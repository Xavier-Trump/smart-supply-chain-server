package handler

import (
	"errors"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/excel"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/utils/conv"
	"github.com/gin-gonic/gin"
)

// LogHandler 登录日志和操作日志请求处理器
type LogHandler struct {
	logSvc *service.LogService
}

// NewLogHandler 创建日志请求处理器
func NewLogHandler(logSvc *service.LogService) *LogHandler {
	return &LogHandler{logSvc: logSvc}
}

// LoginList 对标原项目 SysLogininforController.list()
// @Summary 分页查询登录日志
// @Tags 登录日志
// @Produce json
// @Param ipaddr query string false "登录地址"
// @Param userName query string false "用户名称"
// @Param status query string false "登录状态 0成功 1失败"
// @Param params[beginTime] query string false "开始时间"
// @Param params[endTime] query string false "结束时间"
// @Param orderByColumn query string false "排序字段 loginTime 或 userName"
// @Param isAsc query string false "排序方向 ascending 或 descending"
// @Param pageNum query int false "页码" default(1)
// @Param pageSize query int false "每页条数" default(10)
// @Success 200 {object} response.PageResult "查询成功"
// @Router /monitor/logininfor/list [get]
// @Security BearerAuth
func (h *LogHandler) LoginList(c *gin.Context) {
	filter, ok := parseLogFilter(c, true)
	if !ok {
		return
	}
	page, size, ok := parsePageParams(c)
	if !ok {
		return
	}
	result, err := h.logSvc.ListLogins(page, size, filter)
	writeLogResult(c, "查询登录日志", result, err)
}

// LoginExport 对标原项目 SysLogininforController.export()
// @Summary 按条件导出登录日志
// @Tags 登录日志
// @Produce application/octet-stream
// @Param ipaddr query string false "登录地址"
// @Param userName query string false "用户名称"
// @Param status query string false "登录状态 0成功 1失败"
// @Param params[beginTime] query string false "开始时间"
// @Param params[endTime] query string false "结束时间"
// @Param orderByColumn query string false "排序字段 loginTime 或 userName"
// @Param isAsc query string false "排序方向 ascending 或 descending"
// @Success 200 {file} file "登录日志.xlsx"
// @Router /monitor/logininfor/export [post]
// @Security BearerAuth
func (h *LogHandler) LoginExport(c *gin.Context) {
	filter, ok := parseLogFilter(c, true)
	if !ok {
		return
	}
	list, err := h.logSvc.ExportLogins(filter)
	if err != nil {
		writeLogResult(c, "导出登录日志", nil, err)
		return
	}
	headers := []string{"访问编号", "用户名称", "登录地址", "登录地点", "浏览器", "操作系统", "登录状态", "操作信息", "登录时间"}
	rows := make([][]string, 0, len(list))
	for _, item := range list {
		rows = append(rows, []string{
			strconv.FormatInt(item.InfoID, 10), item.UserName, item.IPAddr, item.LoginLocation,
			item.Browser, item.OS, logStatusLabel(item.Status), item.Msg, item.LoginTime.Format(time.DateTime),
		})
	}
	writeExcelFile(c, "登录日志", headers, rows)
}

// LoginRemove 批量删除登录日志
// @Summary 删除登录日志
// @Tags 登录日志
// @Produce json
// @Param infoIds path string true "访问编号，多个用逗号分隔"
// @Success 200 {object} response.Response "删除成功"
// @Router /monitor/logininfor/{infoIds} [delete]
// @Security BearerAuth
func (h *LogHandler) LoginRemove(c *gin.Context) {
	ids, ok := parseIDList(c, "infoIds")
	if !ok {
		return
	}
	writeLogResult(c, "删除登录日志", nil, h.logSvc.DeleteLogins(ids))
}

// LoginClean 清空所有登录日志
// @Summary 清空登录日志
// @Tags 登录日志
// @Produce json
// @Success 200 {object} response.Response "清空成功"
// @Router /monitor/logininfor/clean [delete]
// @Security BearerAuth
func (h *LogHandler) LoginClean(c *gin.Context) {
	writeLogResult(c, "清空登录日志", nil, h.logSvc.CleanLogins())
}

// Unlock 对标原项目 SysLogininforController.unlock()
// @Summary 解除用户登录锁定
// @Tags 登录日志
// @Produce json
// @Param userName path string true "用户名称"
// @Success 200 {object} response.Response "解锁成功"
// @Router /monitor/logininfor/unlock/{userName} [get]
// @Security BearerAuth
func (h *LogHandler) Unlock(c *gin.Context) {
	name := c.Param("userName")
	if strings.TrimSpace(name) == "" {
		c.JSON(http.StatusOK, response.Error("用户名称不能为空"))
		return
	}
	c.Header("Cache-Control", "no-store")
	writeLogResult(c, "解锁用户", nil, h.logSvc.Unlock(c.Request.Context(), name))
}

// OperList 对标原项目 SysOperlogController.list()
// @Summary 分页查询操作日志
// @Tags 操作日志
// @Produce json
// @Param operIp query string false "操作地址"
// @Param operName query string false "操作人员"
// @Param title query string false "系统模块"
// @Param businessType query int false "操作类型"
// @Param status query string false "操作状态 0成功 1失败"
// @Param params[beginTime] query string false "开始时间"
// @Param params[endTime] query string false "结束时间"
// @Param orderByColumn query string false "排序字段 operTime、operName 或 costTime"
// @Param isAsc query string false "排序方向 ascending 或 descending"
// @Param pageNum query int false "页码" default(1)
// @Param pageSize query int false "每页条数" default(10)
// @Success 200 {object} response.PageResult "查询成功"
// @Router /monitor/operlog/list [get]
// @Security BearerAuth
func (h *LogHandler) OperList(c *gin.Context) {
	filter, ok := parseLogFilter(c, false)
	if !ok {
		return
	}
	page, size, ok := parsePageParams(c)
	if !ok {
		return
	}
	result, err := h.logSvc.ListOperations(c, page, size, filter)
	writeLogResult(c, "查询操作日志", result, err)
}

// OperExport 对标原项目 SysOperlogController.export()
// @Summary 按条件导出操作日志摘要
// @Tags 操作日志
// @Produce application/octet-stream
// @Param operIp query string false "操作地址"
// @Param operName query string false "操作人员"
// @Param title query string false "系统模块"
// @Param businessType query int false "操作类型"
// @Param status query string false "操作状态 0成功 1失败"
// @Param params[beginTime] query string false "开始时间"
// @Param params[endTime] query string false "结束时间"
// @Param orderByColumn query string false "排序字段 operTime、operName 或 costTime"
// @Param isAsc query string false "排序方向 ascending 或 descending"
// @Success 200 {file} file "操作日志.xlsx"
// @Router /monitor/operlog/export [post]
// @Security BearerAuth
func (h *LogHandler) OperExport(c *gin.Context) {
	filter, ok := parseLogFilter(c, false)
	if !ok {
		return
	}
	list, err := h.logSvc.ExportOperations(filter)
	if err != nil {
		writeLogResult(c, "导出操作日志", nil, err)
		return
	}
	headers := []string{"日志编号", "系统模块", "操作类型", "操作人员", "部门名称", "操作地址", "操作地点", "操作状态", "操作时间", "耗时（毫秒）"}
	rows := make([][]string, 0, len(list))
	for _, item := range list {
		rows = append(rows, []string{
			strconv.FormatInt(item.OperID, 10), item.Title, strconv.Itoa(item.BusinessType), item.OperName,
			item.DeptName, item.OperIP, item.OperLocation, logStatusLabel(strconv.Itoa(item.Status)),
			item.OperTime.Format(time.DateTime), strconv.FormatInt(item.CostTime, 10),
		})
	}
	writeExcelFile(c, "操作日志", headers, rows)
}

// OperRemove 批量删除操作日志
// @Summary 删除操作日志
// @Tags 操作日志
// @Produce json
// @Param operIds path string true "日志编号，多个用逗号分隔"
// @Success 200 {object} response.Response "删除成功"
// @Router /monitor/operlog/{operIds} [delete]
// @Security BearerAuth
func (h *LogHandler) OperRemove(c *gin.Context) {
	ids, ok := parseIDList(c, "operIds")
	if !ok {
		return
	}
	writeLogResult(c, "删除操作日志", nil, h.logSvc.DeleteOperations(ids))
}

// OperClean 清空所有操作日志
// @Summary 清空操作日志
// @Tags 操作日志
// @Produce json
// @Success 200 {object} response.Response "清空成功"
// @Router /monitor/operlog/clean [delete]
// @Security BearerAuth
func (h *LogHandler) OperClean(c *gin.Context) {
	writeLogResult(c, "清空操作日志", nil, h.logSvc.CleanOperations())
}

// parseLogFilter 列表和导出使用相同的过滤与排序规则
func parseLogFilter(c *gin.Context, login bool) (repository.LogFilter, bool) {
	filter := repository.LogFilter{Status: c.Query("status"), OrderByColumn: c.Query("orderByColumn")}
	if login {
		filter.IP = c.Query("ipaddr")
		filter.Name = c.Query("userName")
	} else {
		filter.IP = c.Query("operIp")
		filter.Name = c.Query("operName")
		filter.Title = c.Query("title")
		if raw := c.Query("businessType"); raw != "" {
			value, err := conv.ParseInt(raw, 0)
			if err != nil || value < 0 {
				c.JSON(http.StatusOK, response.Error("businessType 参数格式错误"))
				return filter, false
			}
			filter.BusinessType = &value
		}
	}
	if filter.Status != "" && filter.Status != "0" && filter.Status != "1" {
		c.JSON(http.StatusOK, response.Error("status 参数格式错误"))
		return filter, false
	}
	switch strings.ToLower(c.Query("isAsc")) {
	case "ascending", "asc":
		filter.Ascending = true
	case "descending", "desc", "":
	default:
		c.JSON(http.StatusOK, response.Error("isAsc 参数格式错误"))
		return filter, false
	}
	var err error
	filter.BeginTime, err = logTime(c, "beginTime")
	if err != nil {
		c.JSON(http.StatusOK, response.Error("beginTime 参数格式错误"))
		return filter, false
	}
	filter.EndTime, err = logTime(c, "endTime")
	if err != nil || (!filter.EndTime.IsZero() && !filter.EndTime.After(filter.BeginTime)) {
		c.JSON(http.StatusOK, response.Error("结束时间格式错误或早于开始时间"))
		return filter, false
	}
	return filter, true
}

// logTime 兼容原型的 params[beginTime] 和现有用户管理的 beginTime，结束时间采用开区间以包含毫秒
func logTime(c *gin.Context, key string) (time.Time, error) {
	raw := c.DefaultQuery("params["+key+"]", c.Query(key))
	if raw == "" {
		return time.Time{}, nil
	}
	if len(raw) == len(time.DateOnly) {
		t, err := time.ParseInLocation(time.DateOnly, raw, time.Local)
		if key == "endTime" {
			t = t.AddDate(0, 0, 1)
		}
		return t, err
	}
	t, err := time.ParseInLocation(time.DateTime, raw, time.Local)
	if key == "endTime" {
		t = t.Add(time.Second)
	}
	return t, err
}

// parsePageParams 日志与流程管理列表共用的分页参数校验
func parsePageParams(c *gin.Context) (int, int, bool) {
	page, err := conv.ParseInt(c.Query("pageNum"), 1)
	if err != nil || page <= 0 {
		c.JSON(http.StatusOK, response.Error("pageNum 参数格式错误"))
		return 0, 0, false
	}
	size, err := conv.ParseInt(c.Query("pageSize"), 10)
	if err != nil || size <= 0 || page-1 > math.MaxInt/size {
		c.JSON(http.StatusOK, response.Error("pageSize 参数格式错误或分页范围过大"))
		return 0, 0, false
	}
	return page, size, true
}

func writeLogResult(c *gin.Context, action string, page *response.PageResult, err error) {
	switch {
	case errors.Is(err, repository.ErrLogOrderColumn):
		c.JSON(http.StatusOK, response.Error(err.Error()))
	case err != nil:
		log.Printf("[ERROR] %s失败: %v", action, err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
	case page != nil:
		c.JSON(http.StatusOK, page)
	default:
		c.JSON(http.StatusOK, response.Success(nil))
	}
}

func logStatusLabel(status string) string {
	if status == "0" {
		return "成功"
	}
	return "失败"
}

// writeExcelFile 将筛选结果导出为 Excel 附件
func writeExcelFile(c *gin.Context, title string, headers []string, rows [][]string) {
	data, err := excel.ExportExcel(headers, rows, title)
	if err != nil {
		log.Printf("[ERROR] 导出%s失败: %v", title, err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}
	c.Header("Content-Disposition", "attachment; filename="+title+".xlsx")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}
