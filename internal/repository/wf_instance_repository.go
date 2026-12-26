package repository

import (
	"encoding/json"
	"math"
	"strconv"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// WfInstanceRepo 工作流实例数据访问层
// 对标原项目 RuntimeService + HistoryService 的流程实例操作
type WfInstanceRepo struct {
	db *gorm.DB
}

// NewWfInstanceRepo 创建工作流实例仓库
func NewWfInstanceRepo(db *gorm.DB) *WfInstanceRepo {
	return &WfInstanceRepo{db: db}
}

// Transaction 任务流转、变量、历史与实例状态必须一起提交
func (r *WfInstanceRepo) Transaction(fn func(*WfInstanceRepo) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		return fn(NewWfInstanceRepo(tx))
	})
}

// LockProcessInstance 串行处理同一实例上的审批、撤回与取消
func (r *WfInstanceRepo) LockProcessInstance(id string) (*model.ProcessInstance, error) {
	var pi model.ProcessInstance
	err := r.db.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&pi).Error
	return &pi, err
}

// LockActiveDefinition 发起时锁定激活的定义，避免校验后被并发删除或挂起
func (r *WfInstanceRepo) LockActiveDefinition(id string) error {
	return r.db.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").
		Where("id = ? AND status = ?", id, model.ProcessStatusActive).First(&model.ProcessDefinition{}).Error
}

// GetProcessDefinitionByID 在当前流程事务内加载定义
func (r *WfInstanceRepo) GetProcessDefinitionByID(id string) (*model.ProcessDefinition, error) {
	return NewWfDefinitionRepo(r.db).GetProcessDefinitionByID(id)
}

// SaveProcessInstance 保存流程实例
func (r *WfInstanceRepo) SaveProcessInstance(pi *model.ProcessInstance) error {
	return r.db.Create(pi).Error
}

// GetProcessInstanceByID 按 ID 查询流程实例
func (r *WfInstanceRepo) GetProcessInstanceByID(id string) (*model.ProcessInstance, error) {
	var pi model.ProcessInstance
	err := r.db.Where("id = ?", id).First(&pi).Error
	if err != nil {
		return nil, err
	}
	return &pi, nil
}

// UpdateProcessInstanceStatus 更新流程实例状态
func (r *WfInstanceRepo) UpdateProcessInstanceStatus(id string, status int) error {
	return r.db.Model(&model.ProcessInstance{}).Where("id = ?", id).
		Update("status", status).Error
}

// EndProcessInstance 结束流程实例（设置状态 + 结束时间）
func (r *WfInstanceRepo) EndProcessInstance(id string, status int, deleteReason string) error {
	updates := map[string]interface{}{
		"status":        status,
		"delete_reason": deleteReason,
		// 开始与结束时间都从应用侧写入，数据库会话时区可能与应用不同
		"end_time": gorm.Expr("COALESCE(end_time, ?)", r.db.NowFunc()),
	}
	return r.db.Model(&model.ProcessInstance{}).Where("id = ?", id).
		Updates(updates).Error
}

// ListProcessInstancesByStarter 查询用户发起的流程实例列表（分页）
// 对标原项目 FlowTaskServiceImpl.myProcess()
func (r *WfInstanceRepo) ListProcessInstancesByStarter(startUserID int64, keyword string, page, pageSize int) ([]model.ProcessInstance, int64, error) {
	var total int64
	var list []model.ProcessInstance

	query := r.db.Model(&model.ProcessInstance{}).Where("start_user_id = ?", startUserID)
	if keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("id LIKE ?", like)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("start_time DESC").Offset(offset).Limit(pageSize).Find(&list).Error; err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

// SaveProcessVariable 保存流程变量
func (r *WfInstanceRepo) SaveProcessVariable(pv *model.ProcessVariable) error {
	return r.db.Create(pv).Error
}

// SaveProcessVariables 批量保存流程变量
func (r *WfInstanceRepo) SaveProcessVariables(pvs []model.ProcessVariable) error {
	if len(pvs) == 0 {
		return nil
	}
	return r.db.Create(&pvs).Error
}

// SaveHistoricActivity 保存历史活动记录
func (r *WfInstanceRepo) SaveHistoricActivity(ha *model.HistoricActivity) error {
	return r.db.Create(ha).Error
}

// SaveTask 保存任务
func (r *WfInstanceRepo) SaveTask(task *model.Task) error {
	return r.db.Create(task).Error
}

// CancelTasksByInstance 将指定流程实例的所有待办任务置为已办
func (r *WfInstanceRepo) CancelTasksByInstance(procInstID string) error {
	return r.db.Model(&model.Task{}).
		Where("proc_inst_id = ? AND status = ?", procInstID, model.TaskStatusTodo).
		Updates(map[string]interface{}{
			"status":   model.TaskStatusDone,
			"end_time": r.db.NowFunc(),
		}).Error
}

// GetActiveTaskByInstanceID 获取流程实例的当前活跃任务
func (r *WfInstanceRepo) GetActiveTaskByInstanceID(procInstID string) (*model.Task, error) {
	var task model.Task
	err := r.db.Where("proc_inst_id = ? AND status = ?", procInstID, model.TaskStatusTodo).
		First(&task).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// FinishPendingTask 只有状态和办理人仍与校验时一致，才能推进任务
func (r *WfInstanceRepo) FinishPendingTask(task *model.Task, assignee string) error {
	updates := map[string]interface{}{
		"status":   model.TaskStatusDone,
		"end_time": r.db.NowFunc(),
	}
	// 共享待办办结后只归入实际办理人的已办，条件更新仍校验原始办理人列表
	if assignee != task.Assignee {
		updates["assignee"] = assignee
	}
	result := r.db.Model(&model.Task{}).
		Where("id = ? AND status = ? AND assignee = ? AND delegation_state = ?", task.ID, model.TaskStatusTodo, task.Assignee, task.DelegationState).
		Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// EndHistoricActivity 结束历史活动记录
func (r *WfInstanceRepo) EndHistoricActivity(activityID string) error {
	return r.db.Model(&model.HistoricActivity{}).Where("id = ?", activityID).
		Updates(map[string]interface{}{
			"end_time": r.db.NowFunc(),
		}).Error
}

// GetProcessVariables 查询流程实例的变量，转为 map 格式用于网关条件求值
func (r *WfInstanceRepo) GetProcessVariables(procInstID string) (map[string]interface{}, error) {
	var pvs []model.ProcessVariable
	// 旧记录的变量 ID 以纳秒时间戳结尾，按同名变量的写入顺序覆盖
	err := r.db.Where("proc_inst_id = ?", procInstID).Order("id ASC").Find(&pvs).Error
	if err != nil {
		return nil, err
	}
	result := make(map[string]interface{}, len(pvs))
	for _, pv := range pvs {
		if pv.Name == "formJson" {
			result[pv.Name] = pv.Value
			continue
		}
		result[pv.Name] = parseVariableValue(pv.Value)
	}
	return result, nil
}

// parseVariableValue 新值用 JSON 保留数组、布尔和文本类型，兼容早期未编码的表单内容
func parseVariableValue(s string) interface{} {
	var value interface{}
	if json.Unmarshal([]byte(s), &value) == nil {
		return value
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) {
		return f
	}
	return s
}

// SaveHistoricActivities 批量保存历史活动记录
func (r *WfInstanceRepo) SaveHistoricActivities(activities []model.HistoricActivity) error {
	if len(activities) == 0 {
		return nil
	}
	return r.db.Create(&activities).Error
}

// EndProcessInstanceComplete 流程正常结束（设置状态为已完成 + 结束时间）
func (r *WfInstanceRepo) EndProcessInstanceComplete(procInstID string) error {
	return r.db.Model(&model.ProcessInstance{}).Where("id = ?", procInstID).Updates(map[string]interface{}{
		"status":   model.InstanceStatusCompleted,
		"end_time": r.db.NowFunc(),
	}).Error
}

// GetHistoricActivitiesByInstance 查询流程实例的所有历史活动记录，按开始时间升序
func (r *WfInstanceRepo) GetHistoricActivitiesByInstance(procInstID string) ([]model.HistoricActivity, error) {
	var list []model.HistoricActivity
	err := r.db.Where("proc_inst_id = ?", procInstID).Order("start_time ASC").Find(&list).Error
	if err != nil {
		return nil, err
	}
	return list, nil
}

// ListHistoricActivitiesByInstance 按流程实例查询历史活动记录，按开始时间降序（最新在前）
// 对标原项目 historyService.createHistoricActivityInstanceQuery().processInstanceId(procInstId)
// .orderByHistoricActivityInstanceStartTime().desc()
// 供流程流转记录（flowRecord）使用，与升序的 GetHistoricActivitiesByInstance（驳回定位目标节点用）语义不同
func (r *WfInstanceRepo) ListHistoricActivitiesByInstance(procInstID string) ([]model.HistoricActivity, error) {
	var list []model.HistoricActivity
	err := r.db.Where("proc_inst_id = ?", procInstID).Order("start_time DESC").Find(&list).Error
	if err != nil {
		return nil, err
	}
	return list, nil
}

// CompletedTaskInstanceID 流转记录里的已办 taskId 对应历史活动编号
func (r *WfInstanceRepo) CompletedTaskInstanceID(activityID string) (string, error) {
	var activity model.HistoricActivity
	err := r.db.Select("proc_inst_id").
		Where("id = ? AND activity_type = ? AND end_time IS NOT NULL", activityID, model.ActivityTypeUserTask).
		First(&activity).Error
	return activity.ProcessInstanceID, err
}

// ListActiveTasksByInstance 查询流程实例下所有待办任务
func (r *WfInstanceRepo) ListActiveTasksByInstance(procInstID string) ([]model.Task, error) {
	var list []model.Task
	err := r.db.Where("proc_inst_id = ? AND status = ?", procInstID, model.TaskStatusTodo).Find(&list).Error
	if err != nil {
		return nil, err
	}
	return list, nil
}

// LastCompletedTask 查询指定节点上次的实际办理人及候选池
func (r *WfInstanceRepo) LastCompletedTask(instanceID, nodeID string) (*model.Task, error) {
	var task model.Task
	err := r.db.Where("proc_inst_id = ? AND task_def_key = ? AND status = ?", instanceID, nodeID, model.TaskStatusDone).Order("end_time DESC").First(&task).Error
	return &task, err
}
