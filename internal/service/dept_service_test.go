package service

import (
	"errors"
	"slices"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// mockDeptRepo 是 DeptRepo 的 mock 实现，用于 dept_service 的单元测试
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

// =============================================================================
// BuildDeptTree 测试
// =============================================================================

func TestBuildDeptTree_EmptyInput(t *testing.T) {
	svc := NewDeptService(&mockDeptRepo{})
	tree := svc.BuildDeptTree([]model.SysDept{})
	if tree != nil {
		t.Errorf("expected nil for empty input, got %v", tree)
	}
}

func TestBuildDeptTree_SingleRoot(t *testing.T) {
	svc := NewDeptService(&mockDeptRepo{})
	depts := []model.SysDept{
		{DeptID: 1, ParentID: 0, DeptName: "总部", OrderNum: 1},
	}
	tree := svc.BuildDeptTree(depts)
	if len(tree) != 1 {
		t.Fatalf("expected 1 root, got %d", len(tree))
	}
	if tree[0].DeptName != "总部" {
		t.Errorf("expected root '总部', got '%s'", tree[0].DeptName)
	}
	if len(tree[0].Children) != 0 {
		t.Errorf("expected no children, got %d", len(tree[0].Children))
	}
}

func TestBuildDeptTree_TwoLevel(t *testing.T) {
	svc := NewDeptService(&mockDeptRepo{})
	depts := []model.SysDept{
		{DeptID: 1, ParentID: 0, DeptName: "总部", OrderNum: 1},
		{DeptID: 2, ParentID: 1, DeptName: "研发部", OrderNum: 1},
		{DeptID: 3, ParentID: 1, DeptName: "销售部", OrderNum: 2},
	}
	tree := svc.BuildDeptTree(depts)
	if len(tree) != 1 {
		t.Fatalf("expected 1 root, got %d", len(tree))
	}
	root := tree[0]
	if root.DeptID != 1 {
		t.Errorf("expected root deptID 1, got %d", root.DeptID)
	}
	if len(root.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(root.Children))
	}
	if root.Children[0].DeptName != "研发部" {
		t.Errorf("expected first child '研发部', got '%s'", root.Children[0].DeptName)
	}
	if root.Children[1].DeptName != "销售部" {
		t.Errorf("expected second child '销售部', got '%s'", root.Children[1].DeptName)
	}
	// 子节点下无子
	if len(root.Children[0].Children) != 0 {
		t.Errorf("expected 研发部 to have no children")
	}
}

func TestBuildDeptTree_ThreeLevel(t *testing.T) {
	svc := NewDeptService(&mockDeptRepo{})
	depts := []model.SysDept{
		{DeptID: 1, ParentID: 0, DeptName: "总部", OrderNum: 1},
		{DeptID: 2, ParentID: 1, DeptName: "研发部", OrderNum: 1},
		{DeptID: 4, ParentID: 2, DeptName: "前端组", OrderNum: 1},
		{DeptID: 3, ParentID: 1, DeptName: "销售部", OrderNum: 2},
	}
	tree := svc.BuildDeptTree(depts)
	if len(tree) != 1 {
		t.Fatalf("expected 1 root, got %d", len(tree))
	}
	rd := tree[0].Children[0]
	if rd.DeptName != "研发部" {
		t.Errorf("expected '研发部', got '%s'", rd.DeptName)
	}
	if len(rd.Children) != 1 {
		t.Fatalf("expected 1 child under 研发部, got %d", len(rd.Children))
	}
	if rd.Children[0].DeptName != "前端组" {
		t.Errorf("expected '前端组', got '%s'", rd.Children[0].DeptName)
	}
}

func TestBuildDeptTree_MultipleRoots(t *testing.T) {
	svc := NewDeptService(&mockDeptRepo{})
	depts := []model.SysDept{
		{DeptID: 1, ParentID: 0, DeptName: "A公司", OrderNum: 1},
		{DeptID: 2, ParentID: 0, DeptName: "B公司", OrderNum: 2},
	}
	tree := svc.BuildDeptTree(depts)
	if len(tree) != 2 {
		t.Fatalf("expected 2 roots, got %d", len(tree))
	}
}

func TestBuildDeptTree_PreservesOrder(t *testing.T) {
	svc := NewDeptService(&mockDeptRepo{})
	// 输入已按 order_num 排序
	depts := []model.SysDept{
		{DeptID: 1, ParentID: 0, DeptName: "总部", OrderNum: 1},
		{DeptID: 2, ParentID: 1, DeptName: "C部门", OrderNum: 3},
		{DeptID: 3, ParentID: 1, DeptName: "A部门", OrderNum: 1},
		{DeptID: 4, ParentID: 1, DeptName: "B部门", OrderNum: 2},
	}
	tree := svc.BuildDeptTree(depts)
	root := tree[0]
	// 子节点顺序应保持输入顺序
	names := make([]string, len(root.Children))
	for i, c := range root.Children {
		names[i] = c.DeptName
	}
	expectedOrder := []string{"C部门", "A部门", "B部门"}
	for i, name := range expectedOrder {
		if names[i] != name {
			t.Errorf("child[%d] expected %q, got %q", i, name, names[i])
		}
	}
}

func TestBuildDeptTree_OrphanNodes(t *testing.T) {
	svc := NewDeptService(&mockDeptRepo{})
	// dept 2 的 parentID=99，但 99 不存在于列表中 → 孤儿节点应被提升为根
	depts := []model.SysDept{
		{DeptID: 1, ParentID: 0, DeptName: "总部", OrderNum: 1},
		{DeptID: 2, ParentID: 99, DeptName: "孤儿部门", OrderNum: 1},
	}
	tree := svc.BuildDeptTree(depts)
	if len(tree) != 2 {
		t.Fatalf("expected 2 roots (one orphan), got %d", len(tree))
	}
}

func TestBuildDeptTree_AllOrphans(t *testing.T) {
	svc := NewDeptService(&mockDeptRepo{})
	// 所有部门的父节点都不在列表中 → 每个都是根
	depts := []model.SysDept{
		{DeptID: 1, ParentID: 99, DeptName: "A", OrderNum: 1},
		{DeptID: 2, ParentID: 88, DeptName: "B", OrderNum: 2},
	}
	tree := svc.BuildDeptTree(depts)
	if len(tree) != 2 {
		t.Fatalf("expected all orphans as roots, got %d", len(tree))
	}
}

// =============================================================================
// 新增及编辑部门测试
// =============================================================================

func TestInsertDept_RootAndParent(t *testing.T) {
	for _, tt := range []struct {
		name      string
		parentID  int64
		status    string
		ancestors string
		wantErr   error
	}{
		{"顶级部门", 0, "", "0", nil},
		{"正常上级", 2, "0", "0,1,2", nil},
		{"已停用上级", 2, "1", "", ErrDeptDisabled},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var inserted *model.SysDept
			repo := &mockDeptRepo{
				getByIDFn: func(id int64) (*model.SysDept, error) {
					return &model.SysDept{DeptID: id, Ancestors: "0,1", Status: tt.status}, nil
				},
				insertFn: func(dept *model.SysDept) error {
					inserted = dept
					return nil
				},
			}
			c, _ := newUserTestContext(&model.LoginUser{UserName: "admin"})
			err := NewDeptService(repo).InsertDept(c, &model.CreateDeptBody{ParentID: tt.parentID, DeptName: "研发部"})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("新增部门错误 = %v，期望 %v", err, tt.wantErr)
			}
			if tt.wantErr == nil && (inserted == nil || inserted.Ancestors != tt.ancestors) {
				t.Fatalf("新增部门祖先路径应为 %s", tt.ancestors)
			}
			if tt.wantErr != nil && inserted != nil {
				t.Fatal("校验失败时不应新增部门")
			}
		})
	}
}

func TestUpdateDept_RejectInvalidParent(t *testing.T) {
	for _, tt := range []struct {
		name     string
		parentID int64
		parent   *model.SysDept
		wantErr  error
	}{
		{"自己", 2, nil, ErrCircularParent},
		{"子孙部门", 4, &model.SysDept{DeptID: 4, ParentID: 3, Ancestors: "0,1,2,3", Status: "0"}, ErrCircularParent},
		{"停用的上级", 5, &model.SysDept{DeptID: 5, Ancestors: "0", Status: "1"}, ErrDeptParentDisabled},
		{"已删除的上级", 6, nil, ErrDeptNotFound},
	} {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockDeptRepo{
				getByIDFn: func(id int64) (*model.SysDept, error) {
					if id == 2 {
						return &model.SysDept{DeptID: id, ParentID: 1, Ancestors: "0,1", Status: "0"}, nil
					}
					if tt.parent == nil {
						return nil, gorm.ErrRecordNotFound
					}
					return tt.parent, nil
				},
				updateFn: func(*model.SysDept) error {
					t.Fatal("上级不合法时不应写入")
					return nil
				},
			}
			c, _ := newUserTestContext(&model.LoginUser{UserName: "admin"})
			err := NewDeptService(repo).UpdateDept(c, &model.UpdateDeptBody{DeptID: 2, ParentID: tt.parentID, Status: "0"})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("修改部门错误 = %v，期望 %v", err, tt.wantErr)
			}
		})
	}
}

func TestUpdateDept_EnableAncestors(t *testing.T) {
	var enabled []int64
	repo := &mockDeptRepo{
		getByIDFn: func(id int64) (*model.SysDept, error) {
			if id == 2 {
				return &model.SysDept{DeptID: id, ParentID: 12, Ancestors: "0,1,12", Status: "1"}, nil
			}
			return &model.SysDept{DeptID: id, ParentID: 1, Ancestors: "0,1", Status: "1"}, nil
		},
		updateStatusNormalFn: func(ids []int64) error {
			enabled = ids
			return nil
		},
	}
	c, _ := newUserTestContext(&model.LoginUser{UserName: "admin"})
	err := NewDeptService(repo).UpdateDept(c, &model.UpdateDeptBody{DeptID: 2, ParentID: 12, Status: "0"})
	if err != nil || !slices.Equal(enabled, []int64{1, 12}) {
		t.Fatalf("启用原部门时应同步启用上级，实际 %v，错误 %v", enabled, err)
	}
}

// newDeptSQLMock 通过内存连接检查部门事务和逻辑删除条件
func newDeptSQLMock(t *testing.T) (*DeptService, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Error(err)
		}
		_ = db.Close()
	})
	orm, err := gorm.Open(mysql.New(mysql.Config{Conn: db, SkipInitializeWithVersion: true}), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	return NewDeptService(repository.NewDeptRepo(orm)), mock
}

// 停用顶级部门时只统计未删除的正常子部门，有子部门时回滚事务
func TestUpdateDept_DisableRoot(t *testing.T) {
	svc, mock := newDeptSQLMock(t)
	c, _ := newUserTestContext(&model.LoginUser{UserName: "admin"})
	for _, count := range []int64{1, 0} {
		mock.ExpectBegin()
		mock.ExpectQuery("SELECT .* FROM .*sys_dept.* WHERE dept_id = .* FOR UPDATE").
			WillReturnRows(sqlmock.NewRows([]string{"dept_id", "parent_id", "ancestors", "status"}).AddRow(1, 0, "0", "0"))
		mock.ExpectQuery("SELECT .* FROM .*sys_dept.* WHERE [(]dept_name = ").
			WillReturnRows(sqlmock.NewRows([]string{"dept_id"}))
		mock.ExpectQuery("SELECT count.* FROM .*sys_dept.* WHERE find_in_set.* AND status = '0' AND del_flag = '0'").
			WithArgs(1).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(count))
		var wantErr error
		if count > 0 {
			wantErr = ErrDeptHasActiveChildren
			mock.ExpectRollback()
		} else {
			mock.ExpectExec("UPDATE .*sys_dept.* SET ").WillReturnResult(sqlmock.NewResult(0, 1))
			mock.ExpectCommit()
		}
		err := svc.UpdateDept(c, &model.UpdateDeptBody{DeptID: 1, DeptName: "总部", Status: "1"})
		if !errors.Is(err, wantErr) {
			t.Fatalf("正常子部门数 %d，停用错误 = %v，期望 %v", count, err, wantErr)
		}
	}
}

// 子孙路径已写入，当前部门更新失败时必须一起回滚
func TestUpdateDept_MoveRollback(t *testing.T) {
	svc, mock := newDeptSQLMock(t)
	c, _ := newUserTestContext(&model.LoginUser{UserName: "admin"})
	writeErr := errors.New("写入失败")
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT .* FROM .*sys_dept.* WHERE dept_id = .* FOR UPDATE").
		WillReturnRows(sqlmock.NewRows([]string{"dept_id", "parent_id", "ancestors", "status"}).AddRow(2, 1, "0,1", "0"))
	mock.ExpectQuery("SELECT .* FROM .*sys_dept.* WHERE dept_id = .* FOR UPDATE").
		WillReturnRows(sqlmock.NewRows([]string{"dept_id", "parent_id", "ancestors", "status"}).AddRow(12, 0, "0", "0"))
	mock.ExpectQuery("SELECT .* FROM .*sys_dept.* WHERE [(]dept_name = ").
		WillReturnRows(sqlmock.NewRows([]string{"dept_id"}))
	mock.ExpectQuery("SELECT .* FROM .*sys_dept.* WHERE find_in_set.* AND del_flag = '0'").
		WillReturnRows(sqlmock.NewRows([]string{"dept_id", "ancestors"}).AddRow(3, "0,1,2"))
	mock.ExpectExec("UPDATE .*sys_dept.* SET .*ancestors.* WHERE dept_id = ").
		WithArgs("0,12,2", sqlmock.AnyArg(), 3).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("UPDATE .*sys_dept.* SET .*parent_id.* WHERE dept_id = ").WillReturnError(writeErr)
	mock.ExpectRollback()
	err := svc.UpdateDept(c, &model.UpdateDeptBody{DeptID: 2, ParentID: 12, DeptName: "研发部", Status: "0"})
	if !errors.Is(err, writeErr) {
		t.Fatalf("期望部门写入失败，实际 %v", err)
	}
}

// =============================================================================
// DeleteDept 测试
// =============================================================================

func TestDeleteDept_LockMissing(t *testing.T) {
	svc, mock := newDeptSQLMock(t)
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT .* FROM .*sys_dept.* WHERE dept_id = .* FOR UPDATE").
		WillReturnRows(sqlmock.NewRows([]string{"dept_id"}))
	mock.ExpectRollback()
	if err := svc.DeleteDept(nil, 5); !errors.Is(err, ErrDeptNotFound) {
		t.Fatalf("删除已失效部门应返回部门不存在，实际 %v", err)
	}
}

func existingDept(deptID int64) (*model.SysDept, error) {
	return &model.SysDept{DeptID: deptID}, nil
}

func TestDeleteDept_HasChildren(t *testing.T) {
	repo := &mockDeptRepo{
		getByIDFn: existingDept,
		hasChildByDeptIDFn: func(deptID int64) (bool, error) {
			return true, nil
		},
	}
	svc := NewDeptService(repo)
	err := svc.DeleteDept(nil, 5)
	if !errors.Is(err, ErrDeptHasChildren) {
		t.Errorf("expected ErrDeptHasChildren, got %v", err)
	}
}

func TestDeleteDept_HasUsers(t *testing.T) {
	repo := &mockDeptRepo{
		getByIDFn: existingDept,
		hasChildByDeptIDFn: func(deptID int64) (bool, error) {
			return false, nil
		},
		checkDeptExistUserFn: func(deptID int64) (bool, error) {
			return true, nil
		},
	}
	svc := NewDeptService(repo)
	err := svc.DeleteDept(nil, 5)
	if !errors.Is(err, ErrDeptHasUsers) {
		t.Errorf("expected ErrDeptHasUsers, got %v", err)
	}
}

func TestDeleteDept_Success(t *testing.T) {
	deleteCalled := false
	repo := &mockDeptRepo{
		getByIDFn: existingDept,
		hasChildByDeptIDFn: func(deptID int64) (bool, error) {
			return false, nil
		},
		checkDeptExistUserFn: func(deptID int64) (bool, error) {
			return false, nil
		},
		deleteByIDFn: func(deptID int64) error {
			deleteCalled = true
			return nil
		},
	}
	svc := NewDeptService(repo)
	err := svc.DeleteDept(nil, 5)
	if err != nil {
		t.Errorf("expected success, got %v", err)
	}
	if !deleteCalled {
		t.Error("DeleteByID should have been called")
	}
}

// =============================================================================
// GetDeptTree via mock 测试
// =============================================================================

func TestGetDeptTree(t *testing.T) {
	repo := &mockDeptRepo{
		listAllFn: func(filter repository.DeptFilter) ([]model.SysDept, error) {
			return []model.SysDept{
				{DeptID: 1, ParentID: 0, DeptName: "总部"},
				{DeptID: 2, ParentID: 1, DeptName: "研发部"},
			}, nil
		},
	}
	svc := NewDeptService(repo)
	tree, err := svc.GetDeptTree(repository.DeptFilter{})
	if err != nil {
		t.Fatalf("GetDeptTree failed: %v", err)
	}
	if len(tree) != 1 || tree[0].DeptID != 1 {
		t.Errorf("expected root dept 1, got %v", tree)
	}
}

// =============================================================================
// ExcludeChild 测试
// =============================================================================

func TestExcludeChild(t *testing.T) {
	repo := &mockDeptRepo{
		listAllFn: func(filter repository.DeptFilter) ([]model.SysDept, error) {
			return []model.SysDept{
				{DeptID: 1, ParentID: 0, DeptName: "总部", Ancestors: "0"},
				{DeptID: 2, ParentID: 1, DeptName: "研发部", Ancestors: "0,1"},
				{DeptID: 3, ParentID: 1, DeptName: "销售部", Ancestors: "0,1"},
				{DeptID: 4, ParentID: 2, DeptName: "前端组", Ancestors: "0,1,2"},
			}, nil
		},
	}
	svc := NewDeptService(repo)

	// 排除 deptID=2（研发部），应同时排除其子孙（前端组）
	result, err := svc.ExcludeChild(2)
	if err != nil {
		t.Fatalf("ExcludeChild failed: %v", err)
	}
	// 应剩下：总部、销售部
	if len(result) != 2 {
		t.Errorf("expected 2 remaining depts, got %d", len(result))
	}
	for _, d := range result {
		if d.DeptID == 2 || d.DeptID == 4 {
			t.Errorf("dept %d should have been excluded", d.DeptID)
		}
	}
}
