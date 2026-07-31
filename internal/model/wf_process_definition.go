package model

import "time"

// ProcessDefinition 流程定义，对标原项目 act_re_procdef 表
// 存储 BPMN 流程模板的元信息和 XML 定义
type ProcessDefinition struct {
	ID           string     `gorm:"column:id;type:varchar(64);primaryKey" json:"id"`                    // 流程定义ID
	Key          string     `gorm:"column:process_key;type:varchar(255);not null" json:"processKey"`      // 流程标识Key
	Name         string     `gorm:"column:name;type:varchar(255);not null" json:"name"`                   // 流程名称
	Version      int        `gorm:"column:version;not null;default:1" json:"version"`                     // 版本号
	DeploymentID string     `gorm:"column:deployment_id;type:varchar(64)" json:"deploymentId"`            // 部署ID
	BPMNXML      string     `gorm:"column:bpmn_xml;type:longtext" json:"bpmnXml"`                         // 原始 BPMN 2.0 XML
	Status       int        `gorm:"column:status;not null;default:1" json:"status"`                       // 状态 1=激活 2=挂起
	CreateTime   *time.Time `gorm:"column:create_time;autoCreateTime" json:"createTime"`                  // 创建时间
	UpdateTime   *time.Time `gorm:"column:update_time;autoUpdateTime" json:"updateTime"`                  // 更新时间
}

// TableName 指定表名
func (ProcessDefinition) TableName() string {
	return "wf_process_definition"
}

// 流程定义状态常量，对标原项目 SUSPENSION_STATE_
const (
	ProcessStatusActive    = 1 // 激活状态（流程可发起）
	ProcessStatusSuspended = 2 // 挂起状态（流程不可发起）
)
