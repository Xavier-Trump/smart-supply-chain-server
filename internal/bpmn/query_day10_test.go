package bpmn

import (
	"fmt"
	"testing"
)

// ═══════════════════════════════════════════════════════════════
// Day 8/9/10.1 新增图遍历方法的单元测试
// 覆盖：FindReturnableUserTasks（可退回交集）、findRoad/intersectUserTaskSlices、
//       IsSequentialReferTarget（串行校验）、FindChildUserTasks（向下收集）、
//       FindParentUserTasks 的 Day 10.1 补充场景（并行块内向上穿透）
//
// 全部为 bpmn 包纯函数测试：解析 BPMN XML 构造模型，不连数据库
// 拓扑注记：
//   serial —— start → task_apply → task_manager → task_boss → end
//   parallel —— start → task_apply → fork → [task_a, task_b] → join → task_summary → end
//   nested —— start → task_apply → gateway_amount → [task_manager | tech_fork → [tech, eng] → join] → task_boss → end
//   noJoin —— start → task_apply → fork → [task_a1 | task_b1]（各自到 end，无汇合）
// ═══════════════════════════════════════════════════════════════

// ═══════════════════════════════════════════════════════════════
// 测试数据：BPMN XML
// ═══════════════════════════════════════════════════════════════

// day10SerialXML 串行审批流程（退回/串行校验的最简场景）
const day10SerialXML = `<?xml version="1.0" encoding="UTF-8"?>
<definitions xmlns="http://www.omg.org/spec/BPMN/20100524/MODEL"
             xmlns:flowable="http://flowable.org/bpmn">
  <process id="day10Serial" name="串行审批流程">
    <startEvent id="start" name="开始" />
    <userTask id="task_apply" name="发起人填写"
              flowable:assignee="${INITIATOR}"
              flowable:userType="assignee"
              flowable:dataType="fixed" />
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
    <sequenceFlow id="flow2" sourceRef="task_apply" targetRef="task_manager" />
    <sequenceFlow id="flow3" sourceRef="task_manager" targetRef="task_boss" />
    <sequenceFlow id="flow4" sourceRef="task_boss" targetRef="end" />
  </process>
</definitions>`

// day10ParallelXML 并行网关会签流程（退回交集/串行校验的并行场景）
const day10ParallelXML = `<?xml version="1.0" encoding="UTF-8"?>
<definitions xmlns="http://www.omg.org/spec/BPMN/20100524/MODEL"
             xmlns:flowable="http://flowable.org/bpmn">
  <process id="day10Parallel" name="并行会签流程">
    <startEvent id="start" name="开始" />
    <userTask id="task_apply" name="发起人填写"
              flowable:assignee="${INITIATOR}"
              flowable:userType="assignee"
              flowable:dataType="fixed" />
    <parallelGateway id="gateway_fork" name="并行分支" />
    <userTask id="task_a" name="审批人A"
              flowable:assignee="${userA}"
              flowable:userType="assignee"
              flowable:dataType="dynamic" />
    <userTask id="task_b" name="审批人B"
              flowable:assignee="${userB}"
              flowable:userType="assignee"
              flowable:dataType="dynamic" />
    <parallelGateway id="gateway_join" name="并行汇合" />
    <userTask id="task_summary" name="汇总处理"
              flowable:assignee="${INITIATOR}"
              flowable:userType="assignee"
              flowable:dataType="fixed" />
    <endEvent id="end" name="结束" />
    <sequenceFlow id="flow1" sourceRef="start" targetRef="task_apply" />
    <sequenceFlow id="flow2" sourceRef="task_apply" targetRef="gateway_fork" />
    <sequenceFlow id="flow3" sourceRef="gateway_fork" targetRef="task_a" />
    <sequenceFlow id="flow4" sourceRef="gateway_fork" targetRef="task_b" />
    <sequenceFlow id="flow5" sourceRef="task_a" targetRef="gateway_join" />
    <sequenceFlow id="flow6" sourceRef="task_b" targetRef="gateway_join" />
    <sequenceFlow id="flow7" sourceRef="gateway_join" targetRef="task_summary" />
    <sequenceFlow id="flow8" sourceRef="task_summary" targetRef="end" />
  </process>
</definitions>`

// day10NestedXML 嵌套网关流程（排他网关 → 并行网关，退回/串行校验的复杂场景）
const day10NestedXML = `<?xml version="1.0" encoding="UTF-8"?>
<definitions xmlns="http://www.omg.org/spec/BPMN/20100524/MODEL"
             xmlns:flowable="http://flowable.org/bpmn">
  <process id="day10Nested" name="嵌套网关审批流程">
    <startEvent id="start" name="开始" />
    <userTask id="task_apply" name="发起人填写"
              flowable:assignee="${INITIATOR}"
              flowable:userType="assignee"
              flowable:dataType="fixed" />
    <exclusiveGateway id="gateway_amount" name="判断金额" />
    <userTask id="task_manager" name="部门经理审批"
              flowable:candidateGroups="dept_manager"
              flowable:userType="candidateGroups"
              flowable:dataType="fixed" />
    <parallelGateway id="gateway_tech_fork" name="技术并行分支" />
    <userTask id="task_tech_director" name="技术总监审批"
              flowable:assignee="${techDirector}"
              flowable:userType="assignee"
              flowable:dataType="dynamic" />
    <userTask id="task_engineer" name="工程师审批"
              flowable:assignee="${engineer}"
              flowable:userType="assignee"
              flowable:dataType="dynamic" />
    <parallelGateway id="gateway_tech_join" name="技术并行汇合" />
    <exclusiveGateway id="gateway_boss_join" name="判断是否到总经理" />
    <userTask id="task_boss" name="总经理审批"
              flowable:assignee="admin"
              flowable:userType="assignee"
              flowable:dataType="fixed" />
    <endEvent id="end" name="结束" />
    <sequenceFlow id="flow1" sourceRef="start" targetRef="task_apply" />
    <sequenceFlow id="flow2" sourceRef="task_apply" targetRef="gateway_amount" />
    <sequenceFlow id="flow3" sourceRef="gateway_amount" targetRef="task_manager">
      <conditionExpression>${amount &lt;= 5000}</conditionExpression>
    </sequenceFlow>
    <sequenceFlow id="flow4" sourceRef="gateway_amount" targetRef="gateway_tech_fork">
      <conditionExpression>${amount &gt; 5000}</conditionExpression>
    </sequenceFlow>
    <sequenceFlow id="flow5" sourceRef="gateway_tech_fork" targetRef="task_tech_director" />
    <sequenceFlow id="flow6" sourceRef="gateway_tech_fork" targetRef="task_engineer" />
    <sequenceFlow id="flow7" sourceRef="task_tech_director" targetRef="gateway_tech_join" />
    <sequenceFlow id="flow8" sourceRef="task_engineer" targetRef="gateway_tech_join" />
    <sequenceFlow id="flow9" sourceRef="gateway_tech_join" targetRef="gateway_boss_join" />
    <sequenceFlow id="flow10" sourceRef="gateway_boss_join" targetRef="task_boss" />
    <sequenceFlow id="flow11" sourceRef="task_manager" targetRef="end" />
    <sequenceFlow id="flow12" sourceRef="task_boss" targetRef="end" />
  </process>
</definitions>`

// day10NoJoinXML 无汇合流程：并行 fork 后两条分支各自到独立结束事件
// 用于验证"无交集"场景 —— 所有路径没有共同 UserTask（除发起人外）
const day10NoJoinXML = `<?xml version="1.0" encoding="UTF-8"?>
<definitions xmlns="http://www.omg.org/spec/BPMN/20100524/MODEL"
             xmlns:flowable="http://flowable.org/bpmn">
  <process id="noJoinProcess" name="无汇合流程">
    <startEvent id="start" name="开始" />
    <userTask id="task_apply" name="发起人填写"
              flowable:assignee="${INITIATOR}"
              flowable:userType="assignee"
              flowable:dataType="fixed" />
    <parallelGateway id="gateway_fork" name="并行分支" />
    <userTask id="task_a1" name="分支A任务"
              flowable:assignee="${userA}"
              flowable:userType="assignee"
              flowable:dataType="dynamic" />
    <userTask id="task_b1" name="分支B任务"
              flowable:assignee="${userB}"
              flowable:userType="assignee"
              flowable:dataType="dynamic" />
    <endEvent id="end_a" name="结束A" />
    <endEvent id="end_b" name="结束B" />
    <sequenceFlow id="flow1" sourceRef="start" targetRef="task_apply" />
    <sequenceFlow id="flow2" sourceRef="task_apply" targetRef="gateway_fork" />
    <sequenceFlow id="flow3" sourceRef="gateway_fork" targetRef="task_a1" />
    <sequenceFlow id="flow4" sourceRef="gateway_fork" targetRef="task_b1" />
    <sequenceFlow id="flow5" sourceRef="task_a1" targetRef="end_a" />
    <sequenceFlow id="flow6" sourceRef="task_b1" targetRef="end_b" />
  </process>
</definitions>`

// assertIDSet 断言节点切片与期望 ID 集合完全一致（顺序无关）
func assertIDSet(t *testing.T, got []*FlowElement, want []string, label string) {
	t.Helper()
	gotSet := make(map[string]bool, len(got))
	for _, el := range got {
		gotSet[el.ID] = true
	}
	wantSet := make(map[string]bool, len(want))
	for _, id := range want {
		wantSet[id] = true
	}
	if len(gotSet) != len(wantSet) {
		t.Errorf("%s = %v, want %v", label, nodeIDs(got), want)
		return
	}
	for _, id := range want {
		if !gotSet[id] {
			t.Errorf("%s = %v, 缺少 %q（want %v）", label, nodeIDs(got), id, want)
			return
		}
	}
}

// assertSameOrder 断言节点切片与期望 ID 按顺序完全一致
func assertSameOrder(t *testing.T, got []*FlowElement, want []string, label string) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("%s = %v, want %v", label, nodeIDs(got), want)
		return
	}
	for i, id := range want {
		if got[i].ID != id {
			t.Errorf("%s = %v, want %v（第 %d 位不匹配）", label, nodeIDs(got), want, i)
			return
		}
	}
}

// ═══════════════════════════════════════════════════════════════
// FindReturnableUserTasks —— 可退回节点（所有路径交集）
// ═══════════════════════════════════════════════════════════════

// TestDay10_FindReturnableUserTasks_Serial 可退回节点——串行场景
// 拓扑：start → task_apply → task_manager → task_boss → end
// 从 task_boss 向上只有一条路径，全部节点必经 → 返回所有上级 UserTask
func TestDay10_FindReturnableUserTasks_Serial(t *testing.T) {
	model, err := Parse(day10SerialXML)
	if err != nil {
		t.Fatalf("解析 day10SerialXML 失败: %v", err)
	}

	// 从最末节点向上：所有上级审批节点都在唯一路径上 → 全部可退回
	rets := model.FindReturnableUserTasks("task_boss")
	assertIDSet(t, rets, []string{"task_apply", "task_manager"}, "串行流程 task_boss 的可退回节点")

	// 中间节点向上：只剩上级 task_apply
	rets = model.FindReturnableUserTasks("task_manager")
	assertIDSet(t, rets, []string{"task_apply"}, "串行流程 task_manager 的可退回节点")

	fmt.Println("=== 可退回节点·串行场景 OK ===")
	fmt.Printf("  task_boss → %v\n", nodeIDs(model.FindReturnableUserTasks("task_boss")))
}

// TestDay10_FindReturnableUserTasks_Parallel 可退回节点——并行场景（取交集）
// 拓扑：start → task_apply → fork → [task_a, task_b] → join → task_summary → end
// 路径1 = [task_apply, task_a]，路径2 = [task_apply, task_b]
// 交集 = [task_apply] —— 只有发起人节点在所有路径上出现，验证 8.1 由并集修正为交集
func TestDay10_FindReturnableUserTasks_Parallel(t *testing.T) {
	model, err := Parse(day10ParallelXML)
	if err != nil {
		t.Fatalf("解析 day10ParallelXML 失败: %v", err)
	}

	// 并行汇合之后的 task_summary：两条路径，交集应为 [task_apply]
	// 曾因缺陷 FINDROAD-VISITED（findRoad 的 visited 分支间共享导致路径断裂）
	// 错误返回 [task_a, task_apply]，已修复（分支递归时复制 visited），现应正确返回交集
	rets := model.FindReturnableUserTasks("task_summary")
	assertIDSet(t, rets, []string{"task_apply"}, "并行流程 task_summary 的可退回节点（交集）")

	// 并行分支内（join 之前）：只有一条路径 → 上游 task_apply 可退回
	rets = model.FindReturnableUserTasks("task_a")
	assertIDSet(t, rets, []string{"task_apply"}, "并行流程 task_a 的可退回节点")

	rets = model.FindReturnableUserTasks("task_b")
	assertIDSet(t, rets, []string{"task_apply"}, "并行流程 task_b 的可退回节点")

	fmt.Println("=== 可退回节点·并行场景 OK ===")
	fmt.Printf("  task_summary → %v（交集，非并集）\n", nodeIDs(rets))
}

// TestDay10_FindReturnableUserTasks_Nested 可退回节点——嵌套网关场景
// 拓扑：start → task_apply → gateway_amount → [task_manager | tech_fork → [tech, eng] → join] → task_boss → end
// 从 task_boss 向上：路径1 = [task_apply, task_manager]，路径2 = [task_apply, tech, eng]
// 交集 = [task_apply]
func TestDay10_FindReturnableUserTasks_Nested(t *testing.T) {
	model, err := Parse(day10NestedXML)
	if err != nil {
		t.Fatalf("解析 day10NestedXML 失败: %v", err)
	}

	// 曾因缺陷 FINDROAD-VISITED 错误返回 [task_tech_director, task_apply]，
	// 已修复（分支递归时复制 visited），现应正确返回交集 [task_apply]
	rets := model.FindReturnableUserTasks("task_boss")
	assertIDSet(t, rets, []string{"task_apply"}, "嵌套流程 task_boss 的可退回节点（交集）")

	fmt.Println("=== 可退回节点·嵌套网关 OK ===")
	fmt.Printf("  task_boss → %v\n", nodeIDs(rets))
}

// TestDay10_FindReturnableUserTasks_NoIntersect 可退回节点——无交集场景
// 拓扑：start → task_apply → fork → [task_a1 | task_b1]（各自到 end，无汇合）
// 从 task_b1 向上只有一条路径 → 上级 task_apply 可退回（分支任务 A 不可退回）
func TestDay10_FindReturnableUserTasks_NoIntersect(t *testing.T) {
	model, err := Parse(day10NoJoinXML)
	if err != nil {
		t.Fatalf("解析 day10NoJoinXML 失败: %v", err)
	}

	rets := model.FindReturnableUserTasks("task_b1")
	assertIDSet(t, rets, []string{"task_apply"}, "无汇合流程 task_b1 的可退回节点")

	// 首节点：没有入口路径 → 无返回
	rets = model.FindReturnableUserTasks("task_apply")
	if len(rets) != 0 {
		t.Errorf("首节点 task_apply 的可退回节点 = %v, want 空", nodeIDs(rets))
	}

	fmt.Println("=== 可退回节点·无交集场景 OK ===")
	fmt.Printf("  task_b1 → %v\n", nodeIDs(rets))
}

// ═══════════════════════════════════════════════════════════════
// IsSequentialReferTarget —— 退回前置的串行关系校验
// ═══════════════════════════════════════════════════════════════

// TestDay10_IsSequentialReferTarget_Serial 串行校验——串行流程
// 拓扑：start → task_apply → task_manager → task_boss → end
// 当前节点沿入口向上扫描，每条分支都能遇到目标 → 串行成立
func TestDay10_IsSequentialReferTarget_Serial(t *testing.T) {
	model, err := Parse(day10SerialXML)
	if err != nil {
		t.Fatalf("解析 day10SerialXML 失败: %v", err)
	}

	// 隔级目标：task_boss → task_apply 必经 task_manager → 串行
	if !model.IsSequentialReferTarget("task_boss", "task_apply") {
		t.Error("task_boss → task_apply 应为串行关系（必经之路）")
	}
	// 直接上级：task_boss → task_manager 串行
	if !model.IsSequentialReferTarget("task_boss", "task_manager") {
		t.Error("task_boss → task_manager 应为串行关系")
	}
	// 目标为自身：向上扫描只检查上游节点（不含当前节点自身）→ 返回 false
	// 与 Flowable 原实现一致；业务上"退回给当前节点"无意义，且 service 层的
	// 可退回列表只含上级节点，不会出现该调用
	if model.IsSequentialReferTarget("task_manager", "task_manager") {
		t.Error("task_manager → task_manager 应返回 false（自身不是上游节点）")
	}
	// 不存在节点：入口向上扫描不到 → 非串行
	if model.IsSequentialReferTarget("task_boss", "task_not_exist") {
		t.Error("task_boss → 不存在节点不应为串行关系")
	}

	fmt.Println("=== 串行校验·串行流程 OK ===")
	fmt.Printf("  task_boss → task_apply = true\n")
}

// TestDay10_IsSequentialReferTarget_Parallel 串行校验——并行流程
// 拓扑：start → task_apply → fork → [task_a, task_b] → join → task_summary → end
// task_summary 向上有两条分支：一条必经 task_apply（串行成立）；
// 并行兄弟 task_b 只出现在其中一条分支（另一条分支到顶遇不到）→ 非串行
func TestDay10_IsSequentialReferTarget_Parallel(t *testing.T) {
	model, err := Parse(day10ParallelXML)
	if err != nil {
		t.Fatalf("解析 day10ParallelXML 失败: %v", err)
	}

	// 并行汇合后 → 发起人节点：所有分支必经 → 串行
	if !model.IsSequentialReferTarget("task_summary", "task_apply") {
		t.Error("task_summary → task_apply 应为串行关系（所有分支必经）")
	}
	// 并行汇合后 → 并行分支内的任务：另一条分支到顶遇不到目标 → 非串行
	if model.IsSequentialReferTarget("task_summary", "task_b") {
		t.Error("task_summary → task_b 不应为串行关系（并行分支）")
	}
	// 并行分支内部：task_a 与 task_b 互为分支 → 非串行
	if model.IsSequentialReferTarget("task_a", "task_b") {
		t.Error("task_a → task_b 不应为串行关系（并行分支内部）")
	}
	// 分支内 → 发起人：串行
	if !model.IsSequentialReferTarget("task_a", "task_apply") {
		t.Error("task_a → task_apply 应为串行关系")
	}

	fmt.Println("=== 串行校验·并行流程 OK ===")
	fmt.Printf("  task_summary → task_apply = true, task_summary → task_b = false\n")
}

// TestDay10_IsSequentialReferTarget_Nested 串行校验——嵌套网关场景
// 拓扑：start → task_apply → gateway_amount → [task_manager | tech_fork → [tech, eng] → join] → task_boss → end
// task_boss 向上两条路径：路径1 含 task_manager，路径2 含 tech/eng；
// task_manager 只出现在路径1（路径2 到顶遇不到）→ 非串行；
// task_apply 两条路径必经 → 串行
func TestDay10_IsSequentialReferTarget_Nested(t *testing.T) {
	model, err := Parse(day10NestedXML)
	if err != nil {
		t.Fatalf("解析 day10NestedXML 失败: %v", err)
	}

	// 串行分支内的 task_manager 不是 task_boss 的必经之路 → 非串行
	if model.IsSequentialReferTarget("task_boss", "task_manager") {
		t.Error("task_boss → task_manager 不应为串行关系（嵌套并行分支）")
	}
	// 并行分支内的 tech 同理非串行
	if model.IsSequentialReferTarget("task_boss", "task_engineer") {
		t.Error("task_boss → task_engineer 不应为串行关系（嵌套并行分支）")
	}
	// 发起人节点两条路径必经 → 串行
	if !model.IsSequentialReferTarget("task_boss", "task_apply") {
		t.Error("task_boss → task_apply 应为串行关系（所有路径必经）")
	}
	// 并行分支内部互不可退回
	if model.IsSequentialReferTarget("task_tech_director", "task_engineer") {
		t.Error("task_tech_director → task_engineer 不应为串行关系")
	}

	fmt.Println("=== 串行校验·嵌套网关 OK ===")
	fmt.Printf("  task_boss → task_apply = true, task_boss → task_manager = false\n")
}

// ═══════════════════════════════════════════════════════════════
// FindChildUserTasks —— 向下收集运行中的 UserTask（撤回集圈定）
// ═══════════════════════════════════════════════════════════════

// TestDay10_FindChildUserTasks_Serial 向下收集——串行流程
// 拓扑：start → task_apply → task_manager → task_boss → end
// 从 task_apply 向下，运行中 key 含 task_manager/task_boss → 全部收集
func TestDay10_FindChildUserTasks_Serial(t *testing.T) {
	model, err := Parse(day10SerialXML)
	if err != nil {
		t.Fatalf("解析 day10SerialXML 失败: %v", err)
	}

	// 从 task_apply 向下：task_manager 是遇到的第一个运行中 UserTask → 收集后该分支停止
	// 对标原项目：UserTask 是向下遍历的终点（命中即停，不再深入更深层任务）。
	// 串行流程一次只有一个活跃任务，"manager 与 boss 同时运行"不会真实出现，
	// 此断言只验证收集规则（期望 [task_manager]，非 [manager, boss]）
	childs := model.FindChildUserTasks("task_apply", []string{"task_manager", "task_boss"})
	assertIDSet(t, childs, []string{"task_manager"}, "串行流程从 task_apply 向下收集（遇运行中即停止）")

	fmt.Println("=== 向下收集·串行流程 OK ===")
	fmt.Printf("  task_apply → %v\n", nodeIDs(childs))
}

// TestDay10_FindChildUserTasks_Parallel 向下收集——并行网关穿透
// 拓扑：start → task_apply → fork → [task_a, task_b] → join → task_summary → end
// 从 task_apply 向下穿透 fork：两个并行分支的运行中任务都收集；
// 从 fork 向下同样收集；不收集 join/task_summary 之外的非运行中节点
func TestDay10_FindChildUserTasks_Parallel(t *testing.T) {
	model, err := Parse(day10ParallelXML)
	if err != nil {
		t.Fatalf("解析 day10ParallelXML 失败: %v", err)
	}

	// 并行块整体运行中 → 从 task_apply 穿透 fork 收集 task_a + task_b
	childs := model.FindChildUserTasks("task_apply", []string{"task_a", "task_b"})
	assertIDSet(t, childs, []string{"task_a", "task_b"}, "并行流程从 task_apply 向下收集（穿透 fork）")

	// 从 fork 网关本身向下：同样收集两条分支
	childs = model.FindChildUserTasks("gateway_fork", []string{"task_a", "task_b"})
	assertIDSet(t, childs, []string{"task_a", "task_b"}, "并行流程从 gateway_fork 向下收集")

	// 只有一条分支运行中 → 只收集该分支
	childs = model.FindChildUserTasks("task_apply", []string{"task_b"})
	assertIDSet(t, childs, []string{"task_b"}, "并行流程只收集运行中的分支")

	// 分支内节点再向下：task_a → join → task_summary，应穿透 join 收集 summary
	// 注：task_a 是 UserTask 但不在运行 key 中 → 穿透继续，join 穿透后收集 summary
	childs = model.FindChildUserTasks("task_a", []string{"task_summary"})
	assertIDSet(t, childs, []string{"task_summary"}, "task_a 向下穿透 join 收集 task_summary")

	fmt.Println("=== 向下收集·并行流程 OK ===")
	fmt.Printf("  task_apply → %v\n", nodeIDs(childs))
}

// TestDay10_FindChildUserTasks_PassGateway 向下收集——穿透网关到更深层
// 拓扑：start → task_apply → gateway_amount → [task_manager | tech_fork → [tech, eng] → join] → task_boss → end
// 从 task_apply 向下穿透排他 + 并行嵌套网关，收集运行中的深层任务
func TestDay10_FindChildUserTasks_PassGateway(t *testing.T) {
	model, err := Parse(day10NestedXML)
	if err != nil {
		t.Fatalf("解析 day10NestedXML 失败: %v", err)
	}

	// 深层并行分支运行中 → 穿透 gateway_amount + tech_fork 收集
	childs := model.FindChildUserTasks("task_apply", []string{"task_tech_director", "task_engineer"})
	assertIDSet(t, childs, []string{"task_tech_director", "task_engineer"}, "嵌套流程穿透两层网关收集")

	// 串行分支（task_manager 运行中）→ 在 gateway_amount 分支处收集
	childs = model.FindChildUserTasks("task_apply", []string{"task_manager"})
	assertIDSet(t, childs, []string{"task_manager"}, "嵌套流程收集串行分支")

	// 更深层：从 task_boss 继续向下只有 end → 无 UserTask 可收集
	childs = model.FindChildUserTasks("task_boss", []string{"task_boss"})
	if len(childs) != 0 {
		t.Errorf("task_boss 向下收集 = %v, want 空（下游只有 end）", nodeIDs(childs))
	}

	fmt.Println("=== 向下收集·穿透网关 OK ===")
	fmt.Printf("  task_apply → %v\n", nodeIDs(childs))
}

// TestDay10_FindChildUserTasks_NoHit 向下收集——运行中 key 过滤与无命中
// 验证：key 不在运行集合中的 UserTask 不被收集（穿透但不收集）；
// 没有任何命中时返回空；空 key 列表返回空
func TestDay10_FindChildUserTasks_NoHit(t *testing.T) {
	model, err := Parse(day10SerialXML)
	if err != nil {
		t.Fatalf("解析 day10SerialXML 失败: %v", err)
	}

	// key 集合为空 → 无命中
	childs := model.FindChildUserTasks("task_apply", nil)
	if len(childs) != 0 {
		t.Errorf("空 key 列表收集 = %v, want 空", nodeIDs(childs))
	}

	// 运行中 key 只含 task_boss：从 task_apply 向下经过 task_manager（不收集）→ 收集 task_boss
	childs = model.FindChildUserTasks("task_apply", []string{"task_boss"})
	assertIDSet(t, childs, []string{"task_boss"}, "只收集运行中的 task_boss（task_manager 穿透不收集）")

	// 全部不运行 → 空
	childs = model.FindChildUserTasks("task_apply", []string{"task_not_exist"})
	if len(childs) != 0 {
		t.Errorf("无命中收集 = %v, want 空", nodeIDs(childs))
	}

	fmt.Println("=== 向下收集·key 过滤 OK ===")
	fmt.Printf("  仅 task_boss 运行 → %v\n", nodeIDs(childs))
}

// ═══════════════════════════════════════════════════════════════
// FindParentUserTasks —— 向上找父级（Day 10.1 补充场景）
// ═══════════════════════════════════════════════════════════════

// TestDay10_FindParentUserTasks_ParallelBranch 向上找父级——并行分支内
// 拓扑：start → task_apply → fork → [task_a, task_b] → join → task_summary → end
// 分支内 task_a 向上穿透 fork 只找到 task_apply（并行兄弟 task_b 不是父级）；
// task_summary 向上穿透 join + fork 找到全部父级（task_a + task_b 由 query_test 覆盖）
func TestDay10_FindParentUserTasks_ParallelBranch(t *testing.T) {
	model, err := Parse(day10ParallelXML)
	if err != nil {
		t.Fatalf("解析 day10ParallelXML 失败: %v", err)
	}

	// 并行分支内向上：只穿透 fork 找到发起人节点
	parents := model.FindParentUserTasks("task_a")
	assertIDSet(t, parents, []string{"task_apply"}, "task_a 的父级（并行兄弟不互为父级）")

	// 并行分支内向上：task_b 同理
	parents = model.FindParentUserTasks("task_b")
	assertIDSet(t, parents, []string{"task_apply"}, "task_b 的父级")

	fmt.Println("=== 向上找父级·并行分支 OK ===")
	fmt.Printf("  task_a → %v\n", nodeIDs(parents))
}
