package service

import (
	"errors"
	"fmt"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/gin-gonic/gin"
)

// ErrMenuNameDuplicate 同级菜单名称已存在
var ErrMenuNameDuplicate = errors.New("菜单名称已存在")

// ErrMenuSelfParent 上级菜单不能选择自己
var ErrMenuSelfParent = errors.New("上级菜单不能选择自己")

// ErrMenuHasChildren 存在子菜单，不允许删除
var ErrMenuHasChildren = errors.New("存在子菜单,不允许删除")

// ErrMenuAssigned 菜单已分配角色，不允许删除
var ErrMenuAssigned = errors.New("菜单已分配,不允许删除")

// ErrMenuExternalURL 外链地址必须以http(s)://开头
var ErrMenuExternalURL = errors.New("外链地址必须以http(s)://开头")

// MenuService 菜单业务服务
type MenuService struct {
	repo *repository.MenuRepo
}

// NewMenuService 创建菜单服务
func NewMenuService(repo *repository.MenuRepo) *MenuService {
	return &MenuService{repo: repo}
}

// BuildMenuTree 将平铺的菜单列表构建为树形结构
// 对标原项目 SysMenuServiceImpl.buildMenuTree，行为完全一致
func (s *MenuService) BuildMenuTree(menus []model.SysMenu) []*model.SysMenu {
	if len(menus) == 0 {
		return nil
	}

	idSet := make(map[int64]bool, len(menus))
	for i := range menus {
		idSet[menus[i].MenuID] = true
	}

	var roots []*model.SysMenu
	menuPtrs := make([]*model.SysMenu, len(menus))
	for i := range menus {
		menuPtrs[i] = &menus[i]
		if !idSet[menus[i].ParentID] {
			roots = append(roots, menuPtrs[i])
		}
	}

	if len(roots) == 0 {
		return menuPtrs
	}

	for _, root := range roots {
		s.attachChildren(menuPtrs, root)
	}

	return roots
}

func (s *MenuService) attachChildren(all []*model.SysMenu, parent *model.SysMenu) {
	children := make([]*model.SysMenu, 0)
	for _, menu := range all {
		if menu.ParentID == parent.MenuID {
			children = append(children, menu)
		}
	}
	if len(children) == 0 {
		return
	}
	parent.Children = children
	for _, child := range children {
		s.attachChildren(all, child)
	}
}

// GetMenuTree 获取菜单树（平铺列表 → 树形结构），对标原项目 selectMenuList + buildMenuTree
func (s *MenuService) GetMenuTree(filter repository.MenuFilter) ([]*model.SysMenu, error) {
	menus, err := s.repo.ListAll(filter)
	if err != nil {
		return nil, fmt.Errorf("查询菜单列表失败: %w", err)
	}
	return s.BuildMenuTree(menus), nil
}

// GetMenuTreeByUserID 返回当前用户可见的菜单树
func (s *MenuService) GetMenuTreeByUserID(userID int64) ([]*model.SysMenu, error) {
	allowedMenus, err := s.repo.ListByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("查询用户菜单失败: %w", err)
	}

	allMenus, err := s.repo.ListAll(repository.MenuFilter{Status: "0"})
	if err != nil {
		return nil, fmt.Errorf("查询全部菜单失败: %w", err)
	}

	menuByID := make(map[int64]model.SysMenu, len(allMenus))
	for _, menu := range allMenus {
		menuByID[menu.MenuID] = menu
	}

	selected := make(map[int64]bool, len(allowedMenus))
	for _, menu := range allowedMenus {
		selected[menu.MenuID] = true
		parentID := menu.ParentID
		for parentID != 0 {
			parent, exists := menuByID[parentID]
			if !exists || selected[parent.MenuID] {
				break
			}
			selected[parent.MenuID] = true
			parentID = parent.ParentID
		}
	}

	menus := make([]model.SysMenu, 0, len(selected))
	for _, menu := range allMenus {
		if selected[menu.MenuID] && (menu.MenuType == "M" || menu.MenuType == "C") {
			menus = append(menus, menu)
		}
	}
	return s.BuildMenuTree(menus), nil
}

// GetMenuTreeSelect 获取菜单下拉树，对标原项目 buildMenuTreeSelect
func (s *MenuService) GetMenuTreeSelect(filter repository.MenuFilter) ([]*TreeSelect, error) {
	nodes, err := s.GetMenuTree(filter)
	if err != nil {
		return nil, err
	}
	return menuToTreeSelect(nodes), nil
}

// menuToTreeSelect 递归转换 SysMenu 树 → TreeSelect 树
func menuToTreeSelect(menus []*model.SysMenu) []*TreeSelect {
	result := make([]*TreeSelect, 0, len(menus))
	for _, m := range menus {
		node := &TreeSelect{
			ID:       m.MenuID,
			Label:    m.MenuName,
			Children: menuToTreeSelect(m.Children),
		}
		result = append(result, node)
	}
	return result
}

// GetMenuDetail 查询菜单详情，对标原项目 selectMenuById
func (s *MenuService) GetMenuDetail(menuID int64) (*model.SysMenu, error) {
	return s.repo.GetByID(menuID)
}

// GetMenuIDsByRoleID 查询角色关联的菜单ID列表，对标原项目 selectMenuListByRoleId
func (s *MenuService) GetMenuIDsByRoleID(roleID int64) ([]int64, error) {
	return s.repo.GetMenuListByRoleID(roleID)
}

// GetMenuPermsByRoleID 查询角色关联的所有权限字符串，对标原项目 selectMenuPermsByRoleId
func (s *MenuService) GetMenuPermsByRoleID(roleID int64) ([]string, error) {
	return s.repo.SelectMenuPermsByRoleID(roleID)
}

// RoleMenuTreeSelect 返回角色菜单树（已勾选的菜单 + 全部菜单树），对标原项目 roleMenuTreeselect
func (s *MenuService) RoleMenuTreeSelect(roleID int64) (checkedKeys []int64, menus []*TreeSelect, err error) {
	checkedKeys, err = s.repo.GetMenuListByRoleID(roleID)
	if err != nil {
		return nil, nil, fmt.Errorf("查询角色菜单关联失败: %w", err)
	}

	allMenus, err := s.GetMenuTreeSelect(repository.MenuFilter{})
	if err != nil {
		return nil, nil, fmt.Errorf("查询菜单树失败: %w", err)
	}

	return checkedKeys, allMenus, nil
}

// InsertMenu 新增菜单，对标原项目 SysMenuServiceImpl.insertMenu
func (s *MenuService) InsertMenu(c *gin.Context, body *model.CreateMenuBody) error {
	loginUser, err := getLoginUser(c)
	if err != nil {
		return err
	}

	// 校验同级菜单名称唯一
	if existing, _ := s.repo.CheckMenuNameUnique(body.MenuName, body.ParentID, 0); existing != nil {
		return ErrMenuNameDuplicate
	}

	// 外链校验：is_frame=0 时 path 必须以 http(s):// 开头，对标原项目 SysMenuController.add()
	if body.IsFrame == "0" && !isHTTPURL(body.Path) {
		return ErrMenuExternalURL
	}

	status := body.Status
	if status == "" {
		status = "0"
	}
	visible := body.Visible
	if visible == "" {
		visible = "0"
	}
	isFrame := body.IsFrame
	if isFrame == "" {
		isFrame = "1"
	}
	isCache := body.IsCache
	if isCache == "" {
		isCache = "0"
	}

	menu := model.SysMenu{
		ParentID:  body.ParentID,
		MenuName:  body.MenuName,
		OrderNum:  body.OrderNum,
		Path:      body.Path,
		Component: body.Component,
		Query:     body.Query,
		RouteName: body.RouteName,
		IsFrame:   isFrame,
		IsCache:   isCache,
		MenuType:  body.MenuType,
		Visible:   visible,
		Status:    status,
		Perms:     body.Perms,
		Icon:      body.Icon,
		CreateBy:  loginUser.UserName,
		Remark:    body.Remark,
	}

	return s.repo.Insert(&menu)
}

// UpdateMenu 编辑菜单，对标原项目 SysMenuServiceImpl.updateMenu
func (s *MenuService) UpdateMenu(c *gin.Context, body *model.UpdateMenuBody) error {
	loginUser, err := getLoginUser(c)
	if err != nil {
		return err
	}

	// 上级菜单不能选择自己，对标原项目 menu.getMenuId().equals(menu.getParentId())
	if body.MenuID == body.ParentID {
		return ErrMenuSelfParent
	}

	// 校验同级菜单名称唯一（排除自己）
	if existing, _ := s.repo.CheckMenuNameUnique(body.MenuName, body.ParentID, body.MenuID); existing != nil {
		return ErrMenuNameDuplicate
	}

	// 外链校验
	if body.IsFrame == "0" && !isHTTPURL(body.Path) {
		return ErrMenuExternalURL
	}

	menu := model.SysMenu{
		MenuID:    body.MenuID,
		ParentID:  body.ParentID,
		MenuName:  body.MenuName,
		OrderNum:  body.OrderNum,
		Path:      body.Path,
		Component: body.Component,
		Query:     body.Query,
		RouteName: body.RouteName,
		IsFrame:   body.IsFrame,
		IsCache:   body.IsCache,
		MenuType:  body.MenuType,
		Visible:   body.Visible,
		Status:    body.Status,
		Perms:     body.Perms,
		Icon:      body.Icon,
		UpdateBy:  loginUser.UserName,
		Remark:    body.Remark,
	}

	return s.repo.Update(&menu)
}

// DeleteMenu 物理删除菜单，对标原项目 SysMenuServiceImpl.deleteMenuById
func (s *MenuService) DeleteMenu(menuID int64) error {
	// 有子菜单不允许删除，对标原项目 hasChildByMenuId
	hasChild, err := s.repo.HasChildByMenuID(menuID)
	if err != nil {
		return fmt.Errorf("检查子菜单失败: %w", err)
	}
	if hasChild {
		return ErrMenuHasChildren
	}

	// 被角色引用不允许删除，对标原项目 checkMenuExistRole
	hasRole, err := s.repo.CheckMenuExistRole(menuID)
	if err != nil {
		return fmt.Errorf("检查菜单角色关联失败: %w", err)
	}
	if hasRole {
		return ErrMenuAssigned
	}

	return s.repo.DeleteByID(menuID)
}

// isHTTPURL 判断字符串是否以 http:// 或 https:// 开头
func isHTTPURL(s string) bool {
	return len(s) >= 7 && (s[:7] == "http://" || (len(s) >= 8 && s[:8] == "https://"))
}
