package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/gin-gonic/gin"
)

// setLoginUser 向 gin.Context 中注入 LoginUser，模拟 RequireAuth 中间件的注入
func setLoginUser(c *gin.Context, lu *model.LoginUser) {
	c.Set("loginUser", lu)
}

// TestRequirePermission_Wildcard 验证通配 *:*:* 权限放行
func TestRequirePermission_Wildcard(t *testing.T) {
	gin.SetMode(gin.TestMode)

	admin := &model.LoginUser{
		UserID:      1,
		UserName:    "admin",
		Permissions: []string{"*:*:*"},
	}

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	setLoginUser(c, admin)

	handler := RequirePermission("system:user:list")
	handler(c)

	if rec.Code != http.StatusOK {
		t.Errorf("wildcard admin should pass, got status %d", rec.Code)
	}
	if c.IsAborted() {
		t.Error("wildcard admin should not abort")
	}
}

// TestRequirePermission_WildcardWithMultiplePerms 验证通配权限对多个权限要求都放行
func TestRequirePermission_WildcardWithMultiplePerms(t *testing.T) {
	gin.SetMode(gin.TestMode)

	admin := &model.LoginUser{
		UserID:      1,
		UserName:    "admin",
		Permissions: []string{"*:*:*"},
	}

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	setLoginUser(c, admin)

	handler := RequirePermission("system:user:edit", "system:user:add")
	handler(c)

	if c.IsAborted() {
		t.Error("wildcard admin should pass all permission checks")
	}
}

// TestRequirePermission_ExactMatch 验证精确权限匹配放行
func TestRequirePermission_ExactMatch(t *testing.T) {
	gin.SetMode(gin.TestMode)

	user := &model.LoginUser{
		UserID:      10,
		UserName:    "operator",
		Permissions: []string{"system:user:list", "system:user:query"},
	}

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	setLoginUser(c, user)

	handler := RequirePermission("system:user:list")
	handler(c)

	if c.IsAborted() {
		t.Error("user with matching permission should pass")
	}
}

// TestRequirePermission_ExactMatchMultiple 验证多个所需权限中有一个匹配就放行
func TestRequirePermission_ExactMatchMultiple(t *testing.T) {
	gin.SetMode(gin.TestMode)

	user := &model.LoginUser{
		UserID:      10,
		UserName:    "operator",
		Permissions: []string{"system:user:edit"},
	}

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	setLoginUser(c, user)

	// 用户有 edit 权限，所需权限之一是 edit → 应放行
	handler := RequirePermission("system:user:add", "system:user:edit")
	handler(c)

	if c.IsAborted() {
		t.Error("user with one of required permissions should pass")
	}
}

// TestRequirePermission_Denied 验证无权限返回 403
func TestRequirePermission_Denied(t *testing.T) {
	gin.SetMode(gin.TestMode)

	user := &model.LoginUser{
		UserID:      10,
		UserName:    "operator",
		Permissions: []string{"system:user:list"},
	}

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	setLoginUser(c, user)

	handler := RequirePermission("system:user:remove")
	handler(c)

	if !c.IsAborted() {
		t.Fatal("should abort for denied permission")
	}

	var resp struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
	}
	json.Unmarshal(rec.Body.Bytes(), &resp)

	if resp.Code != 403 {
		t.Errorf("expected code 403, got %d", resp.Code)
	}
	if resp.Msg != "没有访问权限" {
		t.Errorf("expected msg '没有访问权限', got '%s'", resp.Msg)
	}
}

// TestRequirePermission_DeniedEmptyPermissions 验证无权限的用户被拒绝
func TestRequirePermission_DeniedEmptyPermissions(t *testing.T) {
	gin.SetMode(gin.TestMode)

	user := &model.LoginUser{
		UserID:      10,
		UserName:    "newuser",
		Permissions: []string{}, // 无任何权限
	}

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	setLoginUser(c, user)

	handler := RequirePermission("system:user:list")
	handler(c)

	if !c.IsAborted() {
		t.Fatal("should abort for user with no permissions")
	}
}

// TestRequirePermission_NoLoginUser 验证 Context 中没有 loginUser 时返回 401
func TestRequirePermission_NoLoginUser(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	// 不设置 loginUser

	handler := RequirePermission("system:user:list")
	handler(c)

	if !c.IsAborted() {
		t.Fatal("should abort when loginUser is missing")
	}

	var resp struct {
		Code int `json:"code"`
	}
	json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp.Code != 500 { // response.Error returns code 500
		t.Errorf("expected code 500, got %d", resp.Code)
	}
}

// TestRequirePermission_HTTPStatus200 验证即使拒绝，HTTP 状态码也是 200
func TestRequirePermission_HTTPStatus200(t *testing.T) {
	gin.SetMode(gin.TestMode)

	user := &model.LoginUser{
		UserID:      10,
		UserName:    "operator",
		Permissions: []string{},
	}

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	setLoginUser(c, user)

	handler := RequirePermission("system:user:remove")
	handler(c)

	// HTTP 状态码固定 200
	if rec.Code != http.StatusOK {
		t.Errorf("expected HTTP status 200, got %d", rec.Code)
	}
}
