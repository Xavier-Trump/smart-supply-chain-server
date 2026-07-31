package model

import "time"

// ProcessInstance 流程实例，对标原项目 act_hi_procinst 表
// 每次发起流程时创建一条记录，记录流程的运行状态
type ProcessInstance struct {
	ID                  string     `gorm:"column:id;type:varchar(64);primaryKey" json:"id"`                    // 流程实例ID
	ProcessDefinitionID string     `gorm:"column:proc_def_id;type:varchar(64);not null" json:"procDefId"`      // 流程定义ID
	BusinessKey         string     `gorm:"column:business_key;type:varchar(255)" json:"businessKey"`            // 业务关联键
	StartUserID         int64      `gorm:"column:start_user_id;not null" json:"startUserId"`                    // 发起人用户ID
	StartTime           *time.Time `gorm:"column:start_time" json:"startTime"`                                  // 发起时间
	EndTime             *time.Time `gorm:"column:end_time" json:"endTime"`                                      // 结束时间
	Status              int        `gorm:"column:status;not null;default:1" json:"status"`                       // 状态 1=运行中 2=已结束 3=已取消
	DeleteReason        string     `gorm:"column:delete_reason;type:varchar(500)" json:"deleteReason"`          // 取消/删除原因
}

// TableName 指定表名
func (ProcessInstance) TableName() string {
	return "wf_process_instance"
}

// 流程实例状态常量
const (
	InstanceStatusRunning   = 1 // 运行中
	InstanceStatusCompleted = 2 // 已结束
	InstanceStatusCancelled = 3 // 已取消
)

// 系统预定义的流程变量名
const (
	VarNameInitiator = "INITIATOR" // 发起人 对标原项目 ProcessConstants.PROCESS_INITIATOR
	VarInitAssign    = "${INITIATOR}" // 发起人变量引用 对标 BPMN 中的 ${INITIATOR}
)
