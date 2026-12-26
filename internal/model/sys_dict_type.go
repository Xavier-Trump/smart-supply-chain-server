package model

import "time"

// SysDictType 对标原项目 sys_dict_type 表，存储字典类型信息
type SysDictType struct {
	DictID     int64      `gorm:"column:dict_id;primaryKey;autoIncrement" json:"dictId"`                              // 字典主键
	DictName   string     `gorm:"column:dict_name;type:varchar(100);not null;default:''" json:"dictName"`             // 字典名称
	DictType   string     `gorm:"column:dict_type;type:varchar(100);not null;uniqueIndex;default:''" json:"dictType"` // 字典类型
	Status     string     `gorm:"column:status;type:char(1);default:'0'" json:"status"`                               // 状态 0正常 1停用
	CreateBy   string     `gorm:"column:create_by;type:varchar(64);default:''" json:"createBy"`                       // 创建者
	CreateTime *time.Time `gorm:"column:create_time;autoCreateTime" json:"createTime"`                                // 创建时间
	UpdateBy   string     `gorm:"column:update_by;type:varchar(64);default:''" json:"updateBy"`                       // 更新者
	UpdateTime *time.Time `gorm:"column:update_time;autoUpdateTime" json:"updateTime"`                                // 更新时间
	Remark     *string    `gorm:"column:remark;type:varchar(500)" json:"remark"`                                      // 备注
}

// TableName 指定表名
func (SysDictType) TableName() string {
	return "sys_dict_type"
}
