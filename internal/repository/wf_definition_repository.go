// repository 包定义数据访问操作
package repository

import (
	"errors"
	"time"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// WfDefinitionRepo 工作流定义数据访问层
// 对标原项目 FlowDefinitionServiceImpl 中的 RepositoryService 调用
type WfDefinitionRepo struct {
	db *gorm.DB
}

// NewWfDefinitionRepo 创建工作流定义仓库
func NewWfDefinitionRepo(db *gorm.DB) *WfDefinitionRepo {
	return &WfDefinitionRepo{db: db}
}

// SaveDeployment 保存部署记录，对标原项目 repositoryService.createDeployment()
func (r *WfDefinitionRepo) SaveDeployment(deployment *model.Deployment) error {
	return r.db.Create(deployment).Error
}

// GetDeploymentByID 按 ID 查部署记录
func (r *WfDefinitionRepo) GetDeploymentByID(id string) (*model.Deployment, error) {
	var d model.Deployment
	err := r.db.Where("id = ?", id).First(&d).Error
	if err != nil {
		return nil, err
	}
	return &d, nil
}

// SaveProcessDefinition 保存流程定义，对标原项目 repositoryService
func (r *WfDefinitionRepo) SaveProcessDefinition(pd *model.ProcessDefinition) error {
	return r.db.Create(pd).Error
}

// UpdateProcessDefinition 更新流程定义
func (r *WfDefinitionRepo) UpdateProcessDefinition(pd *model.ProcessDefinition) error {
	return r.db.Save(pd).Error
}

// GetProcessDefinitionByKey 按 Key 查流程定义（返回最新版本）
// 对标原项目 repositoryService.createProcessDefinitionQuery().processDefinitionKey(key)
func (r *WfDefinitionRepo) GetProcessDefinitionByKey(key string) (*model.ProcessDefinition, error) {
	var pd model.ProcessDefinition
	err := r.db.Where("process_key = ?", key).Order("version DESC").First(&pd).Error
	if err != nil {
		return nil, err
	}
	return &pd, nil
}

// GetProcessDefinitionByID 按 ID 查流程定义
func (r *WfDefinitionRepo) GetProcessDefinitionByID(id string) (*model.ProcessDefinition, error) {
	var pd model.ProcessDefinition
	err := r.db.Where("id = ?", id).First(&pd).Error
	if err != nil {
		return nil, err
	}
	return &pd, nil
}

// GetProcessDefinitionByKeyAndVersion 按 Key + Version 查流程定义（用于重复导入检测）
func (r *WfDefinitionRepo) GetProcessDefinitionByKeyAndVersion(key string, version int) (*model.ProcessDefinition, error) {
	var pd model.ProcessDefinition
	err := r.db.Where("process_key = ? AND version = ?", key, version).First(&pd).Error
	if err != nil {
		return nil, err
	}
	return &pd, nil
}

// GetMaxVersionByKey 获取流程 Key 的最大版本号
func (r *WfDefinitionRepo) GetMaxVersionByKey(key string) int {
	var maxVersion int
	r.db.Model(&model.ProcessDefinition{}).
		Where("process_key = ?", key).
		Select("COALESCE(MAX(version), 0)").
		Scan(&maxVersion)
	return maxVersion
}

// ListProcessDefinitions 分页查询流程定义列表
// 对标原项目 FlowDefinitionServiceImpl.list()
func (r *WfDefinitionRepo) ListProcessDefinitions(keyword string, page, pageSize int) ([]model.ProcessDefinition, int64, error) {
	var total int64
	var list []model.ProcessDefinition

	query := r.db.Model(&model.ProcessDefinition{})
	if keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("name LIKE ? OR process_key LIKE ?", like, like)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("create_time DESC").Offset(offset).Limit(pageSize).Find(&list).Error; err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

var ErrDefinitionInUse = errors.New("流程定义已有实例，无法删除，请使用挂起功能")

// DeleteProcessDefinitionByDeploymentID 按部署 ID 删除流程定义及相关数据
// 对标原项目 repositoryService.deleteDeployment(deployId)
func (r *WfDefinitionRepo) DeleteProcessDefinitionByDeploymentID(deploymentID string) error {
	return r.DeleteDeployments([]string{deploymentID})
}

// DeleteDeployments 批量删除未使用的流程定义及表单关联，保留历史实例所需的定义
func (r *WfDefinitionRepo) DeleteDeployments(ids []string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// 与发起流程锁定同一批定义，避免检查后又产生新实例
		var definitionIDs []string
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Model(&model.ProcessDefinition{}).
			Where("deployment_id IN ?", ids).Order("id").Pluck("id", &definitionIDs).Error; err != nil {
			return err
		}
		var count int64
		if err := tx.Model(&model.ProcessInstance{}).Where("proc_def_id IN ?", definitionIDs).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return ErrDefinitionInUse
		}
		// 表单关联表的 deploy_id 保存的是流程定义 ID
		if err := tx.Where("deploy_id IN ?", definitionIDs).Delete(&model.DeployForm{}).Error; err != nil {
			return err
		}
		if err := tx.Where("deployment_id IN ?", ids).Delete(&model.ProcessDefinition{}).Error; err != nil {
			return err
		}
		return tx.Where("id IN ?", ids).Delete(&model.Deployment{}).Error
	})
}

// UpdateProcessDefinitionStatus 更新流程定义状态（激活/挂起）
// 对标原项目 repositoryService.activateProcessDefinitionById / suspendProcessDefinitionById
func (r *WfDefinitionRepo) UpdateProcessDefinitionStatus(id string, status int) error {
	now := time.Now()
	return r.db.Model(&model.ProcessDefinition{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":      status,
		"update_time": &now,
	}).Error
}

// GetProcessDefinitionsByDeploymentID 按部署 ID 查询所有关联的流程定义
func (r *WfDefinitionRepo) GetProcessDefinitionsByDeploymentID(deploymentID string) ([]model.ProcessDefinition, error) {
	var list []model.ProcessDefinition
	err := r.db.Where("deployment_id = ?", deploymentID).Find(&list).Error
	return list, err
}

// GetProcessDefinitionsByKey 按 Key 查询所有历史版本，按版本号降序排列
// 对标原项目按 processDefinitionKey 查询所有版本的功能
func (r *WfDefinitionRepo) GetProcessDefinitionsByKey(key string) ([]model.ProcessDefinition, error) {
	var list []model.ProcessDefinition
	err := r.db.Where("process_key = ?", key).Order("version DESC").Find(&list).Error
	return list, err
}

// GetActiveProcessDefinitions 查询所有激活状态的流程定义（用于发起流程时的下拉选项）
func (r *WfDefinitionRepo) GetActiveProcessDefinitions() ([]model.ProcessDefinition, error) {
	var list []model.ProcessDefinition
	err := r.db.Where("status = ?", model.ProcessStatusActive).Order("name ASC").Find(&list).Error
	return list, err
}
