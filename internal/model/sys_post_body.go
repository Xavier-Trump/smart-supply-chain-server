package model

// CreatePostBody 新增岗位请求体，对标原项目 SysPostController.add()
type CreatePostBody struct {
	PostCode string  `json:"postCode" binding:"required"` // 岗位编码
	PostName string  `json:"postName" binding:"required"` // 岗位名称
	PostSort int     `json:"postSort"`                    // 显示顺序
	Status   string  `json:"status"`                      // 状态 0正常 1停用
	Remark   *string `json:"remark"`                      // 备注
}

// UpdatePostBody 编辑岗位请求体，对标原项目 SysPostController.edit()
type UpdatePostBody struct {
	PostID   int64   `json:"postId" binding:"required"`   // 岗位ID
	PostCode string  `json:"postCode" binding:"required"` // 岗位编码
	PostName string  `json:"postName" binding:"required"` // 岗位名称
	PostSort int     `json:"postSort"`                    // 显示顺序
	Status   string  `json:"status"`                      // 状态
	Remark   *string `json:"remark"`                      // 备注
}
