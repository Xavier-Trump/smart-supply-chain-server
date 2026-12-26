package model

import "time"

// SysConfig 参数配置，对标原项目 sys_config 表
type SysConfig struct {
	ConfigID    int64      `gorm:"column:config_id;primaryKey;autoIncrement" json:"configId"`                 // 参数主键
	ConfigName  string     `gorm:"column:config_name;type:varchar(100);not null" json:"configName"`           // 参数名称
	ConfigKey   string     `gorm:"column:config_key;type:varchar(100);not null;uniqueIndex" json:"configKey"` // 参数键名
	ConfigValue string     `gorm:"column:config_value;type:varchar(500);not null" json:"configValue"`         // 参数键值
	ConfigType  string     `gorm:"column:config_type;type:char(1);not null;default:'N'" json:"configType"`    // 系统内置 Y是 N否
	CreateBy    string     `gorm:"column:create_by;type:varchar(64);default:''" json:"createBy"`              // 创建者
	CreateTime  *time.Time `gorm:"column:create_time;autoCreateTime" json:"createTime"`                       // 创建时间
	UpdateBy    string     `gorm:"column:update_by;type:varchar(64);default:''" json:"updateBy"`              // 更新者
	UpdateTime  *time.Time `gorm:"column:update_time;autoUpdateTime" json:"updateTime"`                       // 更新时间
	Remark      *string    `gorm:"column:remark;type:varchar(500)" json:"remark"`                             // 备注
}

// TableName 指定表名
func (SysConfig) TableName() string {
	return "sys_config"
}
