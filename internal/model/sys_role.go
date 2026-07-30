package model

import "time"

// SysRole 对标原项目 sys_role 表，存储角色信息
type SysRole struct {
	RoleID            int64      `gorm:"column:role_id;primaryKey;autoIncrement" json:"roleId"`
	RoleName          string     `gorm:"column:role_name;type:varchar(30);not null" json:"roleName"`
	RoleKey           string     `gorm:"column:role_key;type:varchar(100);not null" json:"roleKey"`
	RoleSort          int        `gorm:"column:role_sort;not null" json:"roleSort"`
	DataScope         string     `gorm:"column:data_scope;type:char(1);default:'1'" json:"dataScope"`
	MenuCheckStrictly bool       `gorm:"column:menu_check_strictly;type:tinyint(1);default:1" json:"menuCheckStrictly"`
	DeptCheckStrictly bool       `gorm:"column:dept_check_strictly;type:tinyint(1);default:1" json:"deptCheckStrictly"`
	Status            string     `gorm:"column:status;type:char(1);not null;default:'0'" json:"status"`
	DelFlag           string     `gorm:"column:del_flag;type:char(1);default:'0'" json:"delFlag"`
	CreateBy          string     `gorm:"column:create_by;type:varchar(64);default:''" json:"createBy"`
	CreateTime        *time.Time `gorm:"column:create_time;autoCreateTime" json:"createTime"`
	UpdateBy          string     `gorm:"column:update_by;type:varchar(64);default:''" json:"updateBy"`
	UpdateTime        *time.Time `gorm:"column:update_time;autoUpdateTime" json:"updateTime"`
	Remark            *string    `gorm:"column:remark;type:varchar(500)" json:"remark"`

	// 以下字段不在数据库中，仅用于表单提交和前端展示
	Flag    bool    `gorm:"-" json:"flag"`       // 用户是否拥有此角色
	MenuIDs []int64 `gorm:"-" json:"menuIds"`    // 角色关联的菜单ID列表
	DeptIDs []int64 `gorm:"-" json:"deptIds"`    // 角色关联的部门ID列表（数据权限）
}

// TableName 指定表名
func (SysRole) TableName() string {
	return "sys_role"
}

// IsAdmin 判断是否为超级管理员角色（role_id == 1）
func (r *SysRole) IsAdmin() bool {
	return r.RoleID == 1
}
