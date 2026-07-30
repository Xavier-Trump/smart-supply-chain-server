package repository

import (
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"gorm.io/gorm"
)

// RoleFilter 角色列表查询筛选条件，对标原项目 SysRoleMapper.selectRoleList 的动态参数
type RoleFilter struct {
	RoleName  string // 角色名称模糊搜索
	RoleKey   string // 角色权限字符串模糊搜索
	Status    string // 状态精确匹配
	BeginTime string // 创建时间范围-起始（yyyy-MM-dd）
	EndTime   string // 创建时间范围-结束（yyyy-MM-dd）
}

// RoleRepo 角色数据访问层
type RoleRepo struct {
	db *gorm.DB
}

// NewRoleRepo 创建角色仓库
func NewRoleRepo(db *gorm.DB) *RoleRepo {
	return &RoleRepo{db: db}
}

// DB 暴露底层 gorm.DB 实例，供 Service 层执行事务
func (r *RoleRepo) DB() *gorm.DB {
	return r.db
}

// WithDB 返回一个使用指定 db（通常是事务 tx）的 RoleRepo 副本
// 对标 Spring 的 @Transactional 自动切换数据源——Go 需要手动传入事务
func (r *RoleRepo) WithDB(db interface{}) *RoleRepo {
	tx, ok := db.(*gorm.DB)
	if !ok {
		return r
	}
	return &RoleRepo{db: tx}
}

// List 分页查询角色列表，对标原项目 selectRoleList
func (r *RoleRepo) List(page, pageSize int, filter RoleFilter) ([]model.SysRole, int64, error) {
	var roles []model.SysRole
	var total int64

	query := r.db.Model(&model.SysRole{}).Where("del_flag = ?", "0")

	if filter.RoleName != "" {
		query = query.Where("role_name LIKE ?", "%"+filter.RoleName+"%")
	}
	if filter.RoleKey != "" {
		query = query.Where("role_key LIKE ?", "%"+filter.RoleKey+"%")
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.BeginTime != "" {
		query = query.Where("create_time >= ?", filter.BeginTime)
	}
	if filter.EndTime != "" {
		query = query.Where("create_time <= ?", filter.EndTime)
	}

	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("role_sort ASC").Find(&roles).Error; err != nil {
		return nil, 0, err
	}

	return roles, total, nil
}

// ListAll 查询所有未删除的角色，对标原项目 selectRoleAll
func (r *RoleRepo) ListAll(filter RoleFilter) ([]model.SysRole, error) {
	var roles []model.SysRole
	query := r.db.Model(&model.SysRole{}).Where("del_flag = ?", "0")

	if filter.RoleName != "" {
		query = query.Where("role_name LIKE ?", "%"+filter.RoleName+"%")
	}
	if filter.RoleKey != "" {
		query = query.Where("role_key LIKE ?", "%"+filter.RoleKey+"%")
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}

	if err := query.Order("role_sort ASC").Find(&roles).Error; err != nil {
		return nil, err
	}
	return roles, nil
}

// GetByID 根据主键查询角色，对标原项目 selectRoleById
func (r *RoleRepo) GetByID(roleID int64) (*model.SysRole, error) {
	var role model.SysRole
	err := r.db.Where("role_id = ? AND del_flag = ?", roleID, "0").First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

// CheckRoleNameUnique 检查角色名称是否唯一，对标原项目 checkRoleNameUnique
// excludeRoleID != 0 时排除指定角色（编辑场景排除自己）
func (r *RoleRepo) CheckRoleNameUnique(roleName string, excludeRoleID int64) (*model.SysRole, error) {
	var role model.SysRole
	query := r.db.Where("role_name = ? AND del_flag = ?", roleName, "0")
	if excludeRoleID != 0 {
		query = query.Where("role_id != ?", excludeRoleID)
	}
	err := query.First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

// CheckRoleKeyUnique 检查角色权限字符串是否唯一，对标原项目 checkRoleKeyUnique
func (r *RoleRepo) CheckRoleKeyUnique(roleKey string, excludeRoleID int64) (*model.SysRole, error) {
	var role model.SysRole
	query := r.db.Where("role_key = ? AND del_flag = ?", roleKey, "0")
	if excludeRoleID != 0 {
		query = query.Where("role_id != ?", excludeRoleID)
	}
	err := query.First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

// Insert 新增角色记录，对标原项目 insertRole（useGeneratedKeys 由 GORM 自动处理）
func (r *RoleRepo) Insert(role *model.SysRole) error {
	return r.db.Create(role).Error
}

// Update 更新角色记录，只更新传入的非零值字段，对标原项目 updateRole
func (r *RoleRepo) Update(role *model.SysRole) error {
	cols := []string{"role_name", "role_key", "role_sort", "status", "menu_check_strictly", "dept_check_strictly", "remark", "update_by", "update_time"}
	if role.DataScope != "" {
		cols = append(cols, "data_scope")
	}
	return r.db.Model(&model.SysRole{}).Select(cols).Where("role_id = ?", role.RoleID).Updates(role).Error
}

// DeleteByIDs 逻辑删除角色，将 del_flag 置为 '2'，对标原项目 deleteRoleByIds
func (r *RoleRepo) DeleteByIDs(roleIDs []int64) error {
	return r.db.Model(&model.SysRole{}).Where("role_id IN ?", roleIDs).Update("del_flag", "2").Error
}

// UpdateStatus 修改角色状态，对标原项目 updateRoleStatus -> updateRole
func (r *RoleRepo) UpdateStatus(roleID int64, status string) error {
	return r.db.Model(&model.SysRole{}).Where("role_id = ?", roleID).Update("status", status).Error
}

// CountUserRoleByRoleID 查询角色下已分配的用户数量，对标原项目 countUserRoleByRoleId
func (r *RoleRepo) CountUserRoleByRoleID(roleID int64) (int64, error) {
	var count int64
	err := r.db.Model(&model.SysUserRole{}).Where("role_id = ?", roleID).Count(&count).Error
	return count, err
}

// === 以下方法对标原项目 SysRoleMenuMapper ===

// DeleteRoleMenusByRoleID 通过角色ID删除所有菜单关联，对标原项目 deleteRoleMenuByRoleId
func (r *RoleRepo) DeleteRoleMenusByRoleID(roleID int64) error {
	return r.db.Where("role_id = ?", roleID).Delete(&model.SysRoleMenu{}).Error
}

// DeleteRoleMenusByRoleIDs 批量删除多个角色的菜单关联，对标原项目 deleteRoleMenu
func (r *RoleRepo) DeleteRoleMenusByRoleIDs(roleIDs []int64) error {
	return r.db.Where("role_id IN ?", roleIDs).Delete(&model.SysRoleMenu{}).Error
}

// BatchInsertRoleMenu 批量新增角色菜单关联，对标原项目 batchRoleMenu
func (r *RoleRepo) BatchInsertRoleMenu(roleID int64, menuIDs []int64) error {
	if len(menuIDs) == 0 {
		return nil
	}
	var list []model.SysRoleMenu
	for _, menuID := range menuIDs {
		list = append(list, model.SysRoleMenu{RoleID: roleID, MenuID: menuID})
	}
	return r.db.Create(&list).Error
}

// === 以下方法对标原项目 SysRoleDeptMapper ===

// DeleteRoleDeptsByRoleID 通过角色ID删除所有部门关联，对标原项目 deleteRoleDeptByRoleId
func (r *RoleRepo) DeleteRoleDeptsByRoleID(roleID int64) error {
	return r.db.Where("role_id = ?", roleID).Delete(&model.SysRoleDept{}).Error
}

// DeleteRoleDeptsByRoleIDs 批量删除多个角色的部门关联，对标原项目 deleteRoleDept
func (r *RoleRepo) DeleteRoleDeptsByRoleIDs(roleIDs []int64) error {
	return r.db.Where("role_id IN ?", roleIDs).Delete(&model.SysRoleDept{}).Error
}

// GetDeptIDsByRoleID 查询角色关联的所有部门ID，对标原项目 deptService.selectDeptListByRoleId
func (r *RoleRepo) GetDeptIDsByRoleID(roleID int64) ([]int64, error) {
	var deptIDs []int64
	err := r.db.Model(&model.SysRoleDept{}).Where("role_id = ?", roleID).Pluck("dept_id", &deptIDs).Error
	return deptIDs, err
}

// BatchInsertRoleDept 批量新增角色部门关联，对标原项目 batchRoleDept
func (r *RoleRepo) BatchInsertRoleDept(roleID int64, deptIDs []int64) error {
	if len(deptIDs) == 0 {
		return nil
	}
	var list []model.SysRoleDept
	for _, deptID := range deptIDs {
		list = append(list, model.SysRoleDept{RoleID: roleID, DeptID: deptID})
	}
	return r.db.Create(&list).Error
}

// === 以下方法对标原项目 SysUserRoleMapper（授权用户管理） ===

// BatchInsertUserRole 批量新增用户角色关联，对标原项目 batchUserRole
func (r *RoleRepo) BatchInsertUserRole(roleID int64, userIDs []int64) error {
	if len(userIDs) == 0 {
		return nil
	}
	var list []model.SysUserRole
	for _, userID := range userIDs {
		list = append(list, model.SysUserRole{UserID: userID, RoleID: roleID})
	}
	return r.db.Create(&list).Error
}

// DeleteUserRolesByRoleID 批量删除用户角色关联，对标原项目 deleteUserRoleInfos
func (r *RoleRepo) DeleteUserRolesByRoleID(roleID int64, userIDs []int64) error {
	return r.db.Where("role_id = ? AND user_id IN ?", roleID, userIDs).Delete(&model.SysUserRole{}).Error
}

// DeleteSingleUserRole 删除单个用户角色关联，对标原项目 deleteUserRoleInfo
func (r *RoleRepo) DeleteSingleUserRole(userID int64, roleID int64) error {
	return r.db.Where("user_id = ? AND role_id = ?", userID, roleID).Delete(&model.SysUserRole{}).Error
}

// GetRoleIDsByUserID 查询用户拥有的所有角色ID，对标原项目 selectRoleListByUserId
func (r *RoleRepo) GetRoleIDsByUserID(userID int64) ([]int64, error) {
	var roleIDs []int64
	err := r.db.Model(&model.SysUserRole{}).Where("user_id = ?", userID).Pluck("role_id", &roleIDs).Error
	return roleIDs, err
}
