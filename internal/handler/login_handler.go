package handler

import (
	"context"
	"log"
	"net/http"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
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
}

// NewLoginHandler 创建登录处理器
func NewLoginHandler(loginSvc LoginService) *LoginHandler {
	return &LoginHandler{loginSvc: loginSvc}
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
	var body model.LoginBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数错误"))
		return
	}

	ipaddr := c.ClientIP()
	token, err := h.loginSvc.Login(c.Request.Context(), &body, ipaddr)
	if err != nil {
		log.Printf("登录失败 [%s] %s: %v", ipaddr, body.Username, err)
		c.JSON(http.StatusOK, response.Error(err.Error()))
		return
	}

	log.Printf("登录成功 [%s] %s", ipaddr, body.Username)
	// token 必须在顶层，不能嵌套在 data 里，对标原项目 AjaxResult.put("token", token)
	c.JSON(http.StatusOK, gin.H{
		"code":  response.CodeSuccess,
		"msg":   "操作成功",
		"token": token,
	})
}
