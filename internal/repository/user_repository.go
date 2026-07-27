// repository 包定义数据库查询操作
package repository

import (
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"gorm.io/gorm"
)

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
