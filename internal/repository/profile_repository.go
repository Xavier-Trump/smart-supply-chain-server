package repository

import (
	"errors"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

// ProfileRepo 个人中心数据访问层
type ProfileRepo struct {
	db *gorm.DB
}

// NewProfileRepo 创建个人中心仓库
func NewProfileRepo(db *gorm.DB) *ProfileRepo {
	return &ProfileRepo{db: db}
}

// GetProfile 只读取页面所需字段，分别聚合角色和岗位，避免多表关联产生重复名称
func (r *ProfileRepo) GetProfile(userID int64) (*model.ProfileDetail, error) {
	var detail model.ProfileDetail
	err := r.db.Table("sys_user u").Select(`u.user_id, u.user_name, u.nick_name, u.phonenumber, u.email, u.sex,
  u.avatar, u.create_time, d.dept_name,
  (SELECT GROUP_CONCAT(r.role_name ORDER BY r.role_sort, r.role_id SEPARATOR ',')
   FROM sys_user_role ur JOIN sys_role r ON r.role_id = ur.role_id
   WHERE ur.user_id = u.user_id AND r.del_flag = '0' AND r.status = '0') AS role_group,
  (SELECT GROUP_CONCAT(p.post_name ORDER BY p.post_sort, p.post_id SEPARATOR ',')
   FROM sys_user_post up JOIN sys_post p ON p.post_id = up.post_id
   WHERE up.user_id = u.user_id AND p.status = '0') AS post_group`).
		Joins("LEFT JOIN sys_dept d ON d.dept_id = u.dept_id AND d.del_flag = '0'").
		Where("u.user_id = ? AND u.del_flag = '0' AND u.status = '0'", userID).Take(&detail).Error
	return &detail, err
}

// UpdateProfile 在同一事务内检查手机号和邮箱占用情况，再更新本人资料
func (r *ProfileRepo) UpdateProfile(userID int64, body *model.ProfileBody, check func(*UserRepo) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// 复用用户管理的唯一性查询，保留行锁并隔离每次查询的筛选条件
		locked := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Session(&gorm.Session{})
		if err := check(NewUserRepo(locked)); err != nil {
			return err
		}
		var user model.SysUser
		if err := locked.Select("user_id").Where("user_id = ? AND del_flag = '0' AND status = '0'", userID).Take(&user).Error; err != nil {
			return err
		}
		return tx.Model(&user).Updates(map[string]any{
			"nick_name": body.NickName, "phonenumber": body.Phonenumber, "email": body.Email, "sex": body.Sex,
			"update_by": gorm.Expr("user_name"),
		}).Error
	})
}

// GetPassword 单独查询当前密码摘要，避免把密码带入个人资料
func (r *ProfileRepo) GetPassword(userID int64) (string, error) {
	var user model.SysUser
	err := r.db.Select("password").Where("user_id = ? AND del_flag = '0' AND status = '0'", userID).Take(&user).Error
	return user.Password, err
}

// UpdatePassword 仅在原密码摘要未变时更新，避免覆盖并发改密或管理员重置
func (r *ProfileRepo) UpdatePassword(userID int64, oldHash, newHash string) (bool, error) {
	// 关闭本条语句的参数日志，避免密码摘要被记录
	result := r.db.Session(&gorm.Session{Logger: logger.Discard}).Model(&model.SysUser{}).
		Where("user_id = ? AND del_flag = '0' AND status = '0' AND BINARY password = ?", userID, oldHash).
		Updates(map[string]any{"password": newHash, "update_by": gorm.Expr("user_name")})
	return result.RowsAffected == 1, result.Error
}

// UpdateAvatar 锁定本人记录，返回本次真正替换的头像路径，供提交后清理
func (r *ProfileRepo) UpdateAvatar(userID int64, path string) (string, error) {
	var user model.SysUser
	err := r.db.Transaction(func(tx *gorm.DB) error {
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("user_id", "avatar").
			Where("user_id = ? AND del_flag = '0' AND status = '0'", userID).Take(&user).Error
		if err != nil {
			return err
		}
		result := tx.Model(&model.SysUser{}).Where("user_id = ?", userID).
			Updates(map[string]any{"avatar": path, "update_by": gorm.Expr("user_name")})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return errors.New("更新用户头像失败")
		}
		return nil
	})
	return user.Avatar, err
}
