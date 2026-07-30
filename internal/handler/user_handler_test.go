package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/gin-gonic/gin"
)

// ---------------------------------------------------------------------------
// handler 包内 mock，实现 service.UserRepoInterface
// 与 service 测试中的 mockUserRepo 结构一致，但包隔离需要重新定义
// ---------------------------------------------------------------------------

type mockUserRepo struct {
	getByUserNameFn       func(userName string) (*model.SysUser, error)
	getByIDFn             func(userID int64) (*model.SysUser, error)
	listFn                func(page, pageSize int, filter repository.UserFilter) ([]model.SysUser, int64, error)
	listAllFn             func(filter repository.UserFilter) ([]model.SysUser, error)
	checkUserNameUniqueFn func(userName string, excludeUserID int64) (*model.SysUser, error)
	checkPhoneUniqueFn    func(phonenumber string, excludeUserID int64) (*model.SysUser, error)
	checkEmailUniqueFn    func(email string, excludeUserID int64) (*model.SysUser, error)
	insertFn              func(user *model.SysUser) error
	updateFn              func(user *model.SysUser) error
	deleteByIDsFn         func(userIDs []int64) error
	resetPasswordFn       func(userID int64, newPassword string) error
	updateStatusFn                func(userID int64, status string) error
	listAllocatedByRoleFn          func(roleID int64, filter repository.UserFilter) ([]model.SysUser, int64, error)
	listUnallocatedByRoleFn        func(roleID int64, filter repository.UserFilter) ([]model.SysUser, int64, error)
}

func (m *mockUserRepo) ListAllocatedByRole(roleID int64, filter repository.UserFilter) ([]model.SysUser, int64, error) {
	if m.listAllocatedByRoleFn != nil { return m.listAllocatedByRoleFn(roleID, filter) }; return nil, 0, nil
}
func (m *mockUserRepo) ListUnallocatedByRole(roleID int64, filter repository.UserFilter) ([]model.SysUser, int64, error) {
	if m.listUnallocatedByRoleFn != nil { return m.listUnallocatedByRoleFn(roleID, filter) }; return nil, 0, nil
}

func (m *mockUserRepo) GetByUserName(userName string) (*model.SysUser, error) {
	if m.getByUserNameFn != nil {
		return m.getByUserNameFn(userName)
	}
	return nil, errors.New("not found")
}

func (m *mockUserRepo) GetByID(userID int64) (*model.SysUser, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(userID)
	}
	return nil, errors.New("not found")
}

func (m *mockUserRepo) List(page, pageSize int, filter repository.UserFilter) ([]model.SysUser, int64, error) {
	if m.listFn != nil {
		return m.listFn(page, pageSize, filter)
	}
	return nil, 0, nil
}

func (m *mockUserRepo) ListAll(filter repository.UserFilter) ([]model.SysUser, error) {
	if m.listAllFn != nil {
		return m.listAllFn(filter)
	}
	return nil, nil
}

func (m *mockUserRepo) CheckUserNameUnique(userName string, excludeUserID int64) (*model.SysUser, error) {
	if m.checkUserNameUniqueFn != nil {
		return m.checkUserNameUniqueFn(userName, excludeUserID)
	}
	return nil, nil
}

func (m *mockUserRepo) CheckPhoneUnique(phonenumber string, excludeUserID int64) (*model.SysUser, error) {
	if m.checkPhoneUniqueFn != nil {
		return m.checkPhoneUniqueFn(phonenumber, excludeUserID)
	}
	return nil, nil
}

func (m *mockUserRepo) CheckEmailUnique(email string, excludeUserID int64) (*model.SysUser, error) {
	if m.checkEmailUniqueFn != nil {
		return m.checkEmailUniqueFn(email, excludeUserID)
	}
	return nil, nil
}

func (m *mockUserRepo) Insert(user *model.SysUser) error {
	if m.insertFn != nil {
		return m.insertFn(user)
	}
	return nil
}

func (m *mockUserRepo) Update(user *model.SysUser) error {
	if m.updateFn != nil {
		return m.updateFn(user)
	}
	return nil
}

func (m *mockUserRepo) DeleteByIDs(userIDs []int64) error {
	if m.deleteByIDsFn != nil {
		return m.deleteByIDsFn(userIDs)
	}
	return nil
}

func (m *mockUserRepo) ResetPassword(userID int64, newPassword string) error {
	if m.resetPasswordFn != nil {
		return m.resetPasswordFn(userID, newPassword)
	}
	return nil
}

func (m *mockUserRepo) UpdateStatus(userID int64, status string) error {
	if m.updateStatusFn != nil {
		return m.updateStatusFn(userID, status)
	}
	return nil
}

// ---------------------------------------------------------------------------
// user_test.go 辅助
// ---------------------------------------------------------------------------

// userHandlerResp 解析 handler 返回的 JSON（兼容 Response / PageResult）
type userHandlerResp struct {
	Code  int         `json:"code"`
	Msg   string      `json:"msg"`
	Data  interface{} `json:"data,omitempty"`
	Total int64       `json:"total,omitempty"`
	Rows  interface{} `json:"rows,omitempty"`
}

// newUserHandlerCtx 创建带 loginUser 的 Gin 测试 context
func newUserHandlerCtx(lu *model.LoginUser) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set("loginUser", lu)
	return c, w
}

// adminLoginUser 返回一个 admin 身份的登录用户，方便大多数正常路径测试
func adminLoginUser() *model.LoginUser {
	return &model.LoginUser{UserID: 1, UserName: "admin"}
}

// =============================================================================
// List — GET 查询参数 → 200 + PageResult
// =============================================================================

func TestUserHandler_List_Success(t *testing.T) {
	repo := &mockUserRepo{
		listFn: func(page, pageSize int, filter repository.UserFilter) ([]model.SysUser, int64, error) {
			return []model.SysUser{
				{UserID: 1, UserName: "admin", NickName: "管理员"},
			}, 1, nil
		},
	}
	svc := service.NewUserService(repo)
	h := NewUserHandler(svc)

	c, w := newUserHandlerCtx(adminLoginUser())
	c.Request = httptest.NewRequest(http.MethodGet, "/system/user/list?pageNum=1&pageSize=10", nil)

	h.List(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp userHandlerResp
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if resp.Code != response.CodeSuccess {
		t.Errorf("expected code %d, got %d", response.CodeSuccess, resp.Code)
	}
	if resp.Total != 1 {
		t.Errorf("expected total 1, got %d", resp.Total)
	}
	if resp.Msg != "查询成功" {
		t.Errorf("expected msg '查询成功', got '%s'", resp.Msg)
	}
}

func TestUserHandler_List_ServiceError(t *testing.T) {
	repo := &mockUserRepo{
		listFn: func(page, pageSize int, filter repository.UserFilter) ([]model.SysUser, int64, error) {
			return nil, 0, errors.New("DB error")
		},
	}
	svc := service.NewUserService(repo)
	h := NewUserHandler(svc)

	c, w := newUserHandlerCtx(adminLoginUser())
	c.Request = httptest.NewRequest(http.MethodGet, "/system/user/list?pageNum=1&pageSize=10", nil)

	h.List(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp userHandlerResp
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Code != response.CodeError {
		t.Errorf("expected code %d, got %d", response.CodeError, resp.Code)
	}
}

// =============================================================================
// GetInfo — GET /:userId
// =============================================================================

func TestUserHandler_GetInfo_Success(t *testing.T) {
	repo := &mockUserRepo{
		getByIDFn: func(userID int64) (*model.SysUser, error) {
			return &model.SysUser{UserID: 5, UserName: "testuser", NickName: "测试", DeptID: ptrInt64H(1)}, nil
		},
	}
	svc := service.NewUserService(repo)
	h := NewUserHandler(svc)

	c, w := newUserHandlerCtx(adminLoginUser())
	c.Request = httptest.NewRequest(http.MethodGet, "/system/user/5", nil)
	c.Params = gin.Params{{Key: "userId", Value: "5"}}

	h.GetInfo(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp userHandlerResp
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Code != response.CodeSuccess {
		t.Errorf("expected code %d, got %d", response.CodeSuccess, resp.Code)
	}
}

func TestUserHandler_GetInfo_InvalidUserID(t *testing.T) {
	svc := service.NewUserService(&mockUserRepo{})
	h := NewUserHandler(svc)

	c, w := newUserHandlerCtx(adminLoginUser())
	c.Request = httptest.NewRequest(http.MethodGet, "/system/user/abc", nil)
	c.Params = gin.Params{{Key: "userId", Value: "abc"}}

	h.GetInfo(c)

	var resp userHandlerResp
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Code != response.CodeError {
		t.Errorf("expected code %d, got %d", response.CodeError, resp.Code)
	}
}

func TestUserHandler_GetInfo_EmptyUserID(t *testing.T) {
	svc := service.NewUserService(&mockUserRepo{})
	h := NewUserHandler(svc)

	c, w := newUserHandlerCtx(adminLoginUser())
	c.Request = httptest.NewRequest(http.MethodGet, "/system/user/", nil)
	// 不设置 Params → userId 为空字符串

	h.GetInfo(c)

	var resp userHandlerResp
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Code != response.CodeSuccess {
		t.Errorf("expected code %d, got %d", response.CodeSuccess, resp.Code)
	}
}

// =============================================================================
// Add — POST JSON body
// =============================================================================

func TestUserHandler_Add_Success(t *testing.T) {
	insertCalled := false
	repo := &mockUserRepo{
		checkUserNameUniqueFn: func(userName string, excludeUserID int64) (*model.SysUser, error) {
			return nil, errors.New("not found")
		},
		insertFn: func(user *model.SysUser) error {
			insertCalled = true
			return nil
		},
	}
	svc := service.NewUserService(repo)
	h := NewUserHandler(svc)

	body := `{"userName":"newuser","nickName":"新用户","password":"123456"}`
	c, w := newUserHandlerCtx(adminLoginUser())
	c.Request = httptest.NewRequest(http.MethodPost, "/system/user", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Add(c)

	var resp userHandlerResp
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Code != response.CodeSuccess {
		t.Errorf("expected code %d, got %d (msg=%s)", response.CodeSuccess, resp.Code, resp.Msg)
	}
	if !insertCalled {
		t.Error("Insert should have been called")
	}
}

func TestUserHandler_Add_DuplicateUserName(t *testing.T) {
	repo := &mockUserRepo{
		checkUserNameUniqueFn: func(userName string, excludeUserID int64) (*model.SysUser, error) {
			return &model.SysUser{UserID: 99, UserName: userName}, nil
		},
	}
	svc := service.NewUserService(repo)
	h := NewUserHandler(svc)

	body := `{"userName":"duplicate","nickName":"重复","password":"123456"}`
	c, w := newUserHandlerCtx(adminLoginUser())
	c.Request = httptest.NewRequest(http.MethodPost, "/system/user", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Add(c)

	var resp userHandlerResp
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Code != response.CodeError {
		t.Errorf("expected code %d, got %d", response.CodeError, resp.Code)
	}
}

func TestUserHandler_Add_BindError(t *testing.T) {
	svc := service.NewUserService(&mockUserRepo{})
	h := NewUserHandler(svc)

	c, w := newUserHandlerCtx(adminLoginUser())
	c.Request = httptest.NewRequest(http.MethodPost, "/system/user", strings.NewReader("not-json"))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Add(c)

	var resp userHandlerResp
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Code != response.CodeError {
		t.Errorf("expected code %d, got %d", response.CodeError, resp.Code)
	}
}

// =============================================================================
// Edit — PUT JSON body
// =============================================================================

func TestUserHandler_Edit_Success(t *testing.T) {
	updateCalled := false
	repo := &mockUserRepo{
		getByIDFn: func(userID int64) (*model.SysUser, error) {
			return &model.SysUser{UserID: 5, UserName: "oldname", DeptID: ptrInt64H(1)}, nil
		},
		checkUserNameUniqueFn: func(userName string, excludeUserID int64) (*model.SysUser, error) {
			return nil, errors.New("not found")
		},
		updateFn: func(user *model.SysUser) error {
			updateCalled = true
			return nil
		},
	}
	svc := service.NewUserService(repo)
	h := NewUserHandler(svc)

	body := `{"userId":5,"userName":"newname","nickName":"新昵称"}`
	c, w := newUserHandlerCtx(adminLoginUser())
	c.Request = httptest.NewRequest(http.MethodPut, "/system/user", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Edit(c)

	var resp userHandlerResp
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Code != response.CodeSuccess {
		t.Errorf("expected code %d, got %d (msg=%s)", response.CodeSuccess, resp.Code, resp.Msg)
	}
	if !updateCalled {
		t.Error("Update should have been called")
	}
}

func TestUserHandler_Edit_CannotEditAdmin(t *testing.T) {
	repo := &mockUserRepo{
		getByIDFn: func(userID int64) (*model.SysUser, error) {
			return &model.SysUser{UserID: 1, UserName: "admin"}, nil
		},
	}
	svc := service.NewUserService(repo)
	h := NewUserHandler(svc)

	body := `{"userId":1,"userName":"admin","nickName":"管理员"}`
	c, w := newUserHandlerCtx(adminLoginUser())
	c.Request = httptest.NewRequest(http.MethodPut, "/system/user", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Edit(c)

	var resp userHandlerResp
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Code != response.CodeError {
		t.Errorf("expected code %d, got %d", response.CodeError, resp.Code)
	}
}

// =============================================================================
// Remove — DELETE /:userIds
// =============================================================================

func TestUserHandler_Remove_Success(t *testing.T) {
	deleteCalled := false
	repo := &mockUserRepo{
		getByIDFn: func(userID int64) (*model.SysUser, error) {
			return &model.SysUser{UserID: userID, UserName: "user", DeptID: ptrInt64H(1)}, nil
		},
		deleteByIDsFn: func(userIDs []int64) error {
			deleteCalled = true
			return nil
		},
	}
	svc := service.NewUserService(repo)
	h := NewUserHandler(svc)

	c, w := newUserHandlerCtx(adminLoginUser())
	c.Request = httptest.NewRequest(http.MethodDelete, "/system/user/3,4", nil)
	c.Params = gin.Params{{Key: "userIds", Value: "3,4"}}

	h.Remove(c)

	var resp userHandlerResp
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Code != response.CodeSuccess {
		t.Errorf("expected code %d, got %d (msg=%s)", response.CodeSuccess, resp.Code, resp.Msg)
	}
	if !deleteCalled {
		t.Error("DeleteByIDs should have been called")
	}
}

func TestUserHandler_Remove_CannotDeleteSelf(t *testing.T) {
	svc := service.NewUserService(&mockUserRepo{})
	h := NewUserHandler(svc)

	c, w := newUserHandlerCtx(adminLoginUser() /* UserID=1 */)
	c.Request = httptest.NewRequest(http.MethodDelete, "/system/user/1", nil)
	c.Params = gin.Params{{Key: "userIds", Value: "1"}}

	h.Remove(c)

	var resp userHandlerResp
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Code != response.CodeError {
		t.Errorf("expected code %d, got %d", response.CodeError, resp.Code)
	}
}

func TestUserHandler_Remove_InvalidUserID(t *testing.T) {
	svc := service.NewUserService(&mockUserRepo{})
	h := NewUserHandler(svc)

	c, w := newUserHandlerCtx(adminLoginUser())
	c.Request = httptest.NewRequest(http.MethodDelete, "/system/user/abc", nil)
	c.Params = gin.Params{{Key: "userIds", Value: "abc"}}

	h.Remove(c)

	var resp userHandlerResp
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Code != response.CodeError {
		t.Errorf("expected code %d, got %d", response.CodeError, resp.Code)
	}
}

// =============================================================================
// ResetPwd — PUT JSON body
// =============================================================================

func TestUserHandler_ResetPwd_Success(t *testing.T) {
	resetCalled := false
	repo := &mockUserRepo{
		getByIDFn: func(userID int64) (*model.SysUser, error) {
			return &model.SysUser{UserID: 5, UserName: "user", DeptID: ptrInt64H(1)}, nil
		},
		resetPasswordFn: func(userID int64, newPassword string) error {
			resetCalled = true
			return nil
		},
	}
	svc := service.NewUserService(repo)
	h := NewUserHandler(svc)

	body := `{"userId":5,"password":"newpwd123"}`
	c, w := newUserHandlerCtx(adminLoginUser())
	c.Request = httptest.NewRequest(http.MethodPut, "/system/user/resetPwd", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.ResetPwd(c)

	var resp userHandlerResp
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Code != response.CodeSuccess {
		t.Errorf("expected code %d, got %d (msg=%s)", response.CodeSuccess, resp.Code, resp.Msg)
	}
	if !resetCalled {
		t.Error("ResetPassword should have been called")
	}
}

func TestUserHandler_ResetPwd_CannotEditAdmin(t *testing.T) {
	repo := &mockUserRepo{
		getByIDFn: func(userID int64) (*model.SysUser, error) {
			return &model.SysUser{UserID: 1, UserName: "admin"}, nil
		},
	}
	svc := service.NewUserService(repo)
	h := NewUserHandler(svc)

	body := `{"userId":1,"password":"newpwd"}`
	c, w := newUserHandlerCtx(adminLoginUser())
	c.Request = httptest.NewRequest(http.MethodPut, "/system/user/resetPwd", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.ResetPwd(c)

	var resp userHandlerResp
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Code != response.CodeError {
		t.Errorf("expected code %d, got %d", response.CodeError, resp.Code)
	}
}

// =============================================================================
// ChangeStatus — PUT JSON body
// =============================================================================

func TestUserHandler_ChangeStatus_Success(t *testing.T) {
	statusCalled := false
	repo := &mockUserRepo{
		getByIDFn: func(userID int64) (*model.SysUser, error) {
			return &model.SysUser{UserID: 5, UserName: "user", DeptID: ptrInt64H(1)}, nil
		},
		updateStatusFn: func(userID int64, status string) error {
			statusCalled = true
			return nil
		},
	}
	svc := service.NewUserService(repo)
	h := NewUserHandler(svc)

	body := `{"userId":5,"status":"1"}`
	c, w := newUserHandlerCtx(adminLoginUser())
	c.Request = httptest.NewRequest(http.MethodPut, "/system/user/changeStatus", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.ChangeStatus(c)

	var resp userHandlerResp
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Code != response.CodeSuccess {
		t.Errorf("expected code %d, got %d (msg=%s)", response.CodeSuccess, resp.Code, resp.Msg)
	}
	if !statusCalled {
		t.Error("UpdateStatus should have been called")
	}
}

func TestUserHandler_ChangeStatus_CannotEditAdmin(t *testing.T) {
	repo := &mockUserRepo{
		getByIDFn: func(userID int64) (*model.SysUser, error) {
			return &model.SysUser{UserID: 1, UserName: "admin"}, nil
		},
	}
	svc := service.NewUserService(repo)
	h := NewUserHandler(svc)

	body := `{"userId":1,"status":"1"}`
	c, w := newUserHandlerCtx(adminLoginUser())
	c.Request = httptest.NewRequest(http.MethodPut, "/system/user/changeStatus", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.ChangeStatus(c)

	var resp userHandlerResp
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Code != response.CodeError {
		t.Errorf("expected code %d, got %d", response.CodeError, resp.Code)
	}
}

// =============================================================================
// 辅助函数
// =============================================================================

func ptrInt64H(v int64) *int64 {
	return &v
}
