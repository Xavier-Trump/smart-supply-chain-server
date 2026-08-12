package model

// DeployForm 表单挂载关联，对标原项目 sys_deploy_form 表
// 一个流程定义（deployId）可挂载一个表单，一个表单可被多个流程定义复用
type DeployForm struct {
	ID       uint   `gorm:"column:id;type:bigint;primaryKey;autoIncrement" json:"id"` // 主键
	FormID   uint   `gorm:"column:form_id;type:bigint" json:"formId"`                  // 表单主键
	DeployID string `gorm:"column:deploy_id;type:varchar(50)" json:"deployId"`         // 流程定义ID
}

// TableName 指定表名
func (DeployForm) TableName() string {
	return "sys_deploy_form"
}
