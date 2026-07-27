package handler

import (
	"log"
	"net/http"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/gin-gonic/gin"
)

// LoginHandler 登录请求处理器
type LoginHandler struct {
	loginSvc *service.LoginService
}

// NewLoginHandler 创建登录处理器
func NewLoginHandler(loginSvc *service.LoginService) *LoginHandler {
	return &LoginHandler{loginSvc: loginSvc}
}

// Login 处理登录请求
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
