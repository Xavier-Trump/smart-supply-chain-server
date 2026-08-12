package repository

import (
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"gorm.io/gorm"
)

// DeployFormRepo 表单挂载关联数据访问层
type DeployFormRepo struct {
	db *gorm.DB
}

// NewDeployFormRepo 创建表单挂载仓库
func NewDeployFormRepo(db *gorm.DB) *DeployFormRepo {
	return &DeployFormRepo{db: db}
}

// GetByDeployID 按流程定义ID查询已挂载表单，对标原项目 selectSysDeployFormByDeployId
func (r *DeployFormRepo) GetByDeployID(deployID string) (*model.DeployForm, error) {
	var df model.DeployForm
	err := r.db.Where("deploy_id = ?", deployID).First(&df).Error
	if err != nil {
		return nil, err
	}
	return &df, nil
}

// GetByDeployIDAndFormID 按流程定义ID与表单ID查询挂载记录
func (r *DeployFormRepo) GetByDeployIDAndFormID(deployID string, formID uint) (*model.DeployForm, error) {
	var df model.DeployForm
	err := r.db.Where("deploy_id = ? AND form_id = ?", deployID, formID).First(&df).Error
	if err != nil {
		return nil, err
	}
	return &df, nil
}

// Insert 新增挂载记录
func (r *DeployFormRepo) Insert(df *model.DeployForm) error {
	return r.db.Create(df).Error
}

// ListByFormID 按表单ID查询全部挂载记录，供以后查"表单被哪些流程使用"
func (r *DeployFormRepo) ListByFormID(formID uint) ([]model.DeployForm, error) {
	var list []model.DeployForm
	err := r.db.Where("form_id = ?", formID).Find(&list).Error
	return list, err
}

// DeleteByIDs 按主键物理删除挂载记录
func (r *DeployFormRepo) DeleteByIDs(ids []uint) error {
	return r.db.Where("id IN ?", ids).Delete(&model.DeployForm{}).Error
}
