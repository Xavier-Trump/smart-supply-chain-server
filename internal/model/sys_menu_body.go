package model

// CreateMenuBody 新增菜单请求体，对标原项目 SysMenuController.add()
type CreateMenuBody struct {
	ParentID  int64   `json:"parentId"`                    // 父菜单ID
	MenuName  string  `json:"menuName" binding:"required"` // 菜单名称
	OrderNum  int     `json:"orderNum"`                    // 显示顺序
	Path      string  `json:"path"`                        // 路由地址
	Component string  `json:"component"`                   // 组件路径
	Query     string  `json:"query"`                       // 路由参数
	RouteName string  `json:"routeName"`                   // 路由名称
	IsFrame   string  `json:"isFrame"`                     // 是否外链 0是 1否
	IsCache   string  `json:"isCache"`                     // 是否缓存 0缓存 1不缓存
	MenuType  string  `json:"menuType" binding:"required"` // 类型 M目录 C菜单 F按钮
	Visible   string  `json:"visible"`                     // 显示状态 0显示 1隐藏
	Status    string  `json:"status"`                      // 菜单状态 0正常 1停用
	Perms     *string `json:"perms"`                       // 权限标识
	Icon      string  `json:"icon"`                        // 菜单图标
	Remark    string  `json:"remark"`                      // 备注
}

// UpdateMenuBody 编辑菜单请求体，对标原项目 SysMenuController.edit()
type UpdateMenuBody struct {
	MenuID    int64   `json:"menuId" binding:"required"`   // 菜单ID
	ParentID  int64   `json:"parentId"`                    // 父菜单ID
	MenuName  string  `json:"menuName" binding:"required"` // 菜单名称
	OrderNum  int     `json:"orderNum"`                    // 显示顺序
	Path      string  `json:"path"`                        // 路由地址
	Component string  `json:"component"`                   // 组件路径
	Query     string  `json:"query"`                       // 路由参数
	RouteName string  `json:"routeName"`                   // 路由名称
	IsFrame   string  `json:"isFrame"`                     // 是否外链
	IsCache   string  `json:"isCache"`                     // 是否缓存
	MenuType  string  `json:"menuType" binding:"required"` // 类型
	Visible   string  `json:"visible"`                     // 显示状态
	Status    string  `json:"status"`                      // 菜单状态
	Perms     *string `json:"perms"`                       // 权限标识
	Icon      string  `json:"icon"`                        // 菜单图标
	Remark    string  `json:"remark"`                      // 备注
}
