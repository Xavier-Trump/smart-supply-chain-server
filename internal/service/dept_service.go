package service

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ErrDeptNameDuplicate 部门名称已存在
var ErrDeptNameDuplicate = errors.New("部门名称已存在")

// ErrDeptHasChildren 存在下级部门，不允许删除
var ErrDeptHasChildren = errors.New("存在下级部门,不允许删除")

// ErrDeptHasUsers 部门存在用户，不允许删除
var ErrDeptHasUsers = errors.New("部门存在用户,不允许删除")

// ErrDeptDisabled 部门停用，不允许新增
var ErrDeptDisabled = errors.New("部门停用，不允许新增")

// ErrDeptParentDisabled 不能迁入停用的部门
var ErrDeptParentDisabled = errors.New("上级部门已停用，不允许迁入")

// ErrDeptNotFound 部门已经被删除或不存在
var ErrDeptNotFound = errors.New("部门不存在或已删除，请刷新后重试")

// ErrCircularParent 上级部门不能是自己或自己的子孙
var ErrCircularParent = errors.New("上级部门不能是自己或下级部门")

// ErrDeptHasActiveChildren 该部门包含未停用的子部门
var ErrDeptHasActiveChildren = errors.New("该部门包含未停用的子部门")

// DeptRepoInterface 定义 DeptService 所需的 Repo 方法，便于测试 mock
type DeptRepoInterface interface {
	ListAll(filter repository.DeptFilter) ([]model.SysDept, error)
	GetByID(deptID int64) (*model.SysDept, error)
	Insert(dept *model.SysDept) error
	Update(dept *model.SysDept) error
	DeleteByID(deptID int64) error
	HasChildByDeptID(deptID int64) (bool, error)
	CheckDeptExistUser(deptID int64) (bool, error)
	CheckDeptNameUnique(deptName string, parentID int64, excludeDeptID int64) (*model.SysDept, error)
	SelectChildrenByDeptID(deptID int64) ([]model.SysDept, error)
	UpdateDeptChildren(updates map[int64]string) error
	UpdateStatusNormal(deptIDs []int64) error
	SelectNormalChildrenDeptByID(deptID int64) (int64, error)
}

// DeptService 部门业务服务
type DeptService struct {
	repo DeptRepoInterface
}

// NewDeptService 创建部门服务
func NewDeptService(repo DeptRepoInterface) *DeptService {
	return &DeptService{repo: repo}
}

// ListDepts 返回部门列表（平铺），对标原项目 selectDeptList
func (s *DeptService) ListDepts(filter repository.DeptFilter) ([]model.SysDept, error) {
	return s.repo.ListAll(filter)
}

// BuildDeptTree 将平铺的部门列表构建为树形结构
// 对标原项目 SysDeptServiceImpl.buildDeptTree，行为完全一致
func (s *DeptService) BuildDeptTree(depts []model.SysDept) []*model.SysDept {
	if len(depts) == 0 {
		return nil
	}

	// 收集所有 deptID，用于判断哪些节点是顶级节点
	idSet := make(map[int64]bool, len(depts))
	for i := range depts {
		idSet[depts[i].DeptID] = true
	}

	// 找出顶级节点：parentID 不在 deptID 集合中的即为顶级
	var roots []*model.SysDept
	deptPtrs := make([]*model.SysDept, len(depts))
	for i := range depts {
		deptPtrs[i] = &depts[i]
		if !idSet[depts[i].ParentID] {
			roots = append(roots, deptPtrs[i])
		}
	}

	// 平铺列表无顶级节点时直接返回全部
	if len(roots) == 0 {
		return deptPtrs
	}

	// 递归挂载子节点
	for _, root := range roots {
		s.attachChildren(deptPtrs, root)
	}

	return roots
}

// attachChildren 递归挂载子节点到当前部门下
func (s *DeptService) attachChildren(all []*model.SysDept, parent *model.SysDept) {
	children := make([]*model.SysDept, 0)
	for _, dept := range all {
		if dept.ParentID == parent.DeptID {
			children = append(children, dept)
		}
	}
	if len(children) == 0 {
		return
	}
	parent.Children = children
	for _, child := range children {
		s.attachChildren(all, child)
	}
}

// GetDeptTree 获取部门树（平铺列表 → 树形结构）
func (s *DeptService) GetDeptTree(filter repository.DeptFilter) ([]*model.SysDept, error) {
	depts, err := s.repo.ListAll(filter)
	if err != nil {
		return nil, fmt.Errorf("查询部门列表失败: %w", err)
	}
	return s.BuildDeptTree(depts), nil
}

// TreeSelect 部门树下拉选项，对标原项目 TreeSelect 结构
type TreeSelect struct {
	ID       int64         `json:"id"`
	Label    string        `json:"label"`
	Children []*TreeSelect `json:"children,omitempty"`
}

// GetDeptTreeSelect 获取部门下拉树，对标原项目 selectDeptTreeList
func (s *DeptService) GetDeptTreeSelect(filter repository.DeptFilter) ([]*TreeSelect, error) {
	nodes, err := s.GetDeptTree(filter)
	if err != nil {
		return nil, err
	}
	return toTreeSelect(nodes), nil
}

// toTreeSelect 递归转换 SysDept 树 → TreeSelect 树
func toTreeSelect(depts []*model.SysDept) []*TreeSelect {
	result := make([]*TreeSelect, 0, len(depts))
	for _, d := range depts {
		node := &TreeSelect{
			ID:       d.DeptID,
			Label:    d.DeptName,
			Children: toTreeSelect(d.Children),
		}
		result = append(result, node)
	}
	return result
}

// writeDept 在同一事务内校验上级并更新部门树
func (s *DeptService) writeDept(fn func(*DeptService) error) error {
	repo, ok := s.repo.(*repository.DeptRepo)
	if !ok {
		return fn(s)
	}
	return repo.Transaction(func(tx *repository.DeptRepo) error {
		return fn(NewDeptService(tx))
	})
}

// checkDeptName 同级部门名称不能重复，查询失败时终止写入
func (s *DeptService) checkDeptName(name string, parentID, deptID int64) error {
	existing, err := s.repo.CheckDeptNameUnique(name, parentID, deptID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("查询同级部门失败: %w", err)
	}
	if existing != nil {
		return ErrDeptNameDuplicate
	}
	return nil
}

// InsertDept 新增部门，对标原项目 SysDeptServiceImpl.insertDept
func (s *DeptService) InsertDept(c *gin.Context, body *model.CreateDeptBody) error {
	loginUser, err := getLoginUser(c)
	if err != nil {
		return err
	}
	return s.writeDept(func(tx *DeptService) error {
		return tx.insertDept(loginUser.UserName, body)
	})
}

func (s *DeptService) insertDept(userName string, body *model.CreateDeptBody) error {
	// 顶级部门的祖先固定为 0，子部门沿用校验过的上级路径
	ancestors := "0"
	if body.ParentID != 0 {
		parent, err := s.GetDeptDetail(body.ParentID)
		if err != nil {
			return err
		}
		if parent.Status != "0" {
			return ErrDeptDisabled
		}
		ancestors = parent.Ancestors + "," + strconv.FormatInt(parent.DeptID, 10)
	}

	// 唯一性校验
	if err := s.checkDeptName(body.DeptName, body.ParentID, 0); err != nil {
		return err
	}

	// 构造 SysDept 实体
	status := body.Status
	if status == "" {
		status = "0"
	}
	dept := model.SysDept{
		ParentID:  body.ParentID,
		Ancestors: ancestors,
		DeptName:  body.DeptName,
		OrderNum:  body.OrderNum,
		Leader:    body.Leader,
		Phone:     body.Phone,
		Email:     body.Email,
		Status:    status,
		DelFlag:   "0",
		CreateBy:  userName,
	}

	return s.repo.Insert(&dept)
}

// UpdateDept 编辑部门，对标原项目 SysDeptServiceImpl.updateDept
func (s *DeptService) UpdateDept(c *gin.Context, body *model.UpdateDeptBody) error {
	loginUser, err := getLoginUser(c)
	if err != nil {
		return err
	}
	return s.writeDept(func(tx *DeptService) error {
		return tx.updateDept(loginUser.UserName, body)
	})
}

func (s *DeptService) updateDept(userName string, body *model.UpdateDeptBody) error {
	// 查旧部门
	oldDept, err := s.GetDeptDetail(body.DeptID)
	if err != nil {
		return err
	}

	// 父部门不能是自己
	if body.ParentID == body.DeptID {
		return ErrCircularParent
	}

	// 编辑时重新校验上级，防止下拉树加载后部门层级又发生变化
	newAncestors := "0"
	if body.ParentID != 0 {
		newParent, err := s.GetDeptDetail(body.ParentID)
		if err != nil {
			return err
		}
		if newParent.ParentID == body.DeptID || ancestorsContains(newParent.Ancestors, strconv.FormatInt(body.DeptID, 10)) {
			return ErrCircularParent
		}
		// 原上级停用时仍允许编辑原部门，启用时沿用原型的祖先联动逻辑
		if oldDept.ParentID != body.ParentID && newParent.Status != "0" {
			return ErrDeptParentDisabled
		}
		newAncestors = newParent.Ancestors + "," + strconv.FormatInt(newParent.DeptID, 10)
	}

	// 唯一性校验
	if err := s.checkDeptName(body.DeptName, body.ParentID, body.DeptID); err != nil {
		return err
	}

	status := body.Status
	if status == "" {
		status = oldDept.Status
	}
	// 如果状态为停用，检查是否有未停用的子部门
	if status == "1" {
		count, err := s.repo.SelectNormalChildrenDeptByID(body.DeptID)
		if err != nil {
			return fmt.Errorf("查询子部门失败: %w", err)
		}
		if count > 0 {
			return ErrDeptHasActiveChildren
		}
	}

	oldAncestors := oldDept.Ancestors

	// 如果 ancestors 变了，更新所有子部门的 ancestors
	if newAncestors != oldAncestors {
		children, err := s.repo.SelectChildrenByDeptID(body.DeptID)
		if err != nil {
			return fmt.Errorf("查询子部门失败: %w", err)
		}
		updates := make(map[int64]string)
		for _, child := range children {
			newChildAncestors := strings.Replace(child.Ancestors, oldAncestors, newAncestors, 1)
			updates[child.DeptID] = newChildAncestors
		}
		if len(updates) > 0 {
			if err := s.repo.UpdateDeptChildren(updates); err != nil {
				return fmt.Errorf("更新子部门祖先路径失败: %w", err)
			}
		}
	}

	// 构造更新实体
	dept := model.SysDept{
		DeptID:    body.DeptID,
		ParentID:  body.ParentID,
		Ancestors: newAncestors,
		DeptName:  body.DeptName,
		OrderNum:  body.OrderNum,
		Leader:    body.Leader,
		Phone:     body.Phone,
		Email:     body.Email,
		Status:    status,
		UpdateBy:  userName,
	}

	if err := s.repo.Update(&dept); err != nil {
		return fmt.Errorf("更新部门失败: %w", err)
	}

	// 如果部门是正常状态且有祖先，批量启用所有上级部门
	if status == "0" && newAncestors != "0" {
		// 解析 ancestors 为一串 deptID
		parts := strings.Split(newAncestors, ",")
		var deptIDs []int64
		for _, p := range parts {
			id, err := strconv.ParseInt(p, 10, 64)
			if err != nil {
				continue
			}
			if id != 0 {
				deptIDs = append(deptIDs, id)
			}
		}
		if len(deptIDs) > 0 {
			if err := s.repo.UpdateStatusNormal(deptIDs); err != nil {
				return fmt.Errorf("批量启用上级部门失败: %w", err)
			}
		}
	}

	return nil
}

// DeleteDept 逻辑删除部门，对标原项目 SysDeptServiceImpl.deleteDeptById
func (s *DeptService) DeleteDept(c *gin.Context, deptID int64) error {
	return s.writeDept(func(tx *DeptService) error {
		// 与新增子部门和迁入操作锁定同一行，避免检查通过后又有子部门挂入
		if _, err := tx.GetDeptDetail(deptID); err != nil {
			return err
		}
		return tx.deleteDept(deptID)
	})
}

func (s *DeptService) deleteDept(deptID int64) error {
	// 检查是否有子部门
	hasChild, err := s.repo.HasChildByDeptID(deptID)
	if err != nil {
		return fmt.Errorf("检查子部门失败: %w", err)
	}
	if hasChild {
		return ErrDeptHasChildren
	}

	// 检查是否有用户
	hasUsers, err := s.repo.CheckDeptExistUser(deptID)
	if err != nil {
		return fmt.Errorf("检查部门用户失败: %w", err)
	}
	if hasUsers {
		return ErrDeptHasUsers
	}

	return s.repo.DeleteByID(deptID)
}

// GetDeptDetail 查询部门详情
func (s *DeptService) GetDeptDetail(deptID int64) (*model.SysDept, error) {
	dept, err := s.repo.GetByID(deptID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrDeptNotFound
	}
	return dept, err
}

// ExcludeChild 排除指定节点及其子孙，对标原项目 SysDeptServiceImpl.excludeChild
func (s *DeptService) ExcludeChild(deptID int64) ([]model.SysDept, error) {
	list, err := s.repo.ListAll(repository.DeptFilter{})
	if err != nil {
		return nil, fmt.Errorf("查询部门列表失败: %w", err)
	}

	deptIDStr := strconv.FormatInt(deptID, 10)

	// 过滤掉 deptID 自己 + ancestors 包含 deptID 的
	result := make([]model.SysDept, 0, len(list))
	for _, dept := range list {
		if dept.DeptID == deptID {
			continue
		}
		if ancestorsContains(dept.Ancestors, deptIDStr) {
			continue
		}
		result = append(result, dept)
	}

	return result, nil
}

// ancestorsContains 检查 ancestors 字符串中是否包含指定 deptID
func ancestorsContains(ancestors string, deptIDStr string) bool {
	parts := strings.Split(ancestors, ",")
	for _, p := range parts {
		if p == deptIDStr {
			return true
		}
	}
	return false
}
