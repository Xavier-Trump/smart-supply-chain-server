package handler

import (
	"net/http"
	"strconv"

	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/utils/conv"
	"github.com/gin-gonic/gin"
)

func jobLogStatusLabel(value string) string {
	switch value {
	case "0":
		return "正常"
	case "1":
		return "失败"
	default:
		return value
	}
}

// LogList 分页查询定时任务执行日志
// @Summary 分页查询定时任务日志
// @Tags 定时任务日志
// @Produce json
// @Param jobName query string false "任务名称"
// @Param jobGroup query string false "任务组名"
// @Param status query string false "执行状态 0正常 1失败"
// @Param invokeTarget query string false "调用目标字符串"
// @Param params[beginTime] query string false "开始时间"
// @Param params[endTime] query string false "结束时间"
// @Param pageNum query int false "页码" default(1)
// @Param pageSize query int false "每页条数" default(10)
// @Success 200 {object} response.PageResult "查询成功"
// @Router /monitor/jobLog/list [get]
// @Security BearerAuth
func (h *JobHandler) LogList(c *gin.Context) {
	page, size, ok := parsePageParams(c)
	if !ok {
		return
	}
	filter, ok := parseJobFilter(c)
	if !ok {
		return
	}
	logs, total, err := h.jobSvc.ListLogs(filter, page, size)
	if err != nil {
		jobError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.Page(total, logs))
}

// LogInfo 根据日志编号查询定时任务日志详情
// @Summary 查询定时任务日志详情
// @Tags 定时任务日志
// @Produce json
// @Param jobLogId path int true "日志编号"
// @Success 200 {object} response.Response{data=model.SysJobLog} "查询成功"
// @Router /monitor/jobLog/{jobLogId} [get]
// @Security BearerAuth
func (h *JobHandler) LogInfo(c *gin.Context) {
	id, err := conv.ParseInt64(c.Param("jobLogId"), 0)
	if err != nil || id <= 0 {
		c.JSON(http.StatusOK, response.Error("jobLogId 参数格式错误"))
		return
	}
	item, err := h.jobSvc.GetLog(id)
	if err != nil {
		jobError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.Success(item))
}

// LogClean 清空定时任务执行日志
// @Summary 清空定时任务日志
// @Tags 定时任务日志
// @Produce json
// @Success 200 {object} response.Response "操作成功"
// @Router /monitor/jobLog/clean [delete]
// @Security BearerAuth
func (h *JobHandler) LogClean(c *gin.Context) {
	if err := h.jobSvc.CleanLogs(); err != nil {
		jobError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.Success(nil))
}

// LogRemove 批量删除定时任务执行日志
// @Summary 删除定时任务日志
// @Tags 定时任务日志
// @Produce json
// @Param jobLogIds path string true "日志编号，多个用逗号分隔"
// @Success 200 {object} response.Response "操作成功"
// @Router /monitor/jobLog/{jobLogIds} [delete]
// @Security BearerAuth
func (h *JobHandler) LogRemove(c *gin.Context) {
	ids, ok := parseIDList(c, "jobLogIds")
	if !ok {
		return
	}
	if err := h.jobSvc.DeleteLogs(ids); err != nil {
		jobError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.Success(nil))
}

// LogExport 按筛选条件导出定时任务执行日志
// @Summary 导出定时任务日志
// @Tags 定时任务日志
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param jobName query string false "任务名称"
// @Param jobGroup query string false "任务组名"
// @Param status query string false "执行状态 0正常 1失败"
// @Param invokeTarget query string false "调用目标字符串"
// @Param params[beginTime] query string false "开始时间"
// @Param params[endTime] query string false "结束时间"
// @Success 200 {file} file "定时任务调度日志.xlsx"
// @Router /monitor/jobLog/export [post]
// @Security BearerAuth
func (h *JobHandler) LogExport(c *gin.Context) {
	filter, ok := parseJobFilter(c)
	if !ok {
		return
	}
	logs, _, err := h.jobSvc.ListLogs(filter, 1, 0)
	if err != nil {
		jobError(c, err)
		return
	}
	headers := []string{
		"日志编号", "任务编号", "任务名称", "任务组名", "调用目标字符串",
		"日志信息", "执行状态", "异常信息", "创建时间", "耗时（毫秒）",
	}
	rows := make([][]string, 0, len(logs))
	for _, item := range logs {
		rows = append(rows, []string{
			strconv.FormatInt(item.JobLogID, 10),
			strconv.FormatInt(item.JobID, 10),
			item.JobName,
			item.JobGroup,
			item.InvokeTarget,
			item.JobMessage,
			jobLogStatusLabel(item.Status),
			item.ExceptionInfo,
			formatJobTime(item.CreateTime),
			strconv.FormatInt(item.Duration, 10),
		})
	}
	writeExcelFile(c, "定时任务调度日志", headers, rows)
}
