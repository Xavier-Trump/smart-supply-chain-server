package repository

import (
	"fmt"
	"strings"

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
// 使用 FIND_IN_SET 精确匹配逗号分隔的用户列表，避免用户 1 误匹配用户 11
// 已认领任务仅当前办理人可见，未认领任务仅候选人可见
// keyword 按流程定义名称搜索，需 JOIN wf_process_instance + wf_process_definition
func (r *WfTaskRepo) ListTodoTasks(userID int64, keyword string, page, pageSize int) ([]model.Task, int64, error) {
	var total int64
	var list []model.Task

	// 个人任务（assignee 匹配）或候选池任务（candidates 匹配）都算待办
	userStr := fmt.Sprintf("%d", userID)
	query := r.db.Model(&model.Task{}).
		Where("wf_task.status = ?", model.TaskStatusTodo).
		Where("FIND_IN_SET(?, wf_task.assignee) > 0 OR (wf_task.assignee = '' AND FIND_IN_SET(?, wf_task.candidates) > 0)", userStr, userStr)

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

// ClaimTask 原子认领任务
// 仅待办、未认领且当前用户在候选人列表中时更新，避免并发认领覆盖他人
func (r *WfTaskRepo) ClaimTask(taskID string, assignee string) error {
	result := r.db.Model(&model.Task{}).
		Where("id = ? AND status = ? AND assignee = ? AND FIND_IN_SET(?, candidates) > 0",
			taskID, model.TaskStatusTodo, "", assignee).
		Update("assignee", assignee)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// UnclaimTask 原子取消认领任务
// 仅待办、当前办理人一致且存在候选人时清空办理人，避免并发操作覆盖
func (r *WfTaskRepo) UnclaimTask(taskID string, assignee string) error {
	result := r.db.Model(&model.Task{}).
		Where("id = ? AND status = ? AND assignee = ? AND candidates <> ''",
			taskID, model.TaskStatusTodo, assignee).
		Update("assignee", "")
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// UpdateTaskDelegate 委派任务：设置 owner + 新的 assignee + delegation_state=1
// 对标原项目 taskService.delegateTask(taskId, assignee)
// owner 记录原办理人，任务完成后通过 resolveTask 归还给 owner
func (r *WfTaskRepo) UpdateTaskDelegate(taskID, owner, assignee string) error {
	return r.db.Model(&model.Task{}).Where("id = ?", taskID).Updates(map[string]interface{}{
		"owner":            owner,
		"assignee":         assignee,
		"delegation_state": model.DelegationPending,
	}).Error
}

// UpdateTaskResolve 归还任务：assignee 恢复到 owner，清空 owner 与委派状态
// 对标原项目 taskService.resolveTask(taskId)
func (r *WfTaskRepo) UpdateTaskResolve(taskID string) error {
	// 先从数据库取回任务拿到 owner，再把 assignee 置回 owner
	var task model.Task
	if err := r.db.Where("id = ?", taskID).First(&task).Error; err != nil {
		return err
	}
	return r.db.Model(&model.Task{}).Where("id = ?", taskID).Updates(map[string]interface{}{
		"assignee":         task.Owner,
		"owner":            "",
		"delegation_state": model.DelegationNormal,
	}).Error
}

// AppendTaskAssignees 加签：把新审批人追加到任务的 assignee 逗号分隔列表
// 会签场景下 assignee 是逗号分隔的多用户字符串（如 "101,103"）
// 加签就是往列表末尾追加新用户，去重逻辑在 service 层完成，这里只做追加
// 用 CASE 兜底空 assignee 的场景，避免 CONCAT 产生前导逗号
func (r *WfTaskRepo) AppendTaskAssignees(taskID string, userIDs []string) error {
	// 为空则直接返回，不产生无意义的更新
	if len(userIDs) == 0 {
		return nil
	}
	joined := strings.Join(userIDs, ",")
	return r.db.Model(&model.Task{}).Where("id = ?", taskID).
		Update("assignee", gorm.Expr("CASE WHEN assignee IS NULL OR assignee = '' THEN ? ELSE CONCAT(assignee, ',', ?) END", joined, joined)).Error
}

// RemoveTaskAssignees 减签：从任务的 assignee 逗号分隔列表移除指定用户并更新数据库
// 会签场景下 assignee 是逗号分隔的多用户字符串（如 "101,103"）
// 减签就是把这串中的指定用户剔除，其余成员顺序保持不变，不删除 Task 行
// 幂等：被移除用户不在列表中时直接忽略，不影响其余成员
// 边界校验（至少保留一人）由 service 层完成，这里只做机械的字符串剔除
func (r *WfTaskRepo) RemoveTaskAssignees(taskID string, userIDs []string) error {
	// 只查 assignee 一列，避免加载整行任务数据
	var task model.Task
	if err := r.db.Select("assignee").Where("id = ?", taskID).First(&task).Error; err != nil {
		return err
	}
	removeSet := make(map[string]bool, len(userIDs))
	for _, uid := range userIDs {
		removeSet[uid] = true
	}
	// 遍历原列表，跳过待移除用户，保留其余成员
	var remaining []string
	for _, part := range strings.Split(task.Assignee, ",") {
		part = strings.TrimSpace(part)
		if part == "" || removeSet[part] {
			continue
		}
		remaining = append(remaining, part)
	}
	newAssignee := strings.Join(remaining, ",")
	return r.db.Model(&model.Task{}).Where("id = ?", taskID).Update("assignee", newAssignee).Error
}
