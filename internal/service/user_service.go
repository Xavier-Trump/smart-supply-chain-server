// service 包定义用户业务逻辑，封装权限校验、数据范围过滤
package service

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/excel"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// ErrNoPermission 无权限访问的错误哨兵，Handler 层通过 errors.Is 判断
var ErrNoPermission = errors.New("没有权限访问该用户数据")

// ErrUserNameDuplicate 用户名重复的业务错误哨兵
var ErrUserNameDuplicate = errors.New("登录账号已存在")

// ErrPhoneDuplicate 手机号重复的业务错误哨兵
var ErrPhoneDuplicate = errors.New("手机号码已存在")

// ErrEmailDuplicate 邮箱重复的业务错误哨兵
var ErrEmailDuplicate = errors.New("邮箱账号已存在")

// ErrCannotEditAdmin 不允许操作超级管理员用户的错误哨兵
var ErrCannotEditAdmin = errors.New("不允许操作超级管理员用户")

// ErrCannotDeleteSelf 不允许删除自己的错误哨兵，对标原项目 ArrayUtils.contains(userIds, getUserId())
var ErrCannotDeleteSelf = errors.New("当前用户不能删除")

// UserRepoInterface 定义 UserService 和 LoginService 所需的 Repo 方法，便于测试 mock
type UserRepoInterface interface {
	GetByUserName(userName string) (*model.SysUser, error)
	GetByID(userID int64) (*model.SysUser, error)
	List(page, pageSize int, filter repository.UserFilter) ([]model.SysUser, int64, error)
	ListAll(filter repository.UserFilter) ([]model.SysUser, error)
	CheckUserNameUnique(userName string, excludeUserID int64) (*model.SysUser, error)
	CheckPhoneUnique(phonenumber string, excludeUserID int64) (*model.SysUser, error)
	CheckEmailUnique(email string, excludeUserID int64) (*model.SysUser, error)
	Insert(user *model.SysUser) error
	Update(user *model.SysUser) error
	DeleteByIDs(userIDs []int64) error
	ResetPassword(userID int64, newPassword string) error
	UpdateStatus(userID int64, status string) error
	ListAllocatedByRole(roleID int64, filter repository.UserFilter) ([]model.SysUser, int64, error)
	ListUnallocatedByRole(roleID int64, filter repository.UserFilter) ([]model.SysUser, int64, error)
}

// UserService 用户业务服务
type UserService struct {
	repo UserRepoInterface
}

// NewUserService 创建用户服务
func NewUserService(repo UserRepoInterface) *UserService {
	return &UserService{repo: repo}
}

// getLoginUser 从 Gin Context 中提取当前登录用户
func getLoginUser(c *gin.Context) (*model.LoginUser, error) {
	val, exists := c.Get("loginUser")
	if !exists {
		return nil, fmt.Errorf("未登录")
	}
	loginUser, ok := val.(*model.LoginUser)
	if !ok {
		return nil, fmt.Errorf("会话信息异常")
	}
	return loginUser, nil
}

// ListUsers 分页查询用户列表，自动注入数据权限过滤
// 对标原项目 SysUserServiceImpl.selectUserList + @DataScope AOP
func (s *UserService) ListUsers(c *gin.Context, page, pageSize int, filter repository.UserFilter) (*response.PageResult, error) {
	loginUser, err := getLoginUser(c)
	if err != nil {
		return nil, err
	}

	// 数据范围过滤：非 admin 用户根据角色 data_scope 决定能看哪些数据
	// 对标原项目 DataScopeAspect.dataScopeFilter
	if !loginUser.IsAdmin() {
		filter = applyUserDataScope(loginUser, filter)
	}

	users, total, err := s.repo.List(page, pageSize, filter)
	if err != nil {
		return nil, fmt.Errorf("查询用户列表失败: %w", err)
	}

	return response.Page(total, users), nil
}

// GetUserDetail 查询单个用户详情，对标原项目 selectUserById + checkUserDataScope
func (s *UserService) GetUserDetail(c *gin.Context, userID int64) (*model.SysUser, error) {
	// 获取当前登录用户
	loginUser, err := getLoginUser(c)
	if err != nil {
		return nil, err
	}

	// 查一次库拿到目标用户
	user, err := s.repo.GetByID(userID)
	if err != nil {
		return nil, fmt.Errorf("查询用户详情失败: %w", err)
	}

	// 数据权限校验：非 admin 用户只能查本部门的用户
	// 对标原项目 checkUserDataScope
	if !loginUser.IsAdmin() {
		if user.DeptID == nil || loginUser.DeptID == nil || *user.DeptID != *loginUser.DeptID {
			return nil, ErrNoPermission
		}
	}

	return user, nil
}

// InsertUser 新增用户，对标原项目 SysUserServiceImpl.insertUser
// 校验用户名、手机号、邮箱唯一性，加密密码后插入数据库
func (s *UserService) InsertUser(c *gin.Context, body *model.CreateUserBody) error {
	// 获取当前登录用户
	loginUser, err := getLoginUser(c)
	if err != nil {
		return err
	}

	// 校验用户名唯一性（新增场景 excludeUserID=0，不排除任何人）
	if existingUser, err := s.repo.CheckUserNameUnique(body.UserName, 0); err == nil && existingUser != nil {
		return ErrUserNameDuplicate
	}

	// 校验手机号唯一性
	if body.Phonenumber != "" {
		if existingUser, err := s.repo.CheckPhoneUnique(body.Phonenumber, 0); err == nil && existingUser != nil {
			return ErrPhoneDuplicate
		}
	}

	// 校验邮箱唯一性
	if body.Email != "" {
		if existingUser, err := s.repo.CheckEmailUnique(body.Email, 0); err == nil && existingUser != nil {
			return ErrEmailDuplicate
		}
	}

	// 加密密码
	encryptedPassword, err := bcrypt.GenerateFromPassword([]byte(body.Password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("密码加密失败: %w", err)
	}

	// 构造 SysUser 实体
	status := body.Status
	if status == "" {
		status = "0"
	}
	user := model.SysUser{
		UserName:    body.UserName,
		NickName:    body.NickName,
		Password:    string(encryptedPassword),
		DeptID:      body.DeptID,
		Email:       body.Email,
		Phonenumber: body.Phonenumber,
		Sex:         body.Sex,
		Status:      status,
		DelFlag:     "0",
		CreateBy:    loginUser.UserName,
		Remark:      body.Remark,
	}

	// 插入数据库
	if err := s.repo.Insert(&user); err != nil {
		return fmt.Errorf("新增用户失败: %w", err)
	}

	return nil
}

// UpdateUser 编辑用户，对标原项目 SysUserServiceImpl.updateUser
// 校验管理员不可编辑、数据权限、唯一性后更新数据库
func (s *UserService) UpdateUser(c *gin.Context, body *model.UpdateUserBody) error {
	// 获取当前登录用户
	loginUser, err := getLoginUser(c)
	if err != nil {
		return err
	}

	// 查目标用户
	targetUser, err := s.repo.GetByID(body.UserID)
	if err != nil {
		return fmt.Errorf("查询目标用户失败: %w", err)
	}

	// 不允许操作超级管理员用户，对标原项目 checkUserAllowed
	if targetUser.IsAdmin() {
		return ErrCannotEditAdmin
	}

	// 数据权限校验：非 admin 用户只能编辑本部门的用户，对标原项目 checkUserDataScope
	if !loginUser.IsAdmin() {
		if targetUser.DeptID == nil || loginUser.DeptID == nil || *targetUser.DeptID != *loginUser.DeptID {
			return ErrNoPermission
		}
	}

	// 校验用户名唯一性（SQL 层已排除自己），对标原项目 checkUserNameUnique
	if existingUser, err := s.repo.CheckUserNameUnique(body.UserName, body.UserID); err == nil && existingUser != nil {
		return ErrUserNameDuplicate
	}

	// 校验手机号唯一性（SQL 层已排除自己），对标原项目 checkPhoneUnique
	if body.Phonenumber != "" {
		if existingUser, err := s.repo.CheckPhoneUnique(body.Phonenumber, body.UserID); err == nil && existingUser != nil {
			return ErrPhoneDuplicate
		}
	}

	// 校验邮箱唯一性（SQL 层已排除自己），对标原项目 checkEmailUnique
	if body.Email != "" {
		if existingUser, err := s.repo.CheckEmailUnique(body.Email, body.UserID); err == nil && existingUser != nil {
			return ErrEmailDuplicate
		}
	}

	// 加密密码（如果提供的话）
	encryptedPassword := ""
	if body.Password != "" {
		enc, err := bcrypt.GenerateFromPassword([]byte(body.Password), bcrypt.DefaultCost)
		if err != nil {
			return fmt.Errorf("密码加密失败: %w", err)
		}
		encryptedPassword = string(enc)
	}

	// 构造 SysUser 实体
	user := model.SysUser{
		UserID:      body.UserID,
		NickName:    body.NickName,
		Password:    encryptedPassword,
		DeptID:      body.DeptID,
		Email:       body.Email,
		Phonenumber: body.Phonenumber,
		Sex:         body.Sex,
		Status:      body.Status,
		UpdateBy:    loginUser.UserName,
		Remark:      body.Remark,
	}

	// 更新数据库
	if err := s.repo.Update(&user); err != nil {
		return fmt.Errorf("编辑用户失败: %w", err)
	}

	return nil
}

// DeleteUsers 逻辑删除用户，对标原项目 SysUserServiceImpl.deleteUserByIds
// 依次检查：不能删除自己、不能删除超级管理员、非管理员需要部门数据权限
func (s *UserService) DeleteUsers(c *gin.Context, userIDs []int64) error {
	// 获取当前登录用户
	loginUser, err := getLoginUser(c)
	if err != nil {
		return err
	}

	// 遍历检查每个待删除用户
	for _, userID := range userIDs {
		// 不能删除自己，对标原项目 ArrayUtils.contains(userIds, getUserId())
		if userID == loginUser.UserID {
			return ErrCannotDeleteSelf
		}

		// 查目标用户
		targetUser, err := s.repo.GetByID(userID)
		if err != nil {
			// 用户不存在则跳过，对标原项目继续循环
			continue
		}

		// 不允许操作超级管理员用户，对标原项目 checkUserAllowed
		if targetUser.IsAdmin() {
			return ErrCannotEditAdmin
		}

		// 数据权限校验：非 admin 用户只能删除本部门的用户，对标原项目 checkUserDataScope
		if !loginUser.IsAdmin() {
			if targetUser.DeptID == nil || loginUser.DeptID == nil || *targetUser.DeptID != *loginUser.DeptID {
				return ErrNoPermission
			}
		}
	}

	// 执行逻辑删除
	if err := s.repo.DeleteByIDs(userIDs); err != nil {
		return fmt.Errorf("删除用户失败: %w", err)
	}

	return nil
}

// ResetUserPassword 重置用户密码，对标原项目 SysUserServiceImpl.resetPwd
func (s *UserService) ResetUserPassword(c *gin.Context, userID int64, newPassword string) error {
	// 获取当前登录用户
	loginUser, err := getLoginUser(c)
	if err != nil {
		return err
	}

	// 查目标用户
	targetUser, err := s.repo.GetByID(userID)
	if err != nil {
		return fmt.Errorf("查询目标用户失败: %w", err)
	}

	// 不允许操作超级管理员用户，对标原项目 checkUserAllowed
	if targetUser.IsAdmin() {
		return ErrCannotEditAdmin
	}

	// 数据权限校验：非 admin 用户只能重置本部门用户的密码，对标原项目 checkUserDataScope
	if !loginUser.IsAdmin() {
		if targetUser.DeptID == nil || loginUser.DeptID == nil || *targetUser.DeptID != *loginUser.DeptID {
			return ErrNoPermission
		}
	}

	// bcrypt 加密新密码
	encryptedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("密码加密失败: %w", err)
	}

	// 设置操作人
	targetUser.UpdateBy = loginUser.UserName

	// 更新密码
	if err := s.repo.ResetPassword(userID, string(encryptedPassword)); err != nil {
		return fmt.Errorf("重置密码失败: %w", err)
	}

	return nil
}

// UpdateUserStatus 修改用户状态，对标原项目 SysUserServiceImpl.updateUserStatus
func (s *UserService) UpdateUserStatus(c *gin.Context, userID int64, status string) error {
	// 获取当前登录用户
	loginUser, err := getLoginUser(c)
	if err != nil {
		return err
	}

	// 查目标用户
	targetUser, err := s.repo.GetByID(userID)
	if err != nil {
		return fmt.Errorf("查询目标用户失败: %w", err)
	}

	// 不允许操作超级管理员用户，对标原项目 checkUserAllowed
	if targetUser.IsAdmin() {
		return ErrCannotEditAdmin
	}

	// 数据权限校验：非 admin 用户只能修改本部门用户的状态，对标原项目 checkUserDataScope
	if !loginUser.IsAdmin() {
		if targetUser.DeptID == nil || loginUser.DeptID == nil || *targetUser.DeptID != *loginUser.DeptID {
			return ErrNoPermission
		}
	}

	// 修改状态
	if err := s.repo.UpdateStatus(userID, status); err != nil {
		return fmt.Errorf("修改状态失败: %w", err)
	}

	return nil
}

// ExportUsers 导出用户数据为 Excel 字节流，对标原项目 export
func (s *UserService) ExportUsers(c *gin.Context, filter repository.UserFilter) ([]byte, error) {
	// 获取当前登录用户
	loginUser, err := getLoginUser(c)
	if err != nil {
		return nil, err
	}

	// 数据范围过滤：非 admin 用户只能看本部门的数据
	if !loginUser.IsAdmin() {
		if loginUser.DeptID != nil {
			filter.DeptID = loginUser.DeptID
		}
	}

	// 查询所有符合条件的用户（不分页）
	users, err := s.repo.ListAll(filter)
	if err != nil {
		return nil, fmt.Errorf("查询用户列表失败: %w", err)
	}

	// 构建表头
	headers := []string{"用户ID", "用户名称", "昵称", "邮箱", "手机号码", "性别", "状态", "部门ID", "创建时间"}

	// 将用户数据转为二维字符串数组
	rows := make([][]string, 0, len(users))
	for _, user := range users {
		row := []string{
			strconv.FormatInt(user.UserID, 10),
			user.UserName,
			user.NickName,
			user.Email,
			user.Phonenumber,
			user.Sex,
			user.Status,
			deptIDToString(user.DeptID),
			formatTime(user.CreateTime),
		}
		rows = append(rows, row)
	}

	// 导出为 Excel 字节流
	data, err := excel.ExportExcel(headers, rows, "用户数据")
	if err != nil {
		return nil, fmt.Errorf("导出Excel失败: %w", err)
	}

	return data, nil
}

// ImportUsers 从 Excel 数据导入用户，对标原项目 importUser
// updateSupport 为 true 时，已存在的用户执行更新而非跳过
func (s *UserService) ImportUsers(c *gin.Context, rows [][]string, updateSupport bool) (string, error) {
	// 获取当前登录用户
	loginUser, err := getLoginUser(c)
	if err != nil {
		return "", err
	}

	successCount := 0
	failCount := 0

	for _, row := range rows {
		// 每行格式：[用户名, 昵称, 邮箱, 手机号, 性别, 状态, 密码]
		if len(row) < 7 {
			failCount++
			continue
		}

		userName := row[0]
		// 跳过用户名为空的行
		if userName == "" {
			failCount++
			continue
		}

		nickName := row[1]
		email := row[2]
		phonenumber := row[3]
		sex := row[4]
		status := row[5]
		password := row[6]

		// 检查用户名是否已存在
		existingUser, _ := s.repo.CheckUserNameUnique(userName, 0)
		if existingUser == nil {
			// 不存在则新增
			encryptedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
			if err != nil {
				failCount++
				continue
			}

			newUser := model.SysUser{
				UserName:    userName,
				NickName:    nickName,
				Password:    string(encryptedPassword),
				Email:       email,
				Phonenumber: phonenumber,
				Sex:         sex,
				Status:      status,
				DelFlag:     "0",
				CreateBy:    loginUser.UserName,
			}

			if err := s.repo.Insert(&newUser); err != nil {
				failCount++
				continue
			}
			successCount++
		} else if updateSupport {
			// 已存在且支持更新
			updateUser := model.SysUser{
				UserID:      existingUser.UserID,
				NickName:    nickName,
				Email:       email,
				Phonenumber: phonenumber,
				Sex:         sex,
				Status:      status,
				UpdateBy:    loginUser.UserName,
			}

			// 如果提供了密码则更新密码
			if password != "" {
				encryptedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
				if err != nil {
					failCount++
					continue
				}
				updateUser.Password = string(encryptedPassword)
			}

			if err := s.repo.Update(&updateUser); err != nil {
				failCount++
				continue
			}
			successCount++
		} else {
			// 已存在但不支持更新，跳过
			failCount++
		}
	}

	message := fmt.Sprintf("恭喜您，数据已全部导入成功！共 %d 条，失败 %d 条", successCount, failCount)
	return message, nil
}

// deptIDToString 将部门ID指针转为字符串
func deptIDToString(deptID *int64) string {
	if deptID == nil {
		return ""
	}
	return strconv.FormatInt(*deptID, 10)
}

// formatTime 将时间指针转为字符串
func formatTime(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}

// ListAllocatedByRole 查询已分配指定角色的用户列表，对标原项目 selectAllocatedList
func (s *UserService) ListAllocatedByRole(c *gin.Context, roleID int64, page, pageSize int, filter repository.UserFilter) (*response.PageResult, error) {
	users, total, err := s.repo.ListAllocatedByRole(roleID, filter)
	if err != nil {
		return nil, fmt.Errorf("查询已分配用户列表失败: %w", err)
	}

	// 手动分页（SQL 层没做 LIMIT，因为查询比较特殊）
	start := (page - 1) * pageSize
	if start > len(users) {
		return response.Page(total, []model.SysUser{}), nil
	}
	end := start + pageSize
	if end > len(users) {
		end = len(users)
	}
	return response.Page(total, users[start:end]), nil
}

// ListUnallocatedByRole 查询未分配指定角色的用户列表，对标原项目 selectUnallocatedList
func (s *UserService) ListUnallocatedByRole(c *gin.Context, roleID int64, page, pageSize int, filter repository.UserFilter) (*response.PageResult, error) {
	users, total, err := s.repo.ListUnallocatedByRole(roleID, filter)
	if err != nil {
		return nil, fmt.Errorf("查询未分配用户列表失败: %w", err)
	}

	start := (page - 1) * pageSize
	if start > len(users) {
		return response.Page(total, []model.SysUser{}), nil
	}
	end := start + pageSize
	if end > len(users) {
		end = len(users)
	}
	return response.Page(total, users[start:end]), nil
}


// applyUserDataScope 根据用户角色 data_scope 设置筛选条件
// 对标原项目 DataScopeAspect.dataScopeFilter + MyBatis ${params.dataScope}
func applyUserDataScope(loginUser *model.LoginUser, filter repository.UserFilter) repository.UserFilter {
	if len(loginUser.RoleInfos) == 0 {
		if loginUser.DeptID != nil {
			filter.DeptID = loginUser.DeptID
		}
		return filter
	}
	for _, ri := range loginUser.RoleInfos {
		switch ri.DataScope {
		case DataScopeAll:
			return filter
		case DataScopeDept, DataScopeDeptAndChild:
			if loginUser.DeptID != nil {
				filter.DeptID = loginUser.DeptID
				return filter
			}
		case DataScopeSelf:
			filter.UserID = &loginUser.UserID
			return filter
		}
	}
	if loginUser.DeptID != nil {
		filter.DeptID = loginUser.DeptID
	}
	return filter
}
