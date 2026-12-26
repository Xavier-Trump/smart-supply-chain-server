package handler

import (
	"context"
	"net/http"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/gin-gonic/gin"
)

// LoginService 登录服务接口（方便测试时 mock）
type LoginService interface {
	Login(ctx context.Context, body *model.LoginBody, ipaddr string) (string, error)
}

// LoginHandler 登录请求处理器
type LoginHandler struct {
	loginSvc LoginService
	logRepo  loginLogWriter
}

// NewLoginHandler 创建登录处理器，兼容未注入日志仓库的调用方
func NewLoginHandler(loginSvc LoginService, logs ...loginLogWriter) *LoginHandler {
	h := &LoginHandler{loginSvc: loginSvc}
	if len(logs) > 0 {
		h.logRepo = logs[0]
	}
	return h
}

// Login 处理登录请求
// @Summary 用户登录
// @Description 用户名密码登录（含验证码），成功返回 token，后续请求在 Authorization 头携带 Bearer token
// @Tags 认证
// @Accept json
// @Produce json
// @Param body body model.LoginBody true "登录请求体"
// @Success 200 {object} response.Response "登录成功，token 字段为 JWT"
// @Failure 500 {object} response.Response "用户名或密码错误"
// @Router /login [post]
func (h *LoginHandler) Login(c *gin.Context) {
	ip, location := model.LoginAddress(c.ClientIP())
	browser, os := loginClient(c.Request.UserAgent())
	entry := &model.SysLogininfor{
		IPAddr: ip, LoginLocation: location, Browser: browser, OS: os,
		Status: "1", Msg: "请求参数错误",
	}
	defer h.recordLogin(entry)

	var body model.LoginBody
	err := c.ShouldBindJSON(&body)
	entry.UserName = model.AuditUserName(body.Username)
	if err != nil {
		c.JSON(http.StatusOK, response.Error(entry.Msg))
		return
	}

	ctx := service.WithLoginClient(c.Request.Context(), browser, os, location)
	token, err := h.loginSvc.Login(ctx, &body, ip)
	if err != nil {
		entry.Msg = loginFailureMessage(err)
		c.JSON(http.StatusOK, response.Error(entry.Msg))
		return
	}

	entry.Status = "0"
	entry.Msg = "登录成功"
	// token 必须在顶层，不能嵌套在 data 里，对标原项目 AjaxResult.put("token", token)
	c.JSON(http.StatusOK, gin.H{
		"code":  response.CodeSuccess,
		"msg":   "操作成功",
		"token": token,
	})
}
