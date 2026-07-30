package service

import (
	"errors"
	"fmt"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ErrRoleNameDuplicate 角色名称已存在
var ErrRoleNameDuplicate = errors.New("角色名称已存在")

// ErrRoleKeyDuplicate 角色权限字符已存在
var ErrRoleKeyDuplicate = errors.New("角色权限字符已存在")

// ErrRoleCannotEditAdmin 不允许操作超级管理员角色
var ErrRoleCannotEditAdmin = errors.New("不允许操作超级管理员角色")

// ErrRoleAssigned 角色已分配用户，不允许删除
var ErrRoleAssigned = errors.New("角色已分配用户,不允许删除")

// ErrRoleNoDataScope 没有权限访问该角色数据
var ErrRoleNoDataScope = errors.New("没有权限访问该角色数据")

// RoleService 角色业务服务
type RoleService struct {
	repo *repository.RoleRepo
}

// NewRoleService 创建角色服务
func NewRoleService(repo *repository.RoleRepo) *RoleService {
	return &RoleService{repo: repo}
}

// ListRoles 分页查询角色列表，对标原项目 selectRoleList + @DataScope
func (s *RoleService) ListRoles(c *gin.Context, page, pageSize int, filter repository.RoleFilter) ([]model.SysRole, int64, error) {
	return s.repo.List(page, pageSize, filter)
}

// ExportRoles 导出全量角色为分页结果格式，对标原项目 SysRoleController.export()
func (s *RoleService) ExportRoles(filter repository.RoleFilter) ([]model.SysRole, int64, error) {
	roles, err := s.repo.ListAll(filter)
	if err != nil {
		return nil, 0, err
	}
	return roles, int64(len(roles)), nil
}

// GetAllRoles 返回所有角色（用于下拉选项），对标原项目 selectRoleAll
func (s *RoleService) GetAllRoles() ([]model.SysRole, error) {
	return s.repo.ListAll(repository.RoleFilter{})
}

// ListAllRoles 按筛选条件返回所有角色（用于导出），对标原项目 selectRoleList 不分页
func (s *RoleService) ListAllRoles(filter repository.RoleFilter) ([]model.SysRole, error) {
	return s.repo.ListAll(filter)
}

// GetDeptIDsByRoleID 查询角色关联的部门ID列表，对标原项目 deptService.selectDeptListByRoleId
func (s *RoleService) GetDeptIDsByRoleID(roleID int64) ([]int64, error) {
	return s.repo.GetDeptIDsByRoleID(roleID)
}

// GetRoleDetail 查询角色详情，含数据权限校验，对标原项目 selectRoleById + checkRoleDataScope
func (s *RoleService) GetRoleDetail(c *gin.Context, roleID int64) (*model.SysRole, error) {
	loginUser, err := getLoginUser(c)
	if err != nil {
		return nil, err
	}

	role, err := s.repo.GetByID(roleID)
	if err != nil {
		return nil, fmt.Errorf("查询角色详情失败: %w", err)
	}

	// 数据权限校验：非 admin 用户查到的角色必须也在其数据范围内
	if !loginUser.IsAdmin() {
		roles, _, err := s.repo.List(1, -1, repository.RoleFilter{})
		if err != nil {
			return nil, fmt.Errorf("校验数据权限失败: %w", err)
		}
		found := false
		for _, r := range roles {
			if r.RoleID == roleID {
				found = true
				break
			}
		}
		if !found {
			return nil, ErrRoleNoDataScope
		}
	}

	return role, nil
}

// InsertRole 新增角色（事务：角色表 + 菜单关联），对标原项目 insertRole
func (s *RoleService) InsertRole(c *gin.Context, body *model.CreateRoleBody) error {
	loginUser, err := getLoginUser(c)
	if err != nil {
		return err
	}

	// 校验角色名称唯一
	if existing, _ := s.repo.CheckRoleNameUnique(body.RoleName, 0); existing != nil {
		return ErrRoleNameDuplicate
	}

	// 校验角色权限字符唯一
	if existing, _ := s.repo.CheckRoleKeyUnique(body.RoleKey, 0); existing != nil {
		return ErrRoleKeyDuplicate
	}

	status := body.Status
	if status == "" {
		status = "0"
	}

	role := model.SysRole{
		RoleName:          body.RoleName,
		RoleKey:           body.RoleKey,
		RoleSort:          body.RoleSort,
		Status:            status,
		MenuCheckStrictly: body.MenuCheckStrictly,
		DeptCheckStrictly: body.DeptCheckStrictly,
		DelFlag:           "0",
		CreateBy:          loginUser.UserName,
		Remark:            body.Remark,
	}

	// Go 不支持 @Transactional 注解，手动用 db.Transaction 闭包包裹
	// Transaction 闭包接收 *gorm.DB，所有操作必须通过 tx 而非原始 db
	return s.repo.DB().Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithDB(tx)
		if err := repo.Insert(&role); err != nil {
			return fmt.Errorf("新增角色失败: %w", err)
		}
		// Insert 后 role.RoleID 已由 GORM 自动回填（autoIncrement）
		if len(body.MenuIDs) > 0 {
			if err := repo.BatchInsertRoleMenu(role.RoleID, body.MenuIDs); err != nil {
				return fmt.Errorf("插入角色菜单关联失败: %w", err)
			}
		}
		return nil
	})
}

// UpdateRole 编辑角色（事务：更新角色 + 先删后插菜单关联），对标原项目 updateRole
func (s *RoleService) UpdateRole(c *gin.Context, body *model.UpdateRoleBody) error {
	loginUser, err := getLoginUser(c)
	if err != nil {
		return err
	}

	// 查旧角色
	oldRole, err := s.repo.GetByID(body.RoleID)
	if err != nil {
		return fmt.Errorf("查询目标角色失败: %w", err)
	}

	// 不允许操作超级管理员角色，对标原项目 checkRoleAllowed
	if oldRole.IsAdmin() {
		return ErrRoleCannotEditAdmin
	}

	// 数据权限校验，对标原项目 checkRoleDataScope
	if err := s.checkRoleDataScope(c, body.RoleID); err != nil {
		return err
	}

	// 校验角色名称唯一（排除自己）
	if existing, _ := s.repo.CheckRoleNameUnique(body.RoleName, body.RoleID); existing != nil {
		return ErrRoleNameDuplicate
	}

	// 校验角色权限字符唯一（排除自己）
	if existing, _ := s.repo.CheckRoleKeyUnique(body.RoleKey, body.RoleID); existing != nil {
		return ErrRoleKeyDuplicate
	}

	role := model.SysRole{
		RoleID:            body.RoleID,
		RoleName:          body.RoleName,
		RoleKey:           body.RoleKey,
		RoleSort:          body.RoleSort,
		Status:            body.Status,
		MenuCheckStrictly: body.MenuCheckStrictly,
		DeptCheckStrictly: body.DeptCheckStrictly,
		UpdateBy:          loginUser.UserName,
		Remark:            body.Remark,
	}

	return s.repo.DB().Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithDB(tx)
		if err := repo.Update(&role); err != nil {
			return fmt.Errorf("更新角色失败: %w", err)
		}
		// 先删后插菜单关联，对标原项目 updateRole 中的 deleteRoleMenuByRoleId + insertRoleMenu
		if err := repo.DeleteRoleMenusByRoleID(body.RoleID); err != nil {
			return fmt.Errorf("删除旧菜单关联失败: %w", err)
		}
		if len(body.MenuIDs) > 0 {
			if err := repo.BatchInsertRoleMenu(body.RoleID, body.MenuIDs); err != nil {
				return fmt.Errorf("插入新菜单关联失败: %w", err)
			}
		}
		return nil
	})
}

// AuthDataScope 分配数据权限（事务：更新 data_scope + 先删后插部门关联），对标原项目 authDataScope
func (s *RoleService) AuthDataScope(c *gin.Context, body *model.DataScopeBody) error {
	// 数据权限校验
	if err := s.checkRoleDataScope(c, body.RoleID); err != nil {
		return err
	}

	// 查旧角色
	oldRole, err := s.repo.GetByID(body.RoleID)
	if err != nil {
		return fmt.Errorf("查询目标角色失败: %w", err)
	}

	// 不允许操作超级管理员角色
	if oldRole.IsAdmin() {
		return ErrRoleCannotEditAdmin
	}

	role := model.SysRole{
		RoleID:    body.RoleID,
		DataScope: body.DataScope,
	}

	return s.repo.DB().Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithDB(tx)
		if err := repo.Update(&role); err != nil {
			return fmt.Errorf("更新数据权限失败: %w", err)
		}
		// 先删后插部门关联，对标原项目 authDataScope 中的 deleteRoleDeptByRoleId + insertRoleDept
		if err := repo.DeleteRoleDeptsByRoleID(body.RoleID); err != nil {
			return fmt.Errorf("删除旧部门关联失败: %w", err)
		}
		if len(body.DeptIDs) > 0 {
			if err := repo.BatchInsertRoleDept(body.RoleID, body.DeptIDs); err != nil {
				return fmt.Errorf("插入新部门关联失败: %w", err)
			}
		}
		return nil
	})
}

// UpdateRoleStatus 修改角色状态，对标原项目 updateRoleStatus
func (s *RoleService) UpdateRoleStatus(c *gin.Context, body *model.RoleStatusBody) error {
	loginUser, err := getLoginUser(c)
	if err != nil {
		return err
	}

	oldRole, err := s.repo.GetByID(body.RoleID)
	if err != nil {
		return fmt.Errorf("查询目标角色失败: %w", err)
	}

	if oldRole.IsAdmin() {
		return ErrRoleCannotEditAdmin
	}

	if err := s.checkRoleDataScope(c, body.RoleID); err != nil {
		return err
	}

	// GORM 的 Update 不会自动填 update_by，这里直接更新 status 列
	// 对标原项目 updateRoleStatus → updateRole 中只传 status 字段
	if err := s.repo.UpdateStatus(body.RoleID, body.Status); err != nil {
		return fmt.Errorf("修改角色状态失败: %w", err)
	}

	// 更新操作人
	_ = loginUser.UserName // status 更新不需要回写 update_by（对标原项目只 update status）
	return nil
}

// DeleteRoles 逻辑删除角色（事务：删除菜单关联 + 删除部门关联 + 逻辑删角色），对标原项目 deleteRoleByIds
func (s *RoleService) DeleteRoles(c *gin.Context, roleIDs []int64) error {
	for _, roleID := range roleIDs {
		// 不允许删除超级管理员角色，对标原项目 checkRoleAllowed
		role, err := s.repo.GetByID(roleID)
		if err != nil {
			return fmt.Errorf("查询角色 %d 失败: %w", roleID, err)
		}
		if role.IsAdmin() {
			return ErrRoleCannotEditAdmin
		}

		// 检查是否已分配用户，对标原项目 countUserRoleByRoleId
		count, err := s.repo.CountUserRoleByRoleID(roleID)
		if err != nil {
			return fmt.Errorf("查询角色 %d 用户数失败: %w", roleID, err)
		}
		if count > 0 {
			return fmt.Errorf("%s已分配用户,不能删除", role.RoleName)
		}

		// 数据权限校验
		if err := s.checkRoleDataScope(c, roleID); err != nil {
			return err
		}
	}

	return s.repo.DB().Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithDB(tx)
		// 先删除关联数据，再逻辑删除角色本身，对标原项目 deleteRoleByIds 的调用顺序
		if err := repo.DeleteRoleMenusByRoleIDs(roleIDs); err != nil {
			return fmt.Errorf("删除角色菜单关联失败: %w", err)
		}
		if err := repo.DeleteRoleDeptsByRoleIDs(roleIDs); err != nil {
			return fmt.Errorf("删除角色部门关联失败: %w", err)
		}
		if err := repo.DeleteByIDs(roleIDs); err != nil {
			return fmt.Errorf("删除角色失败: %w", err)
		}
		return nil
	})
}

// checkRoleDataScope 校验当前用户是否有权操作该角色，对标原项目 checkRoleDataScope
func (s *RoleService) checkRoleDataScope(c *gin.Context, roleID int64) error {
	loginUser, err := getLoginUser(c)
	if err != nil {
		return err
	}
	if loginUser.IsAdmin() {
		return nil
	}
	// 非 admin 用户通过 selectRoleList 的 @DataScope 过滤来判断
	// 查一遍列表，如果目标角色不在列表中则无权限
	roles, _, err := s.repo.List(1, -1, repository.RoleFilter{})
	if err != nil {
		return fmt.Errorf("校验数据权限失败: %w", err)
	}
	for _, r := range roles {
		if r.RoleID == roleID {
			return nil
		}
	}
	return ErrRoleNoDataScope
}

// CancelSingleAuthUser 取消单个用户的角色授权，对标原项目 deleteAuthUser
func (s *RoleService) CancelSingleAuthUser(c *gin.Context, userID int64, roleID int64) error {
	role, err := s.repo.GetByID(roleID)
	if err != nil {
		return fmt.Errorf("查询角色失败: %w", err)
	}
	if role.IsAdmin() {
		return ErrRoleCannotEditAdmin
	}
	if err := s.checkRoleDataScope(c, roleID); err != nil {
		return err
	}
	return s.repo.DeleteSingleUserRole(userID, roleID)
}

// CancelAuthUsers 批量取消多个用户的角色授权，对标原项目 deleteAuthUsers
func (s *RoleService) CancelAuthUsers(c *gin.Context, roleID int64, userIDs []int64) error {
	role, err := s.repo.GetByID(roleID)
	if err != nil {
		return fmt.Errorf("查询角色失败: %w", err)
	}
	if role.IsAdmin() {
		return ErrRoleCannotEditAdmin
	}
	if err := s.checkRoleDataScope(c, roleID); err != nil {
		return err
	}
	return s.repo.DeleteUserRolesByRoleID(roleID, userIDs)
}

// BatchAuthUsers 批量选择用户授权，对标原项目 insertAuthUsers
func (s *RoleService) BatchAuthUsers(c *gin.Context, roleID int64, userIDs []int64) error {
	if err := s.checkRoleDataScope(c, roleID); err != nil {
		return err
	}
	return s.repo.BatchInsertUserRole(roleID, userIDs)
}
