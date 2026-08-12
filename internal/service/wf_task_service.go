package service

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/bpmn"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// 任务相关的业务哨兵错误
var (
	ErrTaskNotFound        = errors.New("任务不存在")
	ErrSignUserNotFound    = errors.New("加签用户不存在")
	ErrRemoveUserNotIn     = errors.New("被减签用户不是当前会签成员")
	ErrFlowRecordInstEmpty = errors.New("流程实例ID不能为空")
	// ErrRejectManyToMany 并行网关场景下的多对多边界校验，对标原项目 taskReject()
	// 当要跳转的目标节点(targetIds)和需要撤回的当前节点(currentIds)都多于 1 个时拒绝驳回
	ErrRejectManyToMany = errors.New("任务出现多对多情况，无法撤回")
)

// flowActivityTypeNameMap 历史活动类型到中文名的映射，供流程流转记录展示用
// 对标原项目 BPMN 节点类型语义，兼容引擎已写入的全部类型常量
var flowActivityTypeNameMap = map[string]string{
	model.ActivityTypeStartEvent:       "发起",
	model.ActivityTypeEndEvent:         "结束",
	model.ActivityTypeUserTask:         "审批",
	model.ActivityTypeExclusiveGateway: "排他网关",
	model.ActivityTypeParallelGateway:  "并行网关",
}

// FlowActivityTypeName 将历史活动类型转为中文名，未知类型原样返回
// 导出包装：供 service_test 包单测使用，逻辑同 flowActivityTypeName
func FlowActivityTypeName(t string) string {
	return flowActivityTypeName(t)
}

// flowActivityTypeName 将历史活动类型转为中文名，未知类型原样返回
func flowActivityTypeName(t string) string {
	if name, ok := flowActivityTypeNameMap[t]; ok {
		return name
	}
	return t
}

// FlowTaskDTO 流程任务响应 DTO，对标原项目 FlowTaskDto
type FlowTaskDTO struct {
	TaskID           string     `json:"taskId"`           // 任务ID
	TaskDefKey       string     `json:"taskDefKey"`       // BPMN 节点ID
	TaskName         string     `json:"taskName"`         // 任务名称
	ProcDefID        string     `json:"procDefId"`        // 流程定义ID
	ProcDefName      string     `json:"procDefName"`      // 流程定义名称
	ProcDefVersion   int        `json:"procDefVersion"`   // 流程定义版本
	ProcInsID        string     `json:"procInsId"`        // 流程实例ID
	DeployID         string     `json:"deployId"`         // 部署ID
	CreateTime       *time.Time `json:"createTime"`       // 任务创建时间
	FinishTime       *time.Time `json:"finishTime"`       // 任务完成时间
	Duration         string     `json:"duration"`         // 耗时（格式化字符串）
	StartUserID      string     `json:"startUserId"`      // 发起人ID
	StartUserName    string     `json:"startUserName"`    // 发起人姓名
	StartDeptName    string     `json:"startDeptName"`    // 发起人部门名称
	AssigneeID       int64      `json:"assigneeId"`       // 当前办理人ID
	AssigneeName     string     `json:"assigneeName"`     // 当前办理人姓名
	AssigneeDeptName string     `json:"assigneeDeptName"` // 当前办理人部门
}

// FlowCommentDTO 审批意见 DTO，对标原项目 FlowCommentDto
type FlowCommentDTO struct {
	Type    string `json:"type"`    // 意见类别：1=正常 2=退回 3=驳回 4=委派 5=转办 6=终止
	Comment string `json:"comment"` // 意见内容
}

// FlowRecordDTO 流程流转记录单条 DTO，对标原项目 FlowTaskServiceImpl.flowRecord()
// 由 wf_historic_activity 表记录组装而成，只展示用户任务节点
type FlowRecordDTO struct {
	TaskID       string          `json:"taskId"`       // 任务ID（历史活动记录ID）
	TaskName     string          `json:"taskName"`     // 节点名称
	ActivityID   string          `json:"activityId"`   // BPMN 节点ID
	ActivityType string          `json:"activityType"` // 节点类型 userTask/startEvent/endEvent
	TypeName     string          `json:"typeName"`     // 节点类型中文名（映射自 ActivityType）
	AssigneeID   int64           `json:"assigneeId"`   // 办理人ID
	AssigneeName string          `json:"assigneeName"` // 办理人姓名
	DeptName     string          `json:"deptName"`     // 办理人部门名称
	CreateTime   *time.Time      `json:"createTime"`   // 活动开始时间（接收时间）
	FinishTime   *time.Time      `json:"finishTime"`   // 活动结束时间（处理时间）
	Duration     string          `json:"duration"`     // 耗时（格式化字符串）
	Comment      *FlowCommentDTO `json:"comment"`      // 审批意见
}

// WfTaskService 任务业务服务
// 对标原项目 FlowTaskServiceImpl
type WfTaskService struct {
	taskRepo *repository.WfTaskRepo
	instRepo *repository.WfInstanceRepo
	defRepo  *repository.WfDefinitionRepo
	userRepo *repository.UserRepo
	deptRepo *repository.DeptRepo
	flowEl   *FlowElBuilder
	// flowElFunc 预构建的自定义函数对象，构建一次全流程复用
	flowElFunc *bpmn.FlowEl
}

// NewWfTaskService 创建任务服务
// flowEl 可选（可为 nil）：自定义表达式函数工厂，用于审批推进时对审批人表达式求值
func NewWfTaskService(taskRepo *repository.WfTaskRepo, instRepo *repository.WfInstanceRepo, defRepo *repository.WfDefinitionRepo, userRepo *repository.UserRepo, deptRepo *repository.DeptRepo, flowEl *FlowElBuilder) *WfTaskService {
	s := &WfTaskService{
		taskRepo: taskRepo,
		instRepo: instRepo,
		defRepo:  defRepo,
		userRepo: userRepo,
		deptRepo: deptRepo,
		flowEl:   flowEl,
	}
	if flowEl != nil {
		s.flowElFunc = flowEl.Build()
	}
	return s
}

// buildExprEnv 构造表达式求值环境：流程变量 + 自定义函数对象
// 与 WfInstanceService.buildExprEnv 语义一致，供审批推进时求值审批人表达式
func (s *WfTaskService) buildExprEnv(variables map[string]interface{}) map[string]interface{} {
	if s.flowElFunc != nil {
		return bpmn.BuildEnv(variables, s.flowElFunc.EnvMap())
	}
	return bpmn.BuildEnv(variables, nil)
}

// applyTaskAssignment 按节点的分配模式与时机，把审批人写入任务（待办创建的统一入口）
// assignee 模式 → task.Assignee；candidateUsers/candidateGroups 模式 → task.Candidates
// 内部复用 bpmn.ResolveApprovers，候选组展开通过 s.groupToUsers 查库实现
func (s *WfTaskService) applyTaskAssignment(task *model.Task, target *bpmn.FlowElement, variables map[string]interface{}) {
	env := s.buildExprEnv(variables)
	assignee, candidates, err := bpmn.ResolveApprovers(target, env, s.groupToUsers)
	if err != nil {
		log.Printf("[WARN] 节点 %s 审批人解析失败: %v，任务将无人认领", target.ID, err)
		return
	}
	task.Assignee = assignee
	if len(candidates) > 0 {
		task.Candidates = strings.Join(candidates, ",")
	}
}

// groupToUsers 候选组角色展开，委托给 FlowElBuilder 的查库实现
// 传入 bpmn.ResolveApprovers 作为 candidateGroups 模式的角色展开回调
func (s *WfTaskService) groupToUsers(group string) []string {
	if s.flowEl == nil {
		return nil
	}
	return s.flowEl.GroupToUsers(group)
}

// GetTodoList 待办列表查询，对标原项目 FlowTaskServiceImpl.todoList()
func (s *WfTaskService) GetTodoList(c *gin.Context, keyword string, page, pageSize int) ([]FlowTaskDTO, int64, error) {
	loginUser, err := getLoginUser(c)
	if err != nil {
		return nil, 0, err
	}

	tasks, total, err := s.taskRepo.ListTodoTasks(loginUser.UserID, keyword, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("查询待办列表失败: %w", err)
	}

	dtos := make([]FlowTaskDTO, 0, len(tasks))
	for i := range tasks {
		dtos = append(dtos, s.buildFlowTaskDTO(&tasks[i]))
	}

	return dtos, total, nil
}

// GetFinishedList 已办列表查询，对标原项目 FlowTaskServiceImpl.finishedList()
func (s *WfTaskService) GetFinishedList(c *gin.Context, keyword string, page, pageSize int) ([]FlowTaskDTO, int64, error) {
	loginUser, err := getLoginUser(c)
	if err != nil {
		return nil, 0, err
	}

	tasks, total, err := s.taskRepo.ListDoneTasks(loginUser.UserID, keyword, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("查询已办列表失败: %w", err)
	}

	dtos := make([]FlowTaskDTO, 0, len(tasks))
	for i := range tasks {
		dtos = append(dtos, s.buildFlowTaskDTO(&tasks[i]))
	}

	return dtos, total, nil
}

// buildFlowTaskDTO 将 Task 记录转为 FlowTaskDTO，内部处理查流程实例、流程定义、发起人、部门等关联数据
func (s *WfTaskService) buildFlowTaskDTO(task *model.Task) FlowTaskDTO {
	dto := FlowTaskDTO{
		TaskID:     task.ID,
		TaskDefKey: task.TaskDefinitionKey,
		TaskName:   task.Name,
		ProcInsID:  task.ProcessInstanceID,
		CreateTime: task.CreateTime,
		FinishTime: task.EndTime,
	}

	// 查流程实例
	pi, err := s.instRepo.GetProcessInstanceByID(task.ProcessInstanceID)
	if err != nil {
		return dto
	}

	dto.ProcDefID = pi.ProcessDefinitionID
	dto.StartUserID = strconv.FormatInt(pi.StartUserID, 10)

	// 查流程定义
	pd, err := s.defRepo.GetProcessDefinitionByID(pi.ProcessDefinitionID)
	if err == nil {
		dto.ProcDefName = pd.Name
		dto.ProcDefVersion = pd.Version
		dto.DeployID = pd.DeploymentID
	}

	// 查发起人信息
	startUser, err := s.userRepo.GetByID(pi.StartUserID)
	if err == nil {
		dto.StartUserName = startUser.NickName
		// 查发起人部门
		if startUser.DeptID != nil {
			dept, err := s.deptRepo.GetByID(*startUser.DeptID)
			if err == nil {
				dto.StartDeptName = dept.DeptName
			}
		}
	}

	// 办理人信息
	if task.Assignee != "" {
		assigneeID, err := strconv.ParseInt(task.Assignee, 10, 64)
		if err == nil {
			dto.AssigneeID = assigneeID
			assigneeUser, err := s.userRepo.GetByID(assigneeID)
			if err == nil {
				dto.AssigneeName = assigneeUser.NickName
				if assigneeUser.DeptID != nil {
					dept, err := s.deptRepo.GetByID(*assigneeUser.DeptID)
					if err == nil {
						dto.AssigneeDeptName = dept.DeptName
					}
				}
			}
		}
	}

	// 计算耗时
	dto.Duration = s.calcDuration(task)
	return dto
}

// GetTaskInfo 查询单个任务详情
func (s *WfTaskService) GetTaskInfo(taskID string) (*model.Task, error) {
	task, err := s.taskRepo.GetTaskByID(taskID)
	if err != nil {
		return nil, ErrTaskNotFound
	}
	return task, nil
}

// GetFlowRecord 查询流程流转记录，对标原项目 FlowTaskServiceImpl.flowRecord()
//
// 入参：procInsId 流程实例ID
// 数据来源：wf_historic_activity 表（对标 act_hi_actinst）
// 与原项目的差异（简化模型的取舍）：
//  1. 只保留"用户任务节点"一条记录（原项目会签/多实例会拆成多条 act_hi_actinst，我们对标 FlowTaskDto 语义按任务节点展示）
//  2. 审批意见直接取历史活动的 Comment 字段，并附上意见类别标识（按原项目 FlowComment 枚举：1正常 2退回 3驳回 4委派 5转办 6终止）
//  3. 不做"候选办理人"（candidate）展示——我们的候选人是任务创建时写死的 CandidateUsers，无历史身份链路表可查，故不返回该字段
//  4. 不做 deployId 表单联动（该功能属于表单子系统，Day 9.4 只实现流转记录）
//
// 排序：按活动开始时间倒序（最新在前），与原项目 orderByHistoricActivityInstanceStartTime().desc() 一致
func (s *WfTaskService) GetFlowRecord(procInsID string) ([]FlowRecordDTO, error) {
	// 1. 校验入参非空
	if procInsID == "" {
		return nil, ErrFlowRecordInstEmpty
	}

	// 2. 校验流程实例存在
	if _, err := s.instRepo.GetProcessInstanceByID(procInsID); err != nil {
		return nil, ErrProcessInstanceNotFound
	}

	// 3. 查询历史活动记录（按开始时间倒序，最新在前）
	histActivities, err := s.instRepo.ListHistoricActivitiesByInstance(procInsID)
	if err != nil {
		log.Printf("[ERROR] 查询流程流转记录失败，procInsId=%s: %v", procInsID, err)
		return nil, errors.New("系统繁忙，请稍后再试")
	}

	// 4. 组装流转记录 DTO，只展示用户任务节点（与原项目只处理 taskId 非空的活动一致）
	result := make([]FlowRecordDTO, 0, len(histActivities))
	for i := range histActivities {
		ha := &histActivities[i]
		if ha.ActivityType != model.ActivityTypeUserTask {
			continue
		}
		result = append(result, s.buildFlowRecordDTO(ha))
	}
	return result, nil
}

// buildFlowRecordDTO 将单条历史活动记录转为 FlowRecordDTO，内部查办理人姓名、部门并计算耗时
func (s *WfTaskService) buildFlowRecordDTO(ha *model.HistoricActivity) FlowRecordDTO {
	dto := FlowRecordDTO{
		TaskID:       ha.ID,
		TaskName:     ha.ActivityName,
		ActivityID:   ha.ActivityID,
		ActivityType: ha.ActivityType,
		TypeName:     flowActivityTypeName(ha.ActivityType),
		CreateTime:   ha.StartTime,
		FinishTime:   ha.EndTime,
	}

	// 办理人姓名与部门
	if ha.Assignee != "" {
		if assigneeID, err := strconv.ParseInt(ha.Assignee, 10, 64); err == nil {
			dto.AssigneeID = assigneeID
			if assigneeUser, err := s.userRepo.GetByID(assigneeID); err == nil {
				dto.AssigneeName = assigneeUser.NickName
				if assigneeUser.DeptID != nil {
					if dept, err := s.deptRepo.GetByID(*assigneeUser.DeptID); err == nil {
						dto.DeptName = dept.DeptName
					}
				}
			}
		}
	}

	// 耗时：无结束时间表示节点进行中，不返回耗时（对标原项目 durationInMillis==null 时返回 null）
	if ha.EndTime != nil && ha.StartTime != nil {
		dto.Duration = getDate(ha.EndTime.Sub(*ha.StartTime).Milliseconds())
	}

	// 审批意见：历史活动 Comment 非空时返回
	if ha.Comment != "" {
		dto.Comment = &FlowCommentDTO{
			Type:    flowCommentTypeOf(ha.Comment),
			Comment: ha.Comment,
		}
	}
	return dto
}

// FlowCommentTypeOf 根据审批意见文本推断意见类别
// 导出包装：供 service_test 包单测使用，逻辑同 flowCommentTypeOf
func FlowCommentTypeOf(comment string) string {
	return flowCommentTypeOf(comment)
}

// flowCommentTypeOf 根据审批意见文本推断意见类别，对标原项目 FlowComment 枚举
// 我们的 wf_historic_activity 没有独立的意见类型列，只能从 Comment 文本推断
// 引擎写入的 Comment 格式：
//   - 退回: "退回: xxx"、驳回: "驳回: xxx"（带前缀，用 HasPrefix 精确判断）
//   - 委派: "张三 将任务委派给 李四"、归还: "任务由 李四 归还给原办理人"、转办: "张三 将任务转办给 李四"（含关键词，用 Contains 判断）
//
// 返回: 1=正常 2=退回 3=驳回 4=委派 5=转办 6=终止，无匹配关键词视为正常意见
func flowCommentTypeOf(comment string) string {
	switch {
	case strings.HasPrefix(comment, "驳回"):
		return "3"
	case strings.HasPrefix(comment, "退回"):
		return "2"
	case strings.Contains(comment, "委派") || strings.Contains(comment, "归还"):
		return "4"
	case strings.Contains(comment, "转办"):
		return "5"
	default:
		return "1"
	}
}

// RejectTask 驳回任务，对标原项目 FlowTaskServiceImpl.taskReject()
//
// 业务逻辑：
//  1. 校验任务存在且为待办
//  2. 校验当前用户是办理人
//  3. 解析 BPMN 模型
//  4. 从当前节点向上找所有父级 UserTask
//  5. 从历史记录中确定最后一次经过的父节点作为驳回目标集合 targetIds
//  6. 取一个父级节点向下遍历，与运行中任务比对，算出需撤回的 currentIds
//  7. 多对多边界校验：targetIds>1 且 currentIds>1 → 报错"任务出现多对多情况，无法撤回"
//  8. 完成当前任务 → 记录驳回历史 → 撤回 currentIds 命中的并行任务
//  9. 在目标节点创建新的待办任务
func (s *WfTaskService) RejectTask(c *gin.Context, taskID string, comment string) error {
	// 1. 校验任务
	task, err := s.taskRepo.GetTaskByID(taskID)
	if err != nil {
		return ErrTaskNotFound
	}
	if task.Status != model.TaskStatusTodo {
		return errors.New("任务已被处理，不能重复审批")
	}

	// 2. 校验当前用户是办理人
	loginUser, err := getLoginUser(c)
	if err != nil {
		return err
	}
	assigneeStr := fmt.Sprintf("%d", loginUser.UserID)
	if task.Assignee != "" && task.Assignee != assigneeStr {
		if !containsAssignee(task.Assignee, assigneeStr) {
			return errors.New("你不是当前任务的办理人，无法驳回")
		}
	}

	// 3. 获取流程定义 → 解析 BPMN
	pi, err := s.instRepo.GetProcessInstanceByID(task.ProcessInstanceID)
	if err != nil {
		return fmt.Errorf("查询流程实例失败: %w", err)
	}
	pd, err := s.defRepo.GetProcessDefinitionByID(pi.ProcessDefinitionID)
	if err != nil {
		return fmt.Errorf("查询流程定义失败: %w", err)
	}
	bpmnModel, err := bpmn.Parse(pd.BPMNXML)
	if err != nil {
		return fmt.Errorf("解析 BPMN 失败: %w", err)
	}

	// 4. 向上找所有父级 UserTask（沿入口连线反向 DFS）
	parentTasks := bpmnModel.FindParentUserTasks(task.TaskDefinitionKey)
	if len(parentTasks) == 0 {
		return errors.New("当前节点为初始任务节点，不能驳回")
	}

	// 构造父级节点 ID 集合
	parentIDSet := make(map[string]bool)
	for _, pt := range parentTasks {
		parentIDSet[pt.ID] = true
	}

	// 5. 从历史活动记录中确定驳回目标节点集合 targetIds
	// 对标原项目 taskReject()：向上找父级 + 历史清洗 + 最后一次经过判断
	// 历史记录按开始时间升序，从末尾向前扫，最后一次经过的父级节点即为驳回目标
	histActivities, err := s.instRepo.GetHistoricActivitiesByInstance(task.ProcessInstanceID)
	if err != nil {
		return fmt.Errorf("查询历史活动记录失败: %w", err)
	}

	// 目标节点集合：串行场景命中 1 个，并行分支场景可能命中多个（所有分支最后一次都经过的父级）
	var targetIds []string
	// 已遇到的当前节点次数：0=未遇到 1=当前节点自己(末尾) 2=上次经过当前节点(循环边界)
	currentNodeCount := 0
	for i := len(histActivities) - 1; i >= 0; i-- {
		ha := histActivities[i]
		if ha.ActivityID == task.TaskDefinitionKey {
			currentNodeCount++
			if currentNodeCount == 2 {
				// 第二次遇到当前节点 → 说明已越过最后一次循环范围，停止
				break
			}
			continue
		}
		// 非当前节点：若是父级节点，说明最后一次经过了这个点，需要退回这个点
		if parentIDSet[ha.ActivityID] && ha.ActivityType == model.ActivityTypeUserTask {
			targetIds = append(targetIds, ha.ActivityID)
		}
	}

	// 历史记录中没有明确目标 → 兜底取所有父级节点（并行分支全退回）
	if len(targetIds) == 0 {
		for _, pt := range parentTasks {
			targetIds = append(targetIds, pt.ID)
		}
	}

	// 去重：与原项目 act_hi_taskinst 一行记录一个任务执行不同，
	// 我们的模型每个任务执行会产生 start+complete 两条历史记录，节点 key 会重复出现
	targetIds = dedupeStrings(targetIds)

	// 6. 计算需要被撤回的当前活跃节点集合 currentIds，并做多对多边界校验
	// 对标原项目 taskReject()：取一个父级任务，沿出口连线向下 DFS，
	// 与运行中任务节点 key 比对，找出所有需要撤回的子任务
	// 查询流程实例下所有待办任务（运行中的任务）
	activeTasks, err := s.instRepo.ListActiveTasksByInstance(task.ProcessInstanceID)
	if err != nil {
		return fmt.Errorf("查询运行中任务失败: %w", err)
	}
	// 运行中任务节点 key 集合，供向下遍历比对用
	runTaskKeyList := make([]string, 0, len(activeTasks))
	for _, at := range activeTasks {
		runTaskKeyList = append(runTaskKeyList, at.TaskDefinitionKey)
	}

	// 取其中一个父级任务作为向下遍历起点（原项目注释：后续要么存在公共网关，要么就是串行公共线路）
	var currentIds []string
	if len(parentTasks) > 0 {
		childTasks := bpmnModel.FindChildUserTasks(parentTasks[0].ID, runTaskKeyList)
		for _, ct := range childTasks {
			currentIds = append(currentIds, ct.ID)
		}
	}
	// 去重：同一节点可能被多条汇合连线指向，避免计数虚高影响多对多判定
	currentIds = dedupeStrings(currentIds)

	// 多对多校验：并行网关之前必须存在唯一用户任务节点
	// 当目标节点与撤回节点都多于 1 个时，跳转关系无法确定，拒绝驳回
	// 对标原项目：if (targetIds.size() > 1 && currentIds.size() > 1) throw new CustomException("任务出现多对多情况，无法撤回")
	if len(targetIds) > 1 && len(currentIds) > 1 {
		return ErrRejectManyToMany
	}

	log.Printf("[INFO] 驳回: task=%s → target=%v, currentIds=%v", task.TaskDefinitionKey, targetIds, currentIds)

	// 7. 完成当前任务 + 记录驳回历史
	now := time.Now()
	_ = s.instRepo.CompleteTask(taskID)
	_ = s.instRepo.SaveHistoricActivity(&model.HistoricActivity{
		ID:                fmt.Sprintf("act_%s_%s_reject_%d", task.ProcessInstanceID, task.TaskDefinitionKey, now.UnixNano()),
		ProcessInstanceID: task.ProcessInstanceID,
		ActivityID:        task.TaskDefinitionKey,
		ActivityName:      task.Name,
		ActivityType:      model.ActivityTypeUserTask,
		Assignee:          assigneeStr,
		StartTime:         task.CreateTime,
		EndTime:           &now,
		Comment:           "驳回: " + comment,
	})

	// 8. 撤回需撤回的活跃任务（currentIds 命中的待办任务 + 当前任务本身已完成）
	// 仅撤回 currentIds 圈定的并行分支任务；串行场景 currentIds 只有当前任务自己，不额外撤回
	for _, at := range activeTasks {
		if at.ID == taskID {
			continue
		}
		if containsString(currentIds, at.TaskDefinitionKey) {
			_ = s.instRepo.CompleteTask(at.ID)
			log.Printf("[INFO] 驳回时撤回并行任务: %s (%s)", at.ID, at.Name)
		}
	}

	// 9. 在驳回目标节点创建新的待办任务
	// 只重建"最内层"的目标节点，对标原项目 moveSingleActivityIdToActivityIds 的多目标重建语义：
	//   - 1对多（并行块）：task_a/task_b 互为兄弟无祖先关系 → 所有分支都重建，重新进入并行块
	//   - 串行多级驳回：task_apply→task_manager 是祖先关系 → 只重建最近的 task_manager，
	//     避免串行流程同时出现两个活跃任务导致后续重复创建
	//   - 1对1 / 多对1：目标只有 1 个，正常重建
	recreateTargets := filterInnermostTargets(bpmnModel, targetIds)
	if len(recreateTargets) == 0 {
		// 兜底：过滤异常时至少重建一个目标，保证流程可继续
		recreateTargets = []string{targetIds[0]}
	}
	recreateTime := time.Now()

	for _, targetNodeID := range recreateTargets {
		targetEl := bpmnModel.FlowElements[targetNodeID]
		targetName := targetNodeID
		if targetEl != nil {
			targetName = targetEl.Name
		}
		newTask := model.Task{
			ID:                fmt.Sprintf("task_%s_%s_%s", task.ProcessInstanceID, targetNodeID, uuid.New().String()[:8]),
			ProcessInstanceID: task.ProcessInstanceID,
			TaskDefinitionKey: targetNodeID,
			Name:              targetName,
			Status:            model.TaskStatusTodo,
			CreateTime:        &recreateTime,
		}
		// 保持原来的审批人分配方式（统一按分配模式/时机解析，覆盖候选模式）
		if targetEl != nil {
			allVars, _ := s.instRepo.GetProcessVariables(task.ProcessInstanceID)
			s.applyTaskAssignment(&newTask, targetEl, allVars)
		}
		_ = s.instRepo.SaveTask(&newTask)

		// 记录新节点开始的历史
		_ = s.instRepo.SaveHistoricActivity(&model.HistoricActivity{
			ID:                fmt.Sprintf("act_%s_%s_%d", task.ProcessInstanceID, targetNodeID, recreateTime.UnixNano()),
			ProcessInstanceID: task.ProcessInstanceID,
			ActivityID:        targetNodeID,
			ActivityName:      targetName,
			ActivityType:      model.ActivityTypeUserTask,
			Assignee:          newTask.Assignee,
			StartTime:         &recreateTime,
		})
		log.Printf("[INFO] 驳回重建目标任务: %s（%s）", targetNodeID, targetName)
	}

	log.Printf("[INFO] 驳回成功: 任务 %s 驳回到 %v", taskID, recreateTargets)
	return nil
}

// FilterInnermostTargets 从驳回目标集合中筛出"最内层"节点（不是其它目标的祖先）
// 导出包装：供 service_test 包单测使用，逻辑同 filterInnermostTargets
func FilterInnermostTargets(bpmnModel *bpmn.BPMNModel, targetIds []string) []string {
	return filterInnermostTargets(bpmnModel, targetIds)
}

// filterInnermostTargets 从驳回目标集合中筛出"最内层"节点（不是其它目标的祖先）
// 对标原项目 taskReject() 的多目标重建语义，同时避免串行多级目标同时重建
// 祖先关系判定：复用 bpmn 包的 FindParentUserTasks（沿入口连线向上 DFS）
func filterInnermostTargets(bpmnModel *bpmn.BPMNModel, targetIds []string) []string {
	var result []string
	for _, tid := range targetIds {
		// 判断 tid 是否为其它目标节点的祖先
		isAncestorOfAnother := false
		for _, other := range targetIds {
			if other == tid {
				continue
			}
			for _, p := range bpmnModel.FindParentUserTasks(other) {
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

// FindReturnableTasks 获取可退回的节点列表，对标原项目 FlowTaskServiceImpl.findReturnTaskList()
// 与驳回用的 FindParentUserTasks 不同，这里取所有路径上 UserTask 的"交集"
// 只有所有路径上都存在的节点才可以安全退回（串行关系）
func (s *WfTaskService) FindReturnableTasks(taskID string) ([]NextNodeInfo, error) {
	task, err := s.taskRepo.GetTaskByID(taskID)
	if err != nil {
		return nil, ErrTaskNotFound
	}

	pi, err := s.instRepo.GetProcessInstanceByID(task.ProcessInstanceID)
	if err != nil {
		return nil, fmt.Errorf("查询流程实例失败: %w", err)
	}
	pd, err := s.defRepo.GetProcessDefinitionByID(pi.ProcessDefinitionID)
	if err != nil {
		return nil, fmt.Errorf("查询流程定义失败: %w", err)
	}
	bpmnModel, err := bpmn.Parse(pd.BPMNXML)
	if err != nil {
		return nil, fmt.Errorf("解析 BPMN 失败: %w", err)
	}

	// 使用 FindReturnableUserTasks 取所有路径交集，而非 FindParentUserTasks 取并集
	returnableTasks := bpmnModel.FindReturnableUserTasks(task.TaskDefinitionKey)

	// 加载流程变量，用于解析退回节点的审批人分配
	allVars, _ := s.instRepo.GetProcessVariables(task.ProcessInstanceID)
	env := s.buildExprEnv(allVars)

	var result []NextNodeInfo
	for _, pt := range returnableTasks {
		info := NextNodeInfo{
			NodeID:   pt.ID,
			NodeName: pt.Name,
			Type:     pt.UserType,
			DataType: pt.DataType,
			Vars:     "approval",
		}
		// 解析退回节点的审批人分配（只读），供前端展示
		assignee, candidates, err := bpmn.ResolveApprovers(pt, env, s.groupToUsers)
		if err != nil {
			log.Printf("[WARN] 退回预览节点 %s 审批人解析失败: %v", pt.ID, err)
		} else {
			info.Assignee = assignee
			info.Candidates = strings.Join(candidates, ",")
		}
		result = append(result, info)
	}
	return result, nil
}

// ReturnTask 退回任务，对标原项目 FlowTaskServiceImpl.taskReturn()
//
// 与驳回的区别：
//
//	驳回 — 系统从历史记录自动确定目标，无需串行校验
//	退回 — 用户手动指定目标节点，必须校验串行关系
//
// 业务逻辑：
//  1. 校验任务存在且为待办
//  2. 校验当前用户是办理人
//  3. 校验目标节点存在且为 UserTask
//  4. 校验目标节点与当前节点为串行关系（IsSequentialReferTarget）
//  5. 完成当前任务 → 记录退回历史
//  6. 撤回目标节点之后的所有活跃任务（并行场景）
//  7. 在目标节点重建待办任务 → 记录开始历史
func (s *WfTaskService) ReturnTask(c *gin.Context, taskID, targetKey, comment string) error {
	// 1. 校验任务
	task, err := s.taskRepo.GetTaskByID(taskID)
	if err != nil {
		return ErrTaskNotFound
	}
	if task.Status != model.TaskStatusTodo {
		return errors.New("任务已被处理，不能重复审批")
	}

	// 2. 校验当前用户是办理人
	loginUser, err := getLoginUser(c)
	if err != nil {
		return err
	}
	assigneeStr := fmt.Sprintf("%d", loginUser.UserID)
	if task.Assignee != "" && task.Assignee != assigneeStr {
		if !containsAssignee(task.Assignee, assigneeStr) {
			return errors.New("你不是当前任务的办理人，无法退回")
		}
	}

	// 3. 获取流程定义 → 解析 BPMN
	pi, err := s.instRepo.GetProcessInstanceByID(task.ProcessInstanceID)
	if err != nil {
		return fmt.Errorf("查询流程实例失败: %w", err)
	}
	pd, err := s.defRepo.GetProcessDefinitionByID(pi.ProcessDefinitionID)
	if err != nil {
		return fmt.Errorf("查询流程定义失败: %w", err)
	}
	bpmnModel, err := bpmn.Parse(pd.BPMNXML)
	if err != nil {
		return fmt.Errorf("解析 BPMN 失败: %w", err)
	}

	// 校验目标节点存在且为 UserTask
	targetEl := bpmnModel.GetFlowElement(targetKey)
	if targetEl == nil {
		return errors.New("目标节点不存在")
	}
	if targetEl.Type != bpmn.ElementTypeUserTask {
		return errors.New("目标节点不是用户任务节点，无法退回")
	}

	// 4. 串行关系校验
	if !bpmnModel.IsSequentialReferTarget(task.TaskDefinitionKey, targetKey) {
		return errors.New("当前节点相对于目标节点，不属于串行关系，无法退回")
	}

	now := time.Now()

	// 5. 完成当前任务 + 记录退回历史
	_ = s.instRepo.CompleteTask(taskID)
	_ = s.instRepo.SaveHistoricActivity(&model.HistoricActivity{
		ID:                fmt.Sprintf("act_%s_%s_return_%d", task.ProcessInstanceID, task.TaskDefinitionKey, now.UnixNano()),
		ProcessInstanceID: task.ProcessInstanceID,
		ActivityID:        task.TaskDefinitionKey,
		ActivityName:      task.Name,
		ActivityType:      model.ActivityTypeUserTask,
		Assignee:          assigneeStr,
		StartTime:         task.CreateTime,
		EndTime:           &now,
		Comment:           "退回: " + comment,
	})

	// 6. 撤回目标节点之后的所有活跃任务（并行场景）
	activeTasks, _ := s.instRepo.ListActiveTasksByInstance(task.ProcessInstanceID)
	for _, at := range activeTasks {
		if at.ID != taskID {
			_ = s.instRepo.CompleteTask(at.ID)
			log.Printf("[INFO] 退回时撤回并行任务: %s (%s)", at.ID, at.Name)
		}
	}

	// 7. 在目标节点重建待办任务
	newTask := model.Task{
		ID:                fmt.Sprintf("task_%s_%s_%s", task.ProcessInstanceID, targetKey, uuid.New().String()[:8]),
		ProcessInstanceID: task.ProcessInstanceID,
		TaskDefinitionKey: targetKey,
		Name:              targetEl.Name,
		Status:            model.TaskStatusTodo,
		CreateTime:        &now,
	}
	// 保持目标节点原来的审批人分配方式（统一按分配模式/时机解析，覆盖候选模式）
	allVars, _ := s.instRepo.GetProcessVariables(task.ProcessInstanceID)
	s.applyTaskAssignment(&newTask, targetEl, allVars)
	_ = s.instRepo.SaveTask(&newTask)

	// 记录目标节点开始的历史
	_ = s.instRepo.SaveHistoricActivity(&model.HistoricActivity{
		ID:                fmt.Sprintf("act_%s_%s_%d", task.ProcessInstanceID, targetKey, now.UnixNano()),
		ProcessInstanceID: task.ProcessInstanceID,
		ActivityID:        targetKey,
		ActivityName:      targetEl.Name,
		ActivityType:      model.ActivityTypeUserTask,
		Assignee:          newTask.Assignee,
		StartTime:         &now,
	})

	log.Printf("[INFO] 退回成功: 任务 %s 退回到 %s（%s）", taskID, targetKey, targetEl.Name)
	return nil
}

// DelegateTask 委派任务，对标原项目 FlowTaskServiceImpl.delegateTask()
//
// 委派语义：当前办理人临时把任务交给他人处理，处理完后通过 resolveTask 归还
// 与转办（assignTask）的区别：委派记录 owner，最终所有权仍归 owner
//
// 业务逻辑：
//  1. 校验任务存在且为待办
//  2. 校验当前用户是办理人
//  3. 校验被委派人存在且不是自己
//  4. 更新任务三字段：owner=当前办理人，assignee=被委派人，delegation_state=1
//  5. 记录委派历史
func (s *WfTaskService) DelegateTask(c *gin.Context, taskID, delegateUserID string) error {
	// 1. 校验任务
	task, err := s.taskRepo.GetTaskByID(taskID)
	if err != nil {
		return ErrTaskNotFound
	}
	if task.Status != model.TaskStatusTodo {
		return errors.New("任务已被处理，不能重复委派")
	}

	// 2. 校验当前用户是办理人
	loginUser, err := getLoginUser(c)
	if err != nil {
		return err
	}
	assigneeStr := fmt.Sprintf("%d", loginUser.UserID)
	if task.Assignee != "" && task.Assignee != assigneeStr {
		if !containsAssignee(task.Assignee, assigneeStr) {
			return errors.New("你不是当前任务的办理人，无法委派")
		}
	}

	// 3. 校验被委派人存在且不是自己
	delegateID, err := strconv.ParseInt(delegateUserID, 10, 64)
	if err != nil {
		return errors.New("被委派人ID格式不正确")
	}
	delegateUser, err := s.userRepo.GetByID(delegateID)
	if err != nil || delegateUser.UserID == 0 {
		return errors.New("被委派人不存在")
	}
	if delegateID == loginUser.UserID {
		return errors.New("不能委派给自己")
	}

	// 4. 更新任务：owner=当前办理人，assignee=被委派人，delegation_state=1
	if err := s.taskRepo.UpdateTaskDelegate(taskID, assigneeStr, fmt.Sprintf("%d", delegateID)); err != nil {
		return fmt.Errorf("委派任务失败: %w", err)
	}

	// 5. 记录委派历史
	now := time.Now()
	_ = s.instRepo.SaveHistoricActivity(&model.HistoricActivity{
		ID:                fmt.Sprintf("act_%s_%s_delegate_%d", task.ProcessInstanceID, task.TaskDefinitionKey, now.UnixNano()),
		ProcessInstanceID: task.ProcessInstanceID,
		ActivityID:        task.TaskDefinitionKey,
		ActivityName:      task.Name,
		ActivityType:      model.ActivityTypeUserTask,
		Assignee:          fmt.Sprintf("%d", delegateID),
		StartTime:         task.CreateTime,
		EndTime:           &now,
		Comment:           fmt.Sprintf("%s 将任务委派给 %s", loginUser.NickName, delegateUser.NickName),
	})

	log.Printf("[INFO] 委派成功: 任务 %s 由 %s 委派给 %s", taskID, assigneeStr, delegateUserID)
	return nil
}

// ResolveTask 归还任务，对标原项目 FlowTaskServiceImpl.resolveTask()
// 被委派人处理完后，把任务归还给原办理人（owner）
//
// 业务逻辑：
//  1. 校验任务存在且为待办
//  2. 校验当前用户是被委派人（assignee）
//  3. 校验任务处于委派状态（delegation_state == 1）
//  4. 更新任务：assignee=owner，owner 清空，delegation_state=0
//  5. 记录归还历史
func (s *WfTaskService) ResolveTask(c *gin.Context, taskID string) error {
	// 1. 校验任务
	task, err := s.taskRepo.GetTaskByID(taskID)
	if err != nil {
		return ErrTaskNotFound
	}
	if task.Status != model.TaskStatusTodo {
		return errors.New("任务已被处理，不能重复操作")
	}

	// 2. 校验当前用户是被委派人
	loginUser, err := getLoginUser(c)
	if err != nil {
		return err
	}
	assigneeStr := fmt.Sprintf("%d", loginUser.UserID)
	if task.Assignee != "" && task.Assignee != assigneeStr {
		if !containsAssignee(task.Assignee, assigneeStr) {
			return errors.New("你不是当前任务的办理人，无法归还")
		}
	}

	return s.resolveTaskInternal(task, loginUser.NickName)
}

// resolveTaskInternal 归还任务的内部实现（供 ResolveTask 和 CompleteTask 复用）
// 校验任务处于委派状态，然后执行归还操作
func (s *WfTaskService) resolveTaskInternal(task *model.Task, resolverName string) error {
	// 校验任务处于委派状态
	if task.DelegationState != model.DelegationPending {
		return errors.New("任务未处于委派状态，无需归还")
	}
	if task.Owner == "" {
		return errors.New("任务缺少原办理人记录，无法归还")
	}

	// 执行归还：assignee 回到 owner，owner 清空，委派状态复位
	if err := s.taskRepo.UpdateTaskResolve(task.ID); err != nil {
		return fmt.Errorf("归还任务失败: %w", err)
	}

	// 记录归还历史
	now := time.Now()
	_ = s.instRepo.SaveHistoricActivity(&model.HistoricActivity{
		ID:                fmt.Sprintf("act_%s_%s_resolve_%d", task.ProcessInstanceID, task.TaskDefinitionKey, now.UnixNano()),
		ProcessInstanceID: task.ProcessInstanceID,
		ActivityID:        task.TaskDefinitionKey,
		ActivityName:      task.Name,
		ActivityType:      model.ActivityTypeUserTask,
		Assignee:          task.Owner,
		StartTime:         task.CreateTime,
		EndTime:           &now,
		Comment:           fmt.Sprintf("任务由 %s 归还给原办理人", resolverName),
	})

	log.Printf("[INFO] 归还成功: 任务 %s 归还给原办理人 %s", task.ID, task.Owner)
	return nil
}

// TransferTask 转办任务，对标原项目 FlowTaskServiceImpl.assignTask()
//
// 与委派（DelegateTask）的区别：
//
//	委派 — 记录 owner，办完后归还，delegation_state=1
//	转办 — 直接改 assignee，不设置 owner，不归还，delegation_state 保持 0
//
// 业务逻辑：
//  1. 校验任务存在且为待办
//  2. 校验当前用户是办理人
//  3. 校验新办理人存在且不是自己
//  4. 更新 assignee（不碰 owner 和 delegation_state）
//  5. 记录转办历史
func (s *WfTaskService) TransferTask(c *gin.Context, taskID, newAssigneeID string) error {
	// 1. 校验任务
	task, err := s.taskRepo.GetTaskByID(taskID)
	if err != nil {
		return ErrTaskNotFound
	}
	if task.Status != model.TaskStatusTodo {
		return errors.New("任务已被处理，不能重复转办")
	}

	// 2. 校验当前用户是办理人
	loginUser, err := getLoginUser(c)
	if err != nil {
		return err
	}
	assigneeStr := fmt.Sprintf("%d", loginUser.UserID)
	if task.Assignee != "" && task.Assignee != assigneeStr {
		if !containsAssignee(task.Assignee, assigneeStr) {
			return errors.New("你不是当前任务的办理人，无法转办")
		}
	}

	// 3. 校验新办理人存在且不是自己
	newAssigneeIDInt, err := strconv.ParseInt(newAssigneeID, 10, 64)
	if err != nil {
		return errors.New("新办理人ID格式不正确")
	}
	newAssigneeUser, err := s.userRepo.GetByID(newAssigneeIDInt)
	if err != nil || newAssigneeUser.UserID == 0 {
		return errors.New("新办理人不存在")
	}
	if newAssigneeIDInt == loginUser.UserID {
		return errors.New("不能转办给自己")
	}

	// 4. 直接更新 assignee，不设置 owner（转办是过户，不归还）
	if err := s.taskRepo.UpdateTaskAssignee(taskID, fmt.Sprintf("%d", newAssigneeIDInt)); err != nil {
		return fmt.Errorf("转办任务失败: %w", err)
	}

	// 5. 记录转办历史
	now := time.Now()
	_ = s.instRepo.SaveHistoricActivity(&model.HistoricActivity{
		ID:                fmt.Sprintf("act_%s_%s_transfer_%d", task.ProcessInstanceID, task.TaskDefinitionKey, now.UnixNano()),
		ProcessInstanceID: task.ProcessInstanceID,
		ActivityID:        task.TaskDefinitionKey,
		ActivityName:      task.Name,
		ActivityType:      model.ActivityTypeUserTask,
		Assignee:          fmt.Sprintf("%d", newAssigneeIDInt),
		StartTime:         task.CreateTime,
		EndTime:           &now,
		Comment:           fmt.Sprintf("%s 将任务转办给 %s", loginUser.NickName, newAssigneeUser.NickName),
	})

	log.Printf("[INFO] 转办成功: 任务 %s 由 %s 转办给 %s", taskID, assigneeStr, newAssigneeID)
	return nil
}

// ClaimTask 认领任务，对标原项目 FlowTaskServiceImpl.claim()
// 从候选人池中抢单：任务创建时 assignee 为空、candidates 挂多个候选人，
// 谁先认领谁就是办理人。认领后任务从其他候选人的待办列表中消失
//
// 业务逻辑：
//  1. 校验任务存在且为待办
//  2. 校验任务可认领（有候选人，或尚未被认领）
//  3. 校验当前用户在候选人列表中
//  4. assignee = 当前用户
func (s *WfTaskService) ClaimTask(c *gin.Context, taskID string) error {
	task, err := s.taskRepo.GetTaskByID(taskID)
	if err != nil {
		return ErrTaskNotFound
	}
	if task.Status != model.TaskStatusTodo {
		return errors.New("任务已被处理，不能认领")
	}

	loginUser, err := getLoginUser(c)
	if err != nil {
		return err
	}
	assigneeStr := fmt.Sprintf("%d", loginUser.UserID)

	// 已有人认领则不能再抢
	if task.Assignee != "" && task.Assignee != assigneeStr {
		return errors.New("任务已被他人认领")
	}
	// 已是自己认领，幂等返回成功
	if task.Assignee == assigneeStr {
		return nil
	}

	// 校验当前用户在候选人列表中
	if task.Candidates != "" {
		if !containsAssignee(task.Candidates, assigneeStr) {
			return errors.New("你不是该任务的候选人，无法认领")
		}
	}

	// 认领：assignee = 当前用户
	if err := s.taskRepo.UpdateTaskAssignee(taskID, assigneeStr); err != nil {
		return fmt.Errorf("认领任务失败: %w", err)
	}

	log.Printf("[INFO] 认领成功: 任务 %s 由 %s 认领", taskID, assigneeStr)
	return nil
}

// UnclaimTask 取消认领任务，对标原项目 FlowTaskServiceImpl.unClaim()
// 认领人放弃任务，assignee 清空，任务重新回到候选人池
//
// 业务逻辑：
//  1. 校验任务存在且为待办
//  2. 校验当前用户是办理人（只能取消自己的认领）
//  3. 校验任务有候选人（无候选人的个人任务不能取消认领，否则无人处理）
//  4. assignee 清空
func (s *WfTaskService) UnclaimTask(c *gin.Context, taskID string) error {
	task, err := s.taskRepo.GetTaskByID(taskID)
	if err != nil {
		return ErrTaskNotFound
	}
	if task.Status != model.TaskStatusTodo {
		return errors.New("任务已被处理，不能取消认领")
	}

	loginUser, err := getLoginUser(c)
	if err != nil {
		return err
	}
	assigneeStr := fmt.Sprintf("%d", loginUser.UserID)

	// 只能取消自己的认领
	if task.Assignee != assigneeStr {
		return errors.New("你不是当前任务的办理人，无法取消认领")
	}

	// 没有候选人的个人任务不能取消认领（否则没人能处理）
	if task.Candidates == "" {
		return errors.New("任务没有候选人，不能取消认领")
	}

	// 取消认领：assignee 清空，回到候选人池
	if err := s.taskRepo.UpdateTaskAssignee(taskID, ""); err != nil {
		return fmt.Errorf("取消认领失败: %w", err)
	}

	log.Printf("[INFO] 取消认领成功: 任务 %s 已回到候选人池", taskID)
	return nil
}

// AddSign 加签，对标原项目 FlowTaskServiceImpl.addMultiInstanceExecution()
//
// 原项目语义：通过 Flowable 的 AddMultiInstanceExecutionCmd 在多实例（会签）节点
// 动态增加一个审批人——引擎在 act_ru_task 和 act_ru_identitylink 各生成一条记录
//
// 简化模型语义：会签节点在 wf_task 表只有一条记录，多审批人用 assignee 逗号分隔存储
// （如 "101,103"），所以加签 = 把新审批人追加到 assignee 列表末尾，不新增 Task 行
//
// 业务逻辑：
//  1. 校验任务存在且为待办
//  2. 校验当前用户是办理人
//  3. 解析入参用户ID列表，逐个校验用户存在且不是自己
//  4. 过滤掉已存在的用户（避免重复加签）
//  5. 追加到 assignee 逗号分隔列表 → 记录加签历史
func (s *WfTaskService) AddSign(c *gin.Context, taskID string, userIDs []string) error {
	// 1. 校验任务
	task, err := s.taskRepo.GetTaskByID(taskID)
	if err != nil {
		return ErrTaskNotFound
	}
	if task.Status != model.TaskStatusTodo {
		return errors.New("任务已被处理，不能加签")
	}

	// 2. 校验当前用户是办理人
	loginUser, err := getLoginUser(c)
	if err != nil {
		return err
	}
	assigneeStr := fmt.Sprintf("%d", loginUser.UserID)
	if task.Assignee != "" && task.Assignee != assigneeStr {
		if !containsAssignee(task.Assignee, assigneeStr) {
			return errors.New("你不是当前任务的办理人，无法加签")
		}
	}

	// 3. 校验并过滤加签用户
	newUserIDs := make([]string, 0, len(userIDs))
	nickNames := make([]string, 0, len(userIDs))
	for _, idStr := range userIDs {
		uid, err := strconv.ParseInt(strings.TrimSpace(idStr), 10, 64)
		if err != nil {
			return errors.New("加签用户ID格式不正确")
		}
		// 不能加签给自己
		if uid == loginUser.UserID {
			return errors.New("不能加签给自己")
		}
		// 用户必须真实存在
		user, err := s.userRepo.GetByID(uid)
		if err != nil || user.UserID == 0 {
			return ErrSignUserNotFound
		}
		// 已经是会签成员的用户跳过，避免重复加签
		if containsAssignee(task.Assignee, fmt.Sprintf("%d", uid)) {
			continue
		}
		newUserIDs = append(newUserIDs, fmt.Sprintf("%d", uid))
		nickNames = append(nickNames, user.NickName)
	}

	// 全部是已加签用户，视为重复操作
	if len(newUserIDs) == 0 {
		return errors.New("加签用户已存在，无需重复加签")
	}

	// 4. 追加到 assignee 逗号分隔列表
	if err := s.taskRepo.AppendTaskAssignees(taskID, newUserIDs); err != nil {
		log.Printf("[ERROR] 加签失败，任务 %s: %v", taskID, err)
		return errors.New("系统繁忙，请稍后再试")
	}

	// 5. 记录加签历史
	now := time.Now()
	_ = s.instRepo.SaveHistoricActivity(&model.HistoricActivity{
		ID:                fmt.Sprintf("act_%s_%s_addSign_%d", task.ProcessInstanceID, task.TaskDefinitionKey, now.UnixNano()),
		ProcessInstanceID: task.ProcessInstanceID,
		ActivityID:        task.TaskDefinitionKey,
		ActivityName:      task.Name,
		ActivityType:      model.ActivityTypeUserTask,
		Assignee:          assigneeStr,
		StartTime:         task.CreateTime,
		EndTime:           &now,
		Comment:           fmt.Sprintf("%s 将 %s 加入会签成员", loginUser.NickName, strings.Join(nickNames, ", ")),
	})

	log.Printf("[INFO] 加签成功: 任务 %s（%s）新增审批人 %s", taskID, task.Name, strings.Join(newUserIDs, ","))
	return nil
}

// RemoveSign 减签，对标原项目 FlowTaskServiceImpl.deleteMultiInstanceExecution()
//
// 原项目语义：通过 Flowable 的 DeleteMultiInstanceExecutionCmd 在会签（多实例）节点
// 动态移除一个实例——命令删除该实例的 act_ru_task，被移除的实例不再参与会签统计
// 入参是 currentChildExecutionId（子执行流ID）+ flag（该实例是否已执行）
//
// 简化模型语义：会签节点在 wf_task 表只有一条记录，多审批人用 assignee 逗号分隔存储
// （如 "101,103"），所以减签 = 从 assignee 逗号分隔串中剔除指定用户，不新增 Task 行
// 入参直接简化为被减签用户ID，与前端业务语义一一对应
//
// 业务逻辑：
//  1. 校验任务存在且为待办
//  2. 校验当前用户是办理人
//  3. 解析入参用户ID，校验用户存在且不是自己
//  4. 校验被减签用户真实存在于当前 assignee 列表中（否则报业务错误）
//  5. 从 assignee 逗号分隔列表中移除该用户
//  6. 减光后的边界处理：不允许减光所有审批人（至少保留一人）
//  7. 记录减签历史
func (s *WfTaskService) RemoveSign(c *gin.Context, taskID, removeUserID string) error {
	// 1. 校验任务
	task, err := s.taskRepo.GetTaskByID(taskID)
	if err != nil {
		return ErrTaskNotFound
	}
	if task.Status != model.TaskStatusTodo {
		return errors.New("任务已被处理，不能减签")
	}

	// 2. 校验当前用户是办理人
	loginUser, err := getLoginUser(c)
	if err != nil {
		return err
	}
	assigneeStr := fmt.Sprintf("%d", loginUser.UserID)
	if task.Assignee != "" && task.Assignee != assigneeStr {
		if !containsAssignee(task.Assignee, assigneeStr) {
			return errors.New("你不是当前任务的办理人，无法减签")
		}
	}

	// 3. 解析入参用户ID，校验用户存在且不是自己
	removeID, err := strconv.ParseInt(strings.TrimSpace(removeUserID), 10, 64)
	if err != nil {
		return errors.New("被减签用户ID格式不正确")
	}
	// 不能减签给自己
	if removeID == loginUser.UserID {
		return errors.New("不能减签给自己")
	}
	// 用户必须真实存在
	removeUser, err := s.userRepo.GetByID(removeID)
	if err != nil || removeUser.UserID == 0 {
		return errors.New("被减签用户不存在")
	}

	// 4. 校验被减签用户真实存在于当前 assignee 列表中
	removeUserStr := fmt.Sprintf("%d", removeID)
	if !containsAssignee(task.Assignee, removeUserStr) {
		return ErrRemoveUserNotIn
	}

	// 5. 边界处理：减签后不能清空全部审批人（至少要保留一人处理任务）
	// 从 assignee 串中剔除待移除用户后统计剩余人数
	remainingCount := 0
	for _, part := range splitByComma(task.Assignee) {
		if part != "" && part != removeUserStr {
			remainingCount++
		}
	}
	if remainingCount == 0 {
		return errors.New("至少保留一名会签成员，不能减签所有人")
	}

	// 6. 从 assignee 逗号分隔列表中移除该用户
	if err := s.taskRepo.RemoveTaskAssignees(taskID, []string{removeUserStr}); err != nil {
		log.Printf("[ERROR] 减签失败，任务 %s: %v", taskID, err)
		return errors.New("系统繁忙，请稍后再试")
	}

	// 7. 记录减签历史
	now := time.Now()
	_ = s.instRepo.SaveHistoricActivity(&model.HistoricActivity{
		ID:                fmt.Sprintf("act_%s_%s_removeSign_%d", task.ProcessInstanceID, task.TaskDefinitionKey, now.UnixNano()),
		ProcessInstanceID: task.ProcessInstanceID,
		ActivityID:        task.TaskDefinitionKey,
		ActivityName:      task.Name,
		ActivityType:      model.ActivityTypeUserTask,
		Assignee:          assigneeStr,
		StartTime:         task.CreateTime,
		EndTime:           &now,
		Comment:           fmt.Sprintf("%s 将 %s 移出会签成员", loginUser.NickName, removeUser.NickName),
	})

	log.Printf("[INFO] 减签成功: 任务 %s（%s）移除审批人 %s", taskID, task.Name, removeUserStr)
	return nil
}

// CompleteTask 审批通过，对标原项目 FlowTaskServiceImpl.complete()
// 核心流程：
//  1. 校验任务存在且为待办状态
//  2. 校验当前用户是办理人
//  3. 完成当前任务：status=2，end_time=now
//  4. 记录 HistoricActivity（审批通过活动）
//  5. 保存前端传入的新流程变量
//  6. 合并所有流程变量用于网关条件计算
//  7. 递归穿透 BPMN 图创建下一节点任务
//  8. 如果没有下一节点 → 流程结束
func (s *WfTaskService) CompleteTask(c *gin.Context, taskID string, comment string, variables map[string]interface{}) error {
	// 1. 校验任务
	task, err := s.taskRepo.GetTaskByID(taskID)
	if err != nil {
		return ErrTaskNotFound
	}
	if task.Status != model.TaskStatusTodo {
		return errors.New("任务已被处理，不能重复审批")
	}

	// 2. 校验当前用户是办理人
	loginUser, err := getLoginUser(c)
	if err != nil {
		return err
	}
	assigneeStr := fmt.Sprintf("%d", loginUser.UserID)
	if task.Assignee != "" && task.Assignee != assigneeStr {
		// 会签场景下 assignee 可能是逗号分隔列表，模糊匹配
		if !containsAssignee(task.Assignee, assigneeStr) {
			return errors.New("你不是当前任务的办理人，无法审批")
		}
	}

	// 2.5 委派状态检查：被委派人点"审批通过"时，自动归还给原办理人，流程不前进
	// 对标原项目 complete() 中的 DelegationState.PENDING 判断
	if task.DelegationState == model.DelegationPending {
		if err := s.resolveTaskInternal(task, loginUser.NickName); err != nil {
			return err
		}
		log.Printf("[INFO] 委派中任务 %s 被被委派人审批，自动归还给原办理人 %s", taskID, task.Owner)
		return nil
	}

	now := time.Now()

	// 3. 完成当前任务
	_ = s.instRepo.CompleteTask(taskID)

	// 4. 记录审批通过的历史活动
	activity := &model.HistoricActivity{
		ID:                fmt.Sprintf("act_%s_%s_%d", task.ProcessInstanceID, task.TaskDefinitionKey, now.UnixNano()),
		ProcessInstanceID: task.ProcessInstanceID,
		ActivityID:        task.TaskDefinitionKey,
		ActivityName:      task.Name,
		ActivityType:      model.ActivityTypeUserTask,
		Assignee:          assigneeStr,
		StartTime:         task.CreateTime,
		EndTime:           &now,
		Comment:           comment,
	}
	_ = s.instRepo.SaveHistoricActivity(activity)

	// 5. 保存新传入的流程变量
	if variables != nil {
		for name, val := range variables {
			pv := model.ProcessVariable{
				ID:                fmt.Sprintf("var_%s_%s_%d", task.ProcessInstanceID, name, now.UnixNano()),
				ProcessInstanceID: task.ProcessInstanceID,
				Name:              name,
				Value:             fmt.Sprintf("%v", val),
			}
			_ = s.instRepo.SaveProcessVariable(&pv)
		}
	}

	// 6. 合并所有流程变量（用于网关条件计算）
	allVars, err := s.instRepo.GetProcessVariables(task.ProcessInstanceID)
	if err != nil {
		log.Printf("[WARN] 查询流程变量失败: %v，将使用空变量集合", err)
		allVars = make(map[string]interface{})
	}

	// 7. 获取流程定义 → 解析 BPMN → 沿图递归创建下一节点
	pi, err := s.instRepo.GetProcessInstanceByID(task.ProcessInstanceID)
	if err != nil {
		return fmt.Errorf("查询流程实例失败: %w", err)
	}

	pd, err := s.defRepo.GetProcessDefinitionByID(pi.ProcessDefinitionID)
	if err != nil {
		return fmt.Errorf("查询流程定义失败: %w", err)
	}

	bpmnModel, err := bpmn.Parse(pd.BPMNXML)
	if err != nil {
		return fmt.Errorf("解析 BPMN 失败: %w", err)
	}

	// 8. 沿当前节点出口递归穿透，收集创建的下一节点信息
	hasNext := s.forwardWalk(bpmnModel, task.TaskDefinitionKey, allVars, task.ProcessInstanceID, &now)

	if !hasNext {
		// 没有下一节点 → 流程自然结束
		if err := s.instRepo.EndProcessInstanceComplete(task.ProcessInstanceID); err != nil {
			log.Printf("[WARN] 结束流程实例失败: %v", err)
		}
		endActivity := &model.HistoricActivity{
			ID:                fmt.Sprintf("act_%s_end_%d", task.ProcessInstanceID, now.UnixNano()),
			ProcessInstanceID: task.ProcessInstanceID,
			ActivityID:        "__end__",
			ActivityName:      "流程结束",
			ActivityType:      model.ActivityTypeEndEvent,
			StartTime:         &now,
			EndTime:           &now,
		}
		_ = s.instRepo.SaveHistoricActivity(endActivity)
		log.Printf("[INFO] 流程 %s 审批通过，流程结束", task.ProcessInstanceID)
	}

	log.Printf("[INFO] 任务 %s（%s）审批通过，办理人: %s", taskID, task.Name, loginUser.NickName)
	return nil
}

// forwardWalk 从当前 BPMN 节点出发，沿 SequenceFlow 递归穿透网关，创建 UserTask 待办任务
// 返回 true 表示找到了下一节点（或穿透网关后找到了），false 表示到达结束事件
//
// 递归规则：
//   - UserTask：创建一条待办任务记录 → 返回 true
//   - EndEvent：跳过，不创建任何记录 → 返回 false
//   - ExclusiveGateway：计算每条出口连线的条件，匹配的继续递归
//   - ParallelGateway：所有出口分支同时递归，只要有一条返回 true 就是 true
func (s *WfTaskService) forwardWalk(bpmnModel *bpmn.BPMNModel, currentID string, variables map[string]interface{}, procInstID string, now *time.Time) bool {
	outFlows := bpmnModel.GetOutgoingSequenceFlows(currentID)
	if len(outFlows) == 0 {
		// 没有出口连线——可能是直接结束
		return false
	}

	hasAnyNext := false
	for _, sf := range outFlows {
		// 计算条件表达式——不满足则跳过这条分支
		pass, err := bpmn.EvalCondition(sf.ConditionExpression, variables)
		if err != nil || !pass {
			continue
		}

		target := bpmnModel.GetFlowElement(sf.TargetRef)
		if target == nil {
			continue
		}

		switch target.Type {
		case bpmn.ElementTypeUserTask:
			// 创建新的待办任务
			task := model.Task{
				ID:                fmt.Sprintf("task_%s_%s_%s", procInstID, target.ID, uuid.New().String()[:8]),
				ProcessInstanceID: procInstID,
				TaskDefinitionKey: target.ID,
				Name:              target.Name,
				FormKey:           target.FormKey,
				Status:            model.TaskStatusTodo,
				CreateTime:        now,
			}
			// 统一解析审批人分配（三种模式 × 两种时机）：
			//   assignee 模式 → task.Assignee（含 ${INITIATOR} / ${flowEl.findDeptLeader(INITIATOR)} 表达式求值）
			//   candidateUsers/candidateGroups 模式 → task.Candidates 候选池（认领后才有办理人）
			//   未配置分配 → 均留空，任务等待认领
			s.applyTaskAssignment(&task, target, variables)
			_ = s.instRepo.SaveTask(&task)

			// 创建节点开始的空历史记录（等审批完成后 end_time 被填充）
			_ = s.instRepo.SaveHistoricActivity(&model.HistoricActivity{
				ID:                fmt.Sprintf("act_%s_%s_%d", procInstID, target.ID, now.UnixNano()),
				ProcessInstanceID: procInstID,
				ActivityID:        target.ID,
				ActivityName:      target.Name,
				ActivityType:      model.ActivityTypeUserTask,
				Assignee:          task.Assignee,
				StartTime:         now,
			})

			hasAnyNext = true

		case bpmn.ElementTypeEndEvent:
			// 到达结束节点，不创建任务，返回 false 让调用方决定是否结束流程
			// nothing to do

		case bpmn.ElementTypeExclusiveGateway:
			// 排他网关：递归穿透
			if s.forwardWalk(bpmnModel, target.ID, variables, procInstID, now) {
				hasAnyNext = true
			}

		case bpmn.ElementTypeParallelGateway:
			// 并行网关：所有分支都递归，互不干扰
			if s.forwardWalk(bpmnModel, target.ID, variables, procInstID, now) {
				hasAnyNext = true
			}
		}
	}
	return hasAnyNext
}

// ContainsAssignee 检查 assignee 字符串中是否包含指定用户ID（逗号分隔场景）
// 导出包装：供 service_test 包单测使用，逻辑同 containsAssignee
func ContainsAssignee(assignee, userID string) bool {
	return containsAssignee(assignee, userID)
}

// containsAssignee 检查 assignee 字符串中是否包含指定用户ID（逗号分隔场景）
func containsAssignee(assignee, userID string) bool {
	// assignee 可能是 "101,103,105" 格式
	for _, part := range splitByComma(assignee) {
		if part == userID {
			return true
		}
	}
	return false
}

// containsString 判断字符串切片中是否包含指定值
// 供驳回/退回时判断任务节点 key 是否在 currentIds 集合中
func containsString(list []string, target string) bool {
	for _, item := range list {
		if item == target {
			return true
		}
	}
	return false
}

// dedupeStrings 字符串切片去重，保持首次出现顺序
// 供驳回目标节点集合 targetIds 去重用（历史记录中同一节点 key 可能出现多次）
func dedupeStrings(list []string) []string {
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

// SplitByComma 按逗号拆分字符串并去空白
// 导出包装：供 service_test 包单测使用，逻辑同 splitByComma
func SplitByComma(s string) []string {
	return splitByComma(s)
}

// splitByComma 按逗号拆分字符串并去空白
func splitByComma(s string) []string {
	var result []string
	current := ""
	for _, ch := range s {
		if ch == ',' {
			result = append(result, trimSpace(current))
			current = ""
		} else {
			current += string(ch)
		}
	}
	result = append(result, trimSpace(current))
	return result
}

// trimSpace 去除字符串首尾空白
func trimSpace(s string) string {
	start, end := 0, len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t') {
		end--
	}
	return s[start:end]
}
func (s *WfTaskService) calcDuration(task *model.Task) string {
	if task.CreateTime == nil {
		return "0秒"
	}

	var endTime time.Time
	if task.EndTime != nil {
		endTime = *task.EndTime
	} else {
		endTime = time.Now()
	}

	return getDate(endTime.Sub(*task.CreateTime).Milliseconds())
}

// PreviewNextNodes 审批时获取下一节点预览，对标原项目 FlowTaskServiceImpl.getNextFlowNode()
// 只遍历 BPMN 图收集节点信息，不创建任何数据库记录
func (s *WfTaskService) PreviewNextNodes(c *gin.Context, taskID string) ([]NextNodeInfo, error) {
	task, err := s.taskRepo.GetTaskByID(taskID)
	if err != nil {
		return nil, ErrTaskNotFound
	}

	// 获取流程变量
	allVars, _ := s.instRepo.GetProcessVariables(task.ProcessInstanceID)
	if allVars == nil {
		allVars = make(map[string]interface{})
	}

	// 获取流程实例 → 流程定义 → 解析 BPMN
	pi, err := s.instRepo.GetProcessInstanceByID(task.ProcessInstanceID)
	if err != nil {
		return nil, fmt.Errorf("查询流程实例失败: %w", err)
	}
	pd, err := s.defRepo.GetProcessDefinitionByID(pi.ProcessDefinitionID)
	if err != nil {
		return nil, fmt.Errorf("查询流程定义失败: %w", err)
	}
	bpmnModel, err := bpmn.Parse(pd.BPMNXML)
	if err != nil {
		return nil, fmt.Errorf("解析 BPMN 失败: %w", err)
	}

	// 只读遍历收集下一节点信息
	nodes := s.collectNextNodes(bpmnModel, task.TaskDefinitionKey, allVars)
	return nodes, nil
}

// PreviewNextNodesByStart 发起流程时获取下一节点预览，对标原项目 FlowTaskServiceImpl.getNextFlowNodeByStart()
func (s *WfTaskService) PreviewNextNodesByStart(defID string, variables map[string]interface{}) ([]NextNodeInfo, error) {
	pd, err := s.defRepo.GetProcessDefinitionByID(defID)
	if err != nil {
		return nil, fmt.Errorf("流程定义不存在: %w", err)
	}

	bpmnModel, err := bpmn.Parse(pd.BPMNXML)
	if err != nil {
		return nil, fmt.Errorf("解析 BPMN 失败: %w", err)
	}

	if variables == nil {
		variables = make(map[string]interface{})
	}

	// 从开始事件出发，先跳到第一个 UserTask
	startEvent := bpmnModel.GetStartEvent()
	if startEvent == nil {
		return nil, fmt.Errorf("流程定义缺少开始事件")
	}

	firstTask := s.findFirstUserTaskByModel(bpmnModel, startEvent.ID)
	if firstTask == nil {
		return nil, fmt.Errorf("无法找到第一个用户任务节点")
	}

	// 从第一个 UserTask 开始，收集下一节点
	nodes := s.collectNextNodes(bpmnModel, firstTask.ID, variables)
	return nodes, nil
}

// NextNodeInfo 下一节点预览信息（只读不写库）
type NextNodeInfo struct {
	NodeID     string `json:"nodeKey"`  // BPMN 节点ID
	NodeName   string `json:"nodeName"` // 节点名称
	Type       string `json:"type"`     // 审批人分配模式 assignee/candidateUsers/candidateGroups
	DataType   string `json:"dataType"` // 分配时机 fixed=设计时固定 dynamic=运行时指定
	Vars       string `json:"vars"`     // 流程变量名（用于前端动态指定审批人时的字段 key）
	Assignee   string `json:"assignee"`   // 已解析的指定审批人（assignee 模式，表达式已求值）
	Candidates string `json:"candidates"` // 已解析的候选人列表（候选模式，逗号分隔）
}

// collectNextNodes 只读遍历——沿 BPMN 图递归穿透网关收集下一层 UserTask 信息
// 除返回节点基础属性外，还按分配模式/时机解析审批人（assignee 或 candidates），
// 供前端在预览阶段展示"谁将收到这个任务"，对标原项目 getFlowAttribute + ResolveAssignee
func (s *WfTaskService) collectNextNodes(bpmnModel *bpmn.BPMNModel, currentID string, variables map[string]interface{}) []NextNodeInfo {
	var result []NextNodeInfo

	outFlows := bpmnModel.GetOutgoingSequenceFlows(currentID)
	for _, sf := range outFlows {
		pass, err := bpmn.EvalCondition(sf.ConditionExpression, variables)
		if err != nil || !pass {
			continue
		}

		target := bpmnModel.GetFlowElement(sf.TargetRef)
		if target == nil {
			continue
		}

		switch target.Type {
		case bpmn.ElementTypeUserTask:
			info := NextNodeInfo{
				NodeID:   target.ID,
				NodeName: target.Name,
				Type:     target.UserType,
				DataType: target.DataType,
				Vars:     "approval",
			}

			// 会签节点：前端按多实例变量选人
			if target.MultiInstance != nil {
				info.Vars = target.MultiInstance.Collection
				info.Type = "multiInstance"
				info.DataType = "dynamic"
			} else {
				// 非会签节点：解析审批人分配（只读，不写库）
				// dynamic 模式下前端已把审批人写入 approval 变量，这里直接展示解析结果
				assignee, candidates, err := bpmn.ResolveApprovers(target, s.buildExprEnv(variables), s.groupToUsers)
				if err != nil {
					log.Printf("[WARN] 预览节点 %s 审批人解析失败: %v", target.ID, err)
				} else {
					info.Assignee = assignee
					info.Candidates = strings.Join(candidates, ",")
				}
			}

			result = append(result, info)

		case bpmn.ElementTypeExclusiveGateway:
			result = append(result, s.collectNextNodes(bpmnModel, target.ID, variables)...)

		case bpmn.ElementTypeParallelGateway:
			result = append(result, s.collectNextNodes(bpmnModel, target.ID, variables)...)
		}
	}
	return result
}

// findFirstUserTaskByModel 从开始事件出发，找第一个 UserTask（无条件跳过，用于发起流程预览）
func (s *WfTaskService) findFirstUserTaskByModel(bpmnModel *bpmn.BPMNModel, currentID string) *bpmn.FlowElement {
	visited := make(map[string]bool)
	return s.findFirstTaskDFS(bpmnModel, currentID, visited)
}

func (s *WfTaskService) findFirstTaskDFS(bpmnModel *bpmn.BPMNModel, currentID string, visited map[string]bool) *bpmn.FlowElement {
	if visited[currentID] {
		return nil
	}
	visited[currentID] = true

	current := bpmnModel.GetFlowElement(currentID)
	if current != nil && current.Type == bpmn.ElementTypeUserTask {
		return current
	}

	outFlows := bpmnModel.GetOutgoingSequenceFlows(currentID)
	for _, sf := range outFlows {
		if sf.ConditionExpression != "" {
			continue // 发起预览时跳过带条件的分支
		}
		if result := s.findFirstTaskDFS(bpmnModel, sf.TargetRef, visited); result != nil {
			return result
		}
	}
	return nil
}

// GetDate 将毫秒时长格式化为可读字符串
// 导出包装：供 service_test 包单测使用，逻辑同 getDate
func GetDate(ms int64) string {
	return getDate(ms)
}

// getDate 将毫秒时长格式化为可读字符串，对标原项目 FlowTaskServiceImpl.getDate()
func getDate(ms int64) string {
	day := ms / (24 * 60 * 60 * 1000)
	hour := (ms / (60 * 60 * 1000)) - day*24
	minute := ((ms / (60 * 1000)) - day*24*60 - hour*60)
	second := (ms/1000 - day*24*60*60 - hour*60*60 - minute*60)

	if day > 0 {
		return fmt.Sprintf("%d天%d小时%d分钟", day, hour, minute)
	}
	if hour > 0 {
		return fmt.Sprintf("%d小时%d分钟", hour, minute)
	}
	if minute > 0 {
		return fmt.Sprintf("%d分钟", minute)
	}
	if second > 0 {
		return fmt.Sprintf("%d秒", second)
	}
	return "0秒"
}
