package model

// ProcessVariable 流程变量，对标原项目 act_ru_variable 表
// 存储流程运行时的键值对数据，值统一以 JSON 字符串形式存储
type ProcessVariable struct {
	ID                string `gorm:"column:id;type:varchar(255);primaryKey" json:"id"`                   // 变量ID
	ProcessInstanceID string `gorm:"column:proc_inst_id;type:varchar(64);not null" json:"procInstId"`   // 流程实例ID
	Name              string `gorm:"column:name;type:varchar(255);not null" json:"name"`                // 变量名
	Value             string `gorm:"column:value;type:text" json:"value"`                               // 变量值（JSON 序列化字符串）
}

// TableName 指定表名
func (ProcessVariable) TableName() string {
	return "wf_process_variable"
}
