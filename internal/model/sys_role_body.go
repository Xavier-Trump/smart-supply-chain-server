package model

// CreateRoleBody 新增角色请求体，对标原项目 SysRoleController.add()
type CreateRoleBody struct {
	RoleName          string  `json:"roleName" binding:"required"`          // 角色名称
	RoleKey           string  `json:"roleKey" binding:"required"`           // 角色权限字符串
	RoleSort          int     `json:"roleSort"`                             // 显示顺序
	Status            string  `json:"status"`                               // 状态 0正常 1停用
	MenuCheckStrictly bool    `json:"menuCheckStrictly"`                    // 菜单树是否关联显示
	DeptCheckStrictly bool    `json:"deptCheckStrictly"`                    // 部门树是否关联显示
	Remark            *string `json:"remark"`                               // 备注
	MenuIDs           []int64 `json:"menuIds"`                              // 角色关联的菜单ID列表（后续菜单系统完成后启用）
}

// UpdateRoleBody 编辑角色请求体，对标原项目 SysRoleController.edit()
type UpdateRoleBody struct {
	RoleID            int64   `json:"roleId" binding:"required"`            // 角色ID
	RoleName          string  `json:"roleName" binding:"required"`          // 角色名称
	RoleKey           string  `json:"roleKey" binding:"required"`           // 角色权限字符串
	RoleSort          int     `json:"roleSort"`                             // 显示顺序
	Status            string  `json:"status"`                               // 状态 0正常 1停用
	MenuCheckStrictly bool    `json:"menuCheckStrictly"`                    // 菜单树是否关联显示
	DeptCheckStrictly bool    `json:"deptCheckStrictly"`                    // 部门树是否关联显示
	Remark            *string `json:"remark"`                               // 备注
	MenuIDs           []int64 `json:"menuIds"`                              // 角色关联的菜单ID列表（后续菜单系统完成后启用）
}

// DataScopeBody 数据权限分配请求体，对标原项目 SysRoleController.dataScope()
type DataScopeBody struct {
	RoleID    int64   `json:"roleId" binding:"required"`  // 角色ID
	DataScope string  `json:"dataScope"`                  // 数据范围 1全部 2自定义 3本部门 4本部门及以下 5仅本人
	DeptIDs   []int64 `json:"deptIds"`                    // 自定义数据范围时选中的部门ID列表
}

// RoleStatusBody 角色状态修改请求体，对标原项目 SysRoleController.changeStatus()
type RoleStatusBody struct {
	RoleID int64  `json:"roleId" binding:"required"` // 角色ID
	Status string `json:"status"`                    // 角色状态 0正常 1停用
}
