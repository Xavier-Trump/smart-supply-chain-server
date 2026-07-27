// model 包定义与数据库表对应的 GORM 模型
package model

import "time"

// SysUser 对标原项目 sys_user 表，存储用户信息
type SysUser struct {
	UserID      int64      `gorm:"column:user_id;primaryKey;autoIncrement" json:"userId"`
	DeptID      *int64     `gorm:"column:dept_id" json:"deptId"`
	UserName    string     `gorm:"column:user_name;type:varchar(30);not null" json:"userName"`
	NickName    string     `gorm:"column:nick_name;type:varchar(30);not null" json:"nickName"`
	UserType    string     `gorm:"column:user_type;type:varchar(2);default:'00'" json:"userType"`
	Email       string     `gorm:"column:email;type:varchar(50);default:''" json:"email"`
	Phonenumber string     `gorm:"column:phonenumber;type:varchar(11);default:''" json:"phonenumber"`
	Sex         string     `gorm:"column:sex;type:char(1);default:'0'" json:"sex"`
	Avatar      string     `gorm:"column:avatar;type:varchar(100);default:''" json:"avatar"`
	Password    string     `gorm:"column:password;type:varchar(100);default:''" json:"-"`
	Status      string     `gorm:"column:status;type:char(1);default:'0'" json:"status"`
	DelFlag     string     `gorm:"column:del_flag;type:char(1);default:'0'" json:"delFlag"`
	LoginIP     string     `gorm:"column:login_ip;type:varchar(128);default:''" json:"loginIp"`
	LoginDate   *time.Time `gorm:"column:login_date" json:"loginDate"`
	CreateBy    string     `gorm:"column:create_by;type:varchar(64);default:''" json:"createBy"`
	CreateTime  *time.Time `gorm:"column:create_time;autoCreateTime" json:"createTime"`
	UpdateBy    string     `gorm:"column:update_by;type:varchar(64);default:''" json:"updateBy"`
	UpdateTime  *time.Time `gorm:"column:update_time;autoUpdateTime" json:"updateTime"`
	Remark      *string    `gorm:"column:remark;type:varchar(500)" json:"remark"`
}

// TableName 指定表名，覆盖 GORM 默认的复数蛇形命名
func (SysUser) TableName() string {
	return "sys_user"
}

// IsAdmin 判断是否为超级管理员（user_id == 1）
func (u *SysUser) IsAdmin() bool {
	return u.UserID == 1
}
