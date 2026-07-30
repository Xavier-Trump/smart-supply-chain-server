package model

// SysRoleMenu 对标原项目 sys_role_menu 表，角色-菜单关联
type SysRoleMenu struct {
	RoleID int64 `gorm:"column:role_id;primaryKey" json:"roleId"`
	MenuID int64 `gorm:"column:menu_id;primaryKey" json:"menuId"`
}

// TableName 指定表名
func (SysRoleMenu) TableName() string {
	return "sys_role_menu"
}
