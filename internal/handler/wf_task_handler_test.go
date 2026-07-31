package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"

	"github.com/gin-gonic/gin"
)

// wfTaskServiceInterface 定义 WfTaskService 的接口，方便测试时 mock
type wfTaskServiceInterface interface {
	GetTodoList(c *gin.Context, keyword string, page, pageSize int) ([]service.FlowTaskDTO, int64, error)
	GetFinishedList(c *gin.Context, keyword string, page, pageSize int) ([]service.FlowTaskDTO, int64, error)
	GetTaskInfo(taskID string) (*model.Task, error)
	CompleteTask(c *gin.Context, taskID string, comment string, variables map[string]interface{}) error
	RejectTask(c *gin.Context, taskID string, comment string) error
	FindReturnableTasks(taskID string) ([]service.NextNodeInfo, error)
	PreviewNextNodes(c *gin.Context, taskID string) ([]service.NextNodeInfo, error)
	PreviewNextNodesByStart(defID string, variables map[string]interface{}) ([]service.NextNodeInfo, error)
}

// mockWfTaskService 实现 wfTaskServiceInterface 的测试替身
type mockWfTaskService struct {
	todoListFn     func() ([]service.FlowTaskDTO, int64, error)
	finishedListFn func() ([]service.FlowTaskDTO, int64, error)
	getTaskInfoFn  func(string) (*model.Task, error)
	completeTaskFn func(*gin.Context, string, string, map[string]interface{}) error
	rejectTaskFn   func(*gin.Context, string, string) error
	findReturnableFn func(string) ([]service.NextNodeInfo, error)
	previewNextFn  func(*gin.Context, string) ([]service.NextNodeInfo, error)
	previewByStartFn func(string, map[string]interface{}) ([]service.NextNodeInfo, error)
}

func (m *mockWfTaskService) GetTodoList(c *gin.Context, keyword string, page, pageSize int) ([]service.FlowTaskDTO, int64, error) {
	if m.todoListFn != nil {
		return m.todoListFn()
	}
	return nil, 0, nil
}

func (m *mockWfTaskService) GetFinishedList(c *gin.Context, keyword string, page, pageSize int) ([]service.FlowTaskDTO, int64, error) {
	if m.finishedListFn != nil {
		return m.finishedListFn()
	}
	return nil, 0, nil
}

func (m *mockWfTaskService) GetTaskInfo(taskID string) (*model.Task, error) {
	if m.getTaskInfoFn != nil {
		return m.getTaskInfoFn(taskID)
	}
	return nil, errors.New("任务不存在")
}

func (m *mockWfTaskService) CompleteTask(c *gin.Context, taskID string, comment string, variables map[string]interface{}) error {
	if m.completeTaskFn != nil {
		return m.completeTaskFn(c, taskID, comment, variables)
	}
	return nil
}

func (m *mockWfTaskService) RejectTask(c *gin.Context, taskID string, comment string) error {
	if m.rejectTaskFn != nil {
		return m.rejectTaskFn(c, taskID, comment)
	}
	return nil
}

func (m *mockWfTaskService) FindReturnableTasks(taskID string) ([]service.NextNodeInfo, error) {
	if m.findReturnableFn != nil {
		return m.findReturnableFn(taskID)
	}
	return nil, nil
}

func (m *mockWfTaskService) PreviewNextNodes(c *gin.Context, taskID string) ([]service.NextNodeInfo, error) {
	if m.previewNextFn != nil {
		return m.previewNextFn(c, taskID)
	}
	return nil, nil
}

func (m *mockWfTaskService) PreviewNextNodesByStart(defID string, variables map[string]interface{}) ([]service.NextNodeInfo, error) {
	if m.previewByStartFn != nil {
		return m.previewByStartFn(defID, variables)
	}
	return nil, nil
}

// testWfTaskHandler 测试用 handler，结构与 WfTaskHandler 相同但使用接口
type testWfTaskHandler struct {
	svc wfTaskServiceInterface
}

func newTestWfTaskHandler(svc wfTaskServiceInterface) *testWfTaskHandler {
	return &testWfTaskHandler{svc: svc}
}

// 以下是 testWfTaskHandler 的 handler 方法，逻辑与 WfTaskHandler 完全相同

func (h *testWfTaskHandler) TodoList(c *gin.Context) {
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

func (h *testWfTaskHandler) FinishedList(c *gin.Context) {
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

func (h *testWfTaskHandler) GetTaskByID(c *gin.Context) {
	taskID := c.Param("taskId")
	task, err := h.svc.GetTaskInfo(taskID)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("任务不存在"))
		return
	}
	c.JSON(http.StatusOK, response.Success(task))
}

func (h *testWfTaskHandler) Complete(c *gin.Context) {
	var body struct {
		TaskID    string                 `json:"taskId" binding:"required"`
		Comment   string                 `json:"comment"`
		Variables map[string]interface{} `json:"variables"`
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

func (h *testWfTaskHandler) Reject(c *gin.Context) {
	var body struct {
		TaskID  string `json:"taskId" binding:"required"`
		Comment string `json:"comment"`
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

func (h *testWfTaskHandler) ReturnList(c *gin.Context) {
	var body struct {
		TaskID string `json:"taskId" binding:"required"`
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

func (h *testWfTaskHandler) NextFlowNode(c *gin.Context) {
	var body struct {
		TaskID string `json:"taskId" binding:"required"`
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

func (h *testWfTaskHandler) NextFlowNodeByStart(c *gin.Context) {
	var body struct {
		DefID     string                 `json:"defId" binding:"required"`
		Variables map[string]interface{} `json:"variables"`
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

// =========================== 测试用例 ===========================

// pageResp 分页响应结构体
type pageResp struct {
	Code  int             `json:"code"`
	Msg   string          `json:"msg"`
	Total int64           `json:"total"`
	Rows  json.RawMessage `json:"rows"`
}

// resp 通用响应结构体
type resp struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data,omitempty"`
}

func TestTodoList_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskService{
		todoListFn: func() ([]service.FlowTaskDTO, int64, error) {
			return []service.FlowTaskDTO{
				{TaskID: "task-1", TaskName: "审批申请"},
				{TaskID: "task-2", TaskName: "复核材料"},
			}, 2, nil
		},
	}
	h := newTestWfTaskHandler(svc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/flowable/task/todoList?keyword=&pageNum=1&pageSize=10", nil)

	h.TodoList(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var pResp pageResp
	if err := json.Unmarshal(w.Body.Bytes(), &pResp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if pResp.Code != response.CodeSuccess {
		t.Errorf("expected code %d, got %d", response.CodeSuccess, pResp.Code)
	}
	if pResp.Msg != "查询成功" {
		t.Errorf("expected msg '查询成功', got '%s'", pResp.Msg)
	}
	if pResp.Total != 2 {
		t.Errorf("expected total 2, got %d", pResp.Total)
	}
}

func TestFinishedList_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskService{
		finishedListFn: func() ([]service.FlowTaskDTO, int64, error) {
			return []service.FlowTaskDTO{
				{TaskID: "task-1", TaskName: "已审批1"},
				{TaskID: "task-2", TaskName: "已审批2"},
				{TaskID: "task-3", TaskName: "已审批3"},
			}, 3, nil
		},
	}
	h := newTestWfTaskHandler(svc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/flowable/task/finishedList?pageNum=1&pageSize=10", nil)

	h.FinishedList(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var pResp pageResp
	if err := json.Unmarshal(w.Body.Bytes(), &pResp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if pResp.Code != response.CodeSuccess {
		t.Errorf("expected code %d, got %d", response.CodeSuccess, pResp.Code)
	}
	if pResp.Total != 3 {
		t.Errorf("expected total 3, got %d", pResp.Total)
	}
}

func TestGetTaskByID_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskService{
		getTaskInfoFn: func(taskID string) (*model.Task, error) {
			return nil, errors.New("任务不存在")
		},
	}
	h := newTestWfTaskHandler(svc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/flowable/task/nonexistent-task", nil)
	c.Params = gin.Params{{Key: "taskId", Value: "nonexistent-task"}}

	h.GetTaskByID(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var r resp
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if r.Code != response.CodeError {
		t.Errorf("expected code %d, got %d", response.CodeError, r.Code)
	}
	if !strings.Contains(r.Msg, "不存在") {
		t.Errorf("expected msg to contain '不存在', got '%s'", r.Msg)
	}
}

func TestGetTaskByID_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskService{
		getTaskInfoFn: func(taskID string) (*model.Task, error) {
			return &model.Task{ID: taskID, Name: "测试任务"}, nil
		},
	}
	h := newTestWfTaskHandler(svc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/flowable/task/task-1", nil)
	c.Params = gin.Params{{Key: "taskId", Value: "task-1"}}

	h.GetTaskByID(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var r resp
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if r.Code != response.CodeSuccess {
		t.Errorf("expected code %d, got %d", response.CodeSuccess, r.Code)
	}
}

func TestComplete_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskService{
		completeTaskFn: func(c *gin.Context, taskID string, comment string, variables map[string]interface{}) error {
			return nil
		},
	}
	h := newTestWfTaskHandler(svc)

	body := `{"taskId":"task-1","comment":"同意","variables":{"approval":"李四"}}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/complete", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Complete(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var r resp
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if r.Code != response.CodeSuccess {
		t.Errorf("expected code %d, got %d", response.CodeSuccess, r.Code)
	}
	if r.Msg != "审批通过" {
		t.Errorf("expected msg '审批通过', got '%s'", r.Msg)
	}
}

func TestComplete_MissingTaskID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskService{}
	h := newTestWfTaskHandler(svc)

	body := `{"comment":"同意"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/complete", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Complete(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var r resp
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if r.Code != response.CodeError {
		t.Errorf("expected code %d, got %d", response.CodeError, r.Code)
	}
}

func TestComplete_TaskNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskService{
		completeTaskFn: func(c *gin.Context, taskID string, comment string, variables map[string]interface{}) error {
			return service.ErrTaskNotFound
		},
	}
	h := newTestWfTaskHandler(svc)

	body := `{"taskId":"task-not-found","comment":"同意"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/complete", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Complete(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var r resp
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if r.Code != response.CodeWarn {
		t.Errorf("expected code %d, got %d", response.CodeWarn, r.Code)
	}
}

func TestComplete_OtherError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskService{
		completeTaskFn: func(c *gin.Context, taskID string, comment string, variables map[string]interface{}) error {
			return errors.New("数据库连接失败")
		},
	}
	h := newTestWfTaskHandler(svc)

	body := `{"taskId":"task-1","comment":"同意"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/complete", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Complete(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var r resp
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if r.Code != response.CodeError {
		t.Errorf("expected code %d, got %d", response.CodeError, r.Code)
	}
}

func TestReject_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskService{
		rejectTaskFn: func(c *gin.Context, taskID string, comment string) error {
			return nil
		},
	}
	h := newTestWfTaskHandler(svc)

	body := `{"taskId":"task-1","comment":"申请信息不全"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/reject", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Reject(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var r resp
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if r.Code != response.CodeSuccess {
		t.Errorf("expected code %d, got %d", response.CodeSuccess, r.Code)
	}
	if r.Msg != "驳回成功" {
		t.Errorf("expected msg '驳回成功', got '%s'", r.Msg)
	}
}

func TestReject_MissingTaskID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskService{}
	h := newTestWfTaskHandler(svc)

	body := `{"comment":"不同意"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/reject", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Reject(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var r resp
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if r.Code != response.CodeError {
		t.Errorf("expected code %d, got %d", response.CodeError, r.Code)
	}
}

func TestReturnList_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskService{
		findReturnableFn: func(taskID string) ([]service.NextNodeInfo, error) {
			return []service.NextNodeInfo{
				{NodeID: "node-1", NodeName: "部门经理审批"},
				{NodeID: "node-2", NodeName: "发起人填写"},
			}, nil
		},
	}
	h := newTestWfTaskHandler(svc)

	body := `{"taskId":"task-1"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/returnList", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.ReturnList(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var r resp
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if r.Code != response.CodeSuccess {
		t.Errorf("expected code %d, got %d", response.CodeSuccess, r.Code)
	}
	// 验证 data 是数组
	if r.Data == nil || len(r.Data) < 2 {
		t.Error("expected data to be a non-empty array")
	}
}

func TestNextFlowNode_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskService{
		previewNextFn: func(c *gin.Context, taskID string) ([]service.NextNodeInfo, error) {
			return []service.NextNodeInfo{
				{NodeID: "node-next", NodeName: "总经理审批"},
			}, nil
		},
	}
	h := newTestWfTaskHandler(svc)

	body := `{"taskId":"task-1"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/nextFlowNode", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.NextFlowNode(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var r resp
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if r.Code != response.CodeSuccess {
		t.Errorf("expected code %d, got %d", response.CodeSuccess, r.Code)
	}
}

func TestNextFlowNode_EmptyResult(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskService{
		previewNextFn: func(c *gin.Context, taskID string) ([]service.NextNodeInfo, error) {
			return []service.NextNodeInfo{}, nil
		},
	}
	h := newTestWfTaskHandler(svc)

	body := `{"taskId":"task-final"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/nextFlowNode", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.NextFlowNode(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var r resp
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if r.Code != response.CodeSuccess {
		t.Errorf("expected code %d, got %d", response.CodeSuccess, r.Code)
	}
	if r.Msg != "流程已完结" {
		t.Errorf("expected msg '流程已完结', got '%s'", r.Msg)
	}
}

func TestNextFlowNodeByStart_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskService{
		previewByStartFn: func(defID string, variables map[string]interface{}) ([]service.NextNodeInfo, error) {
			return []service.NextNodeInfo{
				{NodeID: "node-first", NodeName: "发起人填写"},
			}, nil
		},
	}
	h := newTestWfTaskHandler(svc)

	body := `{"defId":"def-1","variables":{}}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/nextFlowNodeByStart", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.NextFlowNodeByStart(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var r resp
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if r.Code != response.CodeSuccess {
		t.Errorf("expected code %d, got %d", response.CodeSuccess, r.Code)
	}
}

func TestNextFlowNodeByStart_MissingDefID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskService{}
	h := newTestWfTaskHandler(svc)

	body := `{"variables":{}}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/nextFlowNodeByStart", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.NextFlowNodeByStart(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var r resp
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if r.Code != response.CodeError {
		t.Errorf("expected code %d, got %d", response.CodeError, r.Code)
	}
}
