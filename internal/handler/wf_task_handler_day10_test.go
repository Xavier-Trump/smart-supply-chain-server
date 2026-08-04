package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"

	"github.com/gin-gonic/gin"
)

// wfTaskDay10ServiceInterface 定义 Day 8/9 新增 handler 依赖的 WfTaskService 方法集合，方便测试时 mock
type wfTaskDay10ServiceInterface interface {
	ReturnTask(c *gin.Context, taskID, targetKey, comment string) error
	DelegateTask(c *gin.Context, taskID, delegateUserID string) error
	ResolveTask(c *gin.Context, taskID string) error
	TransferTask(c *gin.Context, taskID, newAssigneeID string) error
	ClaimTask(c *gin.Context, taskID string) error
	UnclaimTask(c *gin.Context, taskID string) error
	AddSign(c *gin.Context, taskID string, userIDs []string) error
	RemoveSign(c *gin.Context, taskID, removeUserID string) error
	FindReturnableTasks(taskID string) ([]service.NextNodeInfo, error)
	GetFlowRecord(procInsID string) ([]service.FlowRecordDTO, error)
}

// mockWfTaskDay10Service 实现 wfTaskDay10ServiceInterface 的测试替身
type mockWfTaskDay10Service struct {
	returnTaskFn     func(*gin.Context, string, string, string) error
	delegateTaskFn   func(*gin.Context, string, string) error
	resolveTaskFn    func(*gin.Context, string) error
	transferTaskFn   func(*gin.Context, string, string) error
	claimTaskFn      func(*gin.Context, string) error
	unclaimTaskFn    func(*gin.Context, string) error
	addSignFn        func(*gin.Context, string, []string) error
	removeSignFn     func(*gin.Context, string, string) error
	findReturnableFn func(string) ([]service.NextNodeInfo, error)
	getFlowRecordFn  func(string) ([]service.FlowRecordDTO, error)
}

func (m *mockWfTaskDay10Service) ReturnTask(c *gin.Context, taskID, targetKey, comment string) error {
	if m.returnTaskFn != nil {
		return m.returnTaskFn(c, taskID, targetKey, comment)
	}
	return nil
}

func (m *mockWfTaskDay10Service) DelegateTask(c *gin.Context, taskID, delegateUserID string) error {
	if m.delegateTaskFn != nil {
		return m.delegateTaskFn(c, taskID, delegateUserID)
	}
	return nil
}

func (m *mockWfTaskDay10Service) ResolveTask(c *gin.Context, taskID string) error {
	if m.resolveTaskFn != nil {
		return m.resolveTaskFn(c, taskID)
	}
	return nil
}

func (m *mockWfTaskDay10Service) TransferTask(c *gin.Context, taskID, newAssigneeID string) error {
	if m.transferTaskFn != nil {
		return m.transferTaskFn(c, taskID, newAssigneeID)
	}
	return nil
}

func (m *mockWfTaskDay10Service) ClaimTask(c *gin.Context, taskID string) error {
	if m.claimTaskFn != nil {
		return m.claimTaskFn(c, taskID)
	}
	return nil
}

func (m *mockWfTaskDay10Service) UnclaimTask(c *gin.Context, taskID string) error {
	if m.unclaimTaskFn != nil {
		return m.unclaimTaskFn(c, taskID)
	}
	return nil
}

func (m *mockWfTaskDay10Service) AddSign(c *gin.Context, taskID string, userIDs []string) error {
	if m.addSignFn != nil {
		return m.addSignFn(c, taskID, userIDs)
	}
	return nil
}

func (m *mockWfTaskDay10Service) RemoveSign(c *gin.Context, taskID, removeUserID string) error {
	if m.removeSignFn != nil {
		return m.removeSignFn(c, taskID, removeUserID)
	}
	return nil
}

func (m *mockWfTaskDay10Service) FindReturnableTasks(taskID string) ([]service.NextNodeInfo, error) {
	if m.findReturnableFn != nil {
		return m.findReturnableFn(taskID)
	}
	return nil, nil
}

func (m *mockWfTaskDay10Service) GetFlowRecord(procInsID string) ([]service.FlowRecordDTO, error) {
	if m.getFlowRecordFn != nil {
		return m.getFlowRecordFn(procInsID)
	}
	return nil, nil
}

// testWfTaskDay10Handler 测试用 handler，结构与 WfTaskHandler 相同但使用接口
type testWfTaskDay10Handler struct {
	svc wfTaskDay10ServiceInterface
}

func newTestWfTaskDay10Handler(svc wfTaskDay10ServiceInterface) *testWfTaskDay10Handler {
	return &testWfTaskDay10Handler{svc: svc}
}

// 以下是 testWfTaskDay10Handler 的 handler 方法，逻辑与 WfTaskHandler 完全相同

func (h *testWfTaskDay10Handler) Return(c *gin.Context) {
	var body struct {
		TaskID    string `json:"taskId" binding:"required"`
		TargetKey string `json:"targetKey" binding:"required"`
		Comment   string `json:"comment"`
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

func (h *testWfTaskDay10Handler) ReturnList(c *gin.Context) {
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

func (h *testWfTaskDay10Handler) DelegateTask(c *gin.Context) {
	var body struct {
		TaskID   string `json:"taskId" binding:"required"`
		Assignee string `json:"assignee" binding:"required"`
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

func (h *testWfTaskDay10Handler) ResolveTask(c *gin.Context) {
	var body struct {
		TaskID string `json:"taskId" binding:"required"`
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

func (h *testWfTaskDay10Handler) TransferTask(c *gin.Context) {
	var body struct {
		TaskID   string `json:"taskId" binding:"required"`
		Assignee string `json:"assignee" binding:"required"`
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

func (h *testWfTaskDay10Handler) Claim(c *gin.Context) {
	var body struct {
		TaskID string `json:"taskId" binding:"required"`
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

func (h *testWfTaskDay10Handler) Unclaim(c *gin.Context) {
	var body struct {
		TaskID string `json:"taskId" binding:"required"`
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

func (h *testWfTaskDay10Handler) AddSign(c *gin.Context) {
	var body struct {
		TaskID  string   `json:"taskId" binding:"required"`
		UserIDs []string `json:"userIds" binding:"required"`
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

func (h *testWfTaskDay10Handler) RemoveSign(c *gin.Context) {
	var body struct {
		TaskID string `json:"taskId" binding:"required"`
		UserID string `json:"userId" binding:"required"`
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

func (h *testWfTaskDay10Handler) FlowRecord(c *gin.Context) {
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

// =========================== 测试用例（Day 8/9 新增 handler） ===========================

// flowRecordResp 流程流转记录响应结构体
type flowRecordResp struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data struct {
		FlowList json.RawMessage `json:"flowList"`
	} `json:"data,omitempty"`
}

// TestReturn_Success 退回任务成功场景：服务返回 nil 时响应 200 且消息为退回成功
func TestReturn_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{
		returnTaskFn: func(c *gin.Context, taskID string, targetKey string, comment string) error {
			return nil
		},
	}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-1","targetKey":"task_manager","comment":"请重新填写"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/return", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Return(c)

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
	if r.Msg != "退回成功" {
		t.Errorf("expected msg '退回成功', got '%s'", r.Msg)
	}
}

// TestReturn_MissingTaskID 退回任务缺 taskId 场景：响应 500 且提示参数格式错误
func TestReturn_MissingTaskID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"targetKey":"task_manager","comment":"请重新填写"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/return", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Return(c)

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
	if !strings.Contains(r.Msg, "参数格式错误") {
		t.Errorf("expected msg to contain '参数格式错误', got '%s'", r.Msg)
	}
}

// TestReturn_MissingTargetKey 退回任务缺 targetKey 场景：响应 500 且提示参数格式错误
func TestReturn_MissingTargetKey(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-1","comment":"请重新填写"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/return", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Return(c)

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
	if !strings.Contains(r.Msg, "参数格式错误") {
		t.Errorf("expected msg to contain '参数格式错误', got '%s'", r.Msg)
	}
}

// TestReturn_TaskNotFound 退回任务遇到 ErrTaskNotFound 场景：响应 601 且消息为任务不存在或已被处理
func TestReturn_TaskNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{
		returnTaskFn: func(c *gin.Context, taskID string, targetKey string, comment string) error {
			return service.ErrTaskNotFound
		},
	}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-not-found","targetKey":"task_manager"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/return", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Return(c)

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
	if r.Msg != "任务不存在或已被处理" {
		t.Errorf("expected msg '任务不存在或已被处理', got '%s'", r.Msg)
	}
}

// TestReturn_OtherError 退回任务遇到其他错误场景：响应 500 且消息带退回失败前缀
func TestReturn_OtherError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{
		returnTaskFn: func(c *gin.Context, taskID string, targetKey string, comment string) error {
			return errors.New("退回目标节点不存在")
		},
	}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-1","targetKey":"task_manager"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/return", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Return(c)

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
	if !strings.Contains(r.Msg, "退回失败") {
		t.Errorf("expected msg to contain '退回失败', got '%s'", r.Msg)
	}
}

// TestReturnList_ReturnsArray 可驳回节点列表成功场景：响应 200 且 data 为数组
func TestReturnList_ReturnsArray(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{
		findReturnableFn: func(taskID string) ([]service.NextNodeInfo, error) {
			return []service.NextNodeInfo{
				{NodeID: "node-1", NodeName: "部门经理审批"},
				{NodeID: "node-2", NodeName: "发起人填写"},
			}, nil
		},
	}
	h := newTestWfTaskDay10Handler(svc)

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

// TestReturnList_TaskNotFound 可驳回节点列表遇到 ErrTaskNotFound 场景：响应 601
func TestReturnList_TaskNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{
		findReturnableFn: func(taskID string) ([]service.NextNodeInfo, error) {
			return nil, service.ErrTaskNotFound
		},
	}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-not-found"}`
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

	if r.Code != response.CodeWarn {
		t.Errorf("expected code %d, got %d", response.CodeWarn, r.Code)
	}
	if r.Msg != "任务不存在或已被处理" {
		t.Errorf("expected msg '任务不存在或已被处理', got '%s'", r.Msg)
	}
}

// TestReturnList_OtherError 可驳回节点列表遇到其他错误场景：响应 500 且消息带查询可驳回节点失败前缀
func TestReturnList_OtherError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{
		findReturnableFn: func(taskID string) ([]service.NextNodeInfo, error) {
			return nil, errors.New("流程定义解析失败")
		},
	}
	h := newTestWfTaskDay10Handler(svc)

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

	if r.Code != response.CodeError {
		t.Errorf("expected code %d, got %d", response.CodeError, r.Code)
	}
	if !strings.Contains(r.Msg, "查询可驳回节点失败") {
		t.Errorf("expected msg to contain '查询可驳回节点失败', got '%s'", r.Msg)
	}
}

// TestDelegateTask_Success 委派任务成功场景：响应 200 且消息为委派成功
func TestDelegateTask_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{
		delegateTaskFn: func(c *gin.Context, taskID string, delegateUserID string) error {
			return nil
		},
	}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-1","assignee":"102"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/delegateTask", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.DelegateTask(c)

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
	if r.Msg != "委派成功" {
		t.Errorf("expected msg '委派成功', got '%s'", r.Msg)
	}
}

// TestDelegateTask_MissingTaskID 委派任务缺 taskId 场景：响应 500 且提示参数格式错误
func TestDelegateTask_MissingTaskID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"assignee":"102"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/delegateTask", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.DelegateTask(c)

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
	if !strings.Contains(r.Msg, "参数格式错误") {
		t.Errorf("expected msg to contain '参数格式错误', got '%s'", r.Msg)
	}
}

// TestDelegateTask_MissingAssignee 委派任务缺 assignee 场景：响应 500 且提示参数格式错误
func TestDelegateTask_MissingAssignee(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-1"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/delegateTask", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.DelegateTask(c)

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
	if !strings.Contains(r.Msg, "参数格式错误") {
		t.Errorf("expected msg to contain '参数格式错误', got '%s'", r.Msg)
	}
}

// TestDelegateTask_TaskNotFound 委派任务遇到 ErrTaskNotFound 场景：响应 601
func TestDelegateTask_TaskNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{
		delegateTaskFn: func(c *gin.Context, taskID string, delegateUserID string) error {
			return service.ErrTaskNotFound
		},
	}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-not-found","assignee":"102"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/delegateTask", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.DelegateTask(c)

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

// TestDelegateTask_OtherError 委派任务遇到其他错误场景：响应 500 且消息带委派失败前缀
func TestDelegateTask_OtherError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{
		delegateTaskFn: func(c *gin.Context, taskID string, delegateUserID string) error {
			return errors.New("被委派人不存在")
		},
	}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-1","assignee":"102"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/delegateTask", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.DelegateTask(c)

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
	if !strings.Contains(r.Msg, "委派失败") {
		t.Errorf("expected msg to contain '委派失败', got '%s'", r.Msg)
	}
}

// TestResolveTask_Success 归还任务成功场景：响应 200 且消息为归还成功
func TestResolveTask_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{
		resolveTaskFn: func(c *gin.Context, taskID string) error {
			return nil
		},
	}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-1"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/resolveTask", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.ResolveTask(c)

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
	if r.Msg != "归还成功" {
		t.Errorf("expected msg '归还成功', got '%s'", r.Msg)
	}
}

// TestResolveTask_MissingTaskID 归还任务缺 taskId 场景：响应 500 且提示参数格式错误
func TestResolveTask_MissingTaskID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{}
	h := newTestWfTaskDay10Handler(svc)

	body := `{}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/resolveTask", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.ResolveTask(c)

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
	if !strings.Contains(r.Msg, "参数格式错误") {
		t.Errorf("expected msg to contain '参数格式错误', got '%s'", r.Msg)
	}
}

// TestResolveTask_TaskNotFound 归还任务遇到 ErrTaskNotFound 场景：响应 601
func TestResolveTask_TaskNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{
		resolveTaskFn: func(c *gin.Context, taskID string) error {
			return service.ErrTaskNotFound
		},
	}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-not-found"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/resolveTask", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.ResolveTask(c)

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

// TestResolveTask_OtherError 归还任务遇到其他错误场景：响应 500 且消息带归还失败前缀
func TestResolveTask_OtherError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{
		resolveTaskFn: func(c *gin.Context, taskID string) error {
			return errors.New("任务未处于委派状态")
		},
	}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-1"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/resolveTask", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.ResolveTask(c)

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
	if !strings.Contains(r.Msg, "归还失败") {
		t.Errorf("expected msg to contain '归还失败', got '%s'", r.Msg)
	}
}

// TestTransferTask_Success 转办任务成功场景：响应 200 且消息为转办成功
func TestTransferTask_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{
		transferTaskFn: func(c *gin.Context, taskID string, newAssigneeID string) error {
			return nil
		},
	}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-1","assignee":"102"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/assignTask", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.TransferTask(c)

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
	if r.Msg != "转办成功" {
		t.Errorf("expected msg '转办成功', got '%s'", r.Msg)
	}
}

// TestTransferTask_MissingTaskID 转办任务缺 taskId 场景：响应 500 且提示参数格式错误
func TestTransferTask_MissingTaskID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"assignee":"102"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/assignTask", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.TransferTask(c)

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
	if !strings.Contains(r.Msg, "参数格式错误") {
		t.Errorf("expected msg to contain '参数格式错误', got '%s'", r.Msg)
	}
}

// TestTransferTask_MissingAssignee 转办任务缺 assignee 场景：响应 500 且提示参数格式错误
func TestTransferTask_MissingAssignee(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-1"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/assignTask", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.TransferTask(c)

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
	if !strings.Contains(r.Msg, "参数格式错误") {
		t.Errorf("expected msg to contain '参数格式错误', got '%s'", r.Msg)
	}
}

// TestTransferTask_TaskNotFound 转办任务遇到 ErrTaskNotFound 场景：响应 601
func TestTransferTask_TaskNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{
		transferTaskFn: func(c *gin.Context, taskID string, newAssigneeID string) error {
			return service.ErrTaskNotFound
		},
	}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-not-found","assignee":"102"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/assignTask", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.TransferTask(c)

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

// TestTransferTask_OtherError 转办任务遇到其他错误场景：响应 500 且消息带转办失败前缀
func TestTransferTask_OtherError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{
		transferTaskFn: func(c *gin.Context, taskID string, newAssigneeID string) error {
			return errors.New("目标办理人不存在")
		},
	}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-1","assignee":"102"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/assignTask", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.TransferTask(c)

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
	if !strings.Contains(r.Msg, "转办失败") {
		t.Errorf("expected msg to contain '转办失败', got '%s'", r.Msg)
	}
}

// TestClaim_Success 认领任务成功场景：响应 200 且消息为认领成功
func TestClaim_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{
		claimTaskFn: func(c *gin.Context, taskID string) error {
			return nil
		},
	}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-1"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/claim", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Claim(c)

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
	if r.Msg != "认领成功" {
		t.Errorf("expected msg '认领成功', got '%s'", r.Msg)
	}
}

// TestClaim_MissingTaskID 认领任务缺 taskId 场景：响应 500 且提示参数格式错误
func TestClaim_MissingTaskID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{}
	h := newTestWfTaskDay10Handler(svc)

	body := `{}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/claim", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Claim(c)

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
	if !strings.Contains(r.Msg, "参数格式错误") {
		t.Errorf("expected msg to contain '参数格式错误', got '%s'", r.Msg)
	}
}

// TestClaim_TaskNotFound 认领任务遇到 ErrTaskNotFound 场景：响应 601
func TestClaim_TaskNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{
		claimTaskFn: func(c *gin.Context, taskID string) error {
			return service.ErrTaskNotFound
		},
	}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-not-found"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/claim", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Claim(c)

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

// TestClaim_OtherError 认领任务遇到其他错误场景：响应 500 且消息带认领失败前缀
func TestClaim_OtherError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{
		claimTaskFn: func(c *gin.Context, taskID string) error {
			return errors.New("任务已被他人认领")
		},
	}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-1"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/claim", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Claim(c)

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
	if !strings.Contains(r.Msg, "认领失败") {
		t.Errorf("expected msg to contain '认领失败', got '%s'", r.Msg)
	}
}

// TestUnclaim_Success 取消认领任务成功场景：响应 200 且消息为取消认领成功
func TestUnclaim_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{
		unclaimTaskFn: func(c *gin.Context, taskID string) error {
			return nil
		},
	}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-1"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/unClaim", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Unclaim(c)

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
	if r.Msg != "取消认领成功" {
		t.Errorf("expected msg '取消认领成功', got '%s'", r.Msg)
	}
}

// TestUnclaim_MissingTaskID 取消认领任务缺 taskId 场景：响应 500 且提示参数格式错误
func TestUnclaim_MissingTaskID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{}
	h := newTestWfTaskDay10Handler(svc)

	body := `{}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/unClaim", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Unclaim(c)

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
	if !strings.Contains(r.Msg, "参数格式错误") {
		t.Errorf("expected msg to contain '参数格式错误', got '%s'", r.Msg)
	}
}

// TestUnclaim_TaskNotFound 取消认领任务遇到 ErrTaskNotFound 场景：响应 601
func TestUnclaim_TaskNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{
		unclaimTaskFn: func(c *gin.Context, taskID string) error {
			return service.ErrTaskNotFound
		},
	}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-not-found"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/unClaim", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Unclaim(c)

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

// TestUnclaim_OtherError 取消认领任务遇到其他错误场景：响应 500 且消息带取消认领失败前缀
func TestUnclaim_OtherError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{
		unclaimTaskFn: func(c *gin.Context, taskID string) error {
			return errors.New("任务未认领")
		},
	}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-1"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/unClaim", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Unclaim(c)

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
	if !strings.Contains(r.Msg, "取消认领失败") {
		t.Errorf("expected msg to contain '取消认领失败', got '%s'", r.Msg)
	}
}

// TestAddSign_Success 加签任务成功场景：响应 200 且消息为加签成功
func TestAddSign_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{
		addSignFn: func(c *gin.Context, taskID string, userIDs []string) error {
			return nil
		},
	}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-1","userIds":["102","105"]}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/addSign", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.AddSign(c)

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
	if r.Msg != "加签成功" {
		t.Errorf("expected msg '加签成功', got '%s'", r.Msg)
	}
}

// TestAddSign_MissingParams 加签任务缺 taskId 或 userIds 场景：响应 500 且提示参数格式错误
func TestAddSign_MissingParams(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-1"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/addSign", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.AddSign(c)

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
	if !strings.Contains(r.Msg, "参数格式错误") {
		t.Errorf("expected msg to contain '参数格式错误', got '%s'", r.Msg)
	}
}

// TestAddSign_EmptyUserIDs 加签任务 userIds 为空数组场景：响应 500 且提示加签用户不能为空
func TestAddSign_EmptyUserIDs(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-1","userIds":[]}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/addSign", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.AddSign(c)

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
	if !strings.Contains(r.Msg, "加签用户不能为空") {
		t.Errorf("expected msg to contain '加签用户不能为空', got '%s'", r.Msg)
	}
}

// TestAddSign_TaskNotFound 加签任务遇到 ErrTaskNotFound 场景：响应 601
func TestAddSign_TaskNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{
		addSignFn: func(c *gin.Context, taskID string, userIDs []string) error {
			return service.ErrTaskNotFound
		},
	}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-not-found","userIds":["102"]}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/addSign", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.AddSign(c)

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
	if r.Msg != "任务不存在或已被处理" {
		t.Errorf("expected msg '任务不存在或已被处理', got '%s'", r.Msg)
	}
}

// TestAddSign_SignUserNotFound 加签任务遇到 ErrSignUserNotFound 场景：响应 601 且消息为加签用户不存在
func TestAddSign_SignUserNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{
		addSignFn: func(c *gin.Context, taskID string, userIDs []string) error {
			return service.ErrSignUserNotFound
		},
	}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-1","userIds":["999"]}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/addSign", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.AddSign(c)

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
	if r.Msg != "加签用户不存在" {
		t.Errorf("expected msg '加签用户不存在', got '%s'", r.Msg)
	}
}

// TestAddSign_OtherError 加签任务遇到其他错误场景：响应 500 且消息带加签失败前缀
func TestAddSign_OtherError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{
		addSignFn: func(c *gin.Context, taskID string, userIDs []string) error {
			return errors.New("多实例节点创建失败")
		},
	}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-1","userIds":["102"]}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/addSign", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.AddSign(c)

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
	if !strings.Contains(r.Msg, "加签失败") {
		t.Errorf("expected msg to contain '加签失败', got '%s'", r.Msg)
	}
}

// TestRemoveSign_Success 减签任务成功场景：响应 200 且消息为减签成功
func TestRemoveSign_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{
		removeSignFn: func(c *gin.Context, taskID string, removeUserID string) error {
			return nil
		},
	}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-1","userId":"105"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/removeSign", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.RemoveSign(c)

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
	if r.Msg != "减签成功" {
		t.Errorf("expected msg '减签成功', got '%s'", r.Msg)
	}
}

// TestRemoveSign_MissingParams 减签任务缺 taskId 或 userId 场景：响应 500 且提示参数格式错误
func TestRemoveSign_MissingParams(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-1"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/removeSign", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.RemoveSign(c)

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
	if !strings.Contains(r.Msg, "参数格式错误") {
		t.Errorf("expected msg to contain '参数格式错误', got '%s'", r.Msg)
	}
}

// TestRemoveSign_EmptyUserID 减签任务 userId 为空白字符串场景：响应 500 且提示被减签用户不能为空
func TestRemoveSign_EmptyUserID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-1","userId":" "}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/removeSign", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.RemoveSign(c)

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
	if !strings.Contains(r.Msg, "被减签用户不能为空") {
		t.Errorf("expected msg to contain '被减签用户不能为空', got '%s'", r.Msg)
	}
}

// TestRemoveSign_TaskNotFound 减签任务遇到 ErrTaskNotFound 场景：响应 601
func TestRemoveSign_TaskNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{
		removeSignFn: func(c *gin.Context, taskID string, removeUserID string) error {
			return service.ErrTaskNotFound
		},
	}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-not-found","userId":"105"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/removeSign", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.RemoveSign(c)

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
	if r.Msg != "任务不存在或已被处理" {
		t.Errorf("expected msg '任务不存在或已被处理', got '%s'", r.Msg)
	}
}

// TestRemoveSign_RemoveUserNotIn 减签任务遇到 ErrRemoveUserNotIn 场景：响应 601 且消息为被减签用户不是当前会签成员
func TestRemoveSign_RemoveUserNotIn(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{
		removeSignFn: func(c *gin.Context, taskID string, removeUserID string) error {
			return service.ErrRemoveUserNotIn
		},
	}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-1","userId":"999"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/removeSign", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.RemoveSign(c)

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
	if r.Msg != "被减签用户不是当前会签成员" {
		t.Errorf("expected msg '被减签用户不是当前会签成员', got '%s'", r.Msg)
	}
}

// TestRemoveSign_OtherError 减签任务遇到其他错误场景：响应 500 且消息带减签失败前缀
func TestRemoveSign_OtherError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{
		removeSignFn: func(c *gin.Context, taskID string, removeUserID string) error {
			return errors.New("多实例节点删除失败")
		},
	}
	h := newTestWfTaskDay10Handler(svc)

	body := `{"taskId":"task-1","userId":"105"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/flowable/task/removeSign", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.RemoveSign(c)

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
	if !strings.Contains(r.Msg, "减签失败") {
		t.Errorf("expected msg to contain '减签失败', got '%s'", r.Msg)
	}
}

// TestFlowRecord_Success 流程流转记录成功场景：响应 200 且 data.flowList 为数组
func TestFlowRecord_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{
		getFlowRecordFn: func(procInsID string) ([]service.FlowRecordDTO, error) {
			return []service.FlowRecordDTO{
				{TaskID: "rec-1", TaskName: "发起人填写", AssigneeName: "张三"},
				{TaskID: "rec-2", TaskName: "部门经理审批", AssigneeName: "李四"},
			}, nil
		},
	}
	h := newTestWfTaskDay10Handler(svc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/flowable/task/flowRecord?procInsId=proc-1", nil)

	h.FlowRecord(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var r flowRecordResp
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if r.Code != response.CodeSuccess {
		t.Errorf("expected code %d, got %d", response.CodeSuccess, r.Code)
	}
	// 验证 data.flowList 是数组
	if r.Data.FlowList == nil || len(r.Data.FlowList) < 2 {
		t.Error("expected data.flowList to be a non-empty array")
	}
}

// TestFlowRecord_MissingProcInsID 流程流转记录缺 procInsId 场景：响应 500 且消息为流程实例ID不能为空
func TestFlowRecord_MissingProcInsID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{}
	h := newTestWfTaskDay10Handler(svc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/flowable/task/flowRecord", nil)

	h.FlowRecord(c)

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
	if r.Msg != "流程实例ID不能为空" {
		t.Errorf("expected msg '流程实例ID不能为空', got '%s'", r.Msg)
	}
}

// TestFlowRecord_ProcInstNotFound 流程流转记录遇到 ErrProcessInstanceNotFound 场景：响应 601 且消息为流程实例不存在
func TestFlowRecord_ProcInstNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{
		getFlowRecordFn: func(procInsID string) ([]service.FlowRecordDTO, error) {
			return nil, service.ErrProcessInstanceNotFound
		},
	}
	h := newTestWfTaskDay10Handler(svc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/flowable/task/flowRecord?procInsId=proc-not-exist", nil)

	h.FlowRecord(c)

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
	if r.Msg != "流程实例不存在" {
		t.Errorf("expected msg '流程实例不存在', got '%s'", r.Msg)
	}
}

// TestFlowRecord_OtherError 流程流转记录遇到其他错误场景：响应 500 且消息透传错误文本
func TestFlowRecord_OtherError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockWfTaskDay10Service{
		getFlowRecordFn: func(procInsID string) ([]service.FlowRecordDTO, error) {
			return nil, errors.New("查询历史记录失败")
		},
	}
	h := newTestWfTaskDay10Handler(svc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/flowable/task/flowRecord?procInsId=proc-1", nil)

	h.FlowRecord(c)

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
	if r.Msg != "查询历史记录失败" {
		t.Errorf("expected msg '查询历史记录失败', got '%s'", r.Msg)
	}
}
