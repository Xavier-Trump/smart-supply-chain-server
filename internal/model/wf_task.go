package model

import "time"

// Task 任务，对标原项目 act_ru_task（运行时）+ act_hi_taskinst（历史）两张表
// 用 Status 字段区分待办/已办，简化后无需两张表
type Task struct {
	ID                string     `gorm:"column:id;type:varchar(64);primaryKey" json:"id"`                    // 任务ID
	ProcessInstanceID string     `gorm:"column:proc_inst_id;type:varchar(64);not null" json:"procInstId"`    // 流程实例ID
	TaskDefinitionKey string     `gorm:"column:task_def_key;type:varchar(255)" json:"taskDefKey"`            // BPMN 节点ID
	Name              string     `gorm:"column:name;type:varchar(255)" json:"name"`                           // 任务名称（对标 BPMN UserTask 的 name）
	Assignee          string     `gorm:"column:assignee;type:varchar(64)" json:"assignee"`                    // 当前办理人工号
	Owner             string     `gorm:"column:owner;type:varchar(64)" json:"owner"`                          // 委派人（原办理人，委派场景下记录）
	DelegationState   int        `gorm:"column:delegation_state;not null;default:0" json:"delegationState"`   // 委派状态 0=正常 1=委派中
	Candidates        string     `gorm:"column:candidates;type:text" json:"candidates"`                       // 候选人列表 JSON 数组字符串
	FormKey           string     `gorm:"column:form_key;type:varchar(64)" json:"formKey"`                       // 节点绑定的表单ID（BPMN flowable:formKey，关联 sys_form.form_id）
	Status            int        `gorm:"column:status;not null;default:1" json:"status"`                       // 任务状态 1=待办 2=已办
	CreateTime        *time.Time `gorm:"column:create_time" json:"createTime"`                                // 任务创建时间
	EndTime           *time.Time `gorm:"column:end_time" json:"endTime"`                                      // 任务完成时间
}

// TableName 指定表名
func (Task) TableName() string {
	return "wf_task"
}

// 委派状态常量
const (
	DelegationNormal    = 0 // 正常状态
	DelegationPending   = 1 // 委派中（被委派人正在处理）
)

// 任务状态常量
const (
	TaskStatusTodo = 1 // 待办
	TaskStatusDone = 2 // 已办
)
