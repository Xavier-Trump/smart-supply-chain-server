package handler

import (
	"net/http"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/gin-gonic/gin"
)

// ProfileHandler 处理登录用户资料和动态菜单请求
type ProfileHandler struct {
	menuSvc  *service.MenuService
	userRepo *repository.UserRepo
}

// NewProfileHandler 创建登录用户资料处理器
func NewProfileHandler(menuSvc *service.MenuService, userRepo *repository.UserRepo) *ProfileHandler {
	return &ProfileHandler{menuSvc: menuSvc, userRepo: userRepo}
}

// GetInfo 返回当前登录用户的资料、角色和权限
func (h *ProfileHandler) GetInfo(c *gin.Context) {
	loginUser, ok := c.Get("loginUser")
	if !ok {
		c.JSON(http.StatusOK, response.Error("认证失败，无法访问系统资源"))
		return
	}

	user, ok := loginUser.(*model.LoginUser)
	if !ok {
		c.JSON(http.StatusOK, response.Error("认证失败，无法访问系统资源"))
		return
	}
	currentUser, err := h.userRepo.GetByID(user.UserID)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(gin.H{
		"user": gin.H{
			"userId":   currentUser.UserID,
			"userName": currentUser.UserName,
			"nickName": currentUser.NickName,
			"avatar":   currentUser.Avatar,
		},
		"roles":       user.Roles,
		"permissions": user.Permissions,
	}))
}

// GetRouters 返回当前登录用户可访问的菜单树
func (h *ProfileHandler) GetRouters(c *gin.Context) {
	loginUser, ok := c.Get("loginUser")
	if !ok {
		c.JSON(http.StatusOK, response.Error("认证失败，无法访问系统资源"))
		return
	}

	user, ok := loginUser.(*model.LoginUser)
	if !ok {
		c.JSON(http.StatusOK, response.Error("认证失败，无法访问系统资源"))
		return
	}

	menus, err := h.menuSvc.GetMenuTreeByUserID(user.UserID)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(menus))
}
