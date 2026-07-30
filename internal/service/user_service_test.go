package service

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/gin-gonic/gin"
)

// mockUserRepo 是 UserRepo 的 mock 实现
type mockUserRepo struct {
	getByUserNameFn      func(userName string) (*model.SysUser, error)
	getByIDFn            func(userID int64) (*model.SysUser, error)
	listFn               func(page, pageSize int, filter repository.UserFilter) ([]model.SysUser, int64, error)
	listAllFn            func(filter repository.UserFilter) ([]model.SysUser, error)
	checkUserNameUniqueFn func(userName string, excludeUserID int64) (*model.SysUser, error)
	checkPhoneUniqueFn   func(phonenumber string, excludeUserID int64) (*model.SysUser, error)
	checkEmailUniqueFn   func(email string, excludeUserID int64) (*model.SysUser, error)
	insertFn             func(user *model.SysUser) error
	updateFn             func(user *model.SysUser) error
	deleteByIDsFn        func(userIDs []int64) error
	resetPasswordFn      func(userID int64, newPassword string) error
	updateStatusFn               func(userID int64, status string) error
	listAllocatedByRoleFn         func(roleID int64, filter repository.UserFilter) ([]model.SysUser, int64, error)
	listUnallocatedByRoleFn       func(roleID int64, filter repository.UserFilter) ([]model.SysUser, int64, error)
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

// setLoginUserToCtx 向 gin.Context 注入 LoginUser
func setLoginUserToCtx(c *gin.Context, lu *model.LoginUser) {
	c.Set("loginUser", lu)
}

// newUserTestContext 创建带 LoginUser 的测试 context
func newUserTestContext(lu *model.LoginUser) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	c.Set("loginUser", lu)
	return c, w
}

// =============================================================================
// getLoginUser 测试
// =============================================================================

func TestGetLoginUser_Exists(t *testing.T) {
	lu := &model.LoginUser{UserID: 5, UserName: "test"}
	c, _ := newUserTestContext(lu)
	got, err := getLoginUser(c)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got.UserID != 5 {
		t.Errorf("expected UserID 5, got %d", got.UserID)
	}
}

func TestGetLoginUser_Missing(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)

	_, err := getLoginUser(c)
	if err == nil {
		t.Fatal("expected error for missing loginUser")
	}
}

// =============================================================================
// InsertUser 测试
// =============================================================================

func TestInsertUser_UserNameDuplicate(t *testing.T) {
	repo := &mockUserRepo{
		checkUserNameUniqueFn: func(userName string, excludeUserID int64) (*model.SysUser, error) {
			return &model.SysUser{UserID: 99, UserName: userName}, nil
		},
	}
	svc := NewUserService(repo)
	lu := &model.LoginUser{UserID: 1, UserName: "admin"}
	c, _ := newUserTestContext(lu)

	body := &model.CreateUserBody{
		UserName: "zhangsan",
		NickName: "张三",
		Password: "123456",
	}
	err := svc.InsertUser(c, body)
	if !errors.Is(err, ErrUserNameDuplicate) {
		t.Errorf("expected ErrUserNameDuplicate, got %v", err)
	}
}

func TestInsertUser_PhoneDuplicate(t *testing.T) {
	repo := &mockUserRepo{
		checkUserNameUniqueFn: func(userName string, excludeUserID int64) (*model.SysUser, error) {
			return nil, errors.New("not found")
		},
		checkPhoneUniqueFn: func(phonenumber string, excludeUserID int64) (*model.SysUser, error) {
			return &model.SysUser{UserID: 88, Phonenumber: phonenumber}, nil
		},
	}
	svc := NewUserService(repo)
	lu := &model.LoginUser{UserID: 1, UserName: "admin"}
	c, _ := newUserTestContext(lu)

	body := &model.CreateUserBody{
		UserName:    "zhangsan",
		NickName:    "张三",
		Password:    "123456",
		Phonenumber: "13800138000",
	}
	err := svc.InsertUser(c, body)
	if !errors.Is(err, ErrPhoneDuplicate) {
		t.Errorf("expected ErrPhoneDuplicate, got %v", err)
	}
}

func TestInsertUser_EmailDuplicate(t *testing.T) {
	repo := &mockUserRepo{
		checkUserNameUniqueFn: func(userName string, excludeUserID int64) (*model.SysUser, error) {
			return nil, errors.New("not found")
		},
		checkPhoneUniqueFn: func(phonenumber string, excludeUserID int64) (*model.SysUser, error) {
			return nil, errors.New("not found")
		},
		checkEmailUniqueFn: func(email string, excludeUserID int64) (*model.SysUser, error) {
			return &model.SysUser{UserID: 77, Email: email}, nil
		},
	}
	svc := NewUserService(repo)
	lu := &model.LoginUser{UserID: 1, UserName: "admin"}
	c, _ := newUserTestContext(lu)

	body := &model.CreateUserBody{
		UserName: "zhangsan",
		NickName: "张三",
		Password: "123456",
		Email:    "test@test.com",
	}
	err := svc.InsertUser(c, body)
	if !errors.Is(err, ErrEmailDuplicate) {
		t.Errorf("expected ErrEmailDuplicate, got %v", err)
	}
}

func TestInsertUser_Success(t *testing.T) {
	insertCalled := false
	repo := &mockUserRepo{
		checkUserNameUniqueFn: func(userName string, excludeUserID int64) (*model.SysUser, error) {
			return nil, errors.New("not found")
		},
		insertFn: func(user *model.SysUser) error {
			insertCalled = true
			if user.UserName != "zhangsan" {
				t.Errorf("expected UserName 'zhangsan', got %q", user.UserName)
			}
			if user.Status != "0" {
				t.Errorf("expected default Status '0', got %q", user.Status)
			}
			if user.DelFlag != "0" {
				t.Errorf("expected DelFlag '0', got %q", user.DelFlag)
			}
			if user.CreateBy != "admin" {
				t.Errorf("expected CreateBy 'admin', got %q", user.CreateBy)
			}
			if user.Password == "123456" {
				t.Error("password should be bcrypt hashed")
			}
			return nil
		},
	}
	svc := NewUserService(repo)
	lu := &model.LoginUser{UserID: 1, UserName: "admin"}
	c, _ := newUserTestContext(lu)

	body := &model.CreateUserBody{
		UserName: "zhangsan",
		NickName: "张三",
		Password: "123456",
	}
	err := svc.InsertUser(c, body)
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if !insertCalled {
		t.Fatal("Insert should have been called")
	}
}

// =============================================================================
// UpdateUser 测试
// =============================================================================

func TestUpdateUser_CannotEditAdmin(t *testing.T) {
	repo := &mockUserRepo{
		getByIDFn: func(userID int64) (*model.SysUser, error) {
			return &model.SysUser{UserID: 1, UserName: "admin"}, nil // admin
		},
	}
	svc := NewUserService(repo)
	lu := &model.LoginUser{UserID: 1, UserName: "admin"}
	c, _ := newUserTestContext(lu)

	body := &model.UpdateUserBody{
		UserID:   1,
		UserName: "admin",
		NickName: "管理员",
	}
	err := svc.UpdateUser(c, body)
	if !errors.Is(err, ErrCannotEditAdmin) {
		t.Errorf("expected ErrCannotEditAdmin, got %v", err)
	}
}

func TestUpdateUser_ExcludesSelf_UniqueCheck(t *testing.T) {
	// 验证编辑时 CheckUserNameUnique 的 excludeUserID 正确传递
	var capturedExcludeID int64 = -1
	repo := &mockUserRepo{
		getByIDFn: func(userID int64) (*model.SysUser, error) {
			return &model.SysUser{UserID: 5, UserName: "oldname", DeptID: ptrInt64(1)}, nil
		},
		checkUserNameUniqueFn: func(userName string, excludeUserID int64) (*model.SysUser, error) {
			capturedExcludeID = excludeUserID
			return nil, errors.New("not found") // 唯一
		},
	}
	svc := NewUserService(repo)
	lu := &model.LoginUser{UserID: 1, UserName: "admin"} // admin 跳过数据权限
	c, _ := newUserTestContext(lu)

	body := &model.UpdateUserBody{
		UserID:   5,
		UserName: "newname",
		NickName: "新昵称",
	}
	err := svc.UpdateUser(c, body)
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if capturedExcludeID != 5 {
		t.Errorf("expected excludeUserID=5, got %d", capturedExcludeID)
	}
}

// =============================================================================
// DeleteUsers 测试
// =============================================================================

func TestDeleteUsers_CannotDeleteSelf(t *testing.T) {
	svc := NewUserService(&mockUserRepo{})
	lu := &model.LoginUser{UserID: 5, UserName: "user"}
	c, _ := newUserTestContext(lu)

	err := svc.DeleteUsers(c, []int64{5, 6}) // 包含自己
	if !errors.Is(err, ErrCannotDeleteSelf) {
		t.Errorf("expected ErrCannotDeleteSelf, got %v", err)
	}
}

func TestDeleteUsers_CannotDeleteAdmin(t *testing.T) {
	repo := &mockUserRepo{
		getByIDFn: func(userID int64) (*model.SysUser, error) {
			return &model.SysUser{UserID: 1, UserName: "admin"}, nil // admin
		},
	}
	svc := NewUserService(repo)
	lu := &model.LoginUser{UserID: 2, UserName: "user"} // 不是 admin，但目标用户是 admin
	c, _ := newUserTestContext(lu)

	err := svc.DeleteUsers(c, []int64{1})
	if !errors.Is(err, ErrCannotEditAdmin) {
		t.Errorf("expected ErrCannotEditAdmin, got %v", err)
	}
}

func TestDeleteUsers_Success(t *testing.T) {
	deleteCalled := false
	var deleteIDs []int64
	repo := &mockUserRepo{
		getByIDFn: func(userID int64) (*model.SysUser, error) {
			return &model.SysUser{UserID: userID, UserName: "user" + numStr(userID), DeptID: ptrInt64(1)}, nil
		},
		deleteByIDsFn: func(userIDs []int64) error {
			deleteCalled = true
			deleteIDs = userIDs
			return nil
		},
	}
	svc := NewUserService(repo)
	lu := &model.LoginUser{UserID: 1, UserName: "admin"} // admin 跳过数据权限
	c, _ := newUserTestContext(lu)

	err := svc.DeleteUsers(c, []int64{3, 4})
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if !deleteCalled {
		t.Fatal("DeleteByIDs should have been called")
	}
	if len(deleteIDs) != 2 {
		t.Errorf("expected 2 userIDs, got %d", len(deleteIDs))
	}
}

// =============================================================================
// ListUsers 数据权限过滤 测试
// =============================================================================

func TestListUsers_AdminSeesAll(t *testing.T) {
	listCalled := false
	repo := &mockUserRepo{
		listFn: func(page, pageSize int, filter repository.UserFilter) ([]model.SysUser, int64, error) {
			listCalled = true
			if filter.DeptID != nil {
				t.Error("admin should not have dept filter")
			}
			return nil, 0, nil
		},
	}
	svc := NewUserService(repo)
	lu := &model.LoginUser{UserID: 1, UserName: "admin"} // admin
	c, _ := newUserTestContext(lu)

	_, err := svc.ListUsers(c, 1, 10, repository.UserFilter{})
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if !listCalled {
		t.Error("List should have been called")
	}
}

func TestListUsers_NonAdminFilteredByDept(t *testing.T) {
	var capturedFilter repository.UserFilter
	deptID := ptrInt64(3)
	repo := &mockUserRepo{
		listFn: func(page, pageSize int, filter repository.UserFilter) ([]model.SysUser, int64, error) {
			capturedFilter = filter
			return nil, 0, nil
		},
	}
	svc := NewUserService(repo)
	lu := &model.LoginUser{UserID: 10, UserName: "user", DeptID: deptID}
	c, _ := newUserTestContext(lu)

	_, err := svc.ListUsers(c, 1, 10, repository.UserFilter{})
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if capturedFilter.DeptID == nil || *capturedFilter.DeptID != 3 {
		t.Errorf("expected dept filter 3, got %v", capturedFilter.DeptID)
	}
}

// =============================================================================
// ExportUsers 测试
// =============================================================================

func TestExportUsers_Basic(t *testing.T) {
	repo := &mockUserRepo{
		listAllFn: func(filter repository.UserFilter) ([]model.SysUser, error) {
			return []model.SysUser{
				{UserID: 1, UserName: "admin", NickName: "管理员", Status: "0"},
			}, nil
		},
	}
	svc := NewUserService(repo)
	lu := &model.LoginUser{UserID: 1, UserName: "admin"}
	c, _ := newUserTestContext(lu)

	data, err := svc.ExportUsers(c, repository.UserFilter{})
	if err != nil {
		t.Fatalf("ExportUsers failed: %v", err)
	}
	if len(data) == 0 {
		t.Error("expected non-empty export data")
	}
}

func TestExportUsers_EmptyResult(t *testing.T) {
	repo := &mockUserRepo{
		listAllFn: func(filter repository.UserFilter) ([]model.SysUser, error) {
			return []model.SysUser{}, nil
		},
	}
	svc := NewUserService(repo)
	lu := &model.LoginUser{UserID: 1, UserName: "admin"}
	c, _ := newUserTestContext(lu)

	data, err := svc.ExportUsers(c, repository.UserFilter{})
	if err != nil {
		t.Fatalf("ExportUsers failed: %v", err)
	}
	if len(data) == 0 {
		t.Error("export should return valid xlsx even with no rows")
	}
}

// =============================================================================
// ResetUserPassword 测试
// =============================================================================

func TestResetUserPassword_CannotResetAdmin(t *testing.T) {
	repo := &mockUserRepo{
		getByIDFn: func(userID int64) (*model.SysUser, error) {
			return &model.SysUser{UserID: 1, UserName: "admin"}, nil
		},
	}
	svc := NewUserService(repo)
	lu := &model.LoginUser{UserID: 1, UserName: "admin"}
	c, _ := newUserTestContext(lu)

	err := svc.ResetUserPassword(c, 1, "newpassword")
	if !errors.Is(err, ErrCannotEditAdmin) {
		t.Errorf("expected ErrCannotEditAdmin, got %v", err)
	}
}

func TestResetUserPassword_Success(t *testing.T) {
	resetCalled := false
	var capturedPwd string
	repo := &mockUserRepo{
		getByIDFn: func(userID int64) (*model.SysUser, error) {
			return &model.SysUser{UserID: 5, UserName: "user", DeptID: ptrInt64(1)}, nil
		},
		resetPasswordFn: func(userID int64, newPassword string) error {
			resetCalled = true
			capturedPwd = newPassword
			return nil
		},
	}
	svc := NewUserService(repo)
	lu := &model.LoginUser{UserID: 1, UserName: "admin"}
	c, _ := newUserTestContext(lu)

	err := svc.ResetUserPassword(c, 5, "newpassword")
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if !resetCalled {
		t.Fatal("ResetPassword should have been called")
	}
	if capturedPwd == "newpassword" {
		t.Error("password should be bcrypt hashed before saving")
	}
}

// =============================================================================
// UpdateUserStatus 测试
// =============================================================================

func TestUpdateUserStatus_CannotEditAdmin(t *testing.T) {
	repo := &mockUserRepo{
		getByIDFn: func(userID int64) (*model.SysUser, error) {
			return &model.SysUser{UserID: 1, UserName: "admin"}, nil
		},
	}
	svc := NewUserService(repo)
	lu := &model.LoginUser{UserID: 1, UserName: "admin"}
	c, _ := newUserTestContext(lu)

	err := svc.UpdateUserStatus(c, 1, "1")
	if !errors.Is(err, ErrCannotEditAdmin) {
		t.Errorf("expected ErrCannotEditAdmin, got %v", err)
	}
}

func TestUpdateUserStatus_Success(t *testing.T) {
	statusCalled := false
	var capturedStatus string
	repo := &mockUserRepo{
		getByIDFn: func(userID int64) (*model.SysUser, error) {
			return &model.SysUser{UserID: 5, UserName: "user", DeptID: ptrInt64(1)}, nil
		},
		updateStatusFn: func(userID int64, status string) error {
			statusCalled = true
			capturedStatus = status
			return nil
		},
	}
	svc := NewUserService(repo)
	lu := &model.LoginUser{UserID: 1, UserName: "admin"}
	c, _ := newUserTestContext(lu)

	err := svc.UpdateUserStatus(c, 5, "1")
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if !statusCalled {
		t.Fatal("UpdateStatus should have been called")
	}
	if capturedStatus != "1" {
		t.Errorf("expected status '1', got %q", capturedStatus)
	}
}

// =============================================================================
// ImportUsers 测试
// =============================================================================

func TestImportUsers_NewUser(t *testing.T) {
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
	svc := NewUserService(repo)
	lu := &model.LoginUser{UserID: 1, UserName: "admin"}
	c, _ := newUserTestContext(lu)

	rows := [][]string{
		{"newuser", "新用户", "email@test.com", "13800138000", "0", "0", "password123"},
	}
	msg, err := svc.ImportUsers(c, rows, false)
	if err != nil {
		t.Fatalf("ImportUsers failed: %v", err)
	}
	if msg == "" {
		t.Error("expected success message")
	}
	if !insertCalled {
		t.Error("Insert should have been called for new user")
	}
}

func TestImportUsers_DuplicateSkip(t *testing.T) {
	insertCalled := false
	repo := &mockUserRepo{
		checkUserNameUniqueFn: func(userName string, excludeUserID int64) (*model.SysUser, error) {
			return &model.SysUser{UserID: 99, UserName: userName}, nil // 已存在
		},
		insertFn: func(user *model.SysUser) error {
			insertCalled = true
			return nil
		},
	}
	svc := NewUserService(repo)
	lu := &model.LoginUser{UserID: 1, UserName: "admin"}
	c, _ := newUserTestContext(lu)

	rows := [][]string{
		{"existinguser", "已有用户", "", "", "0", "0", "pass"},
	}
	msg, err := svc.ImportUsers(c, rows, false) // updateSupport=false
	if err != nil {
		t.Fatalf("ImportUsers failed: %v", err)
	}
	if msg == "" {
		t.Error("expected message")
	}
	if insertCalled {
		t.Error("Insert should NOT be called for duplicate with updateSupport=false")
	}
}

// =============================================================================
// 辅助函数
// =============================================================================

func ptrInt64(v int64) *int64 {
	return &v
}

func numStr(v int64) string {
	if v < 10 {
		return string(rune('0' + v))
	}
	return ""
}

func (m *mockUserRepo) ListAllocatedByRole(roleID int64, filter repository.UserFilter) ([]model.SysUser, int64, error) {
	if m.listAllocatedByRoleFn != nil { return m.listAllocatedByRoleFn(roleID, filter) }; return nil, 0, nil
}
func (m *mockUserRepo) ListUnallocatedByRole(roleID int64, filter repository.UserFilter) ([]model.SysUser, int64, error) {
	if m.listUnallocatedByRoleFn != nil { return m.listUnallocatedByRoleFn(roleID, filter) }; return nil, 0, nil
}
