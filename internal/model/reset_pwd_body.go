package model

// ResetPwdBody 密码重置请求体
type ResetPwdBody struct {
	UserID   int64  `json:"userId" binding:"required"`
	Password string `json:"password" binding:"required"`
}
