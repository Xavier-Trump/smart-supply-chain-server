package model

import "time"

// HistoricActivity 历史活动记录，对标原项目 act_hi_actinst 表
// 记录流程中每个节点的执行轨迹，包括开始事件、结束事件、网关、用户任务
type HistoricActivity struct {
	ID                string     `gorm:"column:id;type:varchar(64);primaryKey" json:"id"`                  // 活动记录ID
	ProcessInstanceID string     `gorm:"column:proc_inst_id;type:varchar(64);not null" json:"procInstId"`  // 流程实例ID
	ActivityID        string     `gorm:"column:activity_id;type:varchar(255);not null" json:"activityId"`  // BPMN 节点ID
	ActivityName      string     `gorm:"column:activity_name;type:varchar(255)" json:"activityName"`       // 节点名称
	ActivityType      string     `gorm:"column:activity_type;type:varchar(64);not null" json:"activityType"` // 节点类型 userTask/startEvent/endEvent/gateway
	Assignee          string     `gorm:"column:assignee;type:varchar(64)" json:"assignee"`                  // 办理人工号
	StartTime         *time.Time `gorm:"column:start_time;not null" json:"startTime"`                       // 活动开始时间
	EndTime           *time.Time `gorm:"column:end_time" json:"endTime"`                                    // 活动结束时间
	Comment           string     `gorm:"column:comment;type:varchar(500)" json:"comment"`                    // 审批意见
}

// TableName 指定表名
func (HistoricActivity) TableName() string {
	return "wf_historic_activity"
}

// 活动类型常量（对标 BPMN 元素类型）
const (
	ActivityTypeStartEvent         = "startEvent"         // 开始事件
	ActivityTypeEndEvent           = "endEvent"           // 结束事件
	ActivityTypeUserTask           = "userTask"           // 用户任务（审批节点）
	ActivityTypeExclusiveGateway   = "exclusiveGateway"   // 排他网关
	ActivityTypeParallelGateway    = "parallelGateway"    // 并行网关
)
