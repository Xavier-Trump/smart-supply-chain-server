package repository

import (
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"gorm.io/gorm"
)

// FormFilter 表单列表查询筛选条件，对标原项目 SysFormMapper 的动态参数
type FormFilter struct {
	Name string // 表单名称模糊搜索
}

// FormRepo 动态表单模板数据访问层
type FormRepo struct {
	db *gorm.DB
}

// NewFormRepo 创建表单仓库
func NewFormRepo(db *gorm.DB) *FormRepo {
	return &FormRepo{db: db}
}

// List 分页查询表单列表
func (r *FormRepo) List(page, pageSize int, filter FormFilter) ([]model.Form, int64, error) {
	var forms []model.Form
	var total int64

	query := r.db.Model(&model.Form{})
	if filter.Name != "" {
		query = query.Where("form_name LIKE ?", "%"+filter.Name+"%")
	}

	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("form_id DESC").Find(&forms).Error; err != nil {
		return nil, 0, err
	}

	return forms, total, nil
}

// ListAll 查询全部表单，不分页（导出用），对标原项目 SysFormMapper.selectFormList 不分页
func (r *FormRepo) ListAll(filter FormFilter) ([]model.Form, error) {
	var forms []model.Form
	query := r.db.Model(&model.Form{})
	if filter.Name != "" {
		query = query.Where("form_name LIKE ?", "%"+filter.Name+"%")
	}
	if err := query.Order("form_id DESC").Find(&forms).Error; err != nil {
		return nil, err
	}
	return forms, nil
}

// GetByID 根据主键查询表单，对标原项目 selectFormById
func (r *FormRepo) GetByID(formID uint) (*model.Form, error) {
	var form model.Form
	err := r.db.Where("form_id = ?", formID).First(&form).Error
	if err != nil {
		return nil, err
	}
	return &form, nil
}

// Insert 新增表单记录，对标原项目 insertForm
func (r *FormRepo) Insert(form *model.Form) error {
	return r.db.Create(form).Error
}

// Update 更新表单记录，对标原项目 updateForm
func (r *FormRepo) Update(form *model.Form) error {
	cols := []string{"form_name", "form_content", "update_time"}
	return r.db.Model(&model.Form{}).Select(cols).Where("form_id = ?", form.ID).Updates(form).Error
}

// DeleteByIDs 物理删除表单，对标原项目 deleteFormByIds
func (r *FormRepo) DeleteByIDs(formIDs []uint) error {
	return r.db.Where("form_id IN ?", formIDs).Delete(&model.Form{}).Error
}
