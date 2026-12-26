package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/bpmn"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
)

// nextUserTasks 预览与实际推进使用同一套连线、网关和汇合规则
func nextUserTasks(graph *bpmn.BPMNModel, currentID string, env map[string]interface{}, active []model.Task) ([]*bpmn.FlowElement, error) {
	var nodes []*bpmn.FlowElement
	visiting := make(map[string]bool)
	seen := make(map[string]bool)
	var walk func(string) error
	walk = func(id string) error {
		current := graph.GetFlowElement(id)
		if current == nil {
			return fmt.Errorf("节点 %s 不存在", id)
		}
		if visiting[id] {
			return fmt.Errorf("网关存在循环连线: %s", id)
		}
		if seen[id] {
			return nil
		}
		visiting[id] = true
		defer delete(visiting, id)
		seen[id] = true

		// 并行汇合点仍有上游待办，由最后完成的分支继续向下推进
		if current.Type == bpmn.ElementTypeParallelGateway && len(current.IncomingFlows) > 1 && len(active) > 0 {
			for _, task := range active {
				if reachesGateway(graph, task.TaskDefinitionKey, id, make(map[string]bool)) {
					return nil
				}
			}
		}
		exclusive := current.Type == bpmn.ElementTypeExclusiveGateway
		var targets []string
		var fallback string
		for _, flow := range graph.GetOutgoingSequenceFlows(id) {
			if exclusive && strings.TrimSpace(flow.ConditionExpression) == "" {
				if fallback == "" {
					fallback = flow.TargetRef
				}
				continue
			}
			pass, err := bpmn.EvalCondition(flow.ConditionExpression, env)
			if err != nil {
				return fmt.Errorf("连线 %s 条件计算失败: %w", flow.ID, err)
			}
			if pass {
				targets = append(targets, flow.TargetRef)
				if exclusive {
					break
				}
			}
		}
		if len(targets) == 0 && fallback != "" {
			targets = append(targets, fallback)
		}
		if len(targets) == 0 {
			return fmt.Errorf("节点 %s 没有可用出口", id)
		}
		for _, targetID := range targets {
			target := graph.GetFlowElement(targetID)
			if target == nil {
				return fmt.Errorf("节点 %s 不存在", targetID)
			}
			switch target.Type {
			case bpmn.ElementTypeUserTask:
				if !seen[targetID] || targetID == currentID {
					nodes = append(nodes, target)
					seen[targetID] = true
				}
			case bpmn.ElementTypeEndEvent:
				continue
			default:
				if err := walk(targetID); err != nil {
					return err
				}
			}
		}
		return nil
	}
	err := walk(currentID)
	return nodes, err
}

// reachesGateway 并行分支可能包含多个连续的用户任务，需要检查整个上游路径
func reachesGateway(graph *bpmn.BPMNModel, from, gateway string, visited map[string]bool) bool {
	if from == gateway {
		return true
	}
	if visited[from] {
		return false
	}
	visited[from] = true
	for _, flow := range graph.GetOutgoingSequenceFlows(from) {
		if reachesGateway(graph, flow.TargetRef, gateway, visited) {
			return true
		}
	}
	return false
}

// isStarterTask 兼容早期未配置分配属性的发起人节点，动态选人和会签不能自动跳过
func isStarterTask(node *bpmn.FlowElement) bool {
	if node.MultiInstance != nil || node.DataType == bpmn.DataTypeDynamic {
		return false
	}
	return node.Assignee == model.VarInitAssign || (node.Assignee == "" && node.UserType == "" && len(node.CandidateUsers) == 0 && len(node.CandidateGroups) == 0)
}

// startUserTasks 只在首个用户任务确为发起人时自动提交
func startUserTasks(graph *bpmn.BPMNModel, env map[string]interface{}) (*bpmn.FlowElement, []*bpmn.FlowElement, error) {
	start := graph.GetStartEvent()
	if start == nil {
		return nil, nil, errors.New("流程定义缺少开始事件")
	}
	nodes, err := nextUserTasks(graph, start.ID, env, nil)
	if err != nil || len(nodes) != 1 || !isStarterTask(nodes[0]) {
		return nil, nodes, err
	}
	starter := nodes[0]
	nodes, err = nextUserTasks(graph, starter.ID, env, nil)
	return starter, nodes, err
}

// checkMultiInstance 现有单条共享待办无法记录串行顺序或按票数计算完成条件
func checkMultiInstance(node *bpmn.FlowElement) error {
	if node != nil && node.MultiInstance != nil {
		loop := node.MultiInstance
		if loop.IsSequential || strings.TrimSpace(loop.CompletionCondition) != "" {
			return fmt.Errorf("节点 %s 使用了暂不支持的串行会签或会签完成条件", node.Name)
		}
	}
	return nil
}

// nodeAssignments 固定表达式使用完整流程变量，动态选人只取本次提交，防止并行汇合时复用旧审批人
func nodeAssignments(nodes []*bpmn.FlowElement, env, selections map[string]interface{}, groupToUsers func(string) []string) ([]NextNodeInfo, error) {
	result := make([]NextNodeInfo, 0, len(nodes))
	for _, node := range nodes {
		target := *node
		if target.UserType == "" {
			switch {
			case len(target.CandidateGroups) > 0:
				target.UserType = bpmn.UserTypeCandidateGroups
			case len(target.CandidateUsers) > 0:
				target.UserType = bpmn.UserTypeCandidateUsers
			default:
				target.UserType = bpmn.UserTypeAssignee
			}
		}
		if target.DataType == "" {
			target.DataType = bpmn.DataTypeFixed
		}
		if target.Assignee == "" && target.UserType == bpmn.UserTypeAssignee {
			target.DataType = bpmn.DataTypeDynamic
		}
		info := NextNodeInfo{
			NodeID:   node.ID,
			NodeName: node.Name,
			Type:     target.UserType,
			DataType: target.DataType,
			Vars:     bpmn.VarNameApproval,
		}
		if node.MultiInstance != nil {
			if err := checkMultiInstance(node); err != nil {
				return nil, err
			}
			info.Type = "multiInstance"
			info.DataType = bpmn.DataTypeDynamic
			key := strings.TrimSpace(node.MultiInstance.Collection)
			if bpmn.IsExpression(key) {
				key = strings.TrimSpace(key[2 : len(key)-1])
			}
			if key != "" {
				info.Vars = key
			}
			info.Assignee = strings.Join(dedupeStrings(bpmn.ValueToIDList(selections[info.Vars])), ",")
		} else {
			values := env
			if target.DataType == bpmn.DataTypeDynamic {
				values = selections
			}
			assignee, candidates, err := bpmn.ResolveApprovers(&target, values, groupToUsers)
			if err != nil {
				return nil, err
			}
			info.Assignee = assignee
			info.Candidates = strings.Join(candidates, ",")
		}
		result = append(result, info)
	}
	return result, nil
}

// saveFlowVariables 保留数组与字符串类型，表单定义沿用前端的原始 JSON 文本
func saveFlowVariables(tx *repository.WfInstanceRepo, instanceID string, vars map[string]interface{}) error {
	for name, val := range vars {
		data, err := json.Marshal(val)
		if err != nil {
			return err
		}
		if raw, ok := val.(string); ok && name == "formJson" {
			data = []byte(raw)
		}
		pv := model.ProcessVariable{
			ID:                fmt.Sprintf("var_%s_%s_%d", instanceID, name, time.Now().UnixNano()),
			ProcessInstanceID: instanceID,
			Name:              name,
			Value:             string(data),
		}
		if err := tx.SaveProcessVariable(&pv); err != nil {
			return err
		}
	}
	return nil
}

// saveTaskActivity 已办任务用实际操作人记录，待办任务保留开始时间供历史查询
func saveTaskActivity(tx *repository.WfInstanceRepo, task *model.Task, assignee, comment string, end *time.Time) error {
	return tx.SaveHistoricActivity(&model.HistoricActivity{
		ID:                fmt.Sprintf("act_%s_%s_%d", task.ProcessInstanceID, task.TaskDefinitionKey, time.Now().UnixNano()),
		ProcessInstanceID: task.ProcessInstanceID,
		ActivityID:        task.TaskDefinitionKey,
		ActivityName:      task.Name,
		ActivityType:      model.ActivityTypeUserTask,
		Assignee:          assignee,
		StartTime:         task.CreateTime,
		EndTime:           end,
		Comment:           comment,
	})
}

// createFlowTask 发起、审批、撤回与退回都沿用节点的表单绑定
func createFlowTask(tx *repository.WfInstanceRepo, instanceID string, node *bpmn.FlowElement, info NextNodeInfo, autoComment string) error {
	if info.Assignee == "" && info.Candidates == "" {
		if info.DataType == bpmn.DataTypeDynamic {
			return fmt.Errorf("节点 %s 缺少有效审批人，请重新预览并选择", node.Name)
		}
		return fmt.Errorf("节点 %s 未指定审批人或候选人", node.Name)
	}
	if len(info.Assignee) > 64 {
		return errors.New("办理人列表过长")
	}
	now := time.Now()
	task := model.Task{
		ID:                fmt.Sprintf("task_%s_%s_%d", instanceID, node.ID, now.UnixNano()),
		ProcessInstanceID: instanceID,
		TaskDefinitionKey: node.ID,
		Name:              node.Name,
		FormKey:           node.FormKey,
		Assignee:          info.Assignee,
		Candidates:        info.Candidates,
		CreateTime:        &now,
		Status:            model.TaskStatusTodo,
	}
	if autoComment != "" {
		task.Status = model.TaskStatusDone
		task.EndTime = &now
	}
	if err := tx.SaveTask(&task); err != nil {
		return err
	}
	return saveTaskActivity(tx, &task, task.Assignee, autoComment, task.EndTime)
}

// advanceProcess 只有所有并行分支都已结束才关闭实例
func advanceProcess(tx *repository.WfInstanceRepo, pi *model.ProcessInstance, graph *bpmn.BPMNModel, assignments []NextNodeInfo, active []model.Task) error {
	for _, info := range assignments {
		if err := createFlowTask(tx, pi.ID, graph.GetFlowElement(info.NodeID), info, ""); err != nil {
			return err
		}
	}
	if len(assignments) > 0 || len(active) > 0 {
		return nil
	}
	if err := tx.EndProcessInstanceComplete(pi.ID); err != nil {
		return err
	}
	now := time.Now()
	pi.EndTime = &now
	pi.Status = model.InstanceStatusCompleted
	return tx.SaveHistoricActivity(&model.HistoricActivity{
		ID:                fmt.Sprintf("act_%s_end_%d", pi.ID, now.UnixNano()),
		ProcessInstanceID: pi.ID,
		ActivityID:        "__end__",
		ActivityName:      "流程结束",
		ActivityType:      model.ActivityTypeEndEvent,
		StartTime:         &now,
		EndTime:           &now,
	})
}

// nextAssignments 预览时剔除正在办理的任务，和提交事务内完成该任务后的待办集合一致
func (s *WfTaskService) nextAssignments(repo *repository.WfInstanceRepo, pi *model.ProcessInstance, task *model.Task, changes map[string]interface{}) (*bpmn.BPMNModel, []NextNodeInfo, []model.Task, error) {
	vars, err := repo.GetProcessVariables(pi.ID)
	if err != nil {
		return nil, nil, nil, err
	}
	maps.Copy(vars, changes)
	vars[model.VarNameInitiator] = float64(pi.StartUserID)
	env := s.buildExprEnv(vars)
	pd, err := repo.GetProcessDefinitionByID(pi.ProcessDefinitionID)
	if err != nil {
		return nil, nil, nil, err
	}
	graph, err := bpmn.Parse(pd.BPMNXML)
	if err != nil {
		return nil, nil, nil, err
	}
	if err := checkMultiInstance(graph.GetFlowElement(task.TaskDefinitionKey)); err != nil {
		return nil, nil, nil, err
	}
	active, err := repo.ListActiveTasksByInstance(pi.ID)
	if err != nil {
		return nil, nil, nil, err
	}
	active = slices.DeleteFunc(active, func(at model.Task) bool { return at.ID == task.ID })
	nodes, err := nextUserTasks(graph, task.TaskDefinitionKey, env, active)
	if err != nil {
		return nil, nil, nil, err
	}
	assignments, err := nodeAssignments(nodes, env, changes, s.groupToUsers)
	return graph, assignments, active, err
}

// previousAssignments 动态选人变量会被后续节点覆盖，退回时沿用该节点上次的实际分配
func (s *WfTaskService) previousAssignments(repo *repository.WfInstanceRepo, pi *model.ProcessInstance, nodes []*bpmn.FlowElement) ([]NextNodeInfo, error) {
	vars, err := repo.GetProcessVariables(pi.ID)
	if err != nil {
		return nil, err
	}
	vars[model.VarNameInitiator] = float64(pi.StartUserID)
	assignments, err := nodeAssignments(nodes, s.buildExprEnv(vars), nil, s.groupToUsers)
	if err != nil {
		return nil, err
	}
	for i, node := range nodes {
		if assignments[i].DataType != bpmn.DataTypeDynamic {
			continue
		}
		previous, err := repo.LastCompletedTask(pi.ID, node.ID)
		if err != nil {
			return nil, err
		}
		assignments[i].Assignee = previous.Assignee
		assignments[i].Candidates = previous.Candidates
	}
	return assignments, nil
}

// moveBack 原子地撤回命中的并行任务，并按原表单和审批人重建目标节点
func (s *WfTaskService) moveBack(task *model.Task, graph *bpmn.BPMNModel, targets []string, assignee, comment string) error {
	if len(targets) == 0 {
		return errors.New("未找到可退回的任务")
	}
	nodes := make([]*bpmn.FlowElement, 0, len(targets))
	for _, id := range targets {
		node := graph.GetFlowElement(id)
		if node == nil || id == task.TaskDefinitionKey || node.Type != bpmn.ElementTypeUserTask {
			return errors.New("退回节点无效")
		}
		nodes = append(nodes, node)
	}
	return s.instRepo.Transaction(func(tx *repository.WfInstanceRepo) error {
		pi, err := tx.LockProcessInstance(task.ProcessInstanceID)
		if err != nil {
			return err
		}
		if pi.Status != model.InstanceStatusRunning {
			return errors.New("流程已结束")
		}
		if err := tx.FinishPendingTask(task, assignee); err != nil {
			return err
		}
		now := time.Now()
		if err := saveTaskActivity(tx, task, assignee, comment, &now); err != nil {
			return err
		}
		active, err := tx.ListActiveTasksByInstance(pi.ID)
		if err != nil {
			return err
		}
		// 在实例锁内重新计算受影响的并行分支，保留退回目标之外的待办
		activeKeys := []string{task.TaskDefinitionKey}
		for _, at := range active {
			activeKeys = append(activeKeys, at.TaskDefinitionKey)
		}
		var currentIDs []string
		for _, target := range targets {
			for _, child := range graph.FindChildUserTasks(target, activeKeys) {
				currentIDs = append(currentIDs, child.ID)
			}
		}
		currentIDs = dedupeStrings(currentIDs)
		if len(targets) > 1 && len(currentIDs) > 1 {
			return ErrRejectManyToMany
		}
		for i := range active {
			if containsString(currentIDs, active[i].TaskDefinitionKey) {
				if err := tx.FinishPendingTask(&active[i], active[i].Assignee); err != nil {
					return err
				}
			}
		}
		assignments, err := s.previousAssignments(tx, pi, nodes)
		if err != nil {
			return err
		}
		return advanceProcess(tx, pi, graph, assignments, nil)
	})
}
