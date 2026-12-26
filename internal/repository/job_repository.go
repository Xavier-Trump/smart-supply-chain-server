package repository

import (
	"time"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"gorm.io/gorm"
)

// JobFilter 定时任务和任务日志共用的查询条件
type JobFilter struct {
	JobName      string
	JobGroup     string
	Status       string
	InvokeTarget string
	BeginTime    *time.Time // 创建时间下界，包含该时刻
	EndTime      *time.Time // 创建时间上界，不含该时刻
}

// JobRepo 定时任务与任务日志数据访问层
type JobRepo struct {
	db *gorm.DB
}

// NewJobRepo 创建定时任务仓库
func NewJobRepo(db *gorm.DB) *JobRepo {
	return &JobRepo{db: db}
}

func applyJobFilter(query *gorm.DB, filter JobFilter) *gorm.DB {
	if filter.JobName != "" {
		query = query.Where("job_name LIKE ?", "%"+filter.JobName+"%")
	}
	if filter.JobGroup != "" {
		query = query.Where("job_group = ?", filter.JobGroup)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.InvokeTarget != "" {
		query = query.Where("invoke_target LIKE ?", "%"+filter.InvokeTarget+"%")
	}
	if filter.BeginTime != nil {
		query = query.Where("create_time >= ?", *filter.BeginTime)
	}
	if filter.EndTime != nil {
		query = query.Where("create_time < ?", *filter.EndTime)
	}
	return query
}

// List 查询定时任务，size 为 0 时返回全部匹配记录供恢复或导出使用
func (r *JobRepo) List(filter JobFilter, page, size int) ([]model.SysJob, int64, error) {
	query := applyJobFilter(r.db.Model(&model.SysJob{}), filter)
	var total int64
	if size > 0 {
		if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
			return nil, 0, err
		}
		query = query.Offset((page - 1) * size).Limit(size)
	}
	var jobs []model.SysJob
	err := query.Order("job_id ASC").Find(&jobs).Error
	return jobs, total, err
}

// ListLogs 查询定时任务日志，时间范围采用左闭右开，size 为 0 时返回全部匹配记录
func (r *JobRepo) ListLogs(filter JobFilter, page, size int) ([]model.SysJobLog, int64, error) {
	query := applyJobFilter(r.db.Model(&model.SysJobLog{}), filter)
	var total int64
	if size > 0 {
		if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
			return nil, 0, err
		}
		query = query.Offset((page - 1) * size).Limit(size)
	}
	var logs []model.SysJobLog
	err := query.Order("create_time DESC").Order("job_log_id DESC").Find(&logs).Error
	return logs, total, err
}

// Get 根据任务ID查询任务详情
func (r *JobRepo) Get(id int64) (*model.SysJob, error) {
	var job model.SysJob
	if err := r.db.Where("job_id = ?", id).First(&job).Error; err != nil {
		return nil, err
	}
	return &job, nil
}

// GetLog 根据日志ID查询任务日志详情
func (r *JobRepo) GetLog(id int64) (*model.SysJobLog, error) {
	var log model.SysJobLog
	if err := r.db.Where("job_log_id = ?", id).First(&log).Error; err != nil {
		return nil, err
	}
	return &log, nil
}

// Insert 新增定时任务
func (r *JobRepo) Insert(job *model.SysJob) error {
	return r.db.Create(job).Error
}

// Update 更新定时任务的可编辑字段，保留创建信息并强制写入空备注与状态值
func (r *JobRepo) Update(job *model.SysJob) error {
	columns := []string{
		"job_name",
		"job_group",
		"invoke_target",
		"cron_expression",
		"concurrent",
		"status",
		"remark",
		"update_by",
		"update_time",
	}
	return r.db.Model(&model.SysJob{}).Where("job_id = ?", job.JobID).Select(columns).Updates(job).Error
}

// Delete 批量删除定时任务
func (r *JobRepo) Delete(ids []int64) error {
	return r.db.Where("job_id IN ?", ids).Delete(&model.SysJob{}).Error
}

// InsertLog 新增定时任务执行日志
func (r *JobRepo) InsertLog(log *model.SysJobLog) error {
	return r.db.Create(log).Error
}

// DeleteLogs 批量删除定时任务执行日志
func (r *JobRepo) DeleteLogs(ids []int64) error {
	return r.db.Where("job_log_id IN ?", ids).Delete(&model.SysJobLog{}).Error
}

// CleanLogs 清空定时任务执行日志并保留主键自增序列
func (r *JobRepo) CleanLogs() error {
	return r.db.Where("1 = 1").Delete(&model.SysJobLog{}).Error
}
