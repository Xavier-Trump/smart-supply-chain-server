// repository 包定义数据库查询操作
package repository

import (
	"time"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"gorm.io/gorm"
)

// UserFilter 用户列表查询筛选条件，对标原项目 selectUserList 的查询参数
type UserFilter struct {
	UserName    string    // 用户名模糊搜索
	Status      string    // 状态精确匹配
	Phonenumber string    // 手机号模糊搜索
	DeptID      *int64    // 部门ID精确匹配
	UserID      *int64    // 用户ID精确匹配（DATA_SCOPE_SELF 用）
	BeginTime   time.Time // 创建时间范围-起始
	EndTime     time.Time // 创建时间范围-结束
}

// UserRepo 用户数据访问层
type UserRepo struct {
	db *gorm.DB
}

// NewUserRepo 创建用户仓库
func NewUserRepo(db *gorm.DB) *UserRepo {
	return &UserRepo{db: db}
}

// GetByUserName 根据用户名查询用户（排除已删除的）
func (r *UserRepo) GetByUserName(userName string) (*model.SysUser, error) {
	var user model.SysUser
	err := r.db.Where("user_name = ? AND del_flag = ?", userName, "0").First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetByID 根据主键ID查询用户（排除已删除的），对标原项目 selectUserById
func (r *UserRepo) GetByID(userID int64) (*model.SysUser, error) {
	var user model.SysUser
	err := r.db.Where("user_id = ? AND del_flag = ?", userID, "0").First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// applyFilter 为查询构建公共筛选条件，供 List、ListAll、ListAllocatedByRole 和 ListUnallocatedByRole 复用
func (r *UserRepo) applyFilter(query *gorm.DB, filter UserFilter) *gorm.DB {
	if filter.UserName != "" {
		query = query.Where("user_name LIKE ?", "%"+filter.UserName+"%")
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.Phonenumber != "" {
		query = query.Where("phonenumber LIKE ?", "%"+filter.Phonenumber+"%")
	}
	if filter.DeptID != nil {
		query = query.Where("dept_id = ?", *filter.DeptID)
	}
	if !filter.BeginTime.IsZero() {
		query = query.Where("create_time >= ?", filter.BeginTime)
	}
	if !filter.EndTime.IsZero() {
		query = query.Where("create_time <= ?", filter.EndTime)
	}
	if filter.UserID != nil {
		query = query.Where("user_id = ?", *filter.UserID)
	}
	return query
}

// List 分页查询用户列表，对标原项目 selectUserList
// page 从 1 开始，pageSize 为每页条数
func (r *UserRepo) List(page, pageSize int, filter UserFilter) ([]model.SysUser, int64, error) {
	var users []model.SysUser
	var total int64

	// 构建基础查询，只查未删除用户
	query := r.db.Model(&model.SysUser{}).Where("del_flag = ?", "0")

	// 动态拼接筛选条件
	query = r.applyFilter(query, filter)

	// 查总数：必须用 Session 创建副本，防止 Count 的 SELECT count(*) 污染后续查询的 SELECT 列
	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 查列表：在原始 query 上追加分页，因为上面的 Session 副本不影响 query 本身
	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("user_id ASC").Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

// ListAll 查询所有符合条件的用户（不分页），用于导出，对标原项目 selectUserList 无分页场景
func (r *UserRepo) ListAll(filter UserFilter) ([]model.SysUser, error) {
	var users []model.SysUser

	// 构建基础查询，只查未删除用户
	query := r.db.Model(&model.SysUser{}).Where("del_flag = ?", "0")

	// 动态拼接筛选条件
	query = r.applyFilter(query, filter)

	// 查询所有匹配记录
	if err := query.Order("user_id ASC").Find(&users).Error; err != nil {
		return nil, err
	}

	return users, nil
}

// CheckUserNameUnique 检查用户名是否唯一，对标原项目 SysUserMapper.checkUserNameUnique
// excludeUserID 不为 0 时在 SQL 层排除指定用户（编辑场景排除自己）
func (r *UserRepo) CheckUserNameUnique(userName string, excludeUserID int64) (*model.SysUser, error) {
	var user model.SysUser
	query := r.db.Where("user_name = ? AND del_flag = ?", userName, "0")
	if excludeUserID != 0 {
		query = query.Where("user_id != ?", excludeUserID)
	}
	err := query.First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// CheckPhoneUnique 检查手机号是否唯一，对标原项目 SysUserMapper.checkPhoneUnique
// phonenumber 为空时直接返回 nil，不查询数据库
// excludeUserID 不为 0 时在 SQL 层排除指定用户（编辑场景排除自己）
func (r *UserRepo) CheckPhoneUnique(phonenumber string, excludeUserID int64) (*model.SysUser, error) {
	if phonenumber == "" {
		return nil, nil
	}
	var user model.SysUser
	query := r.db.Where("phonenumber = ? AND del_flag = ?", phonenumber, "0")
	if excludeUserID != 0 {
		query = query.Where("user_id != ?", excludeUserID)
	}
	err := query.First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// CheckEmailUnique 检查邮箱是否唯一，对标原项目 SysUserMapper.checkEmailUnique
// email 为空时直接返回 nil，不查询数据库
// excludeUserID 不为 0 时在 SQL 层排除指定用户（编辑场景排除自己）
func (r *UserRepo) CheckEmailUnique(email string, excludeUserID int64) (*model.SysUser, error) {
	if email == "" {
		return nil, nil
	}
	var user model.SysUser
	query := r.db.Where("email = ? AND del_flag = ?", email, "0")
	if excludeUserID != 0 {
		query = query.Where("user_id != ?", excludeUserID)
	}
	err := query.First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// Insert 插入用户记录，对标原项目 SysUserMapper.insertUser
func (r *UserRepo) Insert(user *model.SysUser) error {
	return r.db.Create(user).Error
}

// Update 更新用户记录，只更新传入的非零值字段，对标原项目 SysUserMapper.updateUser
// 通过 Select(cols).Updates(user) 明确指定要更新的列，避免 GORM 跳过空字符串等零值字段
func (r *UserRepo) Update(user *model.SysUser) error {
	// 始终更新的列
	cols := []string{"nick_name", "email", "phonenumber", "sex", "remark", "update_by", "update_time"}

	// 兼容省略状态的编辑请求和 Excel 空白单元格，保留数据库当前状态
	if user.Status != "" {
		cols = append(cols, "status")
	}

	// 如果传入的 Password 不为空，追加 password 列
	if user.Password != "" {
		cols = append(cols, "password")
	}

	// 如果传入的 DeptID 不为 nil，追加 dept_id 列
	if user.DeptID != nil {
		cols = append(cols, "dept_id")
	}

	return r.db.Model(&model.SysUser{}).Select(cols).Where("user_id = ?", user.UserID).Updates(user).Error
}

// DeleteByIDs 逻辑删除用户，将 del_flag 置为 '2'，对标原项目 SysUserMapper.deleteUserByIds
func (r *UserRepo) DeleteByIDs(userIDs []int64) error {
	return r.db.Model(&model.SysUser{}).Where("user_id IN ?", userIDs).Update("del_flag", "2").Error
}

// ListAllocatedByRole 查询已分配指定角色的用户列表，对标原项目 selectAllocatedList
func (r *UserRepo) ListAllocatedByRole(roleID int64, filter UserFilter) ([]model.SysUser, int64, error) {
	var users []model.SysUser
	var total int64

	query := r.db.Table("sys_user u").
		Joins("INNER JOIN sys_user_role ur ON u.user_id = ur.user_id AND ur.role_id = ?", roleID).
		Where("u.del_flag = ?", "0")

	query = r.applyFilter(query, filter)

	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := query.Order("u.user_id ASC").Find(&users).Error; err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

// ListUnallocatedByRole 查询未分配指定角色的用户列表，对标原项目 selectUnallocatedList
func (r *UserRepo) ListUnallocatedByRole(roleID int64, filter UserFilter) ([]model.SysUser, int64, error) {
	var users []model.SysUser
	var total int64

	subQuery := r.db.Table("sys_user_role").Select("user_id").Where("role_id = ?", roleID)
	query := r.db.Table("sys_user u").
		Where("u.del_flag = ? AND u.user_id NOT IN (?)", "0", subQuery)

	query = r.applyFilter(query, filter)

	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := query.Order("u.user_id ASC").Find(&users).Error; err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

// ResetPassword 重置用户密码，对标原项目 SysUserMapper.resetPwd
func (r *UserRepo) ResetPassword(userID int64, newPassword string) error {
	return r.db.Model(&model.SysUser{}).Where("user_id = ?", userID).Update("password", newPassword).Error
}

// UpdateStatus 修改用户状态，对标原项目 SysUserMapper.updateUserStatus
func (r *UserRepo) UpdateStatus(userID int64, status string) error {
	return r.db.Model(&model.SysUser{}).Where("user_id = ?", userID).Update("status", status).Error
}
