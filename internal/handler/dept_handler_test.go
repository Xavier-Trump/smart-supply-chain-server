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
// handler 包内 mock，实现 service.DeptRepoInterface
// ---------------------------------------------------------------------------

type mockDeptRepo struct {
	listAllFn                func(filter repository.DeptFilter) ([]model.SysDept, error)
	getByIDFn                func(deptID int64) (*model.SysDept, error)
	insertFn                 func(dept *model.SysDept) error
	updateFn                 func(dept *model.SysDept) error
	deleteByIDFn             func(deptID int64) error
	hasChildByDeptIDFn       func(deptID int64) (bool, error)
	checkDeptExistUserFn     func(deptID int64) (bool, error)
	checkDeptNameUniqueFn    func(deptName string, parentID int64, excludeDeptID int64) (*model.SysDept, error)
	selectChildrenByDeptIDFn func(deptID int64) ([]model.SysDept, error)
	updateDeptChildrenFn     func(updates map[int64]string) error
	updateStatusNormalFn     func(deptIDs []int64) error
	selectNormalChildrenFn   func(deptID int64) (int64, error)
}

func (m *mockDeptRepo) ListAll(filter repository.DeptFilter) ([]model.SysDept, error) {
	if m.listAllFn != nil {
		return m.listAllFn(filter)
	}
	return nil, nil
}

func (m *mockDeptRepo) GetByID(deptID int64) (*model.SysDept, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(deptID)
	}
	return nil, errors.New("not found")
}

func (m *mockDeptRepo) Insert(dept *model.SysDept) error {
	if m.insertFn != nil {
		return m.insertFn(dept)
	}
	return nil
}

func (m *mockDeptRepo) Update(dept *model.SysDept) error {
	if m.updateFn != nil {
		return m.updateFn(dept)
	}
	return nil
}

func (m *mockDeptRepo) DeleteByID(deptID int64) error {
	if m.deleteByIDFn != nil {
		return m.deleteByIDFn(deptID)
	}
	return nil
}

func (m *mockDeptRepo) HasChildByDeptID(deptID int64) (bool, error) {
	if m.hasChildByDeptIDFn != nil {
		return m.hasChildByDeptIDFn(deptID)
	}
	return false, nil
}

func (m *mockDeptRepo) CheckDeptExistUser(deptID int64) (bool, error) {
	if m.checkDeptExistUserFn != nil {
		return m.checkDeptExistUserFn(deptID)
	}
	return false, nil
}

func (m *mockDeptRepo) CheckDeptNameUnique(deptName string, parentID int64, excludeDeptID int64) (*model.SysDept, error) {
	if m.checkDeptNameUniqueFn != nil {
		return m.checkDeptNameUniqueFn(deptName, parentID, excludeDeptID)
	}
	return nil, nil
}

func (m *mockDeptRepo) SelectChildrenByDeptID(deptID int64) ([]model.SysDept, error) {
	if m.selectChildrenByDeptIDFn != nil {
		return m.selectChildrenByDeptIDFn(deptID)
	}
	return nil, nil
}

func (m *mockDeptRepo) UpdateDeptChildren(updates map[int64]string) error {
	if m.updateDeptChildrenFn != nil {
		return m.updateDeptChildrenFn(updates)
	}
	return nil
}

func (m *mockDeptRepo) UpdateStatusNormal(deptIDs []int64) error {
	if m.updateStatusNormalFn != nil {
		return m.updateStatusNormalFn(deptIDs)
	}
	return nil
}

func (m *mockDeptRepo) SelectNormalChildrenDeptByID(deptID int64) (int64, error) {
	if m.selectNormalChildrenFn != nil {
		return m.selectNormalChildrenFn(deptID)
	}
	return 0, nil
}

// ---------------------------------------------------------------------------
// dept_test.go 辅助
// ---------------------------------------------------------------------------

type deptHandlerResp struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data,omitempty"`
}

func newDeptHandlerCtx(lu *model.LoginUser) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set("loginUser", lu)
	return c, w
}

func adminLoginUserDept() *model.LoginUser {
	return &model.LoginUser{UserID: 1, UserName: "admin"}
}

// =============================================================================
// List — GET query → 200 + 树形数据
// =============================================================================

func TestDeptHandler_List_Success(t *testing.T) {
	repo := &mockDeptRepo{
		listAllFn: func(filter repository.DeptFilter) ([]model.SysDept, error) {
			return []model.SysDept{
				{DeptID: 1, ParentID: 0, DeptName: "总公司", Ancestors: "0", Status: "0"},
				{DeptID: 2, ParentID: 1, DeptName: "研发部", Ancestors: "0,1", Status: "0"},
			}, nil
		},
	}
	svc := service.NewDeptService(repo)
	h := NewDeptHandler(svc)

	c, w := newDeptHandlerCtx(adminLoginUserDept())
	c.Request = httptest.NewRequest(http.MethodGet, "/system/dept/list", nil)

	h.List(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp deptHandlerResp
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Code != response.CodeSuccess {
		t.Errorf("expected code %d, got %d (msg=%s)", response.CodeSuccess, resp.Code, resp.Msg)
	}
}

func TestDeptHandler_List_ServiceError(t *testing.T) {
	repo := &mockDeptRepo{
		listAllFn: func(filter repository.DeptFilter) ([]model.SysDept, error) {
			return nil, errors.New("DB error")
		},
	}
	svc := service.NewDeptService(repo)
	h := NewDeptHandler(svc)

	c, w := newDeptHandlerCtx(adminLoginUserDept())
	c.Request = httptest.NewRequest(http.MethodGet, "/system/dept/list", nil)

	h.List(c)

	var resp deptHandlerResp
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Code != response.CodeError {
		t.Errorf("expected code %d, got %d", response.CodeError, resp.Code)
	}
}

// =============================================================================
// TreeSelect — GET query → 200 + TreeSelect 树
// =============================================================================

func TestDeptHandler_TreeSelect_Success(t *testing.T) {
	repo := &mockDeptRepo{
		listAllFn: func(filter repository.DeptFilter) ([]model.SysDept, error) {
			return []model.SysDept{
				{DeptID: 1, ParentID: 0, DeptName: "总公司", Ancestors: "0"},
				{DeptID: 2, ParentID: 1, DeptName: "研发部", Ancestors: "0,1"},
			}, nil
		},
	}
	svc := service.NewDeptService(repo)
	h := NewDeptHandler(svc)

	c, w := newDeptHandlerCtx(adminLoginUserDept())
	c.Request = httptest.NewRequest(http.MethodGet, "/system/dept/treeselect", nil)

	h.TreeSelect(c)

	var resp deptHandlerResp
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Code != response.CodeSuccess {
		t.Errorf("expected code %d, got %d (msg=%s)", response.CodeSuccess, resp.Code, resp.Msg)
	}
}

// =============================================================================
// GetInfo — GET /:deptId
// =============================================================================

func TestDeptHandler_GetInfo_Success(t *testing.T) {
	repo := &mockDeptRepo{
		getByIDFn: func(deptID int64) (*model.SysDept, error) {
			return &model.SysDept{DeptID: 2, DeptName: "研发部", ParentID: 1}, nil
		},
	}
	svc := service.NewDeptService(repo)
	h := NewDeptHandler(svc)

	c, w := newDeptHandlerCtx(adminLoginUserDept())
	c.Request = httptest.NewRequest(http.MethodGet, "/system/dept/2", nil)
	c.Params = gin.Params{{Key: "deptId", Value: "2"}}

	h.GetInfo(c)

	var resp deptHandlerResp
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Code != response.CodeSuccess {
		t.Errorf("expected code %d, got %d (msg=%s)", response.CodeSuccess, resp.Code, resp.Msg)
	}
}

func TestDeptHandler_GetInfo_InvalidID(t *testing.T) {
	svc := service.NewDeptService(&mockDeptRepo{})
	h := NewDeptHandler(svc)

	c, w := newDeptHandlerCtx(adminLoginUserDept())
	c.Request = httptest.NewRequest(http.MethodGet, "/system/dept/abc", nil)
	c.Params = gin.Params{{Key: "deptId", Value: "abc"}}

	h.GetInfo(c)

	var resp deptHandlerResp
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Code != response.CodeError {
		t.Errorf("expected code %d, got %d", response.CodeError, resp.Code)
	}
}

// =============================================================================
// Add — POST body → 200 + Success(nil)
// =============================================================================

func TestDeptHandler_Add_Success(t *testing.T) {
	insertCalled := false
	repo := &mockDeptRepo{
		checkDeptNameUniqueFn: func(deptName string, parentID int64, excludeDeptID int64) (*model.SysDept, error) {
			return nil, nil // 唯一
		},
		insertFn: func(dept *model.SysDept) error {
			insertCalled = true
			return nil
		},
	}
	svc := service.NewDeptService(repo)
	h := NewDeptHandler(svc)

	body := `{"parentId":0,"deptName":"新部门","orderNum":1}`
	c, w := newDeptHandlerCtx(adminLoginUserDept())
	c.Request = httptest.NewRequest(http.MethodPost, "/system/dept", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Add(c)

	var resp deptHandlerResp
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Code != response.CodeSuccess {
		t.Errorf("expected code %d, got %d (msg=%s)", response.CodeSuccess, resp.Code, resp.Msg)
	}
	if !insertCalled {
		t.Error("Insert should have been called")
	}
}

func TestDeptHandler_Add_DuplicateName(t *testing.T) {
	repo := &mockDeptRepo{
		checkDeptNameUniqueFn: func(deptName string, parentID int64, excludeDeptID int64) (*model.SysDept, error) {
			return &model.SysDept{DeptID: 99, DeptName: deptName}, nil
		},
	}
	svc := service.NewDeptService(repo)
	h := NewDeptHandler(svc)

	body := `{"parentId":0,"deptName":"重复部门"}`
	c, w := newDeptHandlerCtx(adminLoginUserDept())
	c.Request = httptest.NewRequest(http.MethodPost, "/system/dept", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Add(c)

	var resp deptHandlerResp
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Code != response.CodeError {
		t.Errorf("expected code %d, got %d", response.CodeError, resp.Code)
	}
}

// =============================================================================
// Edit — PUT body → 200 + Success(nil)
// =============================================================================

func TestDeptHandler_Edit_Success(t *testing.T) {
	updateCalled := false
	repo := &mockDeptRepo{
		getByIDFn: func(deptID int64) (*model.SysDept, error) {
			return &model.SysDept{
				DeptID: 2, ParentID: 1, DeptName: "旧名称",
				Ancestors: "0,1", Status: "0",
			}, nil
		},
		checkDeptNameUniqueFn: func(deptName string, parentID int64, excludeDeptID int64) (*model.SysDept, error) {
			return nil, nil
		},
		updateFn: func(dept *model.SysDept) error {
			updateCalled = true
			return nil
		},
	}
	svc := service.NewDeptService(repo)
	h := NewDeptHandler(svc)

	body := `{"deptId":2,"parentId":1,"deptName":"新名称"}`
	c, w := newDeptHandlerCtx(adminLoginUserDept())
	c.Request = httptest.NewRequest(http.MethodPut, "/system/dept", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Edit(c)

	var resp deptHandlerResp
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Code != response.CodeSuccess {
		t.Errorf("expected code %d, got %d (msg=%s)", response.CodeSuccess, resp.Code, resp.Msg)
	}
	if !updateCalled {
		t.Error("Update should have been called")
	}
}

// =============================================================================
// Remove — DELETE /:deptId
// =============================================================================

func TestDeptHandler_Remove_Success(t *testing.T) {
	deleteCalled := false
	repo := &mockDeptRepo{
		getByIDFn: func(deptID int64) (*model.SysDept, error) {
			return &model.SysDept{DeptID: deptID}, nil
		},
		hasChildByDeptIDFn: func(deptID int64) (bool, error) {
			return false, nil
		},
		checkDeptExistUserFn: func(deptID int64) (bool, error) {
			return false, nil
		},
		deleteByIDFn: func(deptID int64) error {
			if deptID != 3 {
				t.Fatalf("删除了错误的部门 %d", deptID)
			}
			deleteCalled = true
			return nil
		},
	}
	svc := service.NewDeptService(repo)
	h := NewDeptHandler(svc)

	c, w := newDeptHandlerCtx(adminLoginUserDept())
	c.Request = httptest.NewRequest(http.MethodDelete, "/system/dept/3", nil)
	c.Params = gin.Params{{Key: "deptId", Value: "3"}}

	h.Remove(c)

	var resp deptHandlerResp
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Code != response.CodeSuccess {
		t.Errorf("expected code %d, got %d (msg=%s)", response.CodeSuccess, resp.Code, resp.Msg)
	}
	if !deleteCalled {
		t.Error("DeleteByID should have been called")
	}
}

func TestDeptHandler_Remove_HasChildren(t *testing.T) {
	repo := &mockDeptRepo{
		getByIDFn: func(deptID int64) (*model.SysDept, error) {
			return &model.SysDept{DeptID: deptID}, nil
		},
		hasChildByDeptIDFn: func(deptID int64) (bool, error) {
			return true, nil
		},
		deleteByIDFn: func(deptID int64) error {
			t.Fatalf("存在下级部门时不能删除部门 %d", deptID)
			return nil
		},
	}
	svc := service.NewDeptService(repo)
	h := NewDeptHandler(svc)

	c, w := newDeptHandlerCtx(adminLoginUserDept())
	c.Request = httptest.NewRequest(http.MethodDelete, "/system/dept/1", nil)
	c.Params = gin.Params{{Key: "deptId", Value: "1"}}

	h.Remove(c)

	var resp deptHandlerResp
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Code != response.CodeError || resp.Msg != service.ErrDeptHasChildren.Error() {
		t.Errorf("期望存在下级部门的业务错误，实际 code=%d，msg=%s", resp.Code, resp.Msg)
	}
}

func TestDeptHandler_Remove_InvalidID(t *testing.T) {
	svc := service.NewDeptService(&mockDeptRepo{})
	h := NewDeptHandler(svc)

	c, w := newDeptHandlerCtx(adminLoginUserDept())
	c.Request = httptest.NewRequest(http.MethodDelete, "/system/dept/abc", nil)
	c.Params = gin.Params{{Key: "deptId", Value: "abc"}}

	h.Remove(c)

	var resp deptHandlerResp
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Code != response.CodeError {
		t.Errorf("expected code %d, got %d", response.CodeError, resp.Code)
	}
}

// =============================================================================
// ExcludeChild — GET /list/exclude/:deptId → 200 + 列表
// =============================================================================

func TestDeptHandler_ExcludeChild_Success(t *testing.T) {
	repo := &mockDeptRepo{
		listAllFn: func(filter repository.DeptFilter) ([]model.SysDept, error) {
			return []model.SysDept{
				{DeptID: 1, DeptName: "总公司", Ancestors: "0"},
				{DeptID: 3, DeptName: "市场部", Ancestors: "0"},
			}, nil
		},
	}
	svc := service.NewDeptService(repo)
	h := NewDeptHandler(svc)

	c, w := newDeptHandlerCtx(adminLoginUserDept())
	c.Request = httptest.NewRequest(http.MethodGet, "/system/dept/list/exclude/2", nil)
	c.Params = gin.Params{{Key: "deptId", Value: "2"}}

	h.ExcludeChild(c)

	var resp deptHandlerResp
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Code != response.CodeSuccess {
		t.Errorf("expected code %d, got %d (msg=%s)", response.CodeSuccess, resp.Code, resp.Msg)
	}
}

func TestDeptHandler_ExcludeChild_InvalidID(t *testing.T) {
	svc := service.NewDeptService(&mockDeptRepo{})
	h := NewDeptHandler(svc)

	c, w := newDeptHandlerCtx(adminLoginUserDept())
	c.Request = httptest.NewRequest(http.MethodGet, "/system/dept/list/exclude/abc", nil)
	c.Params = gin.Params{{Key: "deptId", Value: "abc"}}

	h.ExcludeChild(c)

	var resp deptHandlerResp
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Code != response.CodeError {
		t.Errorf("expected code %d, got %d", response.CodeError, resp.Code)
	}
}
