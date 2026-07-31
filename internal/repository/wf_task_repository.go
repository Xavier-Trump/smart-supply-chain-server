package repository

import (
	"fmt"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"gorm.io/gorm"
)

// WfTaskRepo 任务数据访问层
// 对标原项目 FlowTaskServiceImpl 的 todoList / finishedList
type WfTaskRepo struct {
	db *gorm.DB
}

// NewWfTaskRepo 创建任务仓库
func NewWfTaskRepo(db *gorm.DB) *WfTaskRepo {
	return &WfTaskRepo{db: db}
}

// ListTodoTasks 待办列表查询（分页）
// assignee 使用 LIKE 模糊匹配，因为会签场景下 assignee 可以是逗号分隔的多用户列表（如 "101,103"）
// keyword 按流程定义名称搜索，需 JOIN wf_process_instance + wf_process_definition
func (r *WfTaskRepo) ListTodoTasks(userID int64, keyword string, page, pageSize int) ([]model.Task, int64, error) {
	var total int64
	var list []model.Task

	query := r.db.Model(&model.Task{}).
		Where("wf_task.status = ?", model.TaskStatusTodo).
		Where("wf_task.assignee LIKE ?", fmt.Sprintf("%%%d%%", userID))

	if keyword != "" {
		query = query.
			Joins("JOIN wf_process_instance ON wf_process_instance.id = wf_task.proc_inst_id").
			Joins("JOIN wf_process_definition ON wf_process_definition.id = wf_process_instance.proc_def_id").
			Where("wf_process_definition.name LIKE ?", fmt.Sprintf("%%%s%%", keyword))
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("wf_task.create_time DESC").Offset(offset).Limit(pageSize).Find(&list).Error; err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

// ListDoneTasks 已办列表查询（分页）
// assignee 精确匹配，已办任务 assignee 是单人
// keyword 按流程定义名称搜索，需 JOIN wf_process_instance + wf_process_definition
func (r *WfTaskRepo) ListDoneTasks(userID int64, keyword string, page, pageSize int) ([]model.Task, int64, error) {
	var total int64
	var list []model.Task

	query := r.db.Model(&model.Task{}).
		Where("wf_task.status = ?", model.TaskStatusDone).
		Where("wf_task.assignee = ?", fmt.Sprintf("%d", userID))

	if keyword != "" {
		query = query.
			Joins("JOIN wf_process_instance ON wf_process_instance.id = wf_task.proc_inst_id").
			Joins("JOIN wf_process_definition ON wf_process_definition.id = wf_process_instance.proc_def_id").
			Where("wf_process_definition.name LIKE ?", fmt.Sprintf("%%%s%%", keyword))
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("wf_task.end_time DESC").Offset(offset).Limit(pageSize).Find(&list).Error; err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

// GetTaskByID 按 ID 查询任务
func (r *WfTaskRepo) GetTaskByID(taskID string) (*model.Task, error) {
	var task model.Task
	err := r.db.Where("id = ?", taskID).First(&task).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// UpdateTaskAssignee 更新任务办理人
func (r *WfTaskRepo) UpdateTaskAssignee(taskID string, assignee string) error {
	return r.db.Model(&model.Task{}).Where("id = ?", taskID).
		Update("assignee", assignee).Error
}
