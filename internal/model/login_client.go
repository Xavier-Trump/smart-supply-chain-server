package model

import (
	"net/netip"
	"strings"
	"unicode"
	"unicode/utf8"
)

// LoginAddress 统一登录会话与审计日志中的客户端地址，外网地址不调用第三方定位服务
func LoginAddress(raw string) (ip, location string) {
	addr, err := netip.ParseAddr(raw)
	if err != nil || addr.Zone() != "" {
		return "", "未知"
	}
	addr = addr.Unmap()
	if addr.IsLoopback() || addr.IsPrivate() || addr.IsLinkLocalUnicast() {
		return addr.String(), "内网IP"
	}
	return addr.String(), "未知"
}

// AuditUserName 只保留日志字段长度内的可打印账号，避免非法输入污染日志
func AuditUserName(name string) string {
	if utf8.RuneCountInString(name) > 50 || strings.IndexFunc(name, func(r rune) bool { return !unicode.IsPrint(r) }) >= 0 {
		return ""
	}
	return name
}
