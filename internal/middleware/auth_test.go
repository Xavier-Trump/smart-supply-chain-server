package middleware

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/config"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// mockTokenProvider 是 TokenProvider 接口的测试替身
type mockTokenProvider struct {
	getLoginUserFn func(tokenUUID string) (*model.LoginUser, error)
	refreshTokenFn func(tokenUUID string)
}

func (m *mockTokenProvider) GetLoginUser(tokenUUID string) (*model.LoginUser, error) {
	if m.getLoginUserFn != nil {
		return m.getLoginUserFn(tokenUUID)
	}
	return nil, nil
}

func (m *mockTokenProvider) RefreshToken(tokenUUID string) {
	if m.refreshTokenFn != nil {
		m.refreshTokenFn(tokenUUID)
	}
}

// newTestContext 创建一个带有 httptest.ResponseRecorder 的 *gin.Context，并预设请求方法为 GET
func newTestContext(rec *httptest.ResponseRecorder) (*gin.Context, *gin.Engine) {
	gin.SetMode(gin.TestMode)
	c, r := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	return c, r
}

// parseResponse 从 ResponseRecorder 中解析出 response.Response
func parseResponse(rec *httptest.ResponseRecorder) response.Response {
	var resp response.Response
	json.Unmarshal(rec.Body.Bytes(), &resp)
	return resp
}

// initConfig 确保 config.Cfg 在测试中被初始化
func initConfig() {
	if config.Cfg == nil {
		config.Cfg = &config.Config{
			Token: config.TokenConfig{
				Header:     "Authorization",
				Secret:     "test-secret-key-for-unit-testing",
				ExpireTime: 30,
			},
		}
	}
}

// --- 测试用例 ---

// TestRequireAuth_NoAuthHeader 缺少 Authorization 头 →  返回 401
func TestRequireAuth_NoAuthHeader(t *testing.T) {
	initConfig()
	rec := httptest.NewRecorder()
	c, _ := newTestContext(rec)

	mock := &mockTokenProvider{}
	mw := NewAuthMiddleware(mock)
	mw.RequireAuth(c)

	resp := parseResponse(rec)
	if resp.Code != response.CodeUnauthorized {
		t.Fatalf("expected code %d, got %d", response.CodeUnauthorized, resp.Code)
	}
	if resp.Msg == "" {
		t.Fatal("expected non-empty error message")
	}
}

// TestRequireAuth_InvalidBearerPrefix Authorization 头不含 "Bearer " 前缀 →  返回 401
func TestRequireAuth_InvalidBearerPrefix(t *testing.T) {
	initConfig()
	rec := httptest.NewRecorder()
	c, _ := newTestContext(rec)
	c.Request.Header.Set("Authorization", "Token xxxxx")

	mock := &mockTokenProvider{}
	mw := NewAuthMiddleware(mock)
	mw.RequireAuth(c)

	resp := parseResponse(rec)
	if resp.Code != response.CodeUnauthorized {
		t.Fatalf("expected code %d, got %d", response.CodeUnauthorized, resp.Code)
	}
}

// TestRequireAuth_InvalidJWT Bearer 后的 token 不是合法 JWT →  返回 401
func TestRequireAuth_InvalidJWT(t *testing.T) {
	initConfig()
	rec := httptest.NewRecorder()
	c, _ := newTestContext(rec)
	c.Request.Header.Set("Authorization", "Bearer not.valid.jwt")

	mock := &mockTokenProvider{}
	mw := NewAuthMiddleware(mock)
	mw.RequireAuth(c)

	resp := parseResponse(rec)
	if resp.Code != response.CodeUnauthorized {
		t.Fatalf("expected code %d, got %d", response.CodeUnauthorized, resp.Code)
	}
}

// TestRequireAuth_ValidJWT_RedisMiss JWT 合法但 Redis 中找不到会话 →  返回 401
func TestRequireAuth_ValidJWT_RedisMiss(t *testing.T) {
	initConfig()

	// 生成一个合法 JWT
	tokenStr := mustCreateValidJWT(t, "missing-uuid")

	rec := httptest.NewRecorder()
	c, _ := newTestContext(rec)
	c.Request.Header.Set("Authorization", "Bearer "+tokenStr)

	// GetLoginUser 返回错误模拟 Redis miss
	mock := &mockTokenProvider{
		getLoginUserFn: func(tokenUUID string) (*model.LoginUser, error) {
			return nil, fmt.Errorf("token expired or not found")
		},
	}
	mw := NewAuthMiddleware(mock)
	mw.RequireAuth(c)

	resp := parseResponse(rec)
	if resp.Code != response.CodeUnauthorized {
		t.Fatalf("expected code %d, got %d", response.CodeUnauthorized, resp.Code)
	}
}

// TestRequireAuth_ValidJWT_RedisHit JWT 合法且 Redis 中存在会话 →  正常通过
func TestRequireAuth_ValidJWT_RedisHit(t *testing.T) {
	initConfig()

	tokenStr := mustCreateValidJWT(t, "valid-uuid")

	rec := httptest.NewRecorder()
	c, _ := newTestContext(rec)
	c.Request.Header.Set("Authorization", "Bearer "+tokenStr)

	loginUser := &model.LoginUser{
		Token:    "valid-uuid",
		UserID:   1,
		UserName: "admin",
	}

	refreshCalled := false
	mock := &mockTokenProvider{
		getLoginUserFn: func(tokenUUID string) (*model.LoginUser, error) {
			if tokenUUID != "valid-uuid" {
				t.Fatalf("expected tokenUUID 'valid-uuid', got %q", tokenUUID)
			}
			return loginUser, nil
		},
		refreshTokenFn: func(tokenUUID string) {
			refreshCalled = true
		},
	}
	mw := NewAuthMiddleware(mock)
	mw.RequireAuth(c)

	// 1. 中间件不应 abort；状态码应为 200（未写入）
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	// 2. 检查上下文中的注入值
	if v, exists := c.Get("userId"); !exists || v.(int64) != 1 {
		t.Fatalf("expected userId=1 in context, got %v", v)
	}
	if v, exists := c.Get("userName"); !exists || v.(string) != "admin" {
		t.Fatalf("expected userName='admin' in context, got %v", v)
	}
	if v, exists := c.Get("loginUser"); !exists || v != loginUser {
		t.Fatalf("expected loginUser in context")
	}
	// 3. 必须调用了 RefreshToken
	if !refreshCalled {
		t.Fatal("expected RefreshToken to be called")
	}
}

// mustCreateValidJWT 使用 config.Cfg.Token.Secret 签名一个有效的 JWT
func mustCreateValidJWT(t *testing.T, tokenUUID string) string {
	t.Helper()
	claims := service.LoginClaims{
		LoginUserKey: tokenUUID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject: "testuser",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS512, claims)
	tokenStr, err := token.SignedString([]byte(config.Cfg.Token.Secret))
	if err != nil {
		t.Fatalf("failed to create test JWT: %v", err)
	}
	return tokenStr
}
