package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"

	"github.com/gin-gonic/gin"
)

// mockLoginService 实现 LoginService 接口
type mockLoginService struct {
	token string
	err   error
}

func (m *mockLoginService) Login(ctx context.Context, body *model.LoginBody, ipaddr string) (string, error) {
	return m.token, m.err
}

// loginResp 解析登录接口返回的 JSON
type loginResp struct {
	Code  int    `json:"code"`
	Msg   string `json:"msg"`
	Token string `json:"token,omitempty"`
}

func TestLogin_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockLoginService{token: "jwt-token-abc123"}
	h := NewLoginHandler(svc)

	body := `{"username":"admin","password":"admin123","code":"1234","uuid":"uuid-1"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Login(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp loginResp
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if resp.Code != response.CodeSuccess {
		t.Errorf("expected code %d, got %d", response.CodeSuccess, resp.Code)
	}
	if resp.Token != "jwt-token-abc123" {
		t.Errorf("expected token 'jwt-token-abc123', got '%s'", resp.Token)
	}
	if resp.Msg != "操作成功" {
		t.Errorf("expected msg '操作成功', got '%s'", resp.Msg)
	}
}

func TestLogin_BindError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockLoginService{}
	h := NewLoginHandler(svc)

	// 发送非法的 JSON 导致 ShouldBindJSON 失败
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/login", strings.NewReader("not-json"))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Login(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp loginResp
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if resp.Code != response.CodeError {
		t.Errorf("expected code %d, got %d", response.CodeError, resp.Code)
	}
	if resp.Msg != "请求参数错误" {
		t.Errorf("expected msg '请求参数错误', got '%s'", resp.Msg)
	}
}

func TestLogin_ServiceError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockLoginService{err: errors.New("用户不存在或已删除")}
	h := NewLoginHandler(svc)

	body := `{"username":"nobody","password":"pass123"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Login(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp loginResp
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if resp.Code != response.CodeError {
		t.Errorf("expected code %d, got %d", response.CodeError, resp.Code)
	}
	if resp.Msg != "用户不存在或已删除" {
		t.Errorf("expected msg '用户不存在或已删除', got '%s'", resp.Msg)
	}
}

func TestLogin_MissingRequiredFields(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockLoginService{}
	h := NewLoginHandler(svc)

	// username 和 password 都是 required，传空 JSON 对象触发 binding 校验失败
	body := `{}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Login(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp loginResp
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if resp.Code != response.CodeError {
		t.Errorf("expected code %d, got %d", response.CodeError, resp.Code)
	}
	if resp.Msg != "请求参数错误" {
		t.Errorf("expected msg '请求参数错误', got '%s'", resp.Msg)
	}
}
