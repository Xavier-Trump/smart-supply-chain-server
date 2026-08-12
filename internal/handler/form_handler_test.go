// form_handler_test.go — Day 11.7 动态表单 handler 层边界测试
// 覆盖 GetStartFormData 与 GetTaskFormData 的缺参/业务哨兵/系统繁忙/成功全部分支
// FormHandler 依赖具体类型 *service.FormService，无法注入 mock，
// 因此按 Day 10 既有模式用接口 + mock 替身复刻 handler 方法逻辑
package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"

	"github.com/gin-gonic/gin"
)

// formServiceInterface 定义 Day 11.2/11.3 新增 handler 依赖的 FormService 方法集合，方便测试时 mock
type formServiceInterface interface {
	GetStartFormData(deployID string) (map[string]interface{}, error)
	GetTaskFormData(taskID string) (map[string]interface{}, error)
}

// mockFormService 实现 formServiceInterface 的测试替身
type mockFormService struct {
	getStartFormDataFn func(string) (map[string]interface{}, error)
	getTaskFormDataFn  func(string) (map[string]interface{}, error)
}

func (m *mockFormService) GetStartFormData(deployID string) (map[string]interface{}, error) {
	if m.getStartFormDataFn != nil {
		return m.getStartFormDataFn(deployID)
	}
	return nil, nil
}

func (m *mockFormService) GetTaskFormData(taskID string) (map[string]interface{}, error) {
	if m.getTaskFormDataFn != nil {
		return m.getTaskFormDataFn(taskID)
	}
	return nil, nil
}

// testFormHandler 测试用 handler，逻辑与 FormHandler 完全相同但使用接口
type testFormHandler struct {
	formSvc formServiceInterface
}

func newTestFormHandler(svc formServiceInterface) *testFormHandler {
	return &testFormHandler{formSvc: svc}
}

// GetStartFormData 复刻 FormHandler.GetStartFormData 的分支逻辑
func (h *testFormHandler) GetStartFormData(c *gin.Context) {
	deployID := c.Query("deployId")
	if deployID == "" {
		c.JSON(http.StatusOK, response.Error("deployId 不能为空"))
		return
	}

	data, err := h.formSvc.GetStartFormData(deployID)
	if err != nil {
		if errors.Is(err, service.ErrFormNotConfigured) || errors.Is(err, service.ErrFormNotFound) || errors.Is(err, service.ErrFormJSONInvalid) || errors.Is(err, service.ErrDeployIDRequired) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 获取发起流程表单数据失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(data))
}

// GetTaskFormData 复刻 FormHandler.GetTaskFormData 的分支逻辑
func (h *testFormHandler) GetTaskFormData(c *gin.Context) {
	taskID := c.Query("taskId")
	if taskID == "" {
		c.JSON(http.StatusOK, response.Error("taskId 不能为空"))
		return
	}

	data, err := h.formSvc.GetTaskFormData(taskID)
	if err != nil {
		if errors.Is(err, service.ErrTaskNotFound) {
			c.JSON(http.StatusOK, response.Warn("任务不存在或已被处理"))
			return
		}
		if errors.Is(err, service.ErrTaskFormKeyEmpty) || errors.Is(err, service.ErrFormNotFound) || errors.Is(err, service.ErrFormJSONInvalid) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 获取任务表单回显数据失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(data))
}

// =========================== GetStartFormData 测试用例 ===========================

// TestStartFormData_Success 发起表单成功场景：响应 200 且 data 为解析后的表单内容
func TestStartFormData_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockFormService{
		getStartFormDataFn: func(deployID string) (map[string]interface{}, error) {
			return map[string]interface{}{
				"widgetList": []interface{}{map[string]interface{}{"id": "reason", "type": "input"}},
			}, nil
		},
	}
	h := newTestFormHandler(svc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/flowable/form/startFormData?deployId=deploy_1", nil)

	h.GetStartFormData(c)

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
	if !strings.Contains(string(r.Data), "widgetList") {
		t.Errorf("expected data to contain 'widgetList', got '%s'", string(r.Data))
	}
}

// TestStartFormData_MissingDeployID 发起表单缺 deployId 场景：响应 500 且提示 deployId 不能为空
func TestStartFormData_MissingDeployID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockFormService{}
	h := newTestFormHandler(svc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/flowable/form/startFormData", nil)

	h.GetStartFormData(c)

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
	if r.Msg != "deployId 不能为空" {
		t.Errorf("expected msg 'deployId 不能为空', got '%s'", r.Msg)
	}
}

// TestStartFormData_NotConfigured 发起表单遇到 ErrFormNotConfigured 场景：响应 500 且透传错误文本
func TestStartFormData_NotConfigured(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockFormService{
		getStartFormDataFn: func(deployID string) (map[string]interface{}, error) {
			return nil, service.ErrFormNotConfigured
		},
	}
	h := newTestFormHandler(svc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/flowable/form/startFormData?deployId=deploy_1", nil)

	h.GetStartFormData(c)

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
	if r.Msg != "请先配置流程表单" {
		t.Errorf("expected msg '请先配置流程表单', got '%s'", r.Msg)
	}
}

// TestStartFormData_FormNotFound 发起表单遇到 ErrFormNotFound 场景：响应 500 且透传错误文本
func TestStartFormData_FormNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockFormService{
		getStartFormDataFn: func(deployID string) (map[string]interface{}, error) {
			return nil, service.ErrFormNotFound
		},
	}
	h := newTestFormHandler(svc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/flowable/form/startFormData?deployId=deploy_1", nil)

	h.GetStartFormData(c)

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
	if r.Msg != "表单不存在" {
		t.Errorf("expected msg '表单不存在', got '%s'", r.Msg)
	}
}

// TestStartFormData_SystemError 发起表单遇到未知错误场景：响应 500 且提示系统繁忙
func TestStartFormData_SystemError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockFormService{
		getStartFormDataFn: func(deployID string) (map[string]interface{}, error) {
			return nil, errors.New("db down")
		},
	}
	h := newTestFormHandler(svc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/flowable/form/startFormData?deployId=deploy_1", nil)

	h.GetStartFormData(c)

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
	if r.Msg != "系统繁忙，请稍后再试" {
		t.Errorf("expected msg '系统繁忙，请稍后再试', got '%s'", r.Msg)
	}
}

// =========================== GetTaskFormData 测试用例 ===========================

// TestTaskFormData_Success 任务表单成功场景：响应 200 且 data 为合并后的表单内容
func TestTaskFormData_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockFormService{
		getTaskFormDataFn: func(taskID string) (map[string]interface{}, error) {
			return map[string]interface{}{
				"formJson": map[string]interface{}{
					"widgetList": []interface{}{map[string]interface{}{"id": "reason", "type": "input"}},
				},
			}, nil
		},
	}
	h := newTestFormHandler(svc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/flowable/form/taskFormData?taskId=task_1", nil)

	h.GetTaskFormData(c)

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
	if !strings.Contains(string(r.Data), "widgetList") {
		t.Errorf("expected data to contain 'widgetList', got '%s'", string(r.Data))
	}
}

// TestTaskFormData_MissingTaskID 任务表单缺 taskId 场景：响应 500 且提示 taskId 不能为空
func TestTaskFormData_MissingTaskID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockFormService{}
	h := newTestFormHandler(svc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/flowable/form/taskFormData", nil)

	h.GetTaskFormData(c)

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
	if r.Msg != "taskId 不能为空" {
		t.Errorf("expected msg 'taskId 不能为空', got '%s'", r.Msg)
	}
}

// TestTaskFormData_TaskNotFound 任务表单遇到 ErrTaskNotFound 场景：响应 601 且提示任务不存在或已被处理
func TestTaskFormData_TaskNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockFormService{
		getTaskFormDataFn: func(taskID string) (map[string]interface{}, error) {
			return nil, service.ErrTaskNotFound
		},
	}
	h := newTestFormHandler(svc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/flowable/form/taskFormData?taskId=task_not_exist", nil)

	h.GetTaskFormData(c)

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

// TestTaskFormData_FormKeyEmpty 任务表单遇到 ErrTaskFormKeyEmpty 场景：响应 500 且透传错误文本
func TestTaskFormData_FormKeyEmpty(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockFormService{
		getTaskFormDataFn: func(taskID string) (map[string]interface{}, error) {
			return nil, service.ErrTaskFormKeyEmpty
		},
	}
	h := newTestFormHandler(svc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/flowable/form/taskFormData?taskId=task_1", nil)

	h.GetTaskFormData(c)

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
	if r.Msg != "任务节点未绑定表单" {
		t.Errorf("expected msg '任务节点未绑定表单', got '%s'", r.Msg)
	}
}

// TestTaskFormData_FormNotFound 任务表单遇到 ErrFormNotFound 场景：响应 500 且透传错误文本
func TestTaskFormData_FormNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockFormService{
		getTaskFormDataFn: func(taskID string) (map[string]interface{}, error) {
			return nil, service.ErrFormNotFound
		},
	}
	h := newTestFormHandler(svc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/flowable/form/taskFormData?taskId=task_1", nil)

	h.GetTaskFormData(c)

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
	if r.Msg != "表单不存在" {
		t.Errorf("expected msg '表单不存在', got '%s'", r.Msg)
	}
}

// TestTaskFormData_FormJSONInvalid 任务表单遇到 ErrFormJSONInvalid 场景：响应 500 且透传错误文本
func TestTaskFormData_FormJSONInvalid(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockFormService{
		getTaskFormDataFn: func(taskID string) (map[string]interface{}, error) {
			return nil, service.ErrFormJSONInvalid
		},
	}
	h := newTestFormHandler(svc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/flowable/form/taskFormData?taskId=task_1", nil)

	h.GetTaskFormData(c)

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
	if r.Msg != "表单内容 JSON 解析失败" {
		t.Errorf("expected msg '表单内容 JSON 解析失败', got '%s'", r.Msg)
	}
}

// TestTaskFormData_SystemError 任务表单遇到未知错误场景：响应 500 且提示系统繁忙
func TestTaskFormData_SystemError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockFormService{
		getTaskFormDataFn: func(taskID string) (map[string]interface{}, error) {
			return nil, errors.New("db down")
		},
	}
	h := newTestFormHandler(svc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/flowable/form/taskFormData?taskId=task_1", nil)

	h.GetTaskFormData(c)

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
	if r.Msg != "系统繁忙，请稍后再试" {
		t.Errorf("expected msg '系统繁忙，请稍后再试', got '%s'", r.Msg)
	}
}
