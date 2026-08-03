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
	ErrTaskNotFound = errors.New("任务不存在")
)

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

// WfTaskService 任务业务服务
// 对标原项目 FlowTaskServiceImpl
type WfTaskService struct {
	taskRepo *repository.WfTaskRepo
	instRepo *repository.WfInstanceRepo
	defRepo  *repository.WfDefinitionRepo
	userRepo *repository.UserRepo
	deptRepo *repository.DeptRepo
}

// NewWfTaskService 创建任务服务
func NewWfTaskService(taskRepo *repository.WfTaskRepo, instRepo *repository.WfInstanceRepo, defRepo *repository.WfDefinitionRepo, userRepo *repository.UserRepo, deptRepo *repository.DeptRepo) *WfTaskService {
	return &WfTaskService{
		taskRepo: taskRepo,
		instRepo: instRepo,
		defRepo:  defRepo,
		userRepo: userRepo,
		deptRepo: deptRepo,
	}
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

// RejectTask 驳回任务，对标原项目 FlowTaskServiceImpl.taskReject()
//
// 业务逻辑：
//  1. 校验任务存在且为待办
//  2. 校验当前用户是办理人
//  3. 解析 BPMN 模型
//  4. 从当前节点向上找所有父级 UserTask
//  5. 从历史记录中确定最后一次经过的父节点作为驳回目标
//  6. 完成当前任务 → 记录驳回历史
//  7. 在目标节点创建新的待办任务
//  8. 如果并行场景存在多个活跃任务，全部撤回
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

	// 5. 从历史活动记录中确定驳回目标节点
	// 按开始时间升序查历史记录，找到最后一次经过的父级节点
	// TODO: 需要在 WfInstanceRepo 中添加 GetHistoricActivitiesByInstance 方法
	histActivities, err := s.instRepo.GetHistoricActivitiesByInstance(task.ProcessInstanceID)
	if err != nil {
		return fmt.Errorf("查询历史活动记录失败: %w", err)
	}

	// 从历史记录末尾向前找，确定驳回目标
	var targetNodeID string
	for i := len(histActivities) - 1; i >= 0; i-- {
		ha := histActivities[i]
		// 遇到当前节点第二次出现时停止（第一次是当前自己在末尾）
		if ha.ActivityID == task.TaskDefinitionKey && targetNodeID == "" {
			continue
		}
		if ha.ActivityID == task.TaskDefinitionKey {
			break
		}
		// 如果这个历史节点是父级节点，选为驳回目标
		if parentIDSet[ha.ActivityID] && ha.ActivityType == model.ActivityTypeUserTask {
			targetNodeID = ha.ActivityID
		}
	}

	if targetNodeID == "" {
		// 如果历史记录中没有明确目标，取第一个父级节点（最早经过的）
		targetNodeID = parentTasks[0].ID
	}

	log.Printf("[INFO] 驳回: task=%s → target=%s", task.TaskDefinitionKey, targetNodeID)

	// 6. 完成当前任务 + 记录驳回历史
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

	// 7. 撤回并行场景下的其它活跃任务
	// TODO: 需要在 WfInstanceRepo 中添加 ListActiveTasksByInstance 方法
	activeTasks, _ := s.instRepo.ListActiveTasksByInstance(task.ProcessInstanceID)
	for _, at := range activeTasks {
		if at.ID != taskID {
			_ = s.instRepo.CompleteTask(at.ID)
			log.Printf("[INFO] 驳回时撤回并行任务: %s (%s)", at.ID, at.Name)
		}
	}

	// 8. 在驳回目标节点创建新的待办任务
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
		CreateTime:        &now,
	}
	// 保持原来的审批人分配方式
	if targetEl != nil && targetEl.Assignee != "" && targetEl.DataType == "fixed" {
		if targetEl.Assignee == model.VarInitAssign {
			allVars, _ := s.instRepo.GetProcessVariables(task.ProcessInstanceID)
			if initID, ok := allVars[model.VarNameInitiator]; ok {
				newTask.Assignee = fmt.Sprintf("%.0f", initID)
			}
		} else {
			newTask.Assignee = targetEl.Assignee
		}
	}
	_ = s.instRepo.SaveTask(&newTask)

	// 记录新节点开始的历史
	_ = s.instRepo.SaveHistoricActivity(&model.HistoricActivity{
		ID:                fmt.Sprintf("act_%s_%s_%d", task.ProcessInstanceID, targetNodeID, now.UnixNano()),
		ProcessInstanceID: task.ProcessInstanceID,
		ActivityID:        targetNodeID,
		ActivityName:      targetName,
		ActivityType:      model.ActivityTypeUserTask,
		Assignee:          newTask.Assignee,
		StartTime:         &now,
	})

	log.Printf("[INFO] 驳回成功: 任务 %s 驳回到 %s（%s）", taskID, targetNodeID, targetName)
	return nil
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

	var result []NextNodeInfo
	for _, pt := range returnableTasks {
		result = append(result, NextNodeInfo{
			NodeID:   pt.ID,
			NodeName: pt.Name,
			Type:     pt.UserType,
			DataType: pt.DataType,
			Vars:     "approval",
		})
	}
	return result, nil
}

// ReturnTask 退回任务，对标原项目 FlowTaskServiceImpl.taskReturn()
//
// 与驳回的区别：
//   驳回 — 系统从历史记录自动确定目标，无需串行校验
//   退回 — 用户手动指定目标节点，必须校验串行关系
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
	// 保持目标节点原来的审批人分配方式（固定审批人场景）
	if targetEl.Assignee != "" && targetEl.DataType == "fixed" {
		if targetEl.Assignee == model.VarInitAssign {
			allVars, _ := s.instRepo.GetProcessVariables(task.ProcessInstanceID)
			if initID, ok := allVars[model.VarNameInitiator]; ok {
				newTask.Assignee = fmt.Sprintf("%.0f", initID)
			}
		} else {
			newTask.Assignee = targetEl.Assignee
		}
	}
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
//   委派 — 记录 owner，办完后归还，delegation_state=1
//   转办 — 直接改 assignee，不设置 owner，不归还，delegation_state 保持 0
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
				Status:            model.TaskStatusTodo,
				CreateTime:        now,
			}
			// 固定审批人：直接写入 assignee
			if target.DataType == "fixed" && target.Assignee != "" {
				// ${INITIATOR} 替换为实际发起人ID（从变量中取）
				if target.Assignee == model.VarInitAssign {
					if initID, ok := variables[model.VarNameInitiator]; ok {
						task.Assignee = fmt.Sprintf("%.0f", initID)
					}
				} else {
					task.Assignee = target.Assignee
				}
			}
			// 候选人：assignee 留空，candidates 记录候选人列表（组任务池，认领后才有办理人）
			if len(target.CandidateUsers) > 0 {
				task.Candidates = strings.Join(target.CandidateUsers, ",")
			}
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
	NodeID     string `json:"nodeKey"`    // BPMN 节点ID
	NodeName   string `json:"nodeName"`   // 节点名称
	Type       string `json:"type"`       // 审批人分配模式 assignee/candidateUsers/candidateGroups
	DataType   string `json:"dataType"`   // 分配时机 fixed=设计时固定 dynamic=运行时指定
	Vars       string `json:"vars"`       // 流程变量名（用于前端动态指定审批人时的字段 key）
}

// collectNextNodes 只读遍历——沿 BPMN 图递归穿透网关收集下一层 UserTask 信息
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

			// 会签节点
			if target.MultiInstance != nil {
				info.Vars = target.MultiInstance.Collection
				info.Type = "multiInstance"
				info.DataType = "dynamic"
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
