package model

// LoginBody 登录请求体
type LoginBody struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Code     string `json:"code"` // 验证码答案
	UUID     string `json:"uuid"` // 验证码标识
}
