package model

import "time"

// Deployment 流程部署记录，对标原项目 act_re_deployment 表
// 每次导入/更新 BPMN 流程定义时创建一条部署记录
type Deployment struct {
	ID         string     `gorm:"column:id;type:varchar(64);primaryKey" json:"id"`                    // 部署ID
	Name       string     `gorm:"column:name;type:varchar(255)" json:"name"`                           // 部署名称（通常为 BPMN 文件名）
	DeployTime *time.Time `gorm:"column:deploy_time" json:"deployTime"`                                // 部署时间
}

// TableName 指定表名
func (Deployment) TableName() string {
	return "wf_deployment"
}
