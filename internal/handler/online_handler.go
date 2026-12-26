package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/gin-gonic/gin"
)

// OnlineHandler 在线用户请求处理器
type OnlineHandler struct {
	onlineSvc *service.OnlineService
}

// NewOnlineHandler 创建在线用户请求处理器
func NewOnlineHandler(onlineSvc *service.OnlineService) *OnlineHandler {
	return &OnlineHandler{onlineSvc: onlineSvc}
}

// List 查询在线用户，对标原项目 SysUserOnlineController.list()
// @Summary 查询在线用户
// @Description 按登录地址和用户名称精确筛选，返回全部匹配的登录会话，供前端分页
// @Tags 在线用户
// @Produce json
// @Param ipaddr query string false "登录地址"
// @Param userName query string false "用户名称"
// @Success 200 {object} response.PageResult{rows=[]model.OnlineUser} "查询成功"
// @Router /monitor/online/list [get]
// @Security BearerAuth
func (h *OnlineHandler) List(c *gin.Context) {
	rows, err := h.onlineSvc.List(c.Request.Context(), c.Query("ipaddr"), c.Query("userName"))
	if err != nil {
		log.Printf("[ERROR] 查询在线用户失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}
	c.JSON(http.StatusOK, response.Page(int64(len(rows)), rows))
}

// ForceLogout 管理员强退指定会话，对标原项目 SysUserOnlineController.forceLogout()
// @Summary 强制下线
// @Description 只删除指定终端的登录会话，同一账号的其他终端可继续使用
// @Tags 在线用户
// @Produce json
// @Param tokenId path string true "会话编号"
// @Success 200 {object} response.Response "下线成功"
// @Router /monitor/online/{tokenId} [delete]
// @Security BearerAuth
func (h *OnlineHandler) ForceLogout(c *gin.Context) {
	h.logout(c, c.Param("tokenId"))
}

// Logout 退出当前登录，从认证中间件注入的登录用户中获取会话编号
// @Summary 退出登录
// @Tags 认证
// @Produce json
// @Success 200 {object} response.Response "退出成功"
// @Router /logout [post]
// @Security BearerAuth
func (h *OnlineHandler) Logout(c *gin.Context) {
	value, _ := c.Get("loginUser")
	user, ok := value.(*model.LoginUser)
	if !ok || user == nil {
		c.JSON(http.StatusOK, response.ErrorWithCode(response.CodeUnauthorized, "认证失败，无法访问系统资源"))
		return
	}
	h.logout(c, user.Token)
}

func (h *OnlineHandler) logout(c *gin.Context, tokenID string) {
	if err := h.onlineSvc.Logout(c.Request.Context(), tokenID); err != nil {
		if errors.Is(err, service.ErrInvalidTokenID) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 注销登录会话失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}
	c.JSON(http.StatusOK, response.Success(nil))
}
