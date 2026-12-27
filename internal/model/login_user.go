package model

import "slices"

// RoleInfo 存储在 LoginUser 中的角色核心信息，对标 SysRole.data_scope 数据权限
type RoleInfo struct {
	RoleID    int64  `json:"roleId"`    // 角色ID
	RoleKey   string `json:"roleKey"`   // 角色权限字符串
	DataScope string `json:"dataScope"` // 数据范围 1全部 2自定义 3本部门 4本部门及以下 5仅本人
}

// LoginUser 登录用户信息，存储在 Redis 中作为会话
type LoginUser struct {
	Token         string     `json:"token"` // UUID 会话标识
	UserID        int64      `json:"userId"`
	UserName      string     `json:"userName"`
	NickName      string     `json:"nickName"`
	DeptID        *int64     `json:"deptId"`
	Roles         []string   `json:"roles"`       // 角色 key 列表（admin 用户为 ["admin"]）
	Permissions   []string   `json:"permissions"` // 权限字符串列表（admin 用户为 ["*:*:*"]）
	RoleInfos     []RoleInfo `json:"roleInfos"`   // 角色数据权限信息（用于 data_scope 过滤）
	LoginTime     int64      `json:"loginTime"`   // 登录时间 Unix 毫秒
	ExpireTime    int64      `json:"expireTime"`  // 过期时间 Unix 毫秒
	IPAddr        string     `json:"ipaddr"`
	LoginLocation string     `json:"loginLocation,omitempty"` // 登录地点
	Browser       string     `json:"browser,omitempty"`       // 浏览器
	OS            string     `json:"os,omitempty"`            // 操作系统
}

// IsAdmin 判断是否为超级管理员
func (u *LoginUser) IsAdmin() bool {
	return u.UserID == 1
}

// HasAnyPermission 按登录会话中的通配权限或任一精确权限判断
func (u *LoginUser) HasAnyPermission(required ...string) bool {
	if slices.Contains(u.Permissions, "*:*:*") {
		return true
	}
	for _, permission := range required {
		if slices.Contains(u.Permissions, permission) {
			return true
		}
	}
	return false
}
