package model

import "time"

// ProfileBody 修改本人资料，只接收个人中心允许编辑的字段
type ProfileBody struct {
	NickName    string `json:"nickName" binding:"required,max=30"`
	Phonenumber string `json:"phonenumber" binding:"required,len=11"`
	Email       string `json:"email" binding:"required,email,max=50"`
	Sex         string `json:"sex" binding:"oneof=0 1 2"`
}

// ProfilePasswordBody 修改本人密码，原密码只用于核验
type ProfilePasswordBody struct {
	OldPassword string `json:"oldPassword" binding:"required"`
	NewPassword string `json:"newPassword" binding:"required,min=6,max=20"`
}

// ProfileDept 个人中心展示的部门信息
type ProfileDept struct {
	DeptName string `json:"deptName"`
}

// ProfileDetail 个人中心只返回本人可见的信息
type ProfileDetail struct {
	UserID   int64  `json:"userId"`
	UserName string `json:"userName"`
	ProfileBody
	Avatar     string       `json:"avatar"`
	CreateTime *time.Time   `json:"createTime"`
	Dept       *ProfileDept `gorm:"embedded" json:"dept"`
	RoleGroup  string       `json:"-"`
	PostGroup  string       `json:"-"`
}
