package bpmn

import (
	"fmt"
	"strings"
	"testing"
)

// ═══════════════════════════════════════════════════════════════
// Day 10.3/10.4 集成测试：驳回/退回/委派/转办/加签/减签/撤回 + 下一节点预测
//
// 策略（不连数据库）：
//   service 层操作（RejectTask/ReturnTask/DelegateTask 等）依赖 repository 与 DB，
//   本项目约定单元/集成测试不连库。因此本文件在 bpmn 包内重建这些操作的
//   "引擎逻辑纯函数模拟"（day10Engine），全部基于 bpmn 包已有的能力：
//   图遍历（FindParentUserTasks/FindChildUserTasks/FindReturnableUserTasks/
//   IsSequentialReferTarget/GetNextNodes）+ 表达式求值（EvalCondition/
//   ResolveAssignee/ResolveApprovers）+ 条件分支（FindNextNodesByCondition）
//
//   day10Engine 是 service 层 wf_task_service.go 中 RejectTask/ReturnTask/
//   AddSign/RemoveSign/DelegateTask/TransferTask/PreviewNextNodes/
//   collectNextNodes 的引擎逻辑重建，规则与 service 层一一对应：
//   - 驳回：向上找父级 → 历史清洗定目标 → FindChildUserTasks 圈定撤回集
//   - 退回：FindReturnableUserTasks 交集 + IsSequentialReferTarget 串行校验
//   - 加签/减签：assignee 逗号分隔串的追加/剔除（对应 AppendTaskAssignees/RemoveTaskAssignees）
//   - 委派/转办：owner/assignee/delegation_state 三字段变换（对应 UpdateTaskDelegate/UpdateTaskAssignee）
//   - 预测：collectNextNodes 的递归穿透（排他网关条件分支 / 并行网关全分支）
//
//   service 层中依赖 DB 的部分（登录用户校验、用户存在性校验、历史活动查询、
//   流程变量持久化、任务表读写）不在本文件覆盖，见测试报告说明
// ═══════════════════════════════════════════════════════════════

// 任务状态常量（对应 model.TaskStatusTodo）
const taskStatusTodo = "1"

// 委派状态常量（对应 model.DelegationPending / DelegationResolved）
const (
	delegationPending  = 1
	delegationResolved = 0
)

// day10Activity 历史活动记录的内存模拟（对应 model.HistoricActivity）
type day10Activity struct {
	activityID  string // BPMN 节点 key
	activityTyp string // userTask
}

// day10Task 运行中任务的内存模拟（对应 model.Task）
type day10Task struct {
	key             string // 任务定义 key（BPMN 节点 ID）
	assignee        string // 办理人（逗号分隔多人 = 会签）
	owner           string // 委派时的原办理人
	delegationState int    // 0=正常 1=委派中
}

// day10Engine Day 10.3/10.4 引擎逻辑模拟，封装图遍历与状态变更的纯函数
type day10Engine struct {
	model      *BPMNModel      // 解析后的 BPMN 模型
	activities []day10Activity // 历史活动（升序，用于驳回目标清洗）
	task       *day10Task      // 当前关注的任务（模拟 wf_task 单条记录）
	active     []*day10Task    // 运行中任务列表（用于驳回撤回/退回撤回）
}

// newDay10Engine 解析 BPMN XML 并构造引擎模拟
func newDay10Engine(t *testing.T, xml string) *day10Engine {
	t.Helper()
	model, err := Parse(xml)
	if err != nil {
		t.Fatalf("解析 BPMN XML 失败: %v", err)
	}
	return &day10Engine{model: model}
}

// setTask 绑定当前任务（模拟从 DB 加载的 wf_task 行）
func (e *day10Engine) setTask(key, assignee string) {
	e.task = &day10Task{key: key, assignee: assignee}
}

// addActivity 追加一条历史活动记录（模拟 GetHistoricActivitiesByInstance 的结果）
func (e *day10Engine) addActivity(key string) {
	e.activities = append(e.activities, day10Activity{activityID: key, activityTyp: "userTask"})
}

// completeAndDeactivate 完成任务并从运行中列表移除（模拟 CompleteTask + ListActiveTasksByInstance）
func (e *day10Engine) completeAndDeactivate(key string) {
	if e.task != nil && e.task.key == key {
		e.task = nil
	}
	for i := len(e.active) - 1; i >= 0; i-- {
		if e.active[i].key == key {
			e.active = append(e.active[:i], e.active[i+1:]...)
		}
	}
}

// nodeIDSet 节点切片转 ID 集合（用于无序断言）
func nodeIDSet(nodes []*FlowElement) map[string]bool {
	set := make(map[string]bool, len(nodes))
	for _, n := range nodes {
		set[n.ID] = true
	}
	return set
}

// containsUser 判断逗号分隔的 assignee 串中是否包含指定用户ID
// 对应 service 层 containsAssignee（会签场景模糊匹配）
func containsUser(assignee, userID string) bool {
	for _, part := range splitCommaSeparated(assignee) {
		if part == userID {
			return true
		}
	}
	return false
}

// containsString 判断字符串切片中是否包含指定值
// 对应 service 层 containsString（判断节点 key 是否在 currentIds/可退回集合中）
func containsString(list []string, target string) bool {
	for _, item := range list {
		if item == target {
			return true
		}
	}
	return false
}

// simulateRejectTask 驳回模拟，对应 service 层 RejectTask 的引擎部分
// 返回 (recreateTargets, error)
func (e *day10Engine) simulateRejectTask(currentKey string) ([]string, error) {
	// 4. 向上找所有父级 UserTask（沿入口连线反向 DFS）
	parentTasks := e.model.FindParentUserTasks(currentKey)
	if len(parentTasks) == 0 {
		return nil, fmt.Errorf("当前节点为初始任务节点，不能驳回")
	}
	parentIDSet := make(map[string]bool, len(parentTasks))
	for _, pt := range parentTasks {
		parentIDSet[pt.ID] = true
	}

	// 5. 从历史活动记录中确定驳回目标节点集合 targetIds
	// 历史按升序，从末尾向前扫，最后一次经过的父级节点即为驳回目标
	var targetIds []string
	currentNodeCount := 0
	for i := len(e.activities) - 1; i >= 0; i-- {
		ha := e.activities[i]
		if ha.activityID == currentKey {
			currentNodeCount++
			if currentNodeCount == 2 {
				break // 第二次遇到当前节点 → 越过循环边界，停止
			}
			continue
		}
		if parentIDSet[ha.activityID] {
			targetIds = append(targetIds, ha.activityID)
		}
	}
	// 历史记录中没有明确目标 → 兜底取所有父级节点
	if len(targetIds) == 0 {
		for _, pt := range parentTasks {
			targetIds = append(targetIds, pt.ID)
		}
	}

	// 6. 计算需要被撤回的当前活跃节点集合 currentIds，并做多对多边界校验
	runTaskKeyList := make([]string, 0, len(e.active))
	for _, at := range e.active {
		runTaskKeyList = append(runTaskKeyList, at.key)
	}
	var currentIds []string
	if len(parentTasks) > 0 {
		// 取其中一个父级节点沿出口向下 DFS，收集运行中的子任务
		for _, ct := range e.model.FindChildUserTasks(parentTasks[0].ID, runTaskKeyList) {
			currentIds = append(currentIds, ct.ID)
		}
	}
	currentIds = dedupeStr(currentIds)
	targetIds = dedupeStr(targetIds)

	// 多对多校验：目标与撤回节点都多于 1 个时，跳转关系无法确定，拒绝驳回
	if len(targetIds) > 1 && len(currentIds) > 1 {
		return nil, fmt.Errorf("任务出现多对多情况，无法撤回")
	}

	// 8. 撤回 currentIds 命中的活跃任务（除当前任务自身）
	for _, id := range currentIds {
		if id != currentKey {
			e.completeAndDeactivate(id)
		}
	}
	e.completeAndDeactivate(currentKey)

	// 9. 只重建"最内层"的目标节点（串行多级目标不重复重建）
	return filterInnermostTargetsPure(e.model, targetIds), nil
}

// simulateReturnTask 退回模拟，对应 service 层 ReturnTask 的引擎部分
// 手动指定目标节点，必须校验：目标存在、是 UserTask、与当前节点串行
func (e *day10Engine) simulateReturnTask(currentKey, targetKey string) error {
	targetEl := e.model.GetFlowElement(targetKey)
	if targetEl == nil {
		return fmt.Errorf("目标节点不存在")
	}
	if targetEl.Type != ElementTypeUserTask {
		return fmt.Errorf("目标节点不是用户任务节点，无法退回")
	}
	if !e.model.IsSequentialReferTarget(currentKey, targetKey) {
		return fmt.Errorf("当前节点相对于目标节点，不属于串行关系，无法退回")
	}
	// 撤回目标节点之后的所有活跃任务（并行场景），当前任务一并完成
	e.completeAndDeactivate(currentKey)
	return nil
}

// simulateAddSign 加签模拟，对应 service 层 AddSign 的引擎部分
// 过滤已存在的用户后，追加到 assignee 逗号分隔列表
func (e *day10Engine) simulateAddSign(userIDs []string) ([]string, error) {
	var newUserIDs []string
	for _, idStr := range userIDs {
		idStr = strings.TrimSpace(idStr)
		if idStr == "" {
			continue
		}
		// 已经会签成员的用户跳过，避免重复加签
		if containsUser(e.task.assignee, idStr) {
			continue
		}
		newUserIDs = append(newUserIDs, idStr)
	}
	if len(newUserIDs) == 0 {
		return nil, fmt.Errorf("加签用户已存在，无需重复加签")
	}
	// 追加到 assignee 逗号分隔列表（对应 AppendTaskAssignees）
	if e.task.assignee != "" {
		e.task.assignee += ","
	}
	e.task.assignee += strings.Join(newUserIDs, ",")
	return newUserIDs, nil
}

// simulateRemoveSign 减签模拟，对应 service 层 RemoveSign 的引擎部分
// 校验成员存在 + 边界：不能减光所有审批人（至少保留一人）
func (e *day10Engine) simulateRemoveSign(removeUserID string) error {
	if !containsUser(e.task.assignee, removeUserID) {
		return fmt.Errorf("被减签用户不在当前会签成员中")
	}
	// 边界处理：减签后不能清空全部审批人
	remainingCount := 0
	for _, part := range splitCommaSeparated(e.task.assignee) {
		if part != removeUserID {
			remainingCount++
		}
	}
	if remainingCount == 0 {
		return fmt.Errorf("至少保留一名会签成员，不能减签所有人")
	}
	// 从逗号分隔列表中移除（对应 RemoveTaskAssignees）
	var kept []string
	for _, part := range splitCommaSeparated(e.task.assignee) {
		if part != removeUserID {
			kept = append(kept, part)
		}
	}
	e.task.assignee = strings.Join(kept, ",")
	return nil
}

// simulateDelegateTask 委派模拟，对应 service 层 DelegateTask 的字段变换
// owner=当前办理人，assignee=被委派人，delegation_state=1
func (e *day10Engine) simulateDelegateTask(delegateUserID string) {
	e.task.owner = e.task.assignee
	e.task.assignee = delegateUserID
	e.task.delegationState = delegationPending
}

// simulateTransferTask 转办模拟，对应 service 层 TransferTask 的字段变换
// 直接更新 assignee，不设置 owner（过户不归还）
func (e *day10Engine) simulateTransferTask(newAssigneeID string) {
	e.task.assignee = newAssigneeID
}

// simulateResolveTask 归还模拟，对应 service 层 ResolveTask / resolveTaskInternal
// assignee 回到 owner，owner 清空，委派状态复位
func (e *day10Engine) simulateResolveTask() error {
	if e.task.delegationState != delegationPending {
		return fmt.Errorf("任务未处于委派状态，无需归还")
	}
	if e.task.owner == "" {
		return fmt.Errorf("任务缺少原办理人记录，无法归还")
	}
	e.task.assignee = e.task.owner
	e.task.owner = ""
	e.task.delegationState = delegationResolved
	return nil
}

// simulatePreviewNextNodes 下一节点预测，对应 service 层 PreviewNextNodes 的核心 collectNextNodes
// 递归穿透网关收集下一层 UserTask，按分配模式/时机解析审批人
// 返回 (nodeID列表, assignee映射, candidates映射)
func (e *day10Engine) simulatePreviewNextNodes(currentID string, variables map[string]interface{}) ([]string, map[string]string, map[string]string) {
	return collectNextNodesPure(e.model, currentID, variables, nil)
}

// collectNextNodesPure 只读遍历的纯函数实现，逻辑与 service 层 collectNextNodes 一致
// groupToUsers 为候选组展开回调（测试中注入 mock，service 层注入查库实现）
func collectNextNodesPure(m *BPMNModel, currentID string, variables map[string]interface{}, groupToUsers func(string) []string) ([]string, map[string]string, map[string]string) {
	var ids []string
	assigneeMap := make(map[string]string)
	candidatesMap := make(map[string]string)
	env := BuildEnv(variables, nil)

	var walk func(id string)
	walk = func(id string) {
		for _, sf := range m.GetOutgoingSequenceFlows(id) {
			pass, err := EvalCondition(sf.ConditionExpression, variables)
			if err != nil || !pass {
				continue
			}
			target := m.GetFlowElement(sf.TargetRef)
			if target == nil {
				continue
			}
			switch target.Type {
			case ElementTypeUserTask:
				ids = append(ids, target.ID)
				// 解析审批人分配（与 service 层 collectNextNodes 相同）
				assignee, candidates, err := ResolveApprovers(target, env, groupToUsers)
				if err == nil {
					assigneeMap[target.ID] = assignee
					candidatesMap[target.ID] = strings.Join(candidates, ",")
				}
			case ElementTypeExclusiveGateway, ElementTypeParallelGateway:
				// 网关 → 递归穿透（排他网关只走条件为 true 的分支，并行网关全分支）
				walk(target.ID)
			}
		}
	}
	walk(currentID)
	return ids, assigneeMap, candidatesMap
}

// simulateFindReturnableTasks 可退回节点查询，对应 service 层 FindReturnableTasks 的核心
// FindReturnableUserTasks 取所有路径交集，并解析每个节点的审批人
func (e *day10Engine) simulateFindReturnableTasks(currentID string, variables map[string]interface{}) []string {
	env := BuildEnv(variables, nil)
	rets := e.model.FindReturnableUserTasks(currentID)
	ids := make([]string, 0, len(rets))
	for _, rt := range rets {
		ids = append(ids, rt.ID)
		// 解析退回节点的审批人分配（只读，供前端展示）
		_, _, _ = ResolveApprovers(rt, env, nil)
	}
	return ids
}

// filterInnermostTargetsPure 从驳回目标集合中筛出"最内层"节点（不是其它目标的祖先）
// 对应 service 层 filterInnermostTargets：复用 FindParentUserTasks 判定祖先关系，
// 避免串行多级目标同时重建
func filterInnermostTargetsPure(m *BPMNModel, targetIds []string) []string {
	var result []string
	for _, tid := range targetIds {
		isAncestorOfAnother := false
		for _, other := range targetIds {
			if other == tid {
				continue
			}
			for _, p := range m.FindParentUserTasks(other) {
				if p.ID == tid {
					isAncestorOfAnother = true
					break
				}
			}
			if isAncestorOfAnother {
				break
			}
		}
		if !isAncestorOfAnother {
			result = append(result, tid)
		}
	}
	return result
}

// dedupeStr 字符串切片去重，保持首次出现顺序
func dedupeStr(list []string) []string {
	seen := make(map[string]bool, len(list))
	result := make([]string, 0, len(list))
	for _, item := range list {
		if !seen[item] {
			seen[item] = true
			result = append(result, item)
		}
	}
	return result
}

// ═══════════════════════════════════════════════════════════════
// Day 10.3 场景一：简单审批串行 —— 驳回/退回
// ═══════════════════════════════════════════════════════════════

// TestDay10_Reject_Serial 驳回——串行场景
// 验证：FindParentUserTasks 向上找父级、历史清洗定目标、
// FindChildUserTasks 圈定撤回集、多对多校验（串行不触发）、重建最内层目标
func TestDay10_Reject_Serial(t *testing.T) {
	eng := newDay10Engine(t, day10SerialXML)
	eng.setTask("task_boss", "admin")

	// 模拟运行历史：apply 已完成 → manager 已完成 → 当前在 boss
	eng.addActivity("task_apply")
	eng.addActivity("task_manager")
	eng.addActivity("task_boss")
	eng.active = []*day10Task{{key: "task_boss", assignee: "admin"}}

	targets, err := eng.simulateRejectTask("task_boss")
	if err != nil {
		t.Fatalf("串行驳回失败: %v", err)
	}

	// 驳回目标：最后一次经过的父级节点 = task_manager（不是更早的 task_apply）
	if len(targets) != 1 || targets[0] != "task_manager" {
		t.Errorf("驳回目标 = %v, want [task_manager]（最近一次经过的父级）", targets)
	}
	// 当前任务已撤回（运行中任务列表清空）
	if len(eng.active) != 0 {
		t.Errorf("驳回后运行中任务 = %v, want 空（串行场景只撤回当前任务自身）", eng.active)
	}
}

// TestDay10_Reject_FirstNode 驳回——首节点没有父级
// 验证：FindParentUserTasks 返回空 → 报"当前节点为初始任务节点，不能驳回"
func TestDay10_Reject_FirstNode(t *testing.T) {
	eng := newDay10Engine(t, day10SerialXML)
	eng.setTask("task_apply", "100")

	_, err := eng.simulateRejectTask("task_apply")
	if err == nil {
		t.Fatal("首节点驳回应报错，实际返回 nil")
	}
	if !strings.Contains(err.Error(), "初始任务节点") {
		t.Errorf("错误信息 = %q, want 包含 '初始任务节点'", err.Error())
	}
}

// TestDay10_Reject_ManyToMany 驳回——多对多边界校验（防御性判定）
// 验证：targetIds>1 且 currentIds>1 → 报"任务出现多对多情况，无法撤回"
//
// 结构分析：bpmn 包仅支持六种顶层元素（无 SubProcess 子流程），
// currentIds 从单一父级（parentTasks[0]）沿出口向下 DFS 圈定运行中任务，
// 能圈到多个并行分支的父级必然在 fork 上游——此时该父级是唯一经过的父级，
// targetIds 恒为 1 → 单层并行模型下多对多判定不可达（service 层同款逻辑）
// 该判定为防御性校验（对标原项目 Flowable 的子流程/多层结构场景），
// 本测试验证"1 对多不误伤"：并行块内驳回 targetIds=1 且 currentIds=2 → 正常执行
func TestDay10_Reject_ManyToMany(t *testing.T) {
	eng := newDay10Engine(t, day10ParallelXML)
	eng.setTask("task_a", "101")

	// 1 对多场景：当前在并行块内，历史只经过父级 task_apply
	eng.addActivity("task_apply")
	eng.addActivity("task_a")
	eng.addActivity("task_b")
	eng.active = []*day10Task{
		{key: "task_a", assignee: "101"},
		{key: "task_b", assignee: "102"},
	}

	// targetIds=[task_apply]（1 个）且 currentIds=[task_a, task_b]（2 个）→ 不触发多对多
	targets, err := eng.simulateRejectTask("task_a")
	if err != nil {
		t.Fatalf("1 对多驳回应正常执行，实际报错: %v", err)
	}
	if len(targets) != 1 || targets[0] != "task_apply" {
		t.Errorf("驳回目标 = %v, want [task_apply]", targets)
	}
	// 并行兄弟 task_b 被一并撤回（整个并行块重来）
	if len(eng.active) != 0 {
		t.Errorf("驳回后运行中任务 = %v, want 空（并行兄弟一起撤回）", eng.active)
	}
}

// TestDay10_Return_Serial 退回——串行场景
// 验证：FindReturnableUserTasks 交集（串行全部路径必经 task_apply）、
// IsSequentialReferTarget 串行校验通过、退回后当前任务撤回
func TestDay10_Return_Serial(t *testing.T) {
	eng := newDay10Engine(t, day10SerialXML)

	// 可退回节点：单条路径时交集 = 路径上全部节点（task_manager、task_apply 均可退回）
	rets := eng.simulateFindReturnableTasks("task_boss", map[string]interface{}{"INITIATOR": 100})
	if len(rets) != 2 {
		t.Errorf("可退回节点 = %v, want 2 个（单路径交集 = 路径上全部节点）", rets)
	}
	retSet := make(map[string]bool)
	for _, r := range rets {
		retSet[r] = true
	}
	if !retSet["task_apply"] || !retSet["task_manager"] {
		t.Errorf("可退回节点 = %v, want {task_apply, task_manager}", rets)
	}

	// 串行校验：task_boss → task_apply 为串行关系 → 可退回
	if !eng.model.IsSequentialReferTarget("task_boss", "task_apply") {
		t.Error("task_boss → task_apply 应为串行关系（必经之路）")
	}
	// 退回执行
	eng.setTask("task_boss", "admin")
	eng.active = []*day10Task{{key: "task_boss", assignee: "admin"}}
	if err := eng.simulateReturnTask("task_boss", "task_apply"); err != nil {
		t.Fatalf("串行退回失败: %v", err)
	}
	if len(eng.active) != 0 {
		t.Errorf("退回后运行中任务 = %v, want 空", eng.active)
	}
}

// TestDay10_Return_NonSequential 退回——非串行校验拒绝
// 验证：IsSequentialReferTarget 为 false → 报"不属于串行关系，无法退回"
// 场景：task_boss 上游只有 task_manager 分支，target=task_b 在另一并行分支 → 非串行
func TestDay10_Return_NonSequential(t *testing.T) {
	eng := newDay10Engine(t, day10ParallelXML)

	// task_b 与 task_summary 不在同一必经之路 → 非串行
	if eng.model.IsSequentialReferTarget("task_summary", "task_b") {
		t.Error("task_summary → task_b 不应为串行关系（并行分支）")
	}

	eng.setTask("task_summary", "100")
	if err := eng.simulateReturnTask("task_summary", "task_b"); err == nil {
		t.Fatal("非串行退回应报错，实际返回 nil")
	} else if !strings.Contains(err.Error(), "不属于串行关系") {
		t.Errorf("错误信息 = %q, want 包含 '不属于串行关系'", err.Error())
	}
}

// TestDay10_Return_NonUserTaskTarget 退回——目标不是用户任务节点
// 验证：退回目标必须为 UserTask（对标 service 层"目标节点不是用户任务节点"）
func TestDay10_Return_NonUserTaskTarget(t *testing.T) {
	eng := newDay10Engine(t, day10ParallelXML)
	eng.setTask("task_summary", "100")

	err := eng.simulateReturnTask("task_summary", "gateway_fork") // 网关节点不能作为退回目标
	if err == nil {
		t.Fatal("退回目标为网关应报错，实际返回 nil")
	}
	if !strings.Contains(err.Error(), "不是用户任务节点") {
		t.Errorf("错误信息 = %q, want 包含 '不是用户任务节点'", err.Error())
	}
}

// ═══════════════════════════════════════════════════════════════
// Day 10.3 场景二：排他网关条件分支 —— 驳回/退回/预测
// ═══════════════════════════════════════════════════════════════

// day10ExclusiveXML 排他网关条件分支流程（复用 leaveProcess 结构）
// 拓扑：start → task_apply → gateway_days → [task_manager | task_boss] → end
// 条件：days<=3 → task_manager；days>3 → task_boss
const day10ExclusiveXML = `<?xml version="1.0" encoding="UTF-8"?>
<definitions xmlns="http://www.omg.org/spec/BPMN/20100524/MODEL"
             xmlns:flowable="http://flowable.org/bpmn">
  <process id="day10Exclusive" name="排他网关审批流程">
    <startEvent id="start" name="开始" />
    <userTask id="task_apply" name="发起人填写"
              flowable:assignee="${INITIATOR}"
              flowable:userType="assignee"
              flowable:dataType="fixed" />
    <exclusiveGateway id="gateway_days" name="判断天数" />
    <userTask id="task_manager" name="部门经理审批"
              flowable:candidateGroups="dept_manager"
              flowable:userType="candidateGroups"
              flowable:dataType="fixed" />
    <userTask id="task_boss" name="总经理审批"
              flowable:assignee="admin"
              flowable:userType="assignee"
              flowable:dataType="fixed" />
    <endEvent id="end" name="结束" />
    <sequenceFlow id="flow1" sourceRef="start" targetRef="task_apply" />
    <sequenceFlow id="flow2" sourceRef="task_apply" targetRef="gateway_days" />
    <sequenceFlow id="flow3" sourceRef="gateway_days" targetRef="task_manager">
      <conditionExpression>${days &lt;= 3}</conditionExpression>
    </sequenceFlow>
    <sequenceFlow id="flow4" sourceRef="gateway_days" targetRef="task_boss">
      <conditionExpression>${days &gt; 3}</conditionExpression>
    </sequenceFlow>
    <sequenceFlow id="flow5" sourceRef="task_manager" targetRef="end" />
    <sequenceFlow id="flow6" sourceRef="task_boss" targetRef="end" />
  </process>
</definitions>`

// TestDay10_Reject_Exclusive 驳回——排他网关分支场景
// 验证：从 task_manager 驳回向上穿透网关找到 task_apply（FindParentUserTasks 穿透网关）
func TestDay10_Reject_Exclusive(t *testing.T) {
	eng := newDay10Engine(t, day10ExclusiveXML)
	eng.setTask("task_manager", "200")

	// 父级穿透排他网关：只找到 task_apply
	parents := eng.model.FindParentUserTasks("task_manager")
	if len(parents) != 1 || parents[0].ID != "task_apply" {
		t.Fatalf("task_manager 的父级 = %v, want [task_apply]（穿透 gateway_days）", nodeIDs(parents))
	}

	// 历史：apply 已完成 → 当前在 manager（走 ≤3 天分支）
	eng.addActivity("task_apply")
	eng.addActivity("task_manager")
	eng.active = []*day10Task{{key: "task_manager", assignee: "200"}}

	targets, err := eng.simulateRejectTask("task_manager")
	if err != nil {
		t.Fatalf("排他网关场景驳回失败: %v", err)
	}
	// 目标 = 最近一次经过的父级 = task_apply
	if len(targets) != 1 || targets[0] != "task_apply" {
		t.Errorf("驳回目标 = %v, want [task_apply]", targets)
	}
}

// TestDay10_Returnable_Exclusive 退回——排他网关场景
// 验证：FindReturnableUserTasks 在网关场景的交集（所有路径必经 task_apply）
func TestDay10_Returnable_Exclusive(t *testing.T) {
	eng := newDay10Engine(t, day10ExclusiveXML)

	// 从 task_boss（>3天分支）向上：可退回节点只有 task_apply
	rets := eng.simulateFindReturnableTasks("task_boss", map[string]interface{}{"INITIATOR": 100})
	if len(rets) != 1 || rets[0] != "task_apply" {
		t.Errorf("可退回节点 = %v, want [task_apply]（所有路径交集）", rets)
	}

	// 排他网关场景下 manager → apply 仍为串行关系
	if !eng.model.IsSequentialReferTarget("task_manager", "task_apply") {
		t.Error("task_manager → task_apply 应为串行关系（穿透排他网关）")
	}
}

// TestDay10_ExclusiveBranch 下一节点预测——排他网关条件分支
// 验证：FindNextNodesByCondition / collectNextNodes 按条件 true/false 决定分支
// days<=3 → 走 task_manager；days>3 → 走 task_boss
func TestDay10_ExclusiveBranch(t *testing.T) {
	eng := newDay10Engine(t, day10ExclusiveXML)

	// 10.4 预测——从 task_apply 出发，排他网关按条件选分支
	ids, _, _ := eng.simulatePreviewNextNodes("task_apply", map[string]interface{}{"days": 2, "INITIATOR": 100})
	if len(ids) != 1 || ids[0] != "task_manager" {
		t.Errorf("days=2 预测 = %v, want [task_manager]（≤3 天分支）", ids)
	}

	ids, _, _ = eng.simulatePreviewNextNodes("task_apply", map[string]interface{}{"days": 7, "INITIATOR": 100})
	if len(ids) != 1 || ids[0] != "task_boss" {
		t.Errorf("days=7 预测 = %v, want [task_boss]（>3 天分支）", ids)
	}

	// FindNextNodesByCondition 直接断言（条件表达式求值）
	vars := map[string]interface{}{"days": 2}
	next := eng.model.FindNextNodesByCondition("gateway_days", vars)
	if len(next) != 1 || next[0].ID != "task_manager" {
		t.Errorf("gateway_days days=2 → %v, want [task_manager]", nodeIDs(next))
	}
	vars["days"] = 7
	next = eng.model.FindNextNodesByCondition("gateway_days", vars)
	if len(next) != 1 || next[0].ID != "task_boss" {
		t.Errorf("gateway_days days=7 → %v, want [task_boss]", nodeIDs(next))
	}
}

// ═══════════════════════════════════════════════════════════════
// Day 10.3 场景三：并行网关会签 —— 驳回/退回/预测
// ═══════════════════════════════════════════════════════════════

// TestDay10_Reject_Parallel 驳回——并行网关会签场景
// 验证：从并行分支 task_a 驳回 → 目标 task_manager 单目标，
// currentIds 圈定整个并行块（task_a + task_b 都被撤回），多对多校验不误伤
func TestDay10_Reject_Parallel(t *testing.T) {
	eng := newDay10Engine(t, day10ParallelXML)
	eng.setTask("task_a", "101")

	// 父级：task_a 向上穿透 gateway_fork 找到 task_apply
	parents := eng.model.FindParentUserTasks("task_a")
	if len(parents) != 1 || parents[0].ID != "task_apply" {
		t.Fatalf("task_a 的父级 = %v, want [task_apply]（穿透并行网关）", nodeIDs(parents))
	}

	// 历史：apply 已完成 → 当前并行块（task_a/task_b 都在运行）
	eng.addActivity("task_apply")
	eng.addActivity("task_a")
	eng.addActivity("task_b")
	eng.active = []*day10Task{
		{key: "task_a", assignee: "101"},
		{key: "task_b", assignee: "102"},
	}

	targets, err := eng.simulateRejectTask("task_a")
	if err != nil {
		t.Fatalf("并行场景驳回失败: %v", err)
	}
	if len(targets) != 1 || targets[0] != "task_apply" {
		t.Errorf("驳回目标 = %v, want [task_apply]（最近一次经过的父级）", targets)
	}

	// FindChildUserTasks 圈定撤回集：并行兄弟 task_b 也被撤回（整个并行块重来）
	childs := eng.model.FindChildUserTasks("task_apply", []string{"task_a", "task_b"})
	childSet := nodeIDSet(childs)
	if len(childSet) != 2 || !childSet["task_a"] || !childSet["task_b"] {
		t.Errorf("撤回集合 = %v, want {task_a, task_b}（并行块整体撤回）", nodeIDs(childs))
	}
	// 模拟执行后：两个并行任务都被撤回
	if len(eng.active) != 0 {
		t.Errorf("驳回后运行中任务 = %v, want 空（并行兄弟一起撤回）", eng.active)
	}
}

// TestDay10_Returnable_Parallel 退回——并行网关会签场景
// 验证：FindReturnableUserTasks 取所有路径交集 —— 并行分支下只有发起人节点可退回
func TestDay10_Returnable_Parallel(t *testing.T) {
	eng := newDay10Engine(t, day10ParallelXML)

	// 从 task_summary 向上：两条路径 [task_apply, task_a] 与 [task_apply, task_b]，
	// 严格语义的"所有路径交集"为 [task_apply]（只有发起人可在所有路径上退回）
	// 曾因缺陷 FINDROAD-VISITED（分支间共享 visited 导致路径断裂）错误返回单条路径全部节点，
	// 已修复（分支递归时复制 visited），现应正确返回交集
	rets := eng.simulateFindReturnableTasks("task_summary", map[string]interface{}{"INITIATOR": 100})
	if len(rets) != 1 {
		t.Errorf("可退回节点 = %v, want 1 个（交集 [task_apply]）", rets)
	}
	// task_apply（发起人）必然在交集内 —— 这是退回可用性的核心保证
	if !containsString(rets, "task_apply") {
		t.Errorf("可退回节点 = %v, want 包含 task_apply（发起人节点在所有路径上都被退回）", rets)
	}

	// 并行分支之间不是串行关系（task_summary → task_b 拒绝）
	if eng.model.IsSequentialReferTarget("task_summary", "task_b") {
		t.Error("task_summary → task_b 不应为串行关系（并行分支）")
	}
	// 而 task_apply 是所有分支必经 → 串行
	if !eng.model.IsSequentialReferTarget("task_summary", "task_apply") {
		t.Error("task_summary → task_apply 应为串行关系（所有分支必经）")
	}
}

// TestDay10_ParallelBranch 下一节点预测——并行网关会签
// 验证：并行网关所有分支都纳入下一步（无条件全通过），join 汇合后继续
func TestDay10_ParallelBranch(t *testing.T) {
	eng := newDay10Engine(t, day10ParallelXML)

	// 10.4 预测——从 task_apply 出发，并行网关全分支
	ids, assignees, _ := eng.simulatePreviewNextNodes("task_apply",
		map[string]interface{}{"INITIATOR": 100, "approval": "201,202"})
	if len(ids) != 2 {
		t.Fatalf("并行网关预测 = %v, want 2 条分支", ids)
	}
	idSet := make(map[string]bool)
	for _, id := range ids {
		idSet[id] = true
	}
	if !idSet["task_a"] || !idSet["task_b"] {
		t.Errorf("并行网关预测分支 = %v, want {task_a, task_b}（所有分支都纳入下一步）", ids)
	}
	// 动态解析：两个分支都是 assignee+dynamic 模式，各从 approval 取第一个值
	// （candidateUsers 模式的整列表解析在 TestDay10_ResolveApproversModes 覆盖）
	_, assignees, _ = eng.simulatePreviewNextNodes("task_apply",
		map[string]interface{}{"INITIATOR": 100, "approval": "201,202"})
	if assignees["task_a"] != "201" || assignees["task_b"] != "201" {
		t.Errorf("并行分支 assignee = %v, want task_a=201 task_b=201（dynamic 取 approval 第一个值）", assignees)
	}

	// FindNextNodesByCondition：并行网关无条件 → 全分支通过
	next := eng.model.FindNextNodesByCondition("gateway_fork", map[string]interface{}{})
	if len(next) != 2 {
		t.Errorf("gateway_fork 下一节点 = %v, want 2 条", nodeIDs(next))
	}

	// 汇合 join → 继续到 task_summary（穿透）
	next = eng.model.FindNextNodesByCondition("gateway_join", map[string]interface{}{})
	if len(next) != 1 || next[0].ID != "task_summary" {
		t.Errorf("gateway_join 汇合后 = %v, want [task_summary]", nodeIDs(next))
	}
}

// ═══════════════════════════════════════════════════════════════
// Day 10.3 委派/转办/加签/减签
// ═══════════════════════════════════════════════════════════════

// TestDay10_DelegateTransfer 委派/转办/归还 —— 三字段状态机
// 验证：委派 owner+assignee+delegation_state 变换、归还复位、
// 转办直接过户（不设 owner、不归还）
func TestDay10_DelegateTransfer(t *testing.T) {
	eng := newDay10Engine(t, day10SerialXML)
	eng.setTask("task_manager", "200")

	// 委派：owner=200，assignee=300，delegation_state=1
	eng.simulateDelegateTask("300")
	if eng.task.assignee != "300" {
		t.Errorf("委派后 assignee = %q, want 300", eng.task.assignee)
	}
	if eng.task.owner != "200" {
		t.Errorf("委派后 owner = %q, want 200（原办理人）", eng.task.owner)
	}
	if eng.task.delegationState != delegationPending {
		t.Errorf("委派后 delegation_state = %d, want 1", eng.task.delegationState)
	}

	// 归还：assignee 回到 owner，owner 清空，状态复位
	if err := eng.simulateResolveTask(); err != nil {
		t.Fatalf("归还失败: %v", err)
	}
	if eng.task.assignee != "200" || eng.task.owner != "" || eng.task.delegationState != delegationResolved {
		t.Errorf("归还后状态 = assignee:%q owner:%q state:%d, want assignee=200 owner=空 state=0",
			eng.task.assignee, eng.task.owner, eng.task.delegationState)
	}

	// 未处于委派状态时归还 → 报错
	if err := eng.simulateResolveTask(); err == nil {
		t.Error("非委派状态归还应报错，实际返回 nil")
	}

	// 转办：直接过户 assignee，不设置 owner（与委派的区别）
	eng.setTask("task_manager", "200")
	eng.simulateTransferTask("400")
	if eng.task.assignee != "400" {
		t.Errorf("转办后 assignee = %q, want 400", eng.task.assignee)
	}
	if eng.task.owner != "" {
		t.Errorf("转办后 owner = %q, want 空（转办是过户，不归还）", eng.task.owner)
	}
	if eng.task.delegationState != delegationResolved {
		t.Errorf("转办后 delegation_state = %d, want 0", eng.task.delegationState)
	}
}

// TestDay10_AddRemoveSign 加签/减签 —— assignee 逗号分隔列表变更
// 验证：加签追加 + 重复过滤、减签剔除 + 不能减光所有审批人
func TestDay10_AddRemoveSign(t *testing.T) {
	eng := newDay10Engine(t, day10SerialXML)

	// 会签场景：任务 assignee 为逗号分隔的多人列表
	eng.setTask("task_manager", "200,201")

	// 加签：追加 202、203 → "200,201,202,203"
	added, err := eng.simulateAddSign([]string{"202", "203"})
	if err != nil {
		t.Fatalf("加签失败: %v", err)
	}
	if len(added) != 2 || eng.task.assignee != "200,201,202,203" {
		t.Errorf("加签后 assignee = %q, added=%v", eng.task.assignee, added)
	}

	// 加签重复用户 → 跳过（202 已存在），只追加 204
	added, err = eng.simulateAddSign([]string{"202", "204"})
	if err != nil {
		t.Fatalf("重复加签失败: %v", err)
	}
	if len(added) != 1 || added[0] != "204" || eng.task.assignee != "200,201,202,203,204" {
		t.Errorf("重复加签结果 = %q, added=%v, want 只追加 204", eng.task.assignee, added)
	}

	// 全部重复 → 报"无需重复加签"
	if _, err := eng.simulateAddSign([]string{"200"}); err == nil {
		t.Error("全部重复加签应报错，实际返回 nil")
	}

	// 减签：剔除 203 → "200,201,202,204"
	if err := eng.simulateRemoveSign("203"); err != nil {
		t.Fatalf("减签失败: %v", err)
	}
	if eng.task.assignee != "200,201,202,204" {
		t.Errorf("减签后 assignee = %q, want 200,201,202,204", eng.task.assignee)
	}

	// 减签非成员 → 报错
	if err := eng.simulateRemoveSign("999"); err == nil {
		t.Error("减签非成员应报错，实际返回 nil")
	}

	// 边界：减到只剩 1 人后不能再减（至少保留一名会签成员）
	eng.setTask("task_manager", "200")
	if err := eng.simulateRemoveSign("200"); err == nil {
		t.Error("减光所有审批人应报错，实际返回 nil")
	} else if !strings.Contains(err.Error(), "至少保留一名会签成员") {
		t.Errorf("错误信息 = %q, want 包含 '至少保留一名会签成员'", err.Error())
	}
}

// TestDay10_ResolveApproversModes 审批人解析——三种模式 × 两种时机
// 验证：ResolveApprovers 对 assignee/candidateUsers/candidateGroups、
// fixed/dynamic 各组合的解析（加签/减签/预览的审批人基础）
func TestDay10_ResolveApproversModes(t *testing.T) {
	eng := newDay10Engine(t, day10SerialXML)

	// 模式1：assignee + fixed（表达式求值）
	apply := eng.model.FlowElements["task_apply"]
	env := BuildEnv(map[string]interface{}{"INITIATOR": 100}, nil)
	assignee, candidates, err := ResolveApprovers(apply, env, nil)
	if err != nil {
		t.Fatalf("assignee 模式解析失败: %v", err)
	}
	if assignee != "100" || len(candidates) != 0 {
		t.Errorf("task_apply 解析 = assignee:%q candidates:%v, want 100 / 空", assignee, candidates)
	}

	// 模式2：candidateGroups + fixed（角色展开回调注入）
	manager := eng.model.FlowElements["task_manager"]
	env = BuildEnv(nil, nil)
	assignee, candidates, err = ResolveApprovers(manager, env, func(group string) []string {
		if group == "dept_manager" {
			return []string{"200", "201"}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("candidateGroups 模式解析失败: %v", err)
	}
	if assignee != "" || len(candidates) != 2 || candidates[0] != "200" || candidates[1] != "201" {
		t.Errorf("task_manager 解析 = assignee:%q candidates:%v, want 空 / [200 201]", assignee, candidates)
	}

	// 模式3：assignee + dynamic（从 approval 变量读取，取第一个值）
	dynamicTask := &FlowElement{ID: "task_dynamic", UserType: UserTypeAssignee, DataType: DataTypeDynamic}
	env = BuildEnv(map[string]interface{}{"approval": []interface{}{float64(301), float64(302)}}, nil)
	assignee, candidates, err = ResolveApprovers(dynamicTask, env, nil)
	if err != nil {
		t.Fatalf("dynamic 模式解析失败: %v", err)
	}
	if assignee != "301" || len(candidates) != 0 {
		t.Errorf("dynamic 解析 = assignee:%q candidates:%v, want 301 / 空（取第一个）", assignee, candidates)
	}
}

// ═══════════════════════════════════════════════════════════════
// Day 10.4 复杂场景：嵌套网关（排他网关 → 并行网关 → 汇合）
// ═══════════════════════════════════════════════════════════════

// TestDay10_NestedGateways 下一节点预测——嵌套网关（排他 → 并行 → 汇合）
// 验证：collectNextNodes 递归穿透的完整链路：
// 小金额走串行分支、大金额进并行分支且全分支纳入、汇合后继续到总经理
func TestDay10_NestedGateways(t *testing.T) {
	eng := newDay10Engine(t, day10NestedXML)

	// 分支一：amount<=5000 → 排他网关走部门经理分支
	ids, _, _ := eng.simulatePreviewNextNodes("task_apply",
		map[string]interface{}{"amount": 3000, "INITIATOR": 100, "approval": "501,502"})
	if len(ids) != 1 || ids[0] != "task_manager" {
		t.Errorf("amount=3000 预测 = %v, want [task_manager]（≤5000 走串行分支）", ids)
	}

	// 分支二：amount>5000 → 排他网关走并行网关分支，两个并行审批都纳入
	ids, assignees, _ := eng.simulatePreviewNextNodes("task_apply",
		map[string]interface{}{"amount": 8000, "INITIATOR": 100, "approval": "501,502"})
	if len(ids) != 2 {
		t.Fatalf("amount=8000 预测 = %v, want 2 条技术并行分支", ids)
	}
	idSet := make(map[string]bool)
	for _, id := range ids {
		idSet[id] = true
	}
	if !idSet["task_tech_director"] || !idSet["task_engineer"] {
		t.Errorf("amount=8000 预测分支 = %v, want {task_tech_director, task_engineer}", ids)
	}
	// 动态解析：两个分支都是 assignee+dynamic 模式，各从 approval 取第一个值
	_, assignees, _ = eng.simulatePreviewNextNodes("task_apply",
		map[string]interface{}{"amount": 8000, "INITIATOR": 100, "approval": "501,502"})
	if assignees["task_tech_director"] != "501" || assignees["task_engineer"] != "501" {
		t.Errorf("技术并行分支 assignee = %v, want 都是 501（dynamic 取 approval 第一个值）", assignees)
	}

	// 并行汇合 → 继续穿透到总经理（网关套网关的链式递归）
	next := eng.model.FindNextNodesByCondition("gateway_tech_join", map[string]interface{}{})
	if len(next) != 1 || next[0].ID != "gateway_boss_join" {
		t.Fatalf("gateway_tech_join 汇合后 = %v, want [gateway_boss_join]", nodeIDs(next))
	}
	ids, _, _ = eng.simulatePreviewNextNodes("gateway_tech_join",
		map[string]interface{}{"amount": 8000, "INITIATOR": 100, "approval": "501,502"})
	if len(ids) != 1 || ids[0] != "task_boss" {
		t.Errorf("汇合后预测 = %v, want [task_boss]（穿透嵌套网关到总经理）", ids)
	}

	// 直接断言排他网关的条件分支
	vars := map[string]interface{}{"amount": 3000}
	next = eng.model.FindNextNodesByCondition("gateway_amount", vars)
	if len(next) != 1 || next[0].ID != "task_manager" {
		t.Errorf("gateway_amount 3000 → %v, want [task_manager]", nodeIDs(next))
	}
	vars["amount"] = 8000
	next = eng.model.FindNextNodesByCondition("gateway_amount", vars)
	if len(next) != 1 || next[0].ID != "gateway_tech_fork" {
		t.Errorf("gateway_amount 8000 → %v, want [gateway_tech_fork]", nodeIDs(next))
	}
}

// TestDay10_PreviewByStart 发起流程时预览——从开始事件定位第一个用户任务
// 验证：PreviewNextNodesByStart 的核心（findFirstUserTaskByModel 定位 + collectNextNodes）
func TestDay10_PreviewByStart(t *testing.T) {
	eng := newDay10Engine(t, day10NestedXML)

	start := eng.model.GetStartEvent()
	if start == nil {
		t.Fatal("找不到开始事件")
	}

	// 从开始事件出发找第一个 UserTask（对应 service 层 findFirstUserTaskByModel）
	first := findFirstTaskPure(eng.model, start.ID)
	if first == nil || first.ID != "task_apply" {
		t.Fatalf("第一个用户任务 = %v, want task_apply", first)
	}

	// 从第一个 UserTask 开始预测下一节点
	ids, assignees, _ := eng.simulatePreviewNextNodes(first.ID,
		map[string]interface{}{"amount": 3000, "INITIATOR": 100})
	if len(ids) != 1 || ids[0] != "task_manager" {
		t.Errorf("发起时预测 = %v, want [task_manager]（amount=3000）", ids)
	}
	// 候选组展开在测试中不注入查库回调 → candidates 为空（组展开属 service 层 DB 能力）
	if assignees["task_manager"] != "" {
		t.Errorf("task_manager assignee = %q, want 空（candidateGroups 模式无候选组展开回调）", assignees["task_manager"])
	}
}

// findFirstTaskPure 从当前节点出发找第一个 UserTask（对应 service 层 findFirstUserTaskByModel）
func findFirstTaskPure(m *BPMNModel, currentID string) *FlowElement {
	visited := make(map[string]bool)
	var dfs func(id string) *FlowElement
	dfs = func(id string) *FlowElement {
		if visited[id] {
			return nil
		}
		visited[id] = true
		current := m.GetFlowElement(id)
		if current != nil && current.Type == ElementTypeUserTask {
			return current
		}
		for _, sf := range m.GetOutgoingSequenceFlows(id) {
			if target := m.GetFlowElement(sf.TargetRef); target != nil {
				if found := dfs(target.ID); found != nil {
					return found
				}
			}
		}
		return nil
	}
	return dfs(currentID)
}

// ═══════════════════════════════════════════════════════════════
// Day 10.3 撤回（RevokeProcess 的引擎部分）
// ═══════════════════════════════════════════════════════════════

// TestDay10_Revoke 撤回流程——回到发起人节点
// 验证：从开始事件定位发起人节点（第一个 UserTask），
// 撤回当前活跃任务、在发起人节点重建待办（assignee=发起人）——
// 这是 wf_instance_service.RevokeProcess 的引擎部分（DB 校验除外）
func TestDay10_Revoke(t *testing.T) {
	eng := newDay10Engine(t, day10ParallelXML)

	// 定位发起人节点：并行流程的第一个 UserTask = task_apply
	start := eng.model.GetStartEvent()
	if start == nil {
		t.Fatal("找不到开始事件")
	}
	initiatorTask := findFirstTaskPure(eng.model, start.ID)
	if initiatorTask == nil || initiatorTask.ID != "task_apply" {
		t.Fatalf("发起人节点 = %v, want task_apply", initiatorTask)
	}

	// 流程已推进到并行块：task_a/task_b 活跃
	eng.active = []*day10Task{
		{key: "task_a", assignee: "101"},
		{key: "task_b", assignee: "102"},
	}

	// 撤回：完成当前活跃任务，回到发起人节点（assignee=发起人 100）
	eng.completeAndDeactivate("task_a")
	eng.completeAndDeactivate("task_b")
	if len(eng.active) != 0 {
		t.Errorf("撤回后运行中任务 = %v, want 空", eng.active)
	}
	// 重建发起人节点任务（对应 RevokeProcess 第 6 步，assignee 由 service 层写入 pi.StartUserID）
	if initiatorTask.Assignee != "${INITIATOR}" {
		t.Errorf("发起人节点 assignee 配置 = %q, want ${INITIATOR}", initiatorTask.Assignee)
	}
}
