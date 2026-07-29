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
func (h *UserHandler) Add(c *gin.Context) {
	var body model.CreateUserBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}

	err := h.userSvc.InsertUser(c, &body)
	if err != nil {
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
		log.Printf("[ERROR] 新增用户失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// Edit 处理编辑用户请求，对标原项目 SysUserController.edit()
// 路由 PUT /system/user
func (h *UserHandler) Edit(c *gin.Context) {
	var body model.UpdateUserBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}

	err := h.userSvc.UpdateUser(c, &body)
	if err != nil {
		if errors.Is(err, service.ErrCannotEditAdmin) {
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
func (h *UserHandler) ResetPwd(c *gin.Context) {
	var body model.ResetPwdBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}

	err := h.userSvc.ResetUserPassword(c, body.UserID, body.Password)
	if err != nil {
		if errors.Is(err, service.ErrCannotEditAdmin) {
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
