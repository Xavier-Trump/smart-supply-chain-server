package handler

import (
	"log"
	"regexp"
	"strings"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
)

// loginLogWriter 登录日志写入接口
type loginLogWriter interface {
	InsertLogin(*model.SysLogininfor) error
}

// recordLogin 日志写入失败不改变登录结果，避免打印包含参数的数据库错误
func (h *LoginHandler) recordLogin(entry *model.SysLogininfor) {
	if h.logRepo == nil {
		return
	}
	if err := h.logRepo.InsertLogin(entry); err != nil {
		log.Printf("[ERROR] 写入登录日志失败: %T", err)
	}
}

var loginLockMessage = regexp.MustCompile("^密码错误次数超过限制，请[0-9]+分钟后再试$")

// loginFailureMessage 只允许展示已知业务提示，避免把底层错误详情写入响应和日志
func loginFailureMessage(err error) string {
	msg := err.Error()
	switch msg {
	case "验证码不能为空", "验证码已过期", "验证码错误", "用户名必须在2-20个字符之间",
		"密码必须在5-20个字符之间", "用户不存在或已删除", "用户已被停用", "密码错误":
		return msg
	}
	if loginLockMessage.MatchString(msg) {
		return msg
	}
	log.Printf("[ERROR] 登录服务异常: %T", err)
	return "系统繁忙，请稍后再试"
}

// loginClient 只记录浏览器与系统名称，先匹配含有其他浏览器标记的客户端
func loginClient(agent string) (browser, os string) {
	browser, os = "未知", "未知"
	switch {
	case strings.Contains(agent, "Edg/"), strings.Contains(agent, "EdgiOS/"), strings.Contains(agent, "EdgA/"):
		browser = "Edge"
	case strings.Contains(agent, "OPR/"):
		browser = "Opera"
	case strings.Contains(agent, "Chrome/"), strings.Contains(agent, "CriOS/"):
		browser = "Chrome"
	case strings.Contains(agent, "Firefox/"), strings.Contains(agent, "FxiOS/"):
		browser = "Firefox"
	case strings.Contains(agent, "Safari/"):
		browser = "Safari"
	}
	switch {
	case strings.Contains(agent, "Windows"):
		os = "Windows"
	case strings.Contains(agent, "Android"):
		os = "Android"
	case strings.Contains(agent, "iPhone"), strings.Contains(agent, "iPad"):
		os = "iOS"
	case strings.Contains(agent, "Mac OS X"):
		os = "macOS"
	case strings.Contains(agent, "Linux"):
		os = "Linux"
	}
	return browser, os
}
