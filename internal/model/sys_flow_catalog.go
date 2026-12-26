package model

import "time"

// SysExpression 流程表达式，表达式内容按文本保存
type SysExpression struct {
	ID         int64      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Name       string     `gorm:"column:name;type:varchar(50)" json:"name"`
	Expression string     `gorm:"column:expression;type:varchar(255)" json:"expression"`
	DataType   string     `gorm:"column:data_type;type:varchar(255)" json:"dataType"`
	Status     int        `gorm:"column:status;type:tinyint;default:0" json:"status"`
	Remark     string     `gorm:"column:remark;type:varchar(255)" json:"remark"`
	CreateBy   int64      `gorm:"column:create_by" json:"createBy"`
	UpdateBy   int64      `gorm:"column:update_by" json:"updateBy"`
	CreateTime *time.Time `gorm:"column:create_time;autoCreateTime" json:"createTime"`
	UpdateTime *time.Time `gorm:"column:update_time;autoUpdateTime" json:"updateTime"`
}

// TableName 指定表名
func (SysExpression) TableName() string {
	return "sys_expression"
}

// SysListener 流程监听器，执行内容按文本保存
type SysListener struct {
	ID         int64      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Name       string     `gorm:"column:name;type:varchar(128)" json:"name"`
	Type       string     `gorm:"column:type;type:char(2)" json:"type"`
	EventType  string     `gorm:"column:event_type;type:varchar(32)" json:"eventType"`
	ValueType  string     `gorm:"column:value_type;type:varchar(32)" json:"valueType"`
	Value      string     `gorm:"column:value;type:varchar(255)" json:"value"`
	Status     int        `gorm:"column:status;type:tinyint;default:0" json:"status"`
	Remark     string     `gorm:"column:remark;type:varchar(255)" json:"remark"`
	CreateBy   int64      `gorm:"column:create_by" json:"createBy"`
	UpdateBy   int64      `gorm:"column:update_by" json:"updateBy"`
	CreateTime *time.Time `gorm:"column:create_time;autoCreateTime" json:"createTime"`
	UpdateTime *time.Time `gorm:"column:update_time;autoUpdateTime" json:"updateTime"`
}

// TableName 指定表名
func (SysListener) TableName() string {
	return "sys_listener"
}

// ExpressionBody 流程表达式新增和编辑请求体，编辑时可省略状态和备注
type ExpressionBody struct {
	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	Expression string  `json:"expression"`
	DataType   string  `json:"dataType"`
	Status     *int    `json:"status"`
	Remark     *string `json:"remark"`
}

// ListenerBody 流程监听器新增和编辑请求体，编辑时可省略状态和备注
type ListenerBody struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	Type      string  `json:"type"`
	EventType string  `json:"eventType"`
	ValueType string  `json:"valueType"`
	Value     string  `json:"value"`
	Status    *int    `json:"status"`
	Remark    *string `json:"remark"`
}
