package model

// SysRoleDept 对标原项目 sys_role_dept 表，角色-部门关联（数据权限范围）
type SysRoleDept struct {
	RoleID int64 `gorm:"column:role_id;primaryKey" json:"roleId"`
	DeptID int64 `gorm:"column:dept_id;primaryKey" json:"deptId"`
}

// TableName 指定表名
func (SysRoleDept) TableName() string {
	return "sys_role_dept"
}
