package model

import "time"

// SysMenu 对标原项目 sys_menu 表，存储菜单权限数据
type SysMenu struct {
	MenuID     int64      `gorm:"column:menu_id;primaryKey;autoIncrement" json:"menuId"`
	MenuName   string     `gorm:"column:menu_name;type:varchar(50);not null" json:"menuName"`
	ParentID   int64      `gorm:"column:parent_id;default:0" json:"parentId"`
	OrderNum   int        `gorm:"column:order_num;default:0" json:"orderNum"`
	Path       string     `gorm:"column:path;type:varchar(200);default:''" json:"path"`
	Component  string     `gorm:"column:component;type:varchar(255)" json:"component"`
	Query      string     `gorm:"column:query;type:varchar(255)" json:"query"`
	RouteName  string     `gorm:"column:route_name;type:varchar(50);default:''" json:"routeName"`
	IsFrame    string     `gorm:"column:is_frame;type:int(1);default:'1'" json:"isFrame"`
	IsCache    string     `gorm:"column:is_cache;type:int(1);default:'0'" json:"isCache"`
	MenuType   string     `gorm:"column:menu_type;type:char(1)" json:"menuType"`
	Visible    string     `gorm:"column:visible;type:char(1);default:'0'" json:"visible"`
	Status     string     `gorm:"column:status;type:char(1);default:'0'" json:"status"`
	Perms      *string    `gorm:"column:perms;type:varchar(100)" json:"perms"`
	Icon       string     `gorm:"column:icon;type:varchar(100);default:'#'" json:"icon"`
	CreateBy   string     `gorm:"column:create_by;type:varchar(64);default:''" json:"createBy"`
	CreateTime *time.Time `gorm:"column:create_time;autoCreateTime" json:"createTime"`
	UpdateBy   string     `gorm:"column:update_by;type:varchar(64);default:''" json:"updateBy"`
	UpdateTime *time.Time `gorm:"column:update_time;autoUpdateTime" json:"updateTime"`
	Remark     string     `gorm:"column:remark;type:varchar(500);default:''" json:"remark"`

	// 以下字段不在数据库中，仅用于前端返回树形结构
	ParentName string     `gorm:"-" json:"parentName"` // 父菜单名称
	Children   []*SysMenu `gorm:"-" json:"children"`   // 子菜单列表
}

// TableName 指定表名
func (SysMenu) TableName() string {
	return "sys_menu"
}
