package repository

import (
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"gorm.io/gorm"
)

// MenuFilter 菜单列表查询筛选条件，对标原项目 SysMenuMapper.selectMenuList 的动态参数
type MenuFilter struct {
	MenuName string // 菜单名称模糊搜索
	Status   string // 状态精确匹配
	Visible  string // 可见性精确匹配
}

// MenuRepo 菜单数据访问层
type MenuRepo struct {
	db *gorm.DB
}

// NewMenuRepo 创建菜单仓库
func NewMenuRepo(db *gorm.DB) *MenuRepo {
	return &MenuRepo{db: db}
}

// ListAll 查询所有菜单，按 parent_id + order_num 排序，对标原项目 selectMenuList
func (r *MenuRepo) ListAll(filter MenuFilter) ([]model.SysMenu, error) {
	var menus []model.SysMenu
	query := r.db.Model(&model.SysMenu{})
	if filter.MenuName != "" {
		query = query.Where("menu_name LIKE ?", "%"+filter.MenuName+"%")
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.Visible != "" {
		query = query.Where("visible = ?", filter.Visible)
	}
	if err := query.Order("parent_id ASC, order_num ASC").Find(&menus).Error; err != nil {
		return nil, err
	}
	return menus, nil
}

// ListByUserID 查询用户有权访问的启用菜单
func (r *MenuRepo) ListByUserID(userID int64) ([]model.SysMenu, error) {
	var menus []model.SysMenu
	query := r.db.Model(&model.SysMenu{}).
		Where("sys_menu.status = ? AND sys_menu.menu_type IN ?", "0", []string{"M", "C"})

	if userID != 1 {
		query = query.Joins("inner join sys_role_menu rm on rm.menu_id = sys_menu.menu_id").
			Joins("inner join sys_user_role ur on ur.role_id = rm.role_id").
			Joins("inner join sys_role r on r.role_id = ur.role_id").
			Where("ur.user_id = ? AND r.status = ? AND r.del_flag = ?", userID, "0", "0").
			Distinct()
	}

	if err := query.Order("parent_id ASC, order_num ASC").Find(&menus).Error; err != nil {
		return nil, err
	}
	return menus, nil
}

// GetByID 根据主键查询菜单，对标原项目 selectMenuById
func (r *MenuRepo) GetByID(menuID int64) (*model.SysMenu, error) {
	var menu model.SysMenu
	err := r.db.Where("menu_id = ?", menuID).First(&menu).Error
	if err != nil {
		return nil, err
	}
	return &menu, nil
}

// CheckMenuNameUnique 检查同级菜单名称唯一，对标原项目 checkMenuNameUnique
// excludeMenuID != 0 时排除指定菜单（编辑场景排除自己）
func (r *MenuRepo) CheckMenuNameUnique(menuName string, parentID int64, excludeMenuID int64) (*model.SysMenu, error) {
	var menu model.SysMenu
	query := r.db.Where("menu_name = ? AND parent_id = ?", menuName, parentID)
	if excludeMenuID != 0 {
		query = query.Where("menu_id != ?", excludeMenuID)
	}
	err := query.First(&menu).Error
	if err != nil {
		return nil, err
	}
	return &menu, nil
}

// HasChildByMenuID 检查菜单是否有子菜单，对标原项目 hasChildByMenuId
func (r *MenuRepo) HasChildByMenuID(menuID int64) (bool, error) {
	var count int64
	err := r.db.Model(&model.SysMenu{}).Where("parent_id = ?", menuID).Count(&count).Error
	return count > 0, err
}

// CheckMenuExistRole 检查菜单是否被角色引用，对标原项目 checkMenuExistRole
func (r *MenuRepo) CheckMenuExistRole(menuID int64) (bool, error) {
	var count int64
	err := r.db.Model(&model.SysRoleMenu{}).Where("menu_id = ?", menuID).Count(&count).Error
	return count > 0, err
}

// GetMenuListByRoleID 查询角色关联的菜单ID列表，对标原项目 selectMenuListByRoleId
func (r *MenuRepo) GetMenuListByRoleID(roleID int64) ([]int64, error) {
	var menuIDs []int64
	err := r.db.Model(&model.SysRoleMenu{}).Where("role_id = ?", roleID).Pluck("menu_id", &menuIDs).Error
	return menuIDs, err
}

// SelectMenuPermsByRoleID 查询角色关联的所有权限字符串，对标原项目 selectMenuPermsByRoleId
func (r *MenuRepo) SelectMenuPermsByRoleID(roleID int64) ([]string, error) {
	var perms []string
	err := r.db.Model(&model.SysRoleMenu{}).
		Select("distinct m.perms").
		Joins("inner join sys_menu m on sys_role_menu.menu_id = m.menu_id").
		Where("sys_role_menu.role_id = ? AND m.status = '0' AND m.perms != ''", roleID).
		Pluck("m.perms", &perms).Error
	return perms, err
}

// Insert 新增菜单记录，对标原项目 insertMenu
func (r *MenuRepo) Insert(menu *model.SysMenu) error {
	return r.db.Create(menu).Error
}

// Update 更新菜单记录，只更新传入的非零值字段，对标原项目 updateMenu
func (r *MenuRepo) Update(menu *model.SysMenu) error {
	cols := []string{"parent_id", "menu_name", "order_num", "path", "component", "query", "route_name", "is_frame", "is_cache", "menu_type", "visible", "status", "perms", "icon", "remark", "update_by", "update_time"}
	return r.db.Model(&model.SysMenu{}).Select(cols).Where("menu_id = ?", menu.MenuID).Updates(menu).Error
}

// DeleteByID 物理删除菜单，对标原项目 deleteMenuById（菜单是配置数据，不使用逻辑删除）
func (r *MenuRepo) DeleteByID(menuID int64) error {
	return r.db.Where("menu_id = ?", menuID).Delete(&model.SysMenu{}).Error
}
