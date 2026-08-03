package service

import (
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/bpmn"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// 流程实例相关的业务哨兵错误
var (
	ErrProcessDefinitionNotFoundOrSuspended = errors.New("流程定义不存在或已被挂起")
	ErrProcessInstanceNotFound              = errors.New("流程实例不存在")
	ErrNotProcessStarter                    = errors.New("只有发起人可以操作此流程")
)

// WfInstanceService 流程实例业务服务
// 对标原项目 FlowDefinitionServiceImpl.startProcessInstanceById + FlowInstanceServiceImpl
type WfInstanceService struct {
	instRepo *repository.WfInstanceRepo
	defRepo  *repository.WfDefinitionRepo
}

// NewWfInstanceService 创建流程实例服务
func NewWfInstanceService(instRepo *repository.WfInstanceRepo, defRepo *repository.WfDefinitionRepo) *WfInstanceService {
	return &WfInstanceService{instRepo: instRepo, defRepo: defRepo}
}

// StartProcess 发起流程
// 对标原项目 FlowDefinitionServiceImpl.startProcessInstanceById(procDefId, variables)
//
// 业务流程：
//  1. 校验流程定义是否存在且激活
//  2. 获取当前用户作为发起人
//  3. 创建流程实例 → 保存流程变量 → 记录发起历史
//  4. 自动完成第一个 UserTask（跳过发起人节点）
func (s *WfInstanceService) StartProcess(c *gin.Context, procDefID string, variables map[string]interface{}) (*model.ProcessInstance, error) {
	// 1. 校验流程定义存在且激活
	pd, err := s.defRepo.GetProcessDefinitionByID(procDefID)
	if err != nil {
		return nil, ErrProcessDefinitionNotFoundOrSuspended
	}
	if pd.Status != model.ProcessStatusActive {
		return nil, ErrProcessDefinitionNotFoundOrSuspended
	}

	// 2. 获取当前登录用户作为发起人
	loginUser, err := getLoginUser(c)
	if err != nil {
		return nil, fmt.Errorf("获取登录用户失败: %w", err)
	}
	startUserID := loginUser.UserID
	startUserName := loginUser.NickName

	// 3. 生成流程实例 ID
	procInstID := fmt.Sprintf("%s_%d_%s", pd.Key, time.Now().UnixMilli(), uuid.New().String()[:8])

	// 4. 保存流程实例
	now := time.Now()
	pi := &model.ProcessInstance{
		ID:                  procInstID,
		ProcessDefinitionID: procDefID,
		StartUserID:         startUserID,
		StartTime:           &now,
		Status:              model.InstanceStatusRunning,
	}
	if err := s.instRepo.SaveProcessInstance(pi); err != nil {
		return nil, fmt.Errorf("保存流程实例失败: %w", err)
	}

	// 5. 保存流程变量 —— 注入 INITIATOR 并写入所有前端变量
	variables[model.VarNameInitiator] = startUserID
	for name, val := range variables {
		pv := model.ProcessVariable{
			ID:                fmt.Sprintf("var_%s_%s_%d", procInstID, name, time.Now().UnixNano()),
			ProcessInstanceID: procInstID,
			Name:              name,
			Value:             fmt.Sprintf("%v", val),
		}
		_ = s.instRepo.SaveProcessVariable(&pv)
	}

	// 6. 记录"发起流程申请"的历史活动
	startActivity := &model.HistoricActivity{
		ID:                fmt.Sprintf("act_%s_start_%d", procInstID, time.Now().UnixNano()),
		ProcessInstanceID: procInstID,
		ActivityID:        "__start__",
		ActivityName:      "发起流程",
		ActivityType:      model.ActivityTypeStartEvent,
		Assignee:          fmt.Sprintf("%d", startUserID),
		StartTime:         &now,
		EndTime:           &now,
		Comment:           startUserName + "发起流程申请",
	}
	_ = s.instRepo.SaveHistoricActivity(startActivity)

	// 7. 自动跳过发起人节点
	s.autoCompleteFirstTask(procDefID, pd, procInstID, startUserID, startUserName, &now)

	log.Printf("[INFO] 流程发起成功: procInstID=%s, procDefKey=%s, startUser=%s",
		procInstID, pd.Key, startUserName)
	return pi, nil
}

// autoCompleteFirstTask 自动完成第一个 UserTask（跳过发起人节点）
// 对标原项目 taskService.complete(firstTask.getId(), variables)
func (s *WfInstanceService) autoCompleteFirstTask(procDefID string, pd *model.ProcessDefinition, procInstID string, startUserID int64, userName string, now *time.Time) {
	bpmnModel, err := bpmn.Parse(pd.BPMNXML)
	if err != nil {
		log.Printf("[WARN] 跳过发起人节点时解析 BPMN 失败: %v", err)
		return
	}

	startEvent := bpmnModel.GetStartEvent()
	if startEvent == nil {
		return
	}

	firstTask := s.findFirstUserTask(bpmnModel, startEvent.ID, make(map[string]bool))
	if firstTask == nil {
		return
	}

	// 如果第一个 UserTask 不是 INITIATOR 节点，不自动跳过
	if firstTask.DataType == "fixed" && firstTask.Assignee != "" && firstTask.Assignee != model.VarInitAssign {
		log.Printf("[INFO] 第一个节点 [%s] 是指定审批人，不跳过", firstTask.ID)
		return
	}

	// 创建已完成的任务记录
	taskID := fmt.Sprintf("task_%s_%s_%d", procInstID, firstTask.ID, time.Now().UnixNano())
	task := model.Task{
		ID:                taskID,
		ProcessInstanceID: procInstID,
		TaskDefinitionKey: firstTask.ID,
		Name:              firstTask.Name,
		Assignee:          fmt.Sprintf("%d", startUserID),
		Status:            model.TaskStatusDone,
		CreateTime:        now,
		EndTime:           now,
	}
	_ = s.instRepo.SaveTask(&task)

	// 记录历史活动
	activity := &model.HistoricActivity{
		ID:                fmt.Sprintf("act_%s_%s_%d", procInstID, firstTask.ID, time.Now().UnixNano()),
		ProcessInstanceID: procInstID,
		ActivityID:        firstTask.ID,
		ActivityName:      firstTask.Name,
		ActivityType:      model.ActivityTypeUserTask,
		Assignee:          fmt.Sprintf("%d", startUserID),
		StartTime:         now,
		EndTime:           now,
		Comment:           userName + "发起流程申请（自动跳过发起人节点）",
	}
	_ = s.instRepo.SaveHistoricActivity(activity)

	// 创建下一节点的待办任务
	s.createNextNodeTasks(bpmnModel, firstTask, procInstID, now)

	log.Printf("[INFO] 已自动完成发起人节点 [%s] %s", firstTask.ID, firstTask.Name)
}

// findFirstUserTask DFS 查找第一个 UserTask
func (s *WfInstanceService) findFirstUserTask(model *bpmn.BPMNModel, currentID string, visited map[string]bool) *bpmn.FlowElement {
	if visited[currentID] {
		return nil
	}
	visited[currentID] = true

	current := model.GetFlowElement(currentID)
	if current != nil && current.Type == bpmn.ElementTypeUserTask {
		return current
	}

	outFlows := model.GetOutgoingSequenceFlows(currentID)
	for _, sf := range outFlows {
		// 发起时没有变量，跳过带条件的分支
		if sf.ConditionExpression != "" {
			continue
		}
		result := s.findFirstUserTask(model, sf.TargetRef, visited)
		if result != nil {
			return result
		}
	}
	return nil
}

// createNextNodeTasks 沿 BPMN 图创建下一节点的待办任务
func (s *WfInstanceService) createNextNodeTasks(bpmnModel *bpmn.BPMNModel, completedElement *bpmn.FlowElement, procInstID string, now *time.Time) {
	outFlows := bpmnModel.GetOutgoingSequenceFlows(completedElement.ID)
	for _, sf := range outFlows {
		tgt := bpmnModel.GetFlowElement(sf.TargetRef)
		if tgt == nil {
			continue
		}

		switch tgt.Type {
		case bpmn.ElementTypeUserTask:
			task := model.Task{
				ID:                fmt.Sprintf("task_%s_%s_%d", procInstID, tgt.ID, time.Now().UnixNano()),
				ProcessInstanceID: procInstID,
				TaskDefinitionKey: tgt.ID,
				Name:              tgt.Name,
				Status:            model.TaskStatusTodo,
				CreateTime:        now,
			}
			if tgt.Assignee != "" && tgt.DataType == "fixed" {
				task.Assignee = tgt.Assignee
			}
			_ = s.instRepo.SaveTask(&task)

		case bpmn.ElementTypeExclusiveGateway:
			// 排他网关——走第一条无条件分支
			for _, gwSf := range bpmnModel.GetOutgoingSequenceFlows(tgt.ID) {
				if gwSf.ConditionExpression == "" {
					gwTarget := bpmnModel.GetFlowElement(gwSf.TargetRef)
					if gwTarget != nil {
						s.createNextNodeTasks(bpmnModel, gwTarget, procInstID, now)
					}
					break
				}
			}

		case bpmn.ElementTypeParallelGateway:
			// 并行网关——所有分支都要创建
			for _, gwSf := range bpmnModel.GetOutgoingSequenceFlows(tgt.ID) {
				gwTarget := bpmnModel.GetFlowElement(gwSf.TargetRef)
				if gwTarget != nil && gwTarget.Type == bpmn.ElementTypeUserTask {
					task := model.Task{
						ID:                fmt.Sprintf("task_%s_%s_%d", procInstID, gwTarget.ID, time.Now().UnixNano()),
						ProcessInstanceID: procInstID,
						TaskDefinitionKey: gwTarget.ID,
						Name:              gwTarget.Name,
						Status:            model.TaskStatusTodo,
						CreateTime:        now,
					}
					if gwTarget.Assignee != "" {
						task.Assignee = gwTarget.Assignee
					}
					_ = s.instRepo.SaveTask(&task)
				}
			}
		}
	}
}

// GetMyProcessInstances "我发起的流程"列表
// 对标原项目 FlowTaskServiceImpl.myProcess()
func (s *WfInstanceService) GetMyProcessInstances(c *gin.Context, keyword string, page, pageSize int) ([]model.ProcessInstance, int64, error) {
	loginUser, err := getLoginUser(c)
	if err != nil {
		return nil, 0, err
	}
	return s.instRepo.ListProcessInstancesByStarter(loginUser.UserID, keyword, page, pageSize)
}

// GetInstanceByID 查询流程实例
func (s *WfInstanceService) GetInstanceByID(id string) (*model.ProcessInstance, error) {
	return s.instRepo.GetProcessInstanceByID(id)
}

// CancelProcess 取消申请（发起人取消）
// 对标原项目 FlowTaskServiceImpl.stopProcess()
func (s *WfInstanceService) CancelProcess(c *gin.Context, instanceID string) error {
	loginUser, err := getLoginUser(c)
	if err != nil {
		return err
	}
	pi, err := s.instRepo.GetProcessInstanceByID(instanceID)
	if err != nil {
		return ErrProcessInstanceNotFound
	}
	if pi.StartUserID != loginUser.UserID {
		return ErrNotProcessStarter
	}
	if pi.Status != model.InstanceStatusRunning {
		return errors.New("只有运行中的流程可以取消")
	}

	if err := s.instRepo.EndProcessInstance(instanceID, model.InstanceStatusCancelled, "发起人取消申请"); err != nil {
		return fmt.Errorf("取消流程失败: %w", err)
	}

	// 将待办任务置为已办
	_ = s.instRepo.CancelTasksByInstance(instanceID)

	log.Printf("[INFO] 流程 %s 已被发起人取消", instanceID)
	return nil
}

// RevokeProcess 撤回流程，对标原项目 FlowTaskServiceImpl.revokeProcess()
//
// 与取消申请（CancelProcess）的区别：
//   取消申请 — 流程终止，实例状态变为已取消，流程作废
//   撤回 — 流程回退到发起人节点，实例保持运行中，发起人可重新提交
//
// 业务逻辑：
//  1. 校验流程实例存在且运行中
//  2. 校验当前用户是发起人
//  3. 校验存在活跃任务（流程未结束）
//  4. 从 BPMN 图定位发起人节点（第一个 UserTask）
//  5. 撤回当前活跃任务（完成 + 记录撤回历史）
//  6. 在发起人节点重建待办任务（assignee=发起人）
func (s *WfInstanceService) RevokeProcess(c *gin.Context, instanceID string) error {
	loginUser, err := getLoginUser(c)
	if err != nil {
		return err
	}

	// 1. 校验流程实例存在且运行中
	pi, err := s.instRepo.GetProcessInstanceByID(instanceID)
	if err != nil {
		return ErrProcessInstanceNotFound
	}
	if pi.Status != model.InstanceStatusRunning {
		return errors.New("只有运行中的流程可以撤回")
	}

	// 2. 校验当前用户是发起人
	if pi.StartUserID != loginUser.UserID {
		return ErrNotProcessStarter
	}

	// 3. 校验存在活跃任务（流程未结束）
	task, err := s.instRepo.GetActiveTaskByInstanceID(instanceID)
	if err != nil {
		return errors.New("流程未启动或已执行完成，无法撤回")
	}

	// 4. 获取流程定义 → 解析 BPMN → 定位发起人节点
	pd, err := s.defRepo.GetProcessDefinitionByID(pi.ProcessDefinitionID)
	if err != nil {
		return fmt.Errorf("查询流程定义失败: %w", err)
	}
	bpmnModel, err := bpmn.Parse(pd.BPMNXML)
	if err != nil {
		return fmt.Errorf("解析 BPMN 失败: %w", err)
	}
	startEvent := bpmnModel.GetStartEvent()
	if startEvent == nil {
		return errors.New("流程定义缺少开始事件")
	}
	initiatorTask := s.findFirstUserTask(bpmnModel, startEvent.ID, make(map[string]bool))
	if initiatorTask == nil {
		return errors.New("无法找到发起人节点")
	}

	// 5. 撤回当前活跃任务（完成 + 记录撤回历史）
	now := time.Now()
	_ = s.instRepo.CompleteTask(task.ID)
	_ = s.instRepo.SaveHistoricActivity(&model.HistoricActivity{
		ID:                fmt.Sprintf("act_%s_%s_revoke_%d", instanceID, task.TaskDefinitionKey, now.UnixNano()),
		ProcessInstanceID: instanceID,
		ActivityID:        task.TaskDefinitionKey,
		ActivityName:      task.Name,
		ActivityType:      model.ActivityTypeUserTask,
		Assignee:          task.Assignee,
		StartTime:         task.CreateTime,
		EndTime:           &now,
		Comment:           fmt.Sprintf("%s 撤回了流程", loginUser.NickName),
	})

	// 6. 在发起人节点重建待办任务（assignee=发起人）
	newTask := model.Task{
		ID:                fmt.Sprintf("task_%s_%s_%d", instanceID, initiatorTask.ID, now.UnixNano()),
		ProcessInstanceID: instanceID,
		TaskDefinitionKey: initiatorTask.ID,
		Name:              initiatorTask.Name,
		Assignee:          fmt.Sprintf("%d", pi.StartUserID),
		Status:            model.TaskStatusTodo,
		CreateTime:        &now,
	}
	_ = s.instRepo.SaveTask(&newTask)

	// 记录发起人节点开始的历史
	_ = s.instRepo.SaveHistoricActivity(&model.HistoricActivity{
		ID:                fmt.Sprintf("act_%s_%s_%d", instanceID, initiatorTask.ID, now.UnixNano()),
		ProcessInstanceID: instanceID,
		ActivityID:        initiatorTask.ID,
		ActivityName:      initiatorTask.Name,
		ActivityType:      model.ActivityTypeUserTask,
		Assignee:          fmt.Sprintf("%d", pi.StartUserID),
		StartTime:         &now,
	})

	log.Printf("[INFO] 流程 %s 已被发起人撤回，回到节点 %s", instanceID, initiatorTask.ID)
	return nil
}

// DeleteProcessInstance 管理员删除流程实例
func (s *WfInstanceService) DeleteProcessInstance(instanceID string) error {
	pi, err := s.instRepo.GetProcessInstanceByID(instanceID)
	if err != nil {
		return ErrProcessInstanceNotFound
	}
	if pi.Status == model.InstanceStatusRunning {
		return errors.New("请先取消或结束流程后再删除")
	}

	if err := s.instRepo.EndProcessInstance(instanceID, model.InstanceStatusCancelled, "管理员删除"); err != nil {
		return fmt.Errorf("删除流程实例失败: %w", err)
	}

	log.Printf("[INFO] 流程实例 %s 已被删除", instanceID)
	return nil
}

// 确保 gorm.DB 不会被编译报未使用
var _ = (*gorm.DB)(nil)
