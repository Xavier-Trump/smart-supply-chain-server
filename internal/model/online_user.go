package model

// OnlineUser 在线用户列表只返回会话编号和登录信息，对标原项目 SysUserOnline
type OnlineUser struct {
	TokenID       string `json:"tokenId"`       // Redis 会话 UUID
	UserName      string `json:"userName"`      // 登录名称
	DeptName      string `json:"deptName"`      // 部门名称
	IPAddr        string `json:"ipaddr"`        // 登录地址
	LoginLocation string `json:"loginLocation"` // 登录地点
	Browser       string `json:"browser"`       // 浏览器
	OS            string `json:"os"`            // 操作系统
	LoginTime     int64  `json:"loginTime"`     // 登录时间 Unix 毫秒
}
