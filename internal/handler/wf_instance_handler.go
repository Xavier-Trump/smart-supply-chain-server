package handler

import (
	"net/http"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"

	"github.com/gin-gonic/gin"
)

// WfInstanceHandler 流程实例 HTTP 处理器
// 对标原项目 FlowInstanceController + FlowDefinitionController.start()
type WfInstanceHandler struct {
	svc *service.WfInstanceService
}

// NewWfInstanceHandler 创建流程实例处理器
func NewWfInstanceHandler(svc *service.WfInstanceService) *WfInstanceHandler {
	return &WfInstanceHandler{svc: svc}
}

// StartBy 发起流程
// POST /flowable/instance/startBy/:procDefId
// 对标原项目 FlowDefinitionController.start(procDefId, variables)
//
// 请求体：{"days": 3, "reason": "请假"} 等流程变量
// @Summary 发起流程
// @Description 按流程定义ID发起新流程实例，请求体为流程变量（Map），用于网关条件计算与表单数据，允许空 body
// @Tags 流程实例
// @Accept json
// @Produce json
// @Param procDefId path string true "流程定义ID"
// @Param body body object false "流程变量（Map）" SchemaExample({"days":3,"reason":"请假"})
// @Success 200 {object} response.Response "流程启动成功，data 为流程实例详情"
// @Router /flowable/instance/startBy/{procDefId} [post]
// @Security BearerAuth
func (h *WfInstanceHandler) StartBy(c *gin.Context) {
	procDefID := c.Param("procDefId")
	if procDefID == "" {
		c.JSON(http.StatusOK, response.Error("流程定义ID不能为空"))
		return
	}

	// 接收前端传入的流程变量（JSON body）
	var variables map[string]interface{}
	if err := c.ShouldBindJSON(&variables); err != nil {
		// 允许空 body（无需变量）
		variables = make(map[string]interface{})
	}

	pi, err := h.svc.StartProcess(c, procDefID, variables)
	if err != nil {
		if err == service.ErrProcessDefinitionNotFoundOrSuspended {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		c.JSON(http.StatusOK, response.Error("流程启动失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.SuccessWithMsg("流程启动成功", pi))
}

// MyProcess 查询"我发起的流程"列表
// GET /flowable/instance/myProcess
// 对标原项目 FlowTaskServiceImpl.myProcess()
// @Summary 查询我发起的流程列表
// @Description 分页查询当前登录用户发起的流程实例
// @Tags 流程实例
// @Produce json
// @Param keyword query string false "关键字"
// @Param pageNum query int false "页码，默认 1" default(1)
// @Param pageSize query int false "每页条数，默认 10" default(10)
// @Success 200 {object} response.PageResult "查询成功"
// @Router /flowable/instance/myProcess [get]
// @Security BearerAuth
func (h *WfInstanceHandler) MyProcess(c *gin.Context) {
	keyword := c.Query("keyword")
	page := parseIntParam(c, "pageNum", 1)
	pageSize := parseIntParam(c, "pageSize", 10)

	list, total, err := h.svc.GetMyProcessInstances(c, keyword, page, pageSize)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("查询发起流程列表失败"))
		return
	}

	c.JSON(http.StatusOK, response.Page(total, list))
}

// GetInfo 查询流程实例详情
// GET /flowable/instance/:instanceId
// @Summary 查询流程实例详情
// @Description 按流程实例ID查询详情
// @Tags 流程实例
// @Produce json
// @Param instanceId path string true "流程实例ID"
// @Success 200 {object} response.Response "查询成功"
// @Router /flowable/instance/{instanceId} [get]
// @Security BearerAuth
func (h *WfInstanceHandler) GetInfo(c *gin.Context) {
	instanceID := c.Param("instanceId")
	pi, err := h.svc.GetInstanceByID(instanceID)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("流程实例不存在"))
		return
	}
	c.JSON(http.StatusOK, response.Success(pi))
}

// Cancel 取消申请
// POST /flowable/instance/cancel
// 对标原项目 FlowTaskServiceImpl.stopProcess()
// @Summary 取消申请
// @Description 发起人取消自己发起的流程实例（仅限未结束实例）
// @Tags 流程实例
// @Accept json
// @Produce json
// @Param body body object true "取消申请请求体" SchemaExample({"instanceId":"proc_xxx"})
// @Success 200 {object} response.Response "取消成功"
// @Router /flowable/instance/cancel [post]
// @Security BearerAuth
func (h *WfInstanceHandler) Cancel(c *gin.Context) {
	var body struct {
		InstanceID string `json:"instanceId" binding:"required"` // 流程实例ID
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("参数格式错误"))
		return
	}

	if err := h.svc.CancelProcess(c, body.InstanceID); err != nil {
		c.JSON(http.StatusOK, response.Error(err.Error()))
		return
	}
	c.JSON(http.StatusOK, response.Success(nil))
}

// Revoke 撤回流程
// POST /flowable/instance/revoke
// 对标原项目 FlowTaskServiceImpl.revokeProcess()
// @Summary 撤回流程
// @Description 撤回已提交的流程实例，退回至发起节点，仅限第一个任务未完成时
// @Tags 流程实例
// @Accept json
// @Produce json
// @Param body body object true "撤回请求体" SchemaExample({"instanceId":"proc_xxx"})
// @Success 200 {object} response.Response "撤回成功"
// @Router /flowable/instance/revoke [post]
// @Security BearerAuth
func (h *WfInstanceHandler) Revoke(c *gin.Context) {
	var body struct {
		InstanceID string `json:"instanceId" binding:"required"` // 流程实例ID
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("参数格式错误"))
		return
	}

	if err := h.svc.RevokeProcess(c, body.InstanceID); err != nil {
		c.JSON(http.StatusOK, response.Error(err.Error()))
		return
	}
	c.JSON(http.StatusOK, response.Success(nil))
}

// Remove 删除流程实例
// DELETE /flowable/instance/:instanceIds
// @Summary 删除流程实例
// @Description 按流程实例ID删除，支持逗号分隔批量删除
// @Tags 流程实例
// @Produce json
// @Param instanceIds path string true "流程实例ID（多个用逗号分隔）"
// @Success 200 {object} response.Response "删除成功"
// @Router /flowable/instance/{instanceIds} [delete]
// @Security BearerAuth
func (h *WfInstanceHandler) Remove(c *gin.Context) {
	ids := splitIDs(c.Param("instanceIds"))
	for _, id := range ids {
		if err := h.svc.DeleteProcessInstance(id); err != nil {
			c.JSON(http.StatusOK, response.Error("删除失败: "+err.Error()))
			return
		}
	}
	c.JSON(http.StatusOK, response.Success(nil))
}
