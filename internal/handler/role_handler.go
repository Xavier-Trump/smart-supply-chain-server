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
// @Summary 分页查询角色列表
// @Description 按角色名称和权限字符模糊搜索，支持状态及创建时间范围筛选，按显示顺序升序分页返回
// @Tags 角色管理
// @Produce json
// @Param roleName query string false "角色名称，模糊匹配"
// @Param roleKey query string false "权限字符，模糊匹配"
// @Param status query string false "状态 0正常 1停用"
// @Param beginTime query string false "创建时间起始日期（YYYY-MM-DD）"
// @Param endTime query string false "创建时间结束日期（YYYY-MM-DD）"
// @Param pageNum query int false "页码" default(1)
// @Param pageSize query int false "每页条数" default(10)
// @Success 200 {object} response.PageResult{rows=[]model.SysRole} "查询成功"
// @Router /system/role/list [get]
// @Security BearerAuth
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
// @Summary 获取角色下拉选项
// @Description 不分页返回全部未删除角色，用于角色选择及分配场景
// @Tags 角色管理
// @Produce json
// @Success 200 {object} response.Response{data=[]model.SysRole} "查询成功"
// @Router /system/role/optionselect [get]
// @Security BearerAuth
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
// @Summary 查询角色详情
// @Description 按角色ID查询角色详情，并校验当前用户的数据范围权限
// @Tags 角色管理
// @Produce json
// @Param roleId path int true "角色ID"
// @Success 200 {object} response.Response{data=model.SysRole} "查询成功"
// @Router /system/role/{roleId} [get]
// @Security BearerAuth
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
// @Summary 新增角色
// @Description 新增角色并写入角色菜单关联，角色名称和权限字符不可重复
// @Tags 角色管理
// @Accept json
// @Produce json
// @Param body body model.CreateRoleBody true "新增角色请求体"
// @Success 200 {object} response.Response "操作成功"
// @Router /system/role [post]
// @Security BearerAuth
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
// @Summary 修改角色
// @Description 修改角色基础信息并重建角色菜单关联，角色名称和权限字符不可重复
// @Tags 角色管理
// @Accept json
// @Produce json
// @Param body body model.UpdateRoleBody true "修改角色请求体"
// @Success 200 {object} response.Response "操作成功"
// @Router /system/role [put]
// @Security BearerAuth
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
// @Summary 分配角色数据权限
// @Description 设置角色的数据范围，并按请求中的部门ID重建角色与部门关联
// @Tags 角色管理
// @Accept json
// @Produce json
// @Param body body model.DataScopeBody true "分配数据权限请求体"
// @Success 200 {object} response.Response "操作成功"
// @Router /system/role/dataScope [put]
// @Security BearerAuth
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
// @Summary 修改角色状态
// @Description 修改指定角色的启用或停用状态
// @Tags 角色管理
// @Accept json
// @Produce json
// @Param body body model.RoleStatusBody true "修改角色状态请求体"
// @Success 200 {object} response.Response "操作成功"
// @Router /system/role/changeStatus [put]
// @Security BearerAuth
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
// @Summary 删除角色
// @Description 逻辑删除一个或多个角色，多个角色ID以逗号分隔，已分配用户或受保护的超级管理员角色不可删除
// @Tags 角色管理
// @Produce json
// @Param roleIds path string true "角色ID，多个用逗号分隔"
// @Success 200 {object} response.Response "操作成功"
// @Router /system/role/{roleIds} [delete]
// @Security BearerAuth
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
// @Summary 导出角色列表
// @Description 按角色名称、权限字符和状态筛选并导出全部匹配角色为 Excel 文件
// @Tags 角色管理
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param roleName query string false "角色名称，模糊匹配"
// @Param roleKey query string false "权限字符，模糊匹配"
// @Param status query string false "状态 0正常 1停用"
// @Success 200 {file} file "角色数据 Excel 文件"
// @Router /system/role/export [post]
// @Security BearerAuth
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
// @Summary 查询角色部门树
// @Description 按角色ID返回角色已关联的部门ID集合及完整部门树
// @Tags 角色管理
// @Produce json
// @Param roleId path int true "角色ID"
// @Success 200 {object} response.Response{data=object{checkedKeys=[]int64,depts=[]service.TreeSelect}} "查询成功"
// @Router /system/role/deptTree/{roleId} [get]
// @Security BearerAuth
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
// @Summary 查询已分配指定角色的用户列表
// @Description 分页查询已分配指定角色的用户，支持用户名和手机号模糊筛选
// @Tags 角色管理
// @Produce json
// @Param roleId query int true "角色ID"
// @Param userName query string false "用户名，模糊匹配"
// @Param phonenumber query string false "手机号，模糊匹配"
// @Param pageNum query int false "页码" default(1)
// @Param pageSize query int false "每页条数" default(10)
// @Success 200 {object} response.PageResult{rows=[]model.SysUser} "查询成功"
// @Router /system/role/authUser/allocatedList [get]
// @Security BearerAuth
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
// @Summary 查询未分配指定角色的用户列表
// @Description 分页查询尚未分配指定角色的用户，支持用户名和手机号模糊筛选
// @Tags 角色管理
// @Produce json
// @Param roleId query int true "角色ID"
// @Param userName query string false "用户名，模糊匹配"
// @Param phonenumber query string false "手机号，模糊匹配"
// @Param pageNum query int false "页码" default(1)
// @Param pageSize query int false "每页条数" default(10)
// @Success 200 {object} response.PageResult{rows=[]model.SysUser} "查询成功"
// @Router /system/role/authUser/unallocatedList [get]
// @Security BearerAuth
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
// @Summary 取消单个用户的角色授权
// @Description 取消指定用户与指定角色的授权关系
// @Tags 角色管理
// @Accept json
// @Produce json
// @Param body body model.SysUserRole true "用户角色关联，userId 和 roleId 必填"
// @Success 200 {object} response.Response "操作成功"
// @Router /system/role/authUser/cancel [put]
// @Security BearerAuth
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
// @Summary 批量取消用户角色授权
// @Description 为指定角色批量取消多个用户的角色授权
// @Tags 角色管理
// @Produce json
// @Param roleId query int true "角色ID"
// @Param userIds query string true "用户ID，多个用逗号分隔"
// @Success 200 {object} response.Response "操作成功"
// @Router /system/role/authUser/cancelAll [put]
// @Security BearerAuth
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
// @Summary 批量授权用户角色
// @Description 为指定角色批量授权多个用户
// @Tags 角色管理
// @Produce json
// @Param roleId query int true "角色ID"
// @Param userIds query string true "用户ID，多个用逗号分隔"
// @Success 200 {object} response.Response "操作成功"
// @Router /system/role/authUser/selectAll [put]
// @Security BearerAuth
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
