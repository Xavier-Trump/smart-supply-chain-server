package model

// SysUserRole 对标原项目 sys_user_role 表，用户-角色关联
type SysUserRole struct {
	UserID int64 `gorm:"column:user_id;primaryKey" json:"userId"`
	RoleID int64 `gorm:"column:role_id;primaryKey" json:"roleId"`
}

// TableName 指定表名
func (SysUserRole) TableName() string {
	return "sys_user_role"
}
