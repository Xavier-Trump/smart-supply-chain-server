package model

// LoginUser 登录用户信息，存储在 Redis 中作为会话
type LoginUser struct {
	Token       string   `json:"token"`       // UUID 会话标识
	UserID      int64    `json:"userId"`
	UserName    string   `json:"userName"`
	NickName    string   `json:"nickName"`
	DeptID      *int64   `json:"deptId"`
	Roles       []string `json:"roles"`       // 角色列表（admin 用户为 ["admin"]）
	Permissions []string `json:"permissions"` // 权限列表（admin 用户为 ["*:*:*"]）
	LoginTime   int64    `json:"loginTime"`   // 登录时间 Unix 毫秒
	ExpireTime  int64    `json:"expireTime"`  // 过期时间 Unix 毫秒
	IPAddr      string   `json:"ipaddr"`
}

// IsAdmin 判断是否为超级管理员
func (u *LoginUser) IsAdmin() bool {
	return u.UserID == 1
}
