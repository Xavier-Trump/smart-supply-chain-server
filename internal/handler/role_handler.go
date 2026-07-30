package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/excel"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/utils/conv"
	"github.com/gin-gonic/gin"
)

// RoleHandler 角色管理请求处理器
type RoleHandler struct {
	roleSvc *service.RoleService
	userSvc *service.UserService
	deptSvc *service.DeptService
}

// NewRoleHandler 创建角色管理处理器
func NewRoleHandler(roleSvc *service.RoleService, userSvc *service.UserService, deptSvc *service.DeptService) *RoleHandler {
	return &RoleHandler{roleSvc: roleSvc, userSvc: userSvc, deptSvc: deptSvc}
}

// List 处理角色列表查询请求，对标原项目 SysRoleController.list()
func (h *RoleHandler) List(c *gin.Context) {
	pageNum, err := conv.ParseInt(c.Query("pageNum"), 1)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("pageNum 参数格式错误"))
		return
	}
	pageSize, err := conv.ParseInt(c.Query("pageSize"), 10)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("pageSize 参数格式错误"))
		return
	}

	filter := repository.RoleFilter{
		RoleName:  c.Query("roleName"),
		RoleKey:   c.Query("roleKey"),
		Status:    c.Query("status"),
		BeginTime: c.Query("beginTime"),
		EndTime:   c.Query("endTime"),
	}

	roles, total, err := h.roleSvc.ListRoles(c, pageNum, pageSize, filter)
	if err != nil {
		log.Printf("[ERROR] 查询角色列表失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Page(total, roles))
}

// OptionSelect 返回角色下拉选项（新增/编辑用户时选角色），对标原项目 SysRoleController.optionselect()
func (h *RoleHandler) OptionSelect(c *gin.Context) {
	roles, err := h.roleSvc.GetAllRoles()
	if err != nil {
		log.Printf("[ERROR] 查询角色列表失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}
	c.JSON(http.StatusOK, response.Success(roles))
}

// GetInfo 返回角色详情，对标原项目 SysRoleController.getInfo()
func (h *RoleHandler) GetInfo(c *gin.Context) {
	roleID, err := conv.ParseInt64(c.Param("roleId"), 0)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("roleId 参数格式错误"))
		return
	}

	role, err := h.roleSvc.GetRoleDetail(c, roleID)
	if err != nil {
		if errors.Is(err, service.ErrRoleNoDataScope) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 查询角色详情失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(role))
}

// Add 处理新增角色请求，对标原项目 SysRoleController.add()
func (h *RoleHandler) Add(c *gin.Context) {
	var body model.CreateRoleBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}

	err := h.roleSvc.InsertRole(c, &body)
	if err != nil {
		if errors.Is(err, service.ErrRoleNameDuplicate) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		if errors.Is(err, service.ErrRoleKeyDuplicate) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 新增角色失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// Edit 处理编辑角色请求，对标原项目 SysRoleController.edit()
func (h *RoleHandler) Edit(c *gin.Context) {
	var body model.UpdateRoleBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}

	err := h.roleSvc.UpdateRole(c, &body)
	if err != nil {
		if errors.Is(err, service.ErrRoleCannotEditAdmin) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		if errors.Is(err, service.ErrRoleNoDataScope) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		if errors.Is(err, service.ErrRoleNameDuplicate) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		if errors.Is(err, service.ErrRoleKeyDuplicate) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 编辑角色失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// DataScope 处理数据权限分配请求，对标原项目 SysRoleController.dataScope()
func (h *RoleHandler) DataScope(c *gin.Context) {
	var body model.DataScopeBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}

	err := h.roleSvc.AuthDataScope(c, &body)
	if err != nil {
		if errors.Is(err, service.ErrRoleCannotEditAdmin) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		if errors.Is(err, service.ErrRoleNoDataScope) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 分配数据权限失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// ChangeStatus 处理角色状态修改请求，对标原项目 SysRoleController.changeStatus()
func (h *RoleHandler) ChangeStatus(c *gin.Context) {
	var body model.RoleStatusBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}

	err := h.roleSvc.UpdateRoleStatus(c, &body)
	if err != nil {
		if errors.Is(err, service.ErrRoleCannotEditAdmin) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		if errors.Is(err, service.ErrRoleNoDataScope) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 修改角色状态失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// Remove 处理逻辑删除角色请求，对标原项目 SysRoleController.remove()
func (h *RoleHandler) Remove(c *gin.Context) {
	roleIDsStr := c.Param("roleIds")

	var roleIDs []int64
	for _, s := range strings.Split(roleIDsStr, ",") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		id, err := conv.ParseInt64(s, 0)
		if err != nil {
			c.JSON(http.StatusOK, response.Error("roleIds 参数格式错误"))
			return
		}
		roleIDs = append(roleIDs, id)
	}

	if len(roleIDs) == 0 {
		c.JSON(http.StatusOK, response.Error("roleIds 参数格式错误"))
		return
	}

	err := h.roleSvc.DeleteRoles(c, roleIDs)
	if err != nil {
		if errors.Is(err, service.ErrRoleCannotEditAdmin) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		if errors.Is(err, service.ErrRoleNoDataScope) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		if strings.Contains(err.Error(), "已分配用户") {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 删除角色失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// Export 处理角色数据导出请求，对标原项目 SysRoleController.export()
func (h *RoleHandler) Export(c *gin.Context) {
	filter := repository.RoleFilter{
		RoleName: c.Query("roleName"),
		RoleKey:  c.Query("roleKey"),
		Status:   c.Query("status"),
	}

	roles, err := h.roleSvc.ListAllRoles(filter)
	if err != nil {
		log.Printf("[ERROR] 导出角色数据失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	headers := []string{"角色ID", "角色名称", "权限字符", "显示顺序", "数据范围", "状态", "创建时间"}
	rows := make([][]string, 0, len(roles))
	for _, role := range roles {
		row := []string{
			strconv.FormatInt(role.RoleID, 10),
			role.RoleName,
			role.RoleKey,
			strconv.Itoa(role.RoleSort),
			role.DataScope,
			role.Status,
			formatRoleTime(role.CreateTime),
		}
		rows = append(rows, row)
	}

	data, err := excel.ExportExcel(headers, rows, "角色数据")
	if err != nil {
		log.Printf("[ERROR] 导出Excel失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=角色数据.xlsx")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}

// DeptTree 返回角色部门树（已勾选的部门 + 全部部门树），对标原项目 SysRoleController.deptTree()
func (h *RoleHandler) DeptTree(c *gin.Context) {
	roleID, err := conv.ParseInt64(c.Param("roleId"), 0)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("roleId 参数格式错误"))
		return
	}

	checkedKeys, err := h.roleSvc.GetDeptIDsByRoleID(roleID)
	if err != nil {
		log.Printf("[ERROR] 查询角色部门关联失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	depts, err := h.deptSvc.GetDeptTreeSelect(repository.DeptFilter{})
	if err != nil {
		log.Printf("[ERROR] 查询部门树失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	result := map[string]interface{}{
		"checkedKeys": checkedKeys,
		"depts":       depts,
	}
	c.JSON(http.StatusOK, response.Success(result))
}

// AllocatedList 查询已分配指定角色的用户列表，对标原项目 SysRoleController.allocatedList()
func (h *RoleHandler) AllocatedList(c *gin.Context) {
	roleID, err := conv.ParseInt64(c.Query("roleId"), 0)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("roleId 参数格式错误"))
		return
	}

	pageNum, err := conv.ParseInt(c.Query("pageNum"), 1)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("pageNum 参数格式错误"))
		return
	}
	pageSize, err := conv.ParseInt(c.Query("pageSize"), 10)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("pageSize 参数格式错误"))
		return
	}

	filter := repository.UserFilter{
		UserName:    c.Query("userName"),
		Phonenumber: c.Query("phonenumber"),
	}

	pageResult, err := h.userSvc.ListAllocatedByRole(c, roleID, pageNum, pageSize, filter)
	if err != nil {
		log.Printf("[ERROR] 查询已分配用户列表失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, pageResult)
}

// UnallocatedList 查询未分配指定角色的用户列表，对标原项目 SysRoleController.unallocatedList()
func (h *RoleHandler) UnallocatedList(c *gin.Context) {
	roleID, err := conv.ParseInt64(c.Query("roleId"), 0)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("roleId 参数格式错误"))
		return
	}

	pageNum, err := conv.ParseInt(c.Query("pageNum"), 1)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("pageNum 参数格式错误"))
		return
	}
	pageSize, err := conv.ParseInt(c.Query("pageSize"), 10)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("pageSize 参数格式错误"))
		return
	}

	filter := repository.UserFilter{
		UserName:    c.Query("userName"),
		Phonenumber: c.Query("phonenumber"),
	}

	pageResult, err := h.userSvc.ListUnallocatedByRole(c, roleID, pageNum, pageSize, filter)
	if err != nil {
		log.Printf("[ERROR] 查询未分配用户列表失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, pageResult)
}

// CancelAuthUser 取消单个用户的角色授权，对标原项目 SysRoleController.cancelAuthUser()
func (h *RoleHandler) CancelAuthUser(c *gin.Context) {
	var body struct {
		UserID int64 `json:"userId" binding:"required"`
		RoleID int64 `json:"roleId" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}

	if err := h.roleSvc.CancelSingleAuthUser(c, body.UserID, body.RoleID); err != nil {
		if errors.Is(err, service.ErrRoleCannotEditAdmin) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		if errors.Is(err, service.ErrRoleNoDataScope) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 取消授权用户失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// CancelAuthUserAll 批量取消用户的角色授权，对标原项目 SysRoleController.cancelAuthUserAll()
func (h *RoleHandler) CancelAuthUserAll(c *gin.Context) {
	roleID, err := conv.ParseInt64(c.Query("roleId"), 0)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("roleId 参数格式错误"))
		return
	}
	userIDsStr := c.Query("userIds")
	if userIDsStr == "" {
		c.JSON(http.StatusOK, response.Error("userIds 参数格式错误"))
		return
	}

	var userIDs []int64
	for _, s := range strings.Split(userIDsStr, ",") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		id, err2 := conv.ParseInt64(s, 0)
		if err2 != nil {
			c.JSON(http.StatusOK, response.Error("userIds 参数格式错误"))
			return
		}
		userIDs = append(userIDs, id)
	}

	if err := h.roleSvc.CancelAuthUsers(c, roleID, userIDs); err != nil {
		if errors.Is(err, service.ErrRoleCannotEditAdmin) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		if errors.Is(err, service.ErrRoleNoDataScope) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 批量取消授权失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// SelectAuthUserAll 批量选择用户授权，对标原项目 SysRoleController.selectAuthUserAll()
func (h *RoleHandler) SelectAuthUserAll(c *gin.Context) {
	roleID, err := conv.ParseInt64(c.Query("roleId"), 0)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("roleId 参数格式错误"))
		return
	}
	userIDsStr := c.Query("userIds")
	if userIDsStr == "" {
		c.JSON(http.StatusOK, response.Error("userIds 参数格式错误"))
		return
	}

	var userIDs []int64
	for _, s := range strings.Split(userIDsStr, ",") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		id, err2 := conv.ParseInt64(s, 0)
		if err2 != nil {
			c.JSON(http.StatusOK, response.Error("userIds 参数格式错误"))
			return
		}
		userIDs = append(userIDs, id)
	}

	if err := h.roleSvc.BatchAuthUsers(c, roleID, userIDs); err != nil {
		if errors.Is(err, service.ErrRoleCannotEditAdmin) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		if errors.Is(err, service.ErrRoleNoDataScope) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 批量授权用户失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// formatRoleTime 将时间指针转为字符串
func formatRoleTime(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}
