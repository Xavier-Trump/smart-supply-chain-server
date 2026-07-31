package handler

import (
	"net/http"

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
		Variables map[string]interface{} `json:"variables"`                // 流程变量（如指定下一节点审批人）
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
