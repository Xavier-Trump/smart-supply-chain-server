package model

import "time"

// Form 动态表单模板，对标原项目 sys_form 表
// form_content 存储前端拖拽式表单设计器生成的 JSON 定义（widgetList 数组）
type Form struct {
	ID          uint       `gorm:"column:form_id;type:bigint;primaryKey;autoIncrement" json:"formId"` // 表单主键
	Name        string     `gorm:"column:form_name;type:varchar(50)" json:"formName"`                  // 表单名称
	Content     string     `gorm:"column:form_content;type:longtext" json:"formContent"`               // 表单内容（JSON 格式 widgetList）
	CreateTime  *time.Time `gorm:"column:create_time;autoCreateTime" json:"createTime"`                // 创建时间
	UpdateTime  *time.Time `gorm:"column:update_time;autoUpdateTime" json:"updateTime"`                // 更新时间
}

// TableName 指定表名
func (Form) TableName() string {
	return "sys_form"
}
