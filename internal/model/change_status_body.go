package model

// ChangeStatusBody 状态修改请求体
type ChangeStatusBody struct {
	UserID int64  `json:"userId" binding:"required"`
	Status string `json:"status" binding:"required"`
}
