// repository 包定义部门数据库查询操作
package repository

import (
	"fmt"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// DeptRepo 部门数据访问层
type DeptRepo struct {
	db        *gorm.DB
	forUpdate bool
}

// NewDeptRepo 创建部门仓库
func NewDeptRepo(db *gorm.DB) *DeptRepo {
	return &DeptRepo{db: db}
}

// Transaction 部门移动时，当前部门、子孙路径和上级状态一起提交
func (r *DeptRepo) Transaction(fn func(*DeptRepo) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		return fn(&DeptRepo{db: tx, forUpdate: true})
	})
}

// ListAll 查询所有未删除的部门，按 parent_id + order_num 排序
// 对标原项目 SysDeptMapper.selectDeptList
func (r *DeptRepo) ListAll(filter DeptFilter) ([]model.SysDept, error) {
	var depts []model.SysDept
	query := r.db.Where("del_flag = ?", "0")
	if filter.DeptName != "" {
		query = query.Where("dept_name LIKE ?", "%"+filter.DeptName+"%")
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if err := query.Order("parent_id ASC, order_num ASC").Find(&depts).Error; err != nil {
		return nil, err
	}
	return depts, nil
}

// GetByID 根据主键查询部门，对标原项目 SysDeptMapper.selectDeptById
func (r *DeptRepo) GetByID(deptID int64) (*model.SysDept, error) {
	var dept model.SysDept
	query := r.db.Where("dept_id = ? AND del_flag = ?", deptID, "0")
	if r.forUpdate {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	err := query.First(&dept).Error
	if err != nil {
		return nil, err
	}
	return &dept, nil
}

// Insert 插入部门记录，对标原项目 SysDeptMapper.insertDept
func (r *DeptRepo) Insert(dept *model.SysDept) error {
	return r.db.Create(dept).Error
}

// Update 更新部门记录，对标原项目 SysDeptMapper.updateDept
// 用 Select 指定更新列，避免 GORM 跳过零值字段
func (r *DeptRepo) Update(dept *model.SysDept) error {
	cols := []string{"parent_id", "dept_name", "ancestors", "order_num", "leader", "phone", "email", "status", "update_by", "update_time"}
	return r.db.Model(&model.SysDept{}).Select(cols).Where("dept_id = ? AND del_flag = '0'", dept.DeptID).Updates(dept).Error
}

// DeleteByID 逻辑删除部门，将 del_flag 置为 '2'，对标原项目 SysDeptMapper.deleteDeptById
func (r *DeptRepo) DeleteByID(deptID int64) error {
	return r.db.Model(&model.SysDept{}).Where("dept_id = ?", deptID).Update("del_flag", "2").Error
}

// HasChildByDeptID 检查部门是否有未删除的子部门，对标原项目 hasChildByDeptId
func (r *DeptRepo) HasChildByDeptID(deptID int64) (bool, error) {
	var count int64
	err := r.db.Model(&model.SysDept{}).Where("del_flag = '0' AND parent_id = ?", deptID).Limit(1).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// CheckDeptExistUser 检查部门下是否有未删除的用户，对标原项目 checkDeptExistUser
func (r *DeptRepo) CheckDeptExistUser(deptID int64) (bool, error) {
	var count int64
	err := r.db.Model(&model.SysUser{}).Where("dept_id = ? AND del_flag = '0'", deptID).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// CheckDeptNameUnique 检查同级部门名称唯一，对标原项目 checkDeptNameUnique
// excludeDeptID != 0 时排除指定部门（编辑场景排除自己）
func (r *DeptRepo) CheckDeptNameUnique(deptName string, parentID int64, excludeDeptID int64) (*model.SysDept, error) {
	var dept model.SysDept
	query := r.db.Where("dept_name = ? AND parent_id = ? AND del_flag = '0'", deptName, parentID)
	if excludeDeptID != 0 {
		query = query.Where("dept_id != ?", excludeDeptID)
	}
	err := query.First(&dept).Error
	if err != nil {
		return nil, err
	}
	return &dept, nil
}

// SelectChildrenByDeptID 根据 deptID 查所有子部门（通过 ancestors），对标原项目 selectChildrenDeptById
func (r *DeptRepo) SelectChildrenByDeptID(deptID int64) ([]model.SysDept, error) {
	var children []model.SysDept
	err := r.db.Where("find_in_set(?, ancestors) AND del_flag = '0'", deptID).Find(&children).Error
	if err != nil {
		return nil, err
	}
	return children, nil
}

// UpdateDeptChildren 批量更新子部门的 ancestors，对标原项目 updateDeptChildren
// 传入 map[deptID]newAncestors
func (r *DeptRepo) UpdateDeptChildren(updates map[int64]string) error {
	for deptID, newAncestors := range updates {
		if err := r.db.Model(&model.SysDept{}).Where("dept_id = ? AND del_flag = '0'", deptID).Update("ancestors", newAncestors).Error; err != nil {
			return fmt.Errorf("更新部门 %d ancestors 失败: %w", deptID, err)
		}
	}
	return nil
}

// UpdateStatusNormal 批量启用指定部门，对标原项目 updateDeptStatusNormal
func (r *DeptRepo) UpdateStatusNormal(deptIDs []int64) error {
	if len(deptIDs) == 0 {
		return nil
	}
	return r.db.Model(&model.SysDept{}).Where("dept_id IN ? AND del_flag = '0'", deptIDs).Update("status", "0").Error
}

// DeptFilter 部门列表查询筛选条件
type DeptFilter struct {
	DeptName string // 部门名称模糊搜索
	Status   string // 状态精确匹配
}

// SelectNormalChildrenDeptByID 根据 deptID 查所有状态正常的子部门（通过 ancestors），对标原项目 selectNormalChildrenDeptById
func (r *DeptRepo) SelectNormalChildrenDeptByID(deptID int64) (int64, error) {
	var count int64
	err := r.db.Model(&model.SysDept{}).Where("find_in_set(?, ancestors) AND status = '0' AND del_flag = '0'", deptID).Count(&count).Error
	if err != nil {
		return 0, err
	}
	return count, nil
}
