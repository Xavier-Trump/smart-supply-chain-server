package model

import "time"

// SysDictData 对标原项目 sys_dict_data 表，存储字典数据信息
type SysDictData struct {
	DictCode   int64      `gorm:"column:dict_code;primaryKey;autoIncrement" json:"dictCode"`           // 字典编码
	DictSort   int        `gorm:"column:dict_sort;default:0" json:"dictSort"`                          // 字典排序
	DictLabel  string     `gorm:"column:dict_label;type:varchar(100);default:''" json:"dictLabel"`     // 字典标签
	DictValue  string     `gorm:"column:dict_value;type:varchar(100);default:''" json:"dictValue"`     // 字典键值
	DictType   string     `gorm:"column:dict_type;type:varchar(100);default:'';index" json:"dictType"` // 字典类型
	CssClass   *string    `gorm:"column:css_class;type:varchar(100)" json:"cssClass"`                  // 样式属性（其他样式扩展）
	ListClass  *string    `gorm:"column:list_class;type:varchar(100)" json:"listClass"`                // 表格回显样式
	IsDefault  string     `gorm:"column:is_default;type:char(1);default:'N'" json:"isDefault"`         // 是否默认 Y是 N否
	Status     string     `gorm:"column:status;type:char(1);default:'0'" json:"status"`                // 状态 0正常 1停用
	CreateBy   string     `gorm:"column:create_by;type:varchar(64);default:''" json:"createBy"`        // 创建者
	CreateTime *time.Time `gorm:"column:create_time;autoCreateTime" json:"createTime"`                 // 创建时间
	UpdateBy   string     `gorm:"column:update_by;type:varchar(64);default:''" json:"updateBy"`        // 更新者
	UpdateTime *time.Time `gorm:"column:update_time;autoUpdateTime" json:"updateTime"`                 // 更新时间
	Remark     *string    `gorm:"column:remark;type:varchar(500)" json:"remark"`                       // 备注
}

// TableName 指定表名
func (SysDictData) TableName() string {
	return "sys_dict_data"
}
