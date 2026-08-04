package repository

import (
	"strconv"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"gorm.io/gorm"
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
			"end_time": gorm.Expr("NOW()"),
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

// CompleteTask 完成任务（设置状态为已办 + 结束时间）
func (r *WfInstanceRepo) CompleteTask(taskID string) error {
	return r.db.Model(&model.Task{}).Where("id = ?", taskID).Updates(map[string]interface{}{
		"status":   model.TaskStatusDone,
		"end_time": gorm.Expr("NOW()"),
	}).Error
}

// EndHistoricActivity 结束历史活动记录
func (r *WfInstanceRepo) EndHistoricActivity(activityID string) error {
	return r.db.Model(&model.HistoricActivity{}).Where("id = ?", activityID).
		Updates(map[string]interface{}{
			"end_time": gorm.Expr("NOW()"),
		}).Error
}

// GetProcessVariables 查询流程实例的变量，转为 map 格式用于网关条件求值
func (r *WfInstanceRepo) GetProcessVariables(procInstID string) (map[string]interface{}, error) {
	var pvs []model.ProcessVariable
	err := r.db.Where("proc_inst_id = ?", procInstID).Find(&pvs).Error
	if err != nil {
		return nil, err
	}
	result := make(map[string]interface{}, len(pvs))
	for _, pv := range pvs {
		result[pv.Name] = parseVariableValue(pv.Value)
	}
	return result, nil
}

// parseVariableValue 尝试将字符串转为数字，失败则保持字符串
func parseVariableValue(s string) interface{} {
	// 尝试转 int64
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		return float64(n)
	}
	// 尝试转 float64（兼容 "3.5" 这种格式）
	if f, err := strconv.ParseFloat(s, 64); err == nil {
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
		"end_time": gorm.Expr("NOW()"),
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

// ListActiveTasksByInstance 查询流程实例下所有待办任务
func (r *WfInstanceRepo) ListActiveTasksByInstance(procInstID string) ([]model.Task, error) {
	var list []model.Task
	err := r.db.Where("proc_inst_id = ? AND status = ?", procInstID, model.TaskStatusTodo).Find(&list).Error
	if err != nil {
		return nil, err
	}
	return list, nil
}
