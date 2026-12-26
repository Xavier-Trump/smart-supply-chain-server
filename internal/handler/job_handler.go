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
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/utils/conv"
	"github.com/gin-gonic/gin"
)

// JobHandler 定时任务及执行日志请求处理器
type JobHandler struct {
	jobSvc *service.JobService
}

// NewJobHandler 创建定时任务处理器
func NewJobHandler(jobSvc *service.JobService) *JobHandler {
	return &JobHandler{jobSvc: jobSvc}
}

// jobBody 限定新增和编辑定时任务时可绑定的字段
type jobBody struct {
	JobID          int64  `json:"jobId"`
	JobName        string `json:"jobName"`
	JobGroup       string `json:"jobGroup"`
	InvokeTarget   string `json:"invokeTarget"`
	CronExpression string `json:"cronExpression"`
	Concurrent     string `json:"concurrent"`
	Remark         string `json:"remark"`
}

// jobStatusBody 修改任务状态请求体
type jobStatusBody struct {
	JobID  int64  `json:"jobId"`
	Status string `json:"status"`
}

// jobRunBody 立即运行任务请求体
type jobRunBody struct {
	JobID int64 `json:"jobId"`
}

// jobError 只向前端返回已知的定时任务业务错误
func jobError(c *gin.Context, err error) {
	for _, target := range []error{
		service.ErrJobNotFound,
		service.ErrJobInvalid,
		service.ErrJobCron,
		service.ErrJobTarget,
		service.ErrJobRunning,
		service.ErrJobFailed,
	} {
		if errors.Is(err, target) {
			c.JSON(http.StatusOK, response.Error(target.Error()))
			return
		}
	}
	log.Printf("[ERROR] 定时任务处理失败: %v", err)
	c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
}

// jobActor 从登录会话中读取操作人
func jobActor(c *gin.Context) (string, bool) {
	value, exists := c.Get("loginUser")
	if !exists {
		c.JSON(http.StatusOK, response.Error("认证失败，无法访问系统资源"))
		return "", false
	}
	loginUser, ok := value.(*model.LoginUser)
	if !ok || loginUser == nil || strings.TrimSpace(loginUser.UserName) == "" {
		c.JSON(http.StatusOK, response.Error("认证失败，无法访问系统资源"))
		return "", false
	}
	return loginUser.UserName, true
}

// bindJob 解析新增或编辑任务的 JSON 请求体
func bindJob(c *gin.Context) (*model.SysJob, bool) {
	var body jobBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return nil, false
	}
	return &model.SysJob{
		JobID:          body.JobID,
		JobName:        body.JobName,
		JobGroup:       body.JobGroup,
		InvokeTarget:   body.InvokeTarget,
		CronExpression: body.CronExpression,
		Concurrent:     body.Concurrent,
		Remark:         body.Remark,
	}, true
}

// parseJobFilter 任务列表、日志列表和导出共用的筛选条件
func parseJobFilter(c *gin.Context) (repository.JobFilter, bool) {
	filter := repository.JobFilter{
		JobName:      c.Query("jobName"),
		JobGroup:     c.Query("jobGroup"),
		Status:       c.Query("status"),
		InvokeTarget: c.Query("invokeTarget"),
	}
	if filter.Status != "" && filter.Status != "0" && filter.Status != "1" {
		c.JSON(http.StatusOK, response.Error("status 参数格式错误"))
		return filter, false
	}

	beginTime, err := logTime(c, "beginTime")
	if err != nil {
		c.JSON(http.StatusOK, response.Error("beginTime 参数格式错误"))
		return filter, false
	}
	endTime, err := logTime(c, "endTime")
	if err != nil || (!endTime.IsZero() && !beginTime.IsZero() && !endTime.After(beginTime)) {
		c.JSON(http.StatusOK, response.Error("结束时间格式错误或早于开始时间"))
		return filter, false
	}
	if !beginTime.IsZero() {
		filter.BeginTime = &beginTime
	}
	if !endTime.IsZero() {
		filter.EndTime = &endTime
	}
	return filter, true
}

func formatJobTime(value *time.Time) string {
	if value == nil {
		return ""
	}
	return value.Format(time.DateTime)
}

func jobConcurrentLabel(value string) string {
	switch value {
	case "0":
		return "允许"
	case "1":
		return "禁止"
	default:
		return value
	}
}

func jobStatusLabel(value string) string {
	switch value {
	case "0":
		return "正常"
	case "1":
		return "暂停"
	default:
		return value
	}
}

// List 分页查询定时任务
// @Summary 分页查询定时任务
// @Tags 定时任务
// @Produce json
// @Param jobName query string false "任务名称"
// @Param jobGroup query string false "任务组名"
// @Param status query string false "任务状态 0正常 1暂停"
// @Param invokeTarget query string false "调用目标字符串"
// @Param params[beginTime] query string false "开始时间"
// @Param params[endTime] query string false "结束时间"
// @Param pageNum query int false "页码" default(1)
// @Param pageSize query int false "每页条数" default(10)
// @Success 200 {object} response.PageResult "查询成功"
// @Router /monitor/job/list [get]
// @Security BearerAuth
func (h *JobHandler) List(c *gin.Context) {
	page, size, ok := parsePageParams(c)
	if !ok {
		return
	}
	filter, ok := parseJobFilter(c)
	if !ok {
		return
	}
	jobs, total, err := h.jobSvc.List(filter, page, size)
	if err != nil {
		jobError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.Page(total, jobs))
}

// GetInfo 根据任务编号查询定时任务详情
// @Summary 查询定时任务详情
// @Tags 定时任务
// @Produce json
// @Param jobId path int true "任务编号"
// @Success 200 {object} response.Response{data=model.SysJob} "查询成功"
// @Router /monitor/job/{jobId} [get]
// @Security BearerAuth
func (h *JobHandler) GetInfo(c *gin.Context) {
	jobID, err := conv.ParseInt64(c.Param("jobId"), 0)
	if err != nil || jobID <= 0 {
		c.JSON(http.StatusOK, response.Error("jobId 参数格式错误"))
		return
	}
	job, err := h.jobSvc.Get(jobID)
	if err != nil {
		jobError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.Success(job))
}

// Add 新增定时任务
// @Summary 新增定时任务
// @Tags 定时任务
// @Accept json
// @Produce json
// @Param body body jobBody true "定时任务信息，新增后默认暂停"
// @Success 200 {object} response.Response "操作成功"
// @Router /monitor/job [post]
// @Security BearerAuth
func (h *JobHandler) Add(c *gin.Context) {
	job, ok := bindJob(c)
	if !ok {
		return
	}
	actor, ok := jobActor(c)
	if !ok {
		return
	}
	if err := h.jobSvc.Create(job, actor); err != nil {
		jobError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.Success(nil))
}

// Edit 编辑定时任务
// @Summary 修改定时任务
// @Tags 定时任务
// @Accept json
// @Produce json
// @Param body body jobBody true "定时任务信息，保留原启停状态"
// @Success 200 {object} response.Response "操作成功"
// @Router /monitor/job [put]
// @Security BearerAuth
func (h *JobHandler) Edit(c *gin.Context) {
	job, ok := bindJob(c)
	if !ok {
		return
	}
	actor, ok := jobActor(c)
	if !ok {
		return
	}
	if err := h.jobSvc.Update(job, actor); err != nil {
		jobError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.Success(nil))
}

// ChangeStatus 修改定时任务状态
// @Summary 修改定时任务状态
// @Tags 定时任务
// @Accept json
// @Produce json
// @Param body body jobStatusBody true "任务编号和状态"
// @Success 200 {object} response.Response "操作成功"
// @Router /monitor/job/changeStatus [put]
// @Security BearerAuth
func (h *JobHandler) ChangeStatus(c *gin.Context) {
	var body jobStatusBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}
	actor, ok := jobActor(c)
	if !ok {
		return
	}
	if err := h.jobSvc.ChangeStatus(body.JobID, body.Status, actor); err != nil {
		jobError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.Success(nil))
}

// Run 立即执行一次定时任务
// @Summary 立即运行定时任务
// @Tags 定时任务
// @Accept json
// @Produce json
// @Param body body jobRunBody true "任务编号"
// @Success 200 {object} response.Response "操作成功"
// @Router /monitor/job/run [put]
// @Security BearerAuth
func (h *JobHandler) Run(c *gin.Context) {
	var body jobRunBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}
	if err := h.jobSvc.Run(body.JobID); err != nil {
		jobError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.Success(nil))
}

// Remove 批量删除定时任务
// @Summary 删除定时任务
// @Tags 定时任务
// @Produce json
// @Param jobIds path string true "任务编号，多个用逗号分隔"
// @Success 200 {object} response.Response "操作成功"
// @Router /monitor/job/{jobIds} [delete]
// @Security BearerAuth
func (h *JobHandler) Remove(c *gin.Context) {
	ids, ok := parseIDList(c, "jobIds")
	if !ok {
		return
	}
	if err := h.jobSvc.Delete(ids); err != nil {
		jobError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.Success(nil))
}

// Export 按筛选条件导出定时任务
// @Summary 导出定时任务
// @Tags 定时任务
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param jobName query string false "任务名称"
// @Param jobGroup query string false "任务组名"
// @Param status query string false "任务状态 0正常 1暂停"
// @Param invokeTarget query string false "调用目标字符串"
// @Param params[beginTime] query string false "开始时间"
// @Param params[endTime] query string false "结束时间"
// @Success 200 {file} file "定时任务.xlsx"
// @Router /monitor/job/export [post]
// @Security BearerAuth
func (h *JobHandler) Export(c *gin.Context) {
	filter, ok := parseJobFilter(c)
	if !ok {
		return
	}
	jobs, _, err := h.jobSvc.List(filter, 1, 0)
	if err != nil {
		jobError(c, err)
		return
	}
	headers := []string{
		"任务编号", "任务名称", "任务组名", "调用目标字符串",
		"cron执行表达式", "是否并发执行", "状态",
	}
	rows := make([][]string, 0, len(jobs))
	for _, job := range jobs {
		rows = append(rows, []string{
			strconv.FormatInt(job.JobID, 10),
			job.JobName,
			job.JobGroup,
			job.InvokeTarget,
			job.CronExpression,
			jobConcurrentLabel(job.Concurrent),
			jobStatusLabel(job.Status),
		})
	}
	writeExcelFile(c, "定时任务", headers, rows)
}
