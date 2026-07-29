package model

// CreateUserBody 新增用户请求体
type CreateUserBody struct {
	UserName    string  `json:"userName" binding:"required"`
	NickName    string  `json:"nickName" binding:"required"`
	Password    string  `json:"password" binding:"required"`
	DeptID      *int64  `json:"deptId"`
	Email       string  `json:"email"`
	Phonenumber string  `json:"phonenumber"`
	Sex         string  `json:"sex"`
	Status      string  `json:"status"`
	Remark      *string `json:"remark"`
	RoleIDs     []int64 `json:"roleIds"` // 占位，当前不处理角色关联
	PostIDs     []int64 `json:"postIds"` // 占位，当前不处理岗位关联
}
