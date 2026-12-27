package service

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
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

func TestUpdateUser_PasswordPermission(t *testing.T) {
	const newPassword = "newpassword"
	cases := []struct {
		name        string
		permissions []string
		password    string
		wantErr     error
		wantUpdate  bool
	}{
		{"denied without resetPwd", []string{"system:user:edit"}, newPassword, ErrNoPermission, false},
		{"allowed by resetPwd", []string{"system:user:resetPwd"}, newPassword, nil, true},
		{"allowed by wildcard", []string{"*:*:*"}, newPassword, nil, true},
		{"edit without password", []string{"system:user:edit"}, "", nil, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var updated *model.SysUser
			repo := &mockUserRepo{
				getByIDFn: func(userID int64) (*model.SysUser, error) {
					return &model.SysUser{UserID: 5, UserName: "user", DeptID: ptrInt64(1)}, nil
				},
				updateFn: func(user *model.SysUser) error {
					updated = user
					return nil
				},
			}
			c, _ := newUserTestContext(&model.LoginUser{
				UserID: 10, DeptID: ptrInt64(1), Permissions: tc.permissions,
			})
			err := NewUserService(repo).UpdateUser(c, &model.UpdateUserBody{
				UserID:   5,
				UserName: "user",
				NickName: "普通用户",
				Password: tc.password,
			})
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("expected error %v, got %v", tc.wantErr, err)
			}
			if (updated != nil) != tc.wantUpdate {
				t.Fatalf("expected update=%v, got %v", tc.wantUpdate, updated != nil)
			}
			if updated == nil {
				return
			}
			if tc.password == "" {
				if updated.Password != "" {
					t.Errorf("empty password edit must preserve password, got %q", updated.Password)
				}
				return
			}
			if err := bcrypt.CompareHashAndPassword([]byte(updated.Password), []byte(tc.password)); err != nil {
				t.Errorf("password should be bcrypt hashed: %v", err)
			}
		})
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

func TestResetUserPassword_RejectsInvalidPasswordLength(t *testing.T) {
	cases := []struct {
		name     string
		password string
	}{
		{name: "empty", password: ""},
		{name: "too short", password: "abcd"},
		{name: "too long", password: strings.Repeat("p", 21)},
		{name: "multibyte too long", password: strings.Repeat("密", 10)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resetCalled := false
			repo := &mockUserRepo{
				getByIDFn: func(userID int64) (*model.SysUser, error) {
					return &model.SysUser{UserID: 5, UserName: "user", DeptID: ptrInt64(1)}, nil
				},
				resetPasswordFn: func(userID int64, newPassword string) error {
					resetCalled = true
					return nil
				},
			}
			c, _ := newUserTestContext(&model.LoginUser{
				UserID: 10, DeptID: ptrInt64(1), Permissions: []string{"system:user:resetPwd"},
			})
			err := NewUserService(repo).ResetUserPassword(c, 5, tc.password)
			if !errors.Is(err, ErrInvalidUserPassword) {
				t.Errorf("expected ErrInvalidUserPassword, got %v", err)
			}
			if resetCalled {
				t.Error("ResetPassword must not be called when password length is invalid")
			}
		})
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
			return nil, gorm.ErrRecordNotFound
		},
		insertFn: func(user *model.SysUser) error {
			insertCalled = true
			if user.UserName != "newuser" || user.NickName != "新用户" ||
				user.Email != "email@test.com" || user.Phonenumber != "13800138000" ||
				user.Sex != "0" || user.Status != "0" || user.CreateBy != "admin" || user.DelFlag != "0" {
				t.Errorf("imported user fields mismatch: %+v", user)
			}
			if user.Password == "" || user.Password == "password123" {
				t.Errorf("password should be bcrypt hashed, got %q", user.Password)
			}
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
	if msg != "导入完成，成功 1 条，失败 0 条" {
		t.Errorf("unexpected message: %q", msg)
	}
	if !insertCalled {
		t.Error("Insert should have been called for new user")
	}
}

func TestImportUsers_DuplicateSkip(t *testing.T) {
	insertCalled := false
	updateCalled := false
	repo := &mockUserRepo{
		checkUserNameUniqueFn: func(userName string, excludeUserID int64) (*model.SysUser, error) {
			return &model.SysUser{UserID: 99, UserName: userName}, nil // 已存在
		},
		insertFn: func(user *model.SysUser) error {
			insertCalled = true
			return nil
		},
		updateFn: func(user *model.SysUser) error {
			updateCalled = true
			return nil
		},
	}
	svc := NewUserService(repo)
	lu := &model.LoginUser{UserID: 1, UserName: "admin"}
	c, _ := newUserTestContext(lu)

	rows := [][]string{
		{"existinguser", "已有用户", "", "", "0", "0", "pass123"},
	}
	msg, err := svc.ImportUsers(c, rows, false) // updateSupport=false
	if err != nil {
		t.Fatalf("ImportUsers failed: %v", err)
	}
	if msg == "" {
		t.Error("expected message")
	}
	if msg != "导入完成，成功 0 条，失败 1 条" {
		t.Errorf("unexpected message: %q", msg)
	}
	if insertCalled {
		t.Error("Insert should NOT be called for duplicate with updateSupport=false")
	}
	if updateCalled {
		t.Error("Update should NOT be called for duplicate with updateSupport=false")
	}
}

func TestImportUsers_UpdateSixColumnsPreservesPasswordAndRemark(t *testing.T) {
	remark := "原备注"
	deptID := int64(1)
	existing := &model.SysUser{
		UserID:      20,
		UserName:    "existinguser",
		NickName:    "旧昵称",
		Password:    "$2a$10$originalpasswordhash",
		Email:       "old@test.com",
		Phonenumber: "13800000000",
		Sex:         "0",
		Status:      "0",
		Remark:      &remark,
		DeptID:      &deptID,
	}
	getByIDCalled := false
	updateUniqueCheckCalled := false
	insertCalled := false
	var updated *model.SysUser
	repo := &mockUserRepo{
		checkUserNameUniqueFn: func(userName string, excludeUserID int64) (*model.SysUser, error) {
			if excludeUserID == 0 {
				return existing, nil
			}
			if excludeUserID == existing.UserID {
				updateUniqueCheckCalled = true
				return nil, gorm.ErrRecordNotFound
			}
			t.Errorf("unexpected excludeUserID: %d", excludeUserID)
			return nil, nil
		},
		getByIDFn: func(userID int64) (*model.SysUser, error) {
			getByIDCalled = true
			if userID != existing.UserID {
				t.Errorf("expected userID %d, got %d", existing.UserID, userID)
			}
			return existing, nil
		},
		checkPhoneUniqueFn: func(phonenumber string, excludeUserID int64) (*model.SysUser, error) {
			return nil, gorm.ErrRecordNotFound
		},
		checkEmailUniqueFn: func(email string, excludeUserID int64) (*model.SysUser, error) {
			return nil, gorm.ErrRecordNotFound
		},
		insertFn: func(user *model.SysUser) error {
			insertCalled = true
			return nil
		},
		updateFn: func(user *model.SysUser) error {
			updated = user
			return nil
		},
	}
	svc := NewUserService(repo)
	lu := &model.LoginUser{UserID: 10, UserName: "editor", DeptID: &deptID}
	c, _ := newUserTestContext(lu)

	// Excel 最末密码列为空时读取结果只有六列
	rows := [][]string{
		{"existinguser", "更新昵称", "new@test.com", "13900139000", "1", "1"},
	}
	msg, err := svc.ImportUsers(c, rows, true)
	if err != nil {
		t.Fatalf("ImportUsers failed: %v", err)
	}
	if msg != "导入完成，成功 1 条，失败 0 条" {
		t.Errorf("unexpected message: %q", msg)
	}
	if insertCalled {
		t.Error("Insert should NOT be called for existing user")
	}
	if !getByIDCalled || !updateUniqueCheckCalled {
		t.Errorf("update should go through UpdateUser: getByID=%v uniqueCheck=%v", getByIDCalled, updateUniqueCheckCalled)
	}
	if updated == nil {
		t.Fatal("Update should have been called for existing user")
	}
	if updated.UserID != existing.UserID || updated.NickName != "更新昵称" ||
		updated.Email != "new@test.com" || updated.Phonenumber != "13900139000" ||
		updated.Sex != "1" || updated.Status != "1" || updated.UpdateBy != "editor" {
		t.Errorf("updated fields mismatch: %+v", updated)
	}
	if updated.Password != "" && updated.Password != existing.Password {
		t.Errorf("password should be preserved, got %q", updated.Password)
	}
	if updated.Remark == nil || *updated.Remark != remark {
		t.Errorf("remark should be preserved, got %v", updated.Remark)
	}
}

func TestImportUsers_PasswordUpdatePermission(t *testing.T) {
	const newPassword = "newpassword"
	existing := &model.SysUser{
		UserID: 20, UserName: "existinguser", Password: "old-hash", DeptID: ptrInt64(1),
	}
	cases := []struct {
		name        string
		permissions []string
		wantMessage string
		wantUpdate  bool
	}{
		{
			"denied without resetPwd", []string{"system:user:import", "system:user:edit"},
			"导入完成，成功 0 条，失败 1 条", false,
		},
		{
			"allowed with resetPwd", []string{"system:user:import", "system:user:edit", "system:user:resetPwd"},
			"导入完成，成功 1 条，失败 0 条", true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var updated *model.SysUser
			repo := &mockUserRepo{
				checkUserNameUniqueFn: func(userName string, excludeUserID int64) (*model.SysUser, error) {
					if excludeUserID == 0 {
						return existing, nil
					}
					return nil, gorm.ErrRecordNotFound
				},
				getByIDFn: func(userID int64) (*model.SysUser, error) {
					return existing, nil
				},
				updateFn: func(user *model.SysUser) error {
					updated = user
					return nil
				},
			}
			c, _ := newUserTestContext(&model.LoginUser{
				UserID: 10, DeptID: ptrInt64(1), Permissions: tc.permissions,
			})
			rows := [][]string{
				{"existinguser", "更新昵称", "", "", "0", "0", newPassword},
			}
			msg, err := NewUserService(repo).ImportUsers(c, rows, true)
			if err != nil {
				t.Fatalf("ImportUsers failed: %v", err)
			}
			if msg != tc.wantMessage {
				t.Errorf("expected message %q, got %q", tc.wantMessage, msg)
			}
			if (updated != nil) != tc.wantUpdate {
				t.Fatalf("expected update=%v, got %v", tc.wantUpdate, updated != nil)
			}
			if updated != nil {
				if err := bcrypt.CompareHashAndPassword([]byte(updated.Password), []byte(newPassword)); err != nil {
					t.Errorf("password should be bcrypt hashed: %v", err)
				}
			}
		})
	}
}

func TestImportUsers_ProtectedTargets(t *testing.T) {
	cases := []struct {
		name   string
		login  *model.LoginUser
		target *model.SysUser
	}{
		{
			name:   "super admin",
			login:  &model.LoginUser{UserID: 1, UserName: "admin", DeptID: ptrInt64(1)},
			target: &model.SysUser{UserID: 1, UserName: "admin", DeptID: ptrInt64(1)},
		},
		{
			name:   "cross department",
			login:  &model.LoginUser{UserID: 10, UserName: "dept1user", DeptID: ptrInt64(1)},
			target: &model.SysUser{UserID: 30, UserName: "otherdept", DeptID: ptrInt64(2)},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			insertCalled := false
			updateCalled := false
			repo := &mockUserRepo{
				checkUserNameUniqueFn: func(userName string, excludeUserID int64) (*model.SysUser, error) {
					if excludeUserID == 0 {
						return tc.target, nil
					}
					return nil, gorm.ErrRecordNotFound
				},
				getByIDFn: func(userID int64) (*model.SysUser, error) {
					return tc.target, nil
				},
				insertFn: func(user *model.SysUser) error {
					insertCalled = true
					return nil
				},
				updateFn: func(user *model.SysUser) error {
					updateCalled = true
					return nil
				},
			}
			svc := NewUserService(repo)
			c, _ := newUserTestContext(tc.login)
			rows := [][]string{
				{tc.target.UserName, "越权修改", "x@test.com", "13900139000", "0", "0", "pass123"},
			}
			msg, err := svc.ImportUsers(c, rows, true)
			if err != nil {
				t.Fatalf("ImportUsers failed: %v", err)
			}
			if msg != "导入完成，成功 0 条，失败 1 条" {
				t.Errorf("unexpected message: %q", msg)
			}
			if insertCalled || updateCalled {
				t.Errorf("protected target must not be written: insert=%v update=%v", insertCalled, updateCalled)
			}
		})
	}
}

func TestImportUsers_PartialFailureSummary(t *testing.T) {
	insertCalled := 0
	updateCalled := false
	repo := &mockUserRepo{
		checkUserNameUniqueFn: func(userName string, excludeUserID int64) (*model.SysUser, error) {
			switch userName {
			case "new_ok", "new_err":
				return nil, gorm.ErrRecordNotFound
			case "dup":
				return &model.SysUser{UserID: 22, UserName: userName}, nil
			default:
				return nil, gorm.ErrRecordNotFound
			}
		},
		insertFn: func(user *model.SysUser) error {
			insertCalled++
			if user.UserName == "new_err" {
				return errors.New("insert failed")
			}
			return nil
		},
		updateFn: func(user *model.SysUser) error {
			updateCalled = true
			return nil
		},
	}
	svc := NewUserService(repo)
	lu := &model.LoginUser{UserID: 1, UserName: "admin"}
	c, _ := newUserTestContext(lu)

	rows := [][]string{
		{"new_ok", "成功用户", "ok@test.com", "13800000001", "0", "0", "pass123"},
		{"dup", "重复用户", "dup@test.com", "13800000002", "0", "0", "pass123"},
		{"bad"},
		{"new_err", "失败用户", "err@test.com", "13800000003", "0", "0", "pass123"},
	}
	msg, err := svc.ImportUsers(c, rows, false)
	if err != nil {
		t.Fatalf("ImportUsers failed: %v", err)
	}
	if msg != "导入完成，成功 1 条，失败 3 条" {
		t.Errorf("unexpected message: %q", msg)
	}
	if insertCalled != 2 {
		t.Errorf("expected 2 insert attempts, got %d", insertCalled)
	}
	if updateCalled {
		t.Error("Update should NOT be called with updateSupport=false")
	}
}

func TestImportUsers_LookupErrorDoesNotInsert(t *testing.T) {
	insertCalled := false
	updateCalled := false
	repo := &mockUserRepo{
		checkUserNameUniqueFn: func(userName string, excludeUserID int64) (*model.SysUser, error) {
			return nil, errors.New("query failed")
		},
		insertFn: func(user *model.SysUser) error {
			insertCalled = true
			return nil
		},
		updateFn: func(user *model.SysUser) error {
			updateCalled = true
			return nil
		},
	}
	svc := NewUserService(repo)
	lu := &model.LoginUser{UserID: 1, UserName: "admin"}
	c, _ := newUserTestContext(lu)

	rows := [][]string{
		{"lookup_err", "查询失败用户", "err@test.com", "13800000004", "0", "0", "pass123"},
	}
	msg, err := svc.ImportUsers(c, rows, true)
	if err != nil {
		t.Fatalf("ImportUsers failed: %v", err)
	}
	if msg != "导入完成，成功 0 条，失败 1 条" {
		t.Errorf("unexpected message: %q", msg)
	}
	if insertCalled {
		t.Error("Insert must NOT be called when uniqueness lookup fails")
	}
	if updateCalled {
		t.Error("Update must NOT be called when uniqueness lookup fails")
	}
}

func TestImportUsers_RejectsInvalidNameOrPassword(t *testing.T) {
	cases := []struct {
		name          string
		userName      string
		password      string
		updateSupport bool
		existing      bool
	}{
		{"新增用户名过短", "a", "abcde", false, false},
		{"新增用户名过长", strings.Repeat("a", 21), "abcde", false, false},
		{"新增多字节用户名过长", strings.Repeat("中", 10), "abcde", false, false},
		{"新增密码过短", "validname", "abcd", false, false},
		{"新增密码过长", "validname", strings.Repeat("p", 21), false, false},
		{"更新用户名过短", "a", "abcde", true, true},
		{"更新用户名过长", strings.Repeat("a", 21), "abcde", true, true},
		{"更新多字节用户名过长", strings.Repeat("中", 10), "abcde", true, true},
		{"更新密码过短", "existing", "abcd", true, true},
		{"更新密码过长", "existing", strings.Repeat("p", 21), true, true},
		{"更新多字节密码过长", "existing", strings.Repeat("密", 10), true, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			insertCalled := false
			updateCalled := false
			existingUser := &model.SysUser{UserID: 20, UserName: tc.userName, DeptID: ptrInt64(1)}
			repo := &mockUserRepo{
				checkUserNameUniqueFn: func(userName string, excludeUserID int64) (*model.SysUser, error) {
					if tc.existing && excludeUserID == 0 {
						return existingUser, nil
					}
					return nil, gorm.ErrRecordNotFound
				},
				getByIDFn: func(userID int64) (*model.SysUser, error) {
					return existingUser, nil
				},
				insertFn: func(user *model.SysUser) error {
					insertCalled = true
					return nil
				},
				updateFn: func(user *model.SysUser) error {
					updateCalled = true
					return nil
				},
			}
			svc := NewUserService(repo)
			c, _ := newUserTestContext(&model.LoginUser{UserID: 1, UserName: "admin"})
			rows := [][]string{
				{tc.userName, "边界测试", "", "", "0", "0", tc.password},
			}
			msg, err := svc.ImportUsers(c, rows, tc.updateSupport)
			if err != nil {
				t.Fatalf("ImportUsers failed: %v", err)
			}
			if msg != "导入完成，成功 0 条，失败 1 条" {
				t.Errorf("unexpected message: %q", msg)
			}
			if insertCalled || updateCalled {
				t.Errorf("invalid input must not write: insert=%v update=%v", insertCalled, updateCalled)
			}
		})
	}
}

func TestImportUsers_AcceptsLengthBoundaries(t *testing.T) {
	cases := []struct {
		name          string
		userName      string
		password      string
		updateSupport bool
	}{
		{"新增最短边界", "ab", "abcde", false},
		{"新增长度上限", strings.Repeat("u", 20), strings.Repeat("p", 20), false},
		{"更新最短边界", "ab", "abcde", true},
		{"更新长度上限", strings.Repeat("u", 20), strings.Repeat("p", 20), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			insertCalled := false
			updateCalled := false
			deptID := int64(1)
			existingUser := &model.SysUser{
				UserID: 20, UserName: tc.userName, Password: "old-hash", DeptID: &deptID,
			}
			repo := &mockUserRepo{
				checkUserNameUniqueFn: func(userName string, excludeUserID int64) (*model.SysUser, error) {
					if tc.updateSupport && excludeUserID == 0 {
						return existingUser, nil
					}
					return nil, gorm.ErrRecordNotFound
				},
				getByIDFn: func(userID int64) (*model.SysUser, error) {
					return existingUser, nil
				},
				insertFn: func(user *model.SysUser) error {
					insertCalled = true
					return nil
				},
				updateFn: func(user *model.SysUser) error {
					updateCalled = true
					return nil
				},
			}
			svc := NewUserService(repo)
			c, _ := newUserTestContext(&model.LoginUser{
				UserID: 1, UserName: "admin", Permissions: []string{"*:*:*"},
			})
			rows := [][]string{
				{tc.userName, "边界有效", "", "", "0", "0", tc.password},
			}
			msg, err := svc.ImportUsers(c, rows, tc.updateSupport)
			if err != nil {
				t.Fatalf("ImportUsers failed: %v", err)
			}
			if msg != "导入完成，成功 1 条，失败 0 条" {
				t.Errorf("unexpected message: %q", msg)
			}
			if tc.updateSupport {
				if !updateCalled || insertCalled {
					t.Errorf("expected update only: insert=%v update=%v", insertCalled, updateCalled)
				}
				return
			}
			if !insertCalled || updateCalled {
				t.Errorf("expected insert only: insert=%v update=%v", insertCalled, updateCalled)
			}
		})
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
