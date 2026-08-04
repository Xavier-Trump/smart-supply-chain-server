package handler

import (
	"errors"
	"net/http"
	"strings"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"

	"github.com/gin-gonic/gin"
)

// WfTaskHandler 流程任务 HTTP 处理器
// 对标原项目 FlowTaskController
type WfTaskHandler struct {
	svc *service.WfTaskService
}

// NewWfTaskHandler 创建流程任务处理器
func NewWfTaskHandler(svc *service.WfTaskService) *WfTaskHandler {
	return &WfTaskHandler{svc: svc}
}

// TodoList 待办列表查询
// GET /flowable/task/todoList
// 对标原项目 FlowTaskController.todoList()
func (h *WfTaskHandler) TodoList(c *gin.Context) {
	keyword := c.Query("keyword")
	page := parseIntParam(c, "pageNum", 1)
	pageSize := parseIntParam(c, "pageSize", 10)

	list, total, err := h.svc.GetTodoList(c, keyword, page, pageSize)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("查询待办列表失败"))
		return
	}
	c.JSON(http.StatusOK, response.Page(total, list))
}

// FinishedList 已办列表查询
// GET /flowable/task/finishedList
// 对标原项目 FlowTaskController.finishedList()
func (h *WfTaskHandler) FinishedList(c *gin.Context) {
	keyword := c.Query("keyword")
	page := parseIntParam(c, "pageNum", 1)
	pageSize := parseIntParam(c, "pageSize", 10)

	list, total, err := h.svc.GetFinishedList(c, keyword, page, pageSize)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("查询已办列表失败"))
		return
	}
	c.JSON(http.StatusOK, response.Page(total, list))
}

// FlowRecord 流程流转记录查询
// GET /flowable/task/flowRecord
// 对标原项目 FlowTaskController.flowRecord()
//
// 入参（query 参数）：procInsId 流程实例ID
// 返回结构：data.flowList 为流转记录数组，按时间倒序（最新在前）
func (h *WfTaskHandler) FlowRecord(c *gin.Context) {
	procInsID := c.Query("procInsId")
	if strings.TrimSpace(procInsID) == "" {
		c.JSON(http.StatusOK, response.Error("流程实例ID不能为空"))
		return
	}

	list, err := h.svc.GetFlowRecord(procInsID)
	if err != nil {
		if errors.Is(err, service.ErrProcessInstanceNotFound) {
			c.JSON(http.StatusOK, response.Warn("流程实例不存在"))
			return
		}
		if errors.Is(err, service.ErrFlowRecordInstEmpty) {
			c.JSON(http.StatusOK, response.Error("流程实例ID不能为空"))
			return
		}
		c.JSON(http.StatusOK, response.Error(err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.Success(gin.H{"flowList": list}))
}

// GetTaskByID 查询单个任务详情（为后续审批做准备）
// GET /flowable/task/:taskId
func (h *WfTaskHandler) GetTaskByID(c *gin.Context) {
	taskID := c.Param("taskId")
	task, err := h.svc.GetTaskInfo(taskID)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("任务不存在"))
		return
	}
	c.JSON(http.StatusOK, response.Success(task))
}

// Complete 审批通过
// POST /flowable/task/complete
// 对标原项目 FlowTaskController.complete()
//
// 请求体：{"taskId": "task_xxx", "comment": "同意", "variables": {"approval": "李四"}}
func (h *WfTaskHandler) Complete(c *gin.Context) {
	var body struct {
		TaskID    string                 `json:"taskId" binding:"required"` // 任务ID
		Comment   string                 `json:"comment"`                   // 审批意见
		Variables map[string]interface{} `json:"variables"`                 // 流程变量（如指定下一节点审批人）
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("参数格式错误：taskId 不能为空"))
		return
	}

	if err := h.svc.CompleteTask(c, body.TaskID, body.Comment, body.Variables); err != nil {
		if err == service.ErrTaskNotFound {
			c.JSON(http.StatusOK, response.Warn("任务不存在或已被处理"))
			return
		}
		c.JSON(http.StatusOK, response.Error("审批失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.SuccessWithMsg("审批通过", nil))
}

// NextFlowNode 审批时获取下一节点预览
// POST /flowable/task/nextFlowNode
// 对标原项目 FlowTaskController.getNextFlowNode()
func (h *WfTaskHandler) NextFlowNode(c *gin.Context) {
	var body struct {
		TaskID string `json:"taskId" binding:"required"` // 当前任务ID
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("参数格式错误：taskId 不能为空"))
		return
	}

	nodes, err := h.svc.PreviewNextNodes(c, body.TaskID)
	if err != nil {
		if err == service.ErrTaskNotFound {
			c.JSON(http.StatusOK, response.Warn("任务不存在或已被处理"))
			return
		}
		c.JSON(http.StatusOK, response.Error("查询下一节点失败: "+err.Error()))
		return
	}

	if len(nodes) == 0 {
		c.JSON(http.StatusOK, response.SuccessWithMsg("流程已完结", nil))
		return
	}
	c.JSON(http.StatusOK, response.Success(nodes))
}

// NextFlowNodeByStart 流程发起时获取下一节点预览
// POST /flowable/task/nextFlowNodeByStart
// 对标原项目 FlowTaskController.getNextFlowNodeByStart()
func (h *WfTaskHandler) NextFlowNodeByStart(c *gin.Context) {
	var body struct {
		DefID     string                 `json:"defId" binding:"required"` // 流程定义ID
		Variables map[string]interface{} `json:"variables"`                // 流程变量（用于网关条件计算）
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("参数格式错误：defId 不能为空"))
		return
	}

	nodes, err := h.svc.PreviewNextNodesByStart(body.DefID, body.Variables)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("查询下一节点失败: "+err.Error()))
		return
	}

	if len(nodes) == 0 {
		c.JSON(http.StatusOK, response.Error("暂未查找到下一任务，请检查流程设计是否正确"))
		return
	}
	c.JSON(http.StatusOK, response.Success(nodes))
}

// Reject 驳回任务
// POST /flowable/task/reject
// 对标原项目 FlowTaskController.taskReject()
//
// 请求体：{"taskId": "task_xxx", "comment": "申请信息不全"}
func (h *WfTaskHandler) Reject(c *gin.Context) {
	var body struct {
		TaskID  string `json:"taskId" binding:"required"` // 任务ID
		Comment string `json:"comment"`                   // 驳回意见
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("参数格式错误：taskId 不能为空"))
		return
	}

	if err := h.svc.RejectTask(c, body.TaskID, body.Comment); err != nil {
		if err == service.ErrTaskNotFound {
			c.JSON(http.StatusOK, response.Warn("任务不存在或已被处理"))
			return
		}
		c.JSON(http.StatusOK, response.Error("驳回失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.SuccessWithMsg("驳回成功", nil))
}

// Return 退回任务
// POST /flowable/task/return
// 对标原项目 FlowTaskController.taskReturn()
//
// 请求体：{"taskId": "task_xxx", "targetKey": "task_manager", "comment": "请重新填写"}
func (h *WfTaskHandler) Return(c *gin.Context) {
	var body struct {
		TaskID    string `json:"taskId" binding:"required"`    // 任务ID
		TargetKey string `json:"targetKey" binding:"required"` // 退回目标节点ID
		Comment   string `json:"comment"`                      // 退回意见
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("参数格式错误：taskId 和 targetKey 不能为空"))
		return
	}

	if err := h.svc.ReturnTask(c, body.TaskID, body.TargetKey, body.Comment); err != nil {
		if err == service.ErrTaskNotFound {
			c.JSON(http.StatusOK, response.Warn("任务不存在或已被处理"))
			return
		}
		c.JSON(http.StatusOK, response.Error("退回失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.SuccessWithMsg("退回成功", nil))
}

// DelegateTask 委派任务
// POST /flowable/task/delegateTask
// 对标原项目 FlowTaskController.delegate()
//
// 请求体：{"taskId": "task_xxx", "assignee": "102"}
func (h *WfTaskHandler) DelegateTask(c *gin.Context) {
	var body struct {
		TaskID   string `json:"taskId" binding:"required"`   // 任务ID
		Assignee string `json:"assignee" binding:"required"` // 被委派人ID
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("参数格式错误：taskId 和 assignee 不能为空"))
		return
	}

	if err := h.svc.DelegateTask(c, body.TaskID, body.Assignee); err != nil {
		if err == service.ErrTaskNotFound {
			c.JSON(http.StatusOK, response.Warn("任务不存在或已被处理"))
			return
		}
		c.JSON(http.StatusOK, response.Error("委派失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.SuccessWithMsg("委派成功", nil))
}

// ResolveTask 归还任务
// POST /flowable/task/resolveTask
// 对标原项目 FlowTaskController.resolveTask()
//
// 请求体：{"taskId": "task_xxx"}
func (h *WfTaskHandler) ResolveTask(c *gin.Context) {
	var body struct {
		TaskID string `json:"taskId" binding:"required"` // 任务ID
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("参数格式错误：taskId 不能为空"))
		return
	}

	if err := h.svc.ResolveTask(c, body.TaskID); err != nil {
		if err == service.ErrTaskNotFound {
			c.JSON(http.StatusOK, response.Warn("任务不存在或已被处理"))
			return
		}
		c.JSON(http.StatusOK, response.Error("归还失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.SuccessWithMsg("归还成功", nil))
}

// TransferTask 转办任务
// POST /flowable/task/assignTask
// 对标原项目 FlowTaskController.assign()
//
// 请求体：{"taskId": "task_xxx", "assignee": "102"}
func (h *WfTaskHandler) TransferTask(c *gin.Context) {
	var body struct {
		TaskID   string `json:"taskId" binding:"required"`   // 任务ID
		Assignee string `json:"assignee" binding:"required"` // 新办理人ID
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("参数格式错误：taskId 和 assignee 不能为空"))
		return
	}

	if err := h.svc.TransferTask(c, body.TaskID, body.Assignee); err != nil {
		if err == service.ErrTaskNotFound {
			c.JSON(http.StatusOK, response.Warn("任务不存在或已被处理"))
			return
		}
		c.JSON(http.StatusOK, response.Error("转办失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.SuccessWithMsg("转办成功", nil))
}

// Claim 认领任务
// POST /flowable/task/claim
// 对标原项目 FlowTaskController.claim()
//
// 请求体：{"taskId": "task_xxx"}
func (h *WfTaskHandler) Claim(c *gin.Context) {
	var body struct {
		TaskID string `json:"taskId" binding:"required"` // 任务ID
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("参数格式错误：taskId 不能为空"))
		return
	}

	if err := h.svc.ClaimTask(c, body.TaskID); err != nil {
		if err == service.ErrTaskNotFound {
			c.JSON(http.StatusOK, response.Warn("任务不存在或已被处理"))
			return
		}
		c.JSON(http.StatusOK, response.Error("认领失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.SuccessWithMsg("认领成功", nil))
}

// Unclaim 取消认领任务
// POST /flowable/task/unClaim
// 对标原项目 FlowTaskController.unClaim()
//
// 请求体：{"taskId": "task_xxx"}
func (h *WfTaskHandler) Unclaim(c *gin.Context) {
	var body struct {
		TaskID string `json:"taskId" binding:"required"` // 任务ID
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("参数格式错误：taskId 不能为空"))
		return
	}

	if err := h.svc.UnclaimTask(c, body.TaskID); err != nil {
		if err == service.ErrTaskNotFound {
			c.JSON(http.StatusOK, response.Warn("任务不存在或已被处理"))
			return
		}
		c.JSON(http.StatusOK, response.Error("取消认领失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.SuccessWithMsg("取消认领成功", nil))
}

// AddSign 加签
// POST /flowable/task/addSign
// 对标原项目 FlowTaskController.addMultiInstanceExecution()
//
// 请求体：{"taskId": "task_xxx", "userIds": ["102", "105"]}
func (h *WfTaskHandler) AddSign(c *gin.Context) {
	var body struct {
		TaskID  string   `json:"taskId" binding:"required"`  // 任务ID
		UserIDs []string `json:"userIds" binding:"required"` // 加签审批人ID列表
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("参数格式错误：taskId 和 userIds 不能为空"))
		return
	}
	if len(body.UserIDs) == 0 {
		c.JSON(http.StatusOK, response.Error("参数格式错误：加签用户不能为空"))
		return
	}

	if err := h.svc.AddSign(c, body.TaskID, body.UserIDs); err != nil {
		if errors.Is(err, service.ErrTaskNotFound) {
			c.JSON(http.StatusOK, response.Warn("任务不存在或已被处理"))
			return
		}
		if errors.Is(err, service.ErrSignUserNotFound) {
			c.JSON(http.StatusOK, response.Warn("加签用户不存在"))
			return
		}
		c.JSON(http.StatusOK, response.Error("加签失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.SuccessWithMsg("加签成功", nil))
}

// RemoveSign 减签
// POST /flowable/task/removeSign
// 对标原项目 FlowTaskController.deleteMultiInstanceExecution()
//
// 请求体：{"taskId": "task_xxx", "userId": "105"}
func (h *WfTaskHandler) RemoveSign(c *gin.Context) {
	var body struct {
		TaskID string `json:"taskId" binding:"required"` // 任务ID
		UserID string `json:"userId" binding:"required"` // 被减签用户ID
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("参数格式错误：taskId 和 userId 不能为空"))
		return
	}
	if strings.TrimSpace(body.UserID) == "" {
		c.JSON(http.StatusOK, response.Error("参数格式错误：被减签用户不能为空"))
		return
	}

	if err := h.svc.RemoveSign(c, body.TaskID, body.UserID); err != nil {
		if errors.Is(err, service.ErrTaskNotFound) {
			c.JSON(http.StatusOK, response.Warn("任务不存在或已被处理"))
			return
		}
		if errors.Is(err, service.ErrRemoveUserNotIn) {
			c.JSON(http.StatusOK, response.Warn("被减签用户不是当前会签成员"))
			return
		}
		c.JSON(http.StatusOK, response.Error("减签失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.SuccessWithMsg("减签成功", nil))
}

// ReturnList 获取可驳回的节点列表
// POST /flowable/task/returnList
// 对标原项目 FlowTaskController.findReturnTaskList()
func (h *WfTaskHandler) ReturnList(c *gin.Context) {
	var body struct {
		TaskID string `json:"taskId" binding:"required"` // 当前任务ID
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("参数格式错误：taskId 不能为空"))
		return
	}

	nodes, err := h.svc.FindReturnableTasks(body.TaskID)
	if err != nil {
		if err == service.ErrTaskNotFound {
			c.JSON(http.StatusOK, response.Warn("任务不存在或已被处理"))
			return
		}
		c.JSON(http.StatusOK, response.Error("查询可驳回节点失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.Success(nodes))
}
