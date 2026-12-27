package handler

import (
	"errors"
	"io"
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

// UserHandler 用户管理请求处理器
type UserHandler struct {
	userSvc *service.UserService
}

// NewUserHandler 创建用户管理处理器
func NewUserHandler(userSvc *service.UserService) *UserHandler {
	return &UserHandler{userSvc: userSvc}
}

// List 处理用户列表查询请求，对标原项目 SysUserController.list()
// @Summary 分页查询用户列表
// @Description 按用户名称、手机号码模糊搜索，按状态和部门编号精确过滤，可按创建时间范围筛选并分页返回
// @Tags 用户管理
// @Produce json
// @Param userName query string false "用户名称（模糊搜索）"
// @Param status query string false "状态 0正常 1停用"
// @Param phonenumber query string false "手机号码（模糊搜索）"
// @Param deptId query int false "部门编号"
// @Param beginTime query string false "创建时间起始日期 YYYY-MM-DD"
// @Param endTime query string false "创建时间结束日期 YYYY-MM-DD"
// @Param pageNum query int false "页码" default(1)
// @Param pageSize query int false "每页条数" default(10)
// @Success 200 {object} response.PageResult{rows=[]model.SysUser} "查询成功"
// @Router /system/user/list [get]
// @Security BearerAuth
func (h *UserHandler) List(c *gin.Context) {
	// 解析分页参数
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

	// 解析过滤条件
	filter := repository.UserFilter{
		UserName:    c.Query("userName"),
		Status:      c.Query("status"),
		Phonenumber: c.Query("phonenumber"),
	}

	// deptId：空字符串 → nil，有值 → 解析后取地址
	if deptIDStr := c.Query("deptId"); deptIDStr != "" {
		deptID, err := conv.ParseInt64(deptIDStr, 0)
		if err != nil {
			c.JSON(http.StatusOK, response.Error("deptId 参数格式错误"))
			return
		}
		filter.DeptID = &deptID
	}

	// beginTime / endTime 时间范围
	if beginTimeStr := c.Query("beginTime"); beginTimeStr != "" {
		t, err := time.Parse("2006-01-02", beginTimeStr)
		if err != nil {
			c.JSON(http.StatusOK, response.Error("beginTime 参数格式错误，应为 yyyy-MM-dd"))
			return
		}
		filter.BeginTime = t
	}
	if endTimeStr := c.Query("endTime"); endTimeStr != "" {
		t, err := time.Parse("2006-01-02", endTimeStr)
		if err != nil {
			c.JSON(http.StatusOK, response.Error("endTime 参数格式错误，应为 yyyy-MM-dd"))
			return
		}
		filter.EndTime = t
	}

	// 调用 Service 层分页查询
	pageResult, err := h.userSvc.ListUsers(c, pageNum, pageSize, filter)
	if err != nil {
		// 内部日志打印详细信息用于排查
		log.Printf("[ERROR] 查询用户列表失败: %v", err)
		// 对外只返回通用错误提示，不暴露数据库/系统内部细节
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, pageResult)
}

// GetInfo 处理用户详情查询请求，对标原项目 SysUserController.getInfo()
// 路由 GET /system/user/{userId} 或 GET /system/user/
// @Summary 查询用户详情
// @Description 返回结构固定包含 user、roles、posts，当前 roles 和 posts 均为空数组。传入 userId 时返回用户详情，缺省 userId 时用于新增页面初始化且 user 为 null
// @Tags 用户管理
// @Produce json
// @Param userId path int true "用户编号"
// @Success 200 {object} response.Response{data=object{user=model.SysUser,roles=[]string,posts=[]string}} "查询成功"
// @Router /system/user/{userId} [get]
// @Router /system/user/ [get]
// @Security BearerAuth
func (h *UserHandler) GetInfo(c *gin.Context) {
	userIDStr := c.Param("userId")

	// 无 userId 时返回空用户信息（对应原项目新增页面初始化场景）
	if userIDStr == "" {
		c.JSON(http.StatusOK, response.Success(map[string]interface{}{
			"user":  nil,
			"roles": []interface{}{},
			"posts": []interface{}{},
		}))
		return
	}

	userID, err := conv.ParseInt64(userIDStr, 0)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("userId 参数格式错误"))
		return
	}

	user, err := h.userSvc.GetUserDetail(c, userID)
	if err != nil {
		log.Printf("[ERROR] 查询用户详情失败: %v", err)
		// 用 errors.Is 判断哨兵错误，不靠字符串比较
		if errors.Is(err, service.ErrNoPermission) {
			c.JSON(http.StatusOK, response.Error("没有权限访问该用户数据"))
			return
		}
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(map[string]interface{}{
		"user":  user,
		"roles": []interface{}{},
		"posts": []interface{}{},
	}))
}

// Add 处理新增用户请求，对标原项目 SysUserController.add()
// 路由 POST /system/user
// @Summary 新增用户
// @Description 新增用户，userName、nickName、password 必填，密码长度为 5 至 20 字节
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param body body model.CreateUserBody true "新增用户请求体"
// @Success 200 {object} response.Response "操作成功"
// @Router /system/user [post]
// @Security BearerAuth
func (h *UserHandler) Add(c *gin.Context) {
	var body model.CreateUserBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}

	err := h.userSvc.InsertUser(c, &body)
	if err != nil {
		if errors.Is(err, service.ErrUserNameDuplicate) || errors.Is(err, service.ErrInvalidUserPassword) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		if errors.Is(err, service.ErrPhoneDuplicate) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		if errors.Is(err, service.ErrEmailDuplicate) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 新增用户失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// Edit 处理编辑用户请求，对标原项目 SysUserController.edit()
// 路由 PUT /system/user
// @Summary 编辑用户
// @Description 编辑用户资料，password 为空表示不修改密码。传入非空 password 时还需额外具备 system:user:resetPwd 权限
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param body body model.UpdateUserBody true "编辑用户请求体"
// @Success 200 {object} response.Response "操作成功"
// @Router /system/user [put]
// @Security BearerAuth
func (h *UserHandler) Edit(c *gin.Context) {
	var body model.UpdateUserBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}

	err := h.userSvc.UpdateUser(c, &body)
	if err != nil {
		if errors.Is(err, service.ErrCannotEditAdmin) || errors.Is(err, service.ErrInvalidUserPassword) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		if errors.Is(err, service.ErrNoPermission) {
			c.JSON(http.StatusOK, response.Error("没有权限访问该用户数据"))
			return
		}
		if errors.Is(err, service.ErrUserNameDuplicate) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		if errors.Is(err, service.ErrPhoneDuplicate) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		if errors.Is(err, service.ErrEmailDuplicate) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 编辑用户失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// Remove 处理逻辑删除用户请求，对标原项目 SysUserController.remove()
// 路由 DELETE /system/user/:userIds，userIds 为逗号分隔的多个用户ID
// @Summary 删除用户
// @Description 按用户编号逻辑删除用户，多个编号用逗号分隔。不能删除当前登录用户和超级管理员
// @Tags 用户管理
// @Produce json
// @Param userIds path string true "用户编号，多个用逗号分隔"
// @Success 200 {object} response.Response "操作成功"
// @Router /system/user/{userIds} [delete]
// @Security BearerAuth
func (h *UserHandler) Remove(c *gin.Context) {
	userIDsStr := c.Param("userIds")

	// 按逗号拆分并解析为 []int64
	var userIds []int64
	for _, s := range strings.Split(userIDsStr, ",") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		id, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			c.JSON(http.StatusOK, response.Error("userIds 参数格式错误"))
			return
		}
		userIds = append(userIds, id)
	}

	// 参数为空时返回错误
	if len(userIds) == 0 {
		c.JSON(http.StatusOK, response.Error("userIds 参数格式错误"))
		return
	}

	err := h.userSvc.DeleteUsers(c, userIds)
	if err != nil {
		if errors.Is(err, service.ErrCannotDeleteSelf) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		if errors.Is(err, service.ErrCannotEditAdmin) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		if errors.Is(err, service.ErrNoPermission) {
			c.JSON(http.StatusOK, response.Error("没有权限访问该用户数据"))
			return
		}
		log.Printf("[ERROR] 删除用户失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// ResetPwd 处理密码重置请求，对标原项目 SysUserController.resetPwd()
// 路由 PUT /system/user/resetPwd
// @Summary 重置用户密码
// @Description 需要 system:user:resetPwd 权限，新密码长度为 5 至 20 字节
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param body body model.ResetPwdBody true "重置密码请求体"
// @Success 200 {object} response.Response "操作成功"
// @Router /system/user/resetPwd [put]
// @Security BearerAuth
func (h *UserHandler) ResetPwd(c *gin.Context) {
	var body model.ResetPwdBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}

	err := h.userSvc.ResetUserPassword(c, body.UserID, body.Password)
	if err != nil {
		if errors.Is(err, service.ErrCannotEditAdmin) || errors.Is(err, service.ErrInvalidUserPassword) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		if errors.Is(err, service.ErrNoPermission) {
			c.JSON(http.StatusOK, response.Error("没有权限访问该用户数据"))
			return
		}
		log.Printf("[ERROR] 重置密码失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// ChangeStatus 处理状态修改请求，对标原项目 SysUserController.changeStatus()
// 路由 PUT /system/user/changeStatus
// @Summary 修改用户状态
// @Description 修改指定用户的启用状态
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param body body model.ChangeStatusBody true "修改用户状态请求体"
// @Success 200 {object} response.Response "操作成功"
// @Router /system/user/changeStatus [put]
// @Security BearerAuth
func (h *UserHandler) ChangeStatus(c *gin.Context) {
	var body model.ChangeStatusBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}

	err := h.userSvc.UpdateUserStatus(c, body.UserID, body.Status)
	if err != nil {
		if errors.Is(err, service.ErrCannotEditAdmin) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		if errors.Is(err, service.ErrNoPermission) {
			c.JSON(http.StatusOK, response.Error("没有权限访问该用户数据"))
			return
		}
		log.Printf("[ERROR] 修改状态失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// Export 处理用户数据导出请求，对标原项目 SysUserController.export()
// 路由 POST /system/user/export
// @Summary 导出用户数据
// @Description 按筛选条件导出全部用户为 Excel 文件
// @Tags 用户管理
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param userName query string false "用户名称（模糊搜索）"
// @Param status query string false "状态 0正常 1停用"
// @Param phonenumber query string false "手机号码（模糊搜索）"
// @Param deptId query int false "部门编号"
// @Param beginTime query string false "创建时间起始日期 YYYY-MM-DD"
// @Param endTime query string false "创建时间结束日期 YYYY-MM-DD"
// @Success 200 {file} file "用户数据.xlsx"
// @Router /system/user/export [post]
// @Security BearerAuth
func (h *UserHandler) Export(c *gin.Context) {
	// 解析过滤条件（跟 List 一样的参数，但不需要 pageNum/pageSize）
	filter := repository.UserFilter{
		UserName:    c.Query("userName"),
		Status:      c.Query("status"),
		Phonenumber: c.Query("phonenumber"),
	}

	// deptId
	if deptIDStr := c.Query("deptId"); deptIDStr != "" {
		deptID, err := conv.ParseInt64(deptIDStr, 0)
		if err != nil {
			c.JSON(http.StatusOK, response.Error("deptId 参数格式错误"))
			return
		}
		filter.DeptID = &deptID
	}

	// beginTime / endTime
	if beginTimeStr := c.Query("beginTime"); beginTimeStr != "" {
		t, err := time.Parse("2006-01-02", beginTimeStr)
		if err != nil {
			c.JSON(http.StatusOK, response.Error("beginTime 参数格式错误，应为 yyyy-MM-dd"))
			return
		}
		filter.BeginTime = t
	}
	if endTimeStr := c.Query("endTime"); endTimeStr != "" {
		t, err := time.Parse("2006-01-02", endTimeStr)
		if err != nil {
			c.JSON(http.StatusOK, response.Error("endTime 参数格式错误，应为 yyyy-MM-dd"))
			return
		}
		filter.EndTime = t
	}

	// 调用 Service 层导出
	data, err := h.userSvc.ExportUsers(c, filter)
	if err != nil {
		log.Printf("[ERROR] 导出用户数据失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	// 设置 Excel 文件下载响应头
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=用户数据.xlsx")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}

// ImportData 处理用户数据导入请求，对标原项目 SysUserController.importData()
// 路由 POST /system/user/importData
// @Summary 导入用户数据
// @Description 上传用户 Excel 文件导入用户。updateSupport 为 true 时覆盖已存在用户，覆盖时如密码列非空还需额外具备 system:user:resetPwd 权限
// @Tags 用户管理
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "用户数据 Excel 文件"
// @Param updateSupport formData bool false "是否覆盖已存在用户，true 为覆盖"
// @Success 200 {object} response.Response "导入成功，msg 为导入结果统计"
// @Router /system/user/importData [post]
// @Security BearerAuth
func (h *UserHandler) ImportData(c *gin.Context) {
	// 接收上传的 Excel 文件
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusOK, response.Error("请选择要上传的Excel文件"))
		return
	}

	// 打开文件
	src, err := file.Open()
	if err != nil {
		log.Printf("[ERROR] 打开上传文件失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}
	defer src.Close()

	// 读取文件内容
	fileData, err := io.ReadAll(src)
	if err != nil {
		log.Printf("[ERROR] 读取上传文件失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	// 获取是否更新已存在用户
	updateSupport := c.PostForm("updateSupport") == "true"

	// 解析 Excel 数据
	rows, err := excel.ImportExcel(fileData)
	if err != nil {
		log.Printf("[ERROR] 解析Excel文件失败: %v", err)
		c.JSON(http.StatusOK, response.Error("Excel文件解析失败"))
		return
	}

	if len(rows) == 0 {
		c.JSON(http.StatusOK, response.Error("Excel文件中没有数据"))
		return
	}

	// 调用 Service 层导入
	message, err := h.userSvc.ImportUsers(c, rows, updateSupport)
	if err != nil {
		log.Printf("[ERROR] 导入用户数据失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.SuccessWithMsg(message, nil))
}

// ImportTemplate 处理导入模板下载请求，对标原项目 SysUserController.importTemplate()
// 路由 POST /system/user/importTemplate
// @Summary 下载用户导入模板
// @Description 生成并下载仅含表头的用户数据导入 Excel 模板
// @Tags 用户管理
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Success 200 {file} file "用户导入模板.xlsx"
// @Router /system/user/importTemplate [post]
// @Security BearerAuth
func (h *UserHandler) ImportTemplate(c *gin.Context) {
	// 构建模板表头（仅含用户可填写的字段）
	headers := []string{"用户名称", "昵称", "邮箱", "手机号码", "性别", "状态", "密码"}

	// 生成只含表头不含数据的 Excel 文件
	data, err := excel.ExportExcel(headers, [][]string{}, "用户数据")
	if err != nil {
		log.Printf("[ERROR] 生成导入模板失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	// 设置 Excel 文件下载响应头
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=用户导入模板.xlsx")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}
