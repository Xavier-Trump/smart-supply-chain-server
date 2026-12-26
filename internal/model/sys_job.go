package model

import "time"

// SysJob 定时任务调度，对标原项目 sys_job 表
type SysJob struct {
	JobID          int64      `gorm:"column:job_id;primaryKey;autoIncrement" json:"jobId"`                                                  // 任务ID
	JobName        string     `gorm:"column:job_name;type:varchar(64);not null" json:"jobName"`                                             // 任务名称
	JobGroup       string     `gorm:"column:job_group;type:varchar(64);not null;index:idx_sys_job_group_status,priority:1" json:"jobGroup"` // 任务组名
	InvokeTarget   string     `gorm:"column:invoke_target;type:varchar(500);not null" json:"invokeTarget"`                                  // 调用目标字符串
	CronExpression string     `gorm:"column:cron_expression;type:varchar(255);not null" json:"cronExpression"`                              // Cron 执行表达式
	Concurrent     string     `gorm:"column:concurrent;type:char(1);not null" json:"concurrent"`                                            // 是否并发执行
	Status         string     `gorm:"column:status;type:char(1);not null;index:idx_sys_job_group_status,priority:2" json:"status"`          // 任务状态
	CreateBy       string     `gorm:"column:create_by;type:varchar(64);not null" json:"createBy"`                                           // 创建者
	CreateTime     *time.Time `gorm:"column:create_time;autoCreateTime;index:idx_sys_job_create_time" json:"createTime"`                    // 创建时间
	UpdateBy       string     `gorm:"column:update_by;type:varchar(64);not null" json:"updateBy"`                                           // 更新者
	UpdateTime     *time.Time `gorm:"column:update_time;autoUpdateTime" json:"updateTime"`                                                  // 更新时间
	Remark         string     `gorm:"column:remark;type:varchar(500);not null" json:"remark"`                                               // 备注
	NextValidTime  *time.Time `gorm:"-" json:"nextValidTime"`                                                                               // 下次执行时间，仅用于接口序列化
}

// TableName 指定表名
func (SysJob) TableName() string {
	return "sys_job"
}

// SysJobLog 定时任务执行日志，对标原项目 sys_job_log 表
type SysJobLog struct {
	JobLogID      int64      `gorm:"column:job_log_id;primaryKey;autoIncrement" json:"jobLogId"`                                               // 日志ID
	JobID         int64      `gorm:"column:job_id;type:bigint;not null;index:idx_sys_job_log_job_id" json:"jobId"`                             // 任务ID
	JobName       string     `gorm:"column:job_name;type:varchar(64);not null" json:"jobName"`                                                 // 任务名称
	JobGroup      string     `gorm:"column:job_group;type:varchar(64);not null;index:idx_sys_job_log_group_status,priority:1" json:"jobGroup"` // 任务组名
	InvokeTarget  string     `gorm:"column:invoke_target;type:varchar(500);not null" json:"invokeTarget"`                                      // 调用目标字符串
	JobMessage    string     `gorm:"column:job_message;type:varchar(500);not null" json:"jobMessage"`                                          // 日志信息
	Status        string     `gorm:"column:status;type:char(1);not null;index:idx_sys_job_log_group_status,priority:2" json:"status"`          // 执行状态
	ExceptionInfo string     `gorm:"column:exception_info;type:varchar(2000);not null" json:"exceptionInfo"`                                   // 异常信息
	CreateTime    *time.Time `gorm:"column:create_time;autoCreateTime;index:idx_sys_job_log_create_time" json:"createTime"`                    // 创建时间
	Duration      int64      `gorm:"column:duration;type:bigint;not null" json:"duration"`                                                     // 执行耗时，单位毫秒
}

// TableName 指定表名
func (SysJobLog) TableName() string {
	return "sys_job_log"
}
