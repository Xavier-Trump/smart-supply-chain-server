package service

import (
	"errors"
	"fmt"
	"log"
	"maps"
	"time"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/bpmn"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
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
	instRepo   *repository.WfInstanceRepo
	defRepo    *repository.WfDefinitionRepo
	flowEl     *FlowElBuilder
	flowElFunc *bpmn.FlowEl
}

// NewWfInstanceService 创建流程实例服务
// flowEl 可选（可为 nil）：自定义表达式函数工厂，用于发起流程时对审批人表达式求值
func NewWfInstanceService(instRepo *repository.WfInstanceRepo, defRepo *repository.WfDefinitionRepo, flowEl *FlowElBuilder) *WfInstanceService {
	s := &WfInstanceService{instRepo: instRepo, defRepo: defRepo, flowEl: flowEl}
	if flowEl != nil {
		s.flowElFunc = flowEl.Build()
	}
	return s
}

// buildExprEnv 构造表达式求值环境：流程变量 + 自定义函数对象
// 对标原项目 Aviator 的 env 装配：变量 map 与 FlowEl 实例一起传入求值器
func (s *WfInstanceService) buildExprEnv(variables map[string]interface{}) map[string]interface{} {
	if s.flowElFunc != nil {
		// FlowEl.EnvMap() 返回 {"flowEl": {...}}，直接合并进环境
		return bpmn.BuildEnv(variables, s.flowElFunc.EnvMap())
	}
	return bpmn.BuildEnv(variables, nil)
}

// StartProcess 发起流程
// 对标原项目 FlowDefinitionServiceImpl.startProcessInstanceById(procDefId, variables)
//
// 业务流程：
//  1. 校验流程定义是否存在且激活
//  2. 获取当前用户作为发起人
//  3. 按表单变量定位第一个审批节点，自动跳过发起人节点
//  4. 创建流程实例 → 保存流程变量 → 记录发起历史 → 创建待办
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

	// 3. 先定位真正的首个待办，与发起预览使用相同的发起人和表单变量
	graph, err := bpmn.Parse(pd.BPMNXML)
	if err != nil {
		return nil, fmt.Errorf("解析 BPMN 失败: %w", err)
	}
	vars := make(map[string]interface{}, len(variables)+1)
	maps.Copy(vars, variables)
	vars[model.VarNameInitiator] = float64(startUserID)
	env := s.buildExprEnv(vars)
	starter, nodes, err := startUserTasks(graph, env)
	if err != nil {
		return nil, err
	}
	assignments, err := nodeAssignments(nodes, env, variables, s.groupToUsers)
	if err != nil {
		return nil, err
	}

	// 4. 实例、变量、发起记录和待办在同一事务内写入
	now := time.Now()
	procInstID := fmt.Sprintf("%s_%d_%s", pd.Key, now.UnixMilli(), uuid.New().String()[:8])
	if len(procInstID) > 64 {
		procInstID = uuid.NewString()
	}
	pi := &model.ProcessInstance{
		ID:                  procInstID,
		ProcessDefinitionID: procDefID,
		StartUserID:         startUserID,
		StartTime:           &now,
		Status:              model.InstanceStatusRunning,
	}
	err = s.instRepo.Transaction(func(tx *repository.WfInstanceRepo) error {
		if err := tx.LockActiveDefinition(procDefID); err != nil {
			return ErrProcessDefinitionNotFoundOrSuspended
		}
		if err := tx.SaveProcessInstance(pi); err != nil {
			return err
		}
		if err := saveFlowVariables(tx, pi.ID, vars); err != nil {
			return err
		}
		assignee := fmt.Sprint(startUserID)
		if err := tx.SaveHistoricActivity(&model.HistoricActivity{
			ID:                fmt.Sprintf("act_%s_start_%d", pi.ID, now.UnixNano()),
			ProcessInstanceID: pi.ID,
			ActivityID:        "__start__",
			ActivityName:      "发起流程",
			ActivityType:      model.ActivityTypeStartEvent,
			Assignee:          assignee,
			StartTime:         &now,
			EndTime:           &now,
			Comment:           startUserName + "发起流程申请",
		}); err != nil {
			return err
		}
		if starter != nil {
			if err := createFlowTask(tx, pi.ID, starter, NextNodeInfo{Assignee: assignee}, startUserName+"发起流程申请（自动跳过发起人节点）"); err != nil {
				return err
			}
		}
		return advanceProcess(tx, pi, graph, assignments, nil)
	})
	if err != nil {
		return nil, fmt.Errorf("发起流程失败: %w", err)
	}
	return pi, nil
}

// groupToUsers 候选组角色展开，委托给 FlowElBuilder 的查库实现
// 传入 bpmn.ResolveApprovers 作为 candidateGroups 模式的角色展开回调
func (s *WfInstanceService) groupToUsers(group string) []string {
	if s.flowEl == nil {
		return nil
	}
	return s.flowEl.GroupToUsers(group)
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
	return s.instRepo.Transaction(func(tx *repository.WfInstanceRepo) error {
		pi, err := tx.LockProcessInstance(instanceID)
		if err != nil {
			return ErrProcessInstanceNotFound
		}
		if pi.StartUserID != loginUser.UserID {
			return ErrNotProcessStarter
		}
		if pi.Status != model.InstanceStatusRunning {
			return errors.New("只有运行中的流程可以取消")
		}
		if err := tx.EndProcessInstance(instanceID, model.InstanceStatusCancelled, "发起人取消申请"); err != nil {
			return err
		}
		return tx.CancelTasksByInstance(instanceID)
	})
}

// RevokeProcess 撤回流程，对标原项目 FlowTaskServiceImpl.revokeProcess()
//
// 与取消申请（CancelProcess）的区别：
//
//	取消申请 — 流程终止，实例状态变为已取消，流程作废
//	撤回 — 流程回退到发起人节点，实例保持运行中，发起人可重新提交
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

	return s.instRepo.Transaction(func(tx *repository.WfInstanceRepo) error {
		pi, err := tx.LockProcessInstance(instanceID)
		if err != nil {
			return ErrProcessInstanceNotFound
		}
		if pi.StartUserID != loginUser.UserID {
			return ErrNotProcessStarter
		}
		if pi.Status != model.InstanceStatusRunning {
			return errors.New("只有运行中的流程可以撤回")
		}
		active, err := tx.ListActiveTasksByInstance(instanceID)
		if err != nil {
			return err
		}
		if len(active) == 0 {
			return errors.New("流程未启动或已执行完成，无法撤回")
		}
		pd, err := tx.GetProcessDefinitionByID(pi.ProcessDefinitionID)
		if err != nil {
			return err
		}
		graph, err := bpmn.Parse(pd.BPMNXML)
		if err != nil {
			return err
		}
		// 只回到实际自动提交过的发起节点，避免把普通审批节点分配给发起人
		history, err := tx.GetHistoricActivitiesByInstance(instanceID)
		if err != nil {
			return err
		}
		var starter *bpmn.FlowElement
		for _, ha := range history {
			if ha.ActivityType == model.ActivityTypeUserTask && ha.EndTime != nil {
				starter = graph.GetFlowElement(ha.ActivityID)
				break
			}
		}
		if starter == nil || !isStarterTask(starter) {
			return errors.New("无法找到发起人节点")
		}
		now := time.Now()
		for i := range active {
			task := &active[i]
			if task.TaskDefinitionKey == starter.ID {
				return errors.New("流程已在发起人节点")
			}
			if err := tx.FinishPendingTask(task, task.Assignee); err != nil {
				return err
			}
			if err := saveTaskActivity(tx, task, task.Assignee, loginUser.NickName+" 撤回了流程", &now); err != nil {
				return err
			}
		}
		return createFlowTask(tx, pi.ID, starter, NextNodeInfo{Assignee: fmt.Sprint(pi.StartUserID)}, "")
	})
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
