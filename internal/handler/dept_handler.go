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

// DeptHandler 部门管理请求处理器
type DeptHandler struct {
	deptSvc *service.DeptService
}

// NewDeptHandler 创建部门管理处理器
func NewDeptHandler(deptSvc *service.DeptService) *DeptHandler {
	return &DeptHandler{deptSvc: deptSvc}
}

// List 返回部门列表（树形），对标原项目 SysDeptController.list()
func (h *DeptHandler) List(c *gin.Context) {
	filter := repository.DeptFilter{
		DeptName: c.Query("deptName"),
		Status:   c.Query("status"),
	}

	tree, err := h.deptSvc.GetDeptTree(filter)
	if err != nil {
		log.Printf("[ERROR] 查询部门列表失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(tree))
}

// TreeSelect 返回部门下拉树，对标原项目 SysDeptController.treeselect()
func (h *DeptHandler) TreeSelect(c *gin.Context) {
	filter := repository.DeptFilter{
		DeptName: c.Query("deptName"),
		Status:   c.Query("status"),
	}

	tree, err := h.deptSvc.GetDeptTreeSelect(filter)
	if err != nil {
		log.Printf("[ERROR] 查询部门树失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(tree))
}

// GetInfo 返回部门详情，对标原项目 SysDeptController.getInfo()
func (h *DeptHandler) GetInfo(c *gin.Context) {
	deptID, err := conv.ParseInt64(c.Param("deptId"), 0)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("deptId 参数格式错误"))
		return
	}

	dept, err := h.deptSvc.GetDeptDetail(deptID)
	if err != nil {
		if errors.Is(err, service.ErrDeptNotFound) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 查询部门详情失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(dept))
}

// Add 处理新增部门请求，对标原项目 SysDeptController.add()
func (h *DeptHandler) Add(c *gin.Context) {
	var body model.CreateDeptBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}

	err := h.deptSvc.InsertDept(c, &body)
	if err != nil {
		if errors.Is(err, service.ErrDeptDisabled) || errors.Is(err, service.ErrDeptNotFound) || errors.Is(err, service.ErrDeptNameDuplicate) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 新增部门失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// Edit 处理编辑部门请求，对标原项目 SysDeptController.edit()
func (h *DeptHandler) Edit(c *gin.Context) {
	var body model.UpdateDeptBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}

	err := h.deptSvc.UpdateDept(c, &body)
	if err != nil {
		if errors.Is(err, service.ErrDeptNameDuplicate) || errors.Is(err, service.ErrCircularParent) ||
			errors.Is(err, service.ErrDeptHasActiveChildren) || errors.Is(err, service.ErrDeptNotFound) ||
			errors.Is(err, service.ErrDeptParentDisabled) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 编辑部门失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// Remove 处理逻辑删除部门请求，对标原项目 SysDeptController.remove()
func (h *DeptHandler) Remove(c *gin.Context) {
	deptID, err := conv.ParseInt64(c.Param("deptId"), 0)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("deptId 参数格式错误"))
		return
	}

	err = h.deptSvc.DeleteDept(c, deptID)
	if err != nil {
		if errors.Is(err, service.ErrDeptNotFound) || errors.Is(err, service.ErrDeptHasChildren) || errors.Is(err, service.ErrDeptHasUsers) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 删除部门失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// ExcludeChild 返回排除指定节点的部门列表，对标原项目 SysDeptController.excludeChild()
func (h *DeptHandler) ExcludeChild(c *gin.Context) {
	deptID, err := conv.ParseInt64(c.Param("deptId"), 0)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("deptId 参数格式错误"))
		return
	}

	depts, err := h.deptSvc.ExcludeChild(deptID)
	if err != nil {
		log.Printf("[ERROR] 查询部门排除列表失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(depts))
}
