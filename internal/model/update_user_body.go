package model

// UpdateUserBody 编辑用户请求体
type UpdateUserBody struct {
	UserID      int64   `json:"userId" binding:"required"`
	UserName    string  `json:"userName" binding:"required"`
	NickName    string  `json:"nickName" binding:"required"`
	Password    string  `json:"password"`  // 可选，空字符串表示不修改密码
	DeptID      *int64  `json:"deptId"`
	Email       string  `json:"email"`
	Phonenumber string  `json:"phonenumber"`
	Sex         string  `json:"sex"`
	Status      string  `json:"status"`
	Remark      *string `json:"remark"`
	RoleIDs     []int64 `json:"roleIds"` // 占位，当前不处理角色关联
	PostIDs     []int64 `json:"postIds"` // 占位，当前不处理岗位关联
}
