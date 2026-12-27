package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/utils/conv"
	"github.com/gin-gonic/gin"
)

// MenuHandler 菜单管理请求处理器
type MenuHandler struct {
	menuSvc *service.MenuService
}

// NewMenuHandler 创建菜单管理处理器
func NewMenuHandler(menuSvc *service.MenuService) *MenuHandler {
	return &MenuHandler{menuSvc: menuSvc}
}

// List 返回菜单列表（树形），对标原项目 SysMenuController.list()
// @Summary 查询菜单列表
// @Description 按菜单名称模糊搜索、菜单状态精确过滤，返回树形菜单列表，需要 system:menu:list 权限
// @Tags 菜单管理
// @Produce json
// @Param menuName query string false "菜单名称，模糊匹配"
// @Param status query string false "菜单状态 0正常 1停用"
// @Success 200 {object} response.Response{data=[]model.SysMenu} "查询成功"
// @Router /system/menu/list [get]
// @Security BearerAuth
func (h *MenuHandler) List(c *gin.Context) {
	filter := repository.MenuFilter{
		MenuName: c.Query("menuName"),
		Status:   c.Query("status"),
	}

	tree, err := h.menuSvc.GetMenuTree(filter)
	if err != nil {
		log.Printf("[ERROR] 查询菜单列表失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(tree))
}

// TreeSelect 返回菜单下拉树，对标原项目 SysMenuController.treeselect()
// @Summary 获取菜单下拉树
// @Description 按菜单名称模糊搜索、菜单状态精确过滤，返回菜单下拉树，供上级菜单选择等场景使用
// @Tags 菜单管理
// @Produce json
// @Param menuName query string false "菜单名称，模糊匹配"
// @Param status query string false "菜单状态 0正常 1停用"
// @Success 200 {object} response.Response{data=[]service.TreeSelect} "查询成功"
// @Router /system/menu/treeselect [get]
// @Security BearerAuth
func (h *MenuHandler) TreeSelect(c *gin.Context) {
	filter := repository.MenuFilter{
		MenuName: c.Query("menuName"),
		Status:   c.Query("status"),
	}

	tree, err := h.menuSvc.GetMenuTreeSelect(filter)
	if err != nil {
		log.Printf("[ERROR] 查询菜单树失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(tree))
}

// GetInfo 返回菜单详情，对标原项目 SysMenuController.getInfo()
// @Summary 查询菜单详情
// @Description 按菜单ID查询菜单详情，需要 system:menu:query 权限
// @Tags 菜单管理
// @Produce json
// @Param menuId path int true "菜单ID"
// @Success 200 {object} response.Response{data=model.SysMenu} "查询成功"
// @Router /system/menu/{menuId} [get]
// @Security BearerAuth
func (h *MenuHandler) GetInfo(c *gin.Context) {
	menuID, err := conv.ParseInt64(c.Param("menuId"), 0)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("menuId 参数格式错误"))
		return
	}

	menu, err := h.menuSvc.GetMenuDetail(menuID)
	if err != nil {
		log.Printf("[ERROR] 查询菜单详情失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(menu))
}

// RoleMenuTreeSelect 返回角色菜单树（已勾选的菜单ID + 全部菜单树），对标原项目 roleMenuTreeselect
// @Summary 查询角色菜单树
// @Description 按角色ID返回已关联的菜单ID集合（checkedKeys）及完整菜单下拉树（menus），需要 system:role:query 权限
// @Tags 菜单管理
// @Produce json
// @Param roleId path int true "角色ID"
// @Success 200 {object} response.Response{data=object{checkedKeys=[]int64,menus=[]service.TreeSelect}} "查询成功"
// @Router /system/menu/roleMenuTreeselect/{roleId} [get]
// @Security BearerAuth
func (h *MenuHandler) RoleMenuTreeSelect(c *gin.Context) {
	roleID, err := conv.ParseInt64(c.Param("roleId"), 0)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("roleId 参数格式错误"))
		return
	}

	checkedKeys, menus, err := h.menuSvc.RoleMenuTreeSelect(roleID)
	if err != nil {
		log.Printf("[ERROR] 查询角色菜单树失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	result := map[string]interface{}{
		"checkedKeys": checkedKeys,
		"menus":       menus,
	}
	c.JSON(http.StatusOK, response.Success(result))
}

// Add 处理新增菜单请求，对标原项目 SysMenuController.add()
// @Summary 新增菜单
// @Description 新增菜单，同级菜单名称不可重复，isFrame 为 0（外链）时 path 必须以 http(s):// 开头，需要 system:menu:add 权限
// @Tags 菜单管理
// @Accept json
// @Produce json
// @Param body body model.CreateMenuBody true "新增菜单请求体"
// @Success 200 {object} response.Response "操作成功"
// @Router /system/menu [post]
// @Security BearerAuth
func (h *MenuHandler) Add(c *gin.Context) {
	var body model.CreateMenuBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}

	err := h.menuSvc.InsertMenu(c, &body)
	if err != nil {
		if errors.Is(err, service.ErrMenuNameDuplicate) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		if errors.Is(err, service.ErrMenuExternalURL) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 新增菜单失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// Edit 处理编辑菜单请求，对标原项目 SysMenuController.edit()
// @Summary 修改菜单
// @Description 修改菜单信息，上级菜单不能选择自己，同级菜单名称不可重复，isFrame 为 0（外链）时 path 必须以 http(s):// 开头，需要 system:menu:edit 权限
// @Tags 菜单管理
// @Accept json
// @Produce json
// @Param body body model.UpdateMenuBody true "修改菜单请求体"
// @Success 200 {object} response.Response "操作成功"
// @Router /system/menu [put]
// @Security BearerAuth
func (h *MenuHandler) Edit(c *gin.Context) {
	var body model.UpdateMenuBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}

	err := h.menuSvc.UpdateMenu(c, &body)
	if err != nil {
		if errors.Is(err, service.ErrMenuNameDuplicate) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		if errors.Is(err, service.ErrMenuSelfParent) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		if errors.Is(err, service.ErrMenuExternalURL) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 编辑菜单失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// Remove 处理物理删除菜单请求，对标原项目 SysMenuController.remove()
// @Summary 删除菜单
// @Description 按菜单ID物理删除菜单，存在子菜单或已分配角色时不允许删除，需要 system:menu:remove 权限
// @Tags 菜单管理
// @Produce json
// @Param menuId path int true "菜单ID"
// @Success 200 {object} response.Response "删除成功"
// @Router /system/menu/{menuId} [delete]
// @Security BearerAuth
func (h *MenuHandler) Remove(c *gin.Context) {
	menuID, err := conv.ParseInt64(c.Param("menuId"), 0)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("menuId 参数格式错误"))
		return
	}

	err = h.menuSvc.DeleteMenu(menuID)
	if err != nil {
		if errors.Is(err, service.ErrMenuHasChildren) {
			c.JSON(http.StatusOK, response.Warn(err.Error()))
			return
		}
		if errors.Is(err, service.ErrMenuAssigned) {
			c.JSON(http.StatusOK, response.Warn(err.Error()))
			return
		}
		log.Printf("[ERROR] 删除菜单失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}
