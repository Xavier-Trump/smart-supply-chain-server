package repository

import (
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"gorm.io/gorm"
)

// DictTypeFilter 字典类型列表查询筛选条件，对标原项目 SysDictTypeMapper.selectDictTypeList 的动态参数
type DictTypeFilter struct {
	DictName string // 字典名称模糊搜索
	DictType string // 字典类型模糊搜索
	Status   string // 状态精确匹配
}

// DictTypeRepo 字典类型数据访问层
type DictTypeRepo struct {
	db *gorm.DB
}

// NewDictTypeRepo 创建字典类型仓库
func NewDictTypeRepo(db *gorm.DB) *DictTypeRepo {
	return &DictTypeRepo{db: db}
}

// DB 暴露底层 gorm.DB 实例，供 Service 层执行事务
func (r *DictTypeRepo) DB() *gorm.DB {
	return r.db
}

// WithDB 返回使用指定 db（通常是事务 tx）的字典类型仓库副本
func (r *DictTypeRepo) WithDB(db *gorm.DB) *DictTypeRepo {
	return &DictTypeRepo{db: db}
}

// ListWithPage 分页查询字典类型列表，对标原项目 selectDictTypeList
func (r *DictTypeRepo) ListWithPage(page, pageSize int, filter DictTypeFilter) ([]model.SysDictType, int64, error) {
	var list []model.SysDictType
	var total int64

	query := r.db.Model(&model.SysDictType{})
	if filter.DictName != "" {
		query = query.Where("dict_name LIKE ?", "%"+filter.DictName+"%")
	}
	if filter.DictType != "" {
		query = query.Where("dict_type LIKE ?", "%"+filter.DictType+"%")
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}

	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("dict_id ASC").Find(&list).Error; err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

// ListAll 查询所有字典类型，对标原项目 selectDictTypeAll
func (r *DictTypeRepo) ListAll() ([]model.SysDictType, error) {
	var list []model.SysDictType
	if err := r.db.Model(&model.SysDictType{}).Order("dict_id ASC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// GetByID 根据主键查询字典类型，对标原项目 selectDictTypeById
func (r *DictTypeRepo) GetByID(dictID int64) (*model.SysDictType, error) {
	var dictType model.SysDictType
	if err := r.db.Where("dict_id = ?", dictID).First(&dictType).Error; err != nil {
		return nil, err
	}
	return &dictType, nil
}

// GetByType 根据字典类型查询，兼作唯一性校验，对标原项目 selectDictTypeByType
func (r *DictTypeRepo) GetByType(dictType string) (*model.SysDictType, error) {
	var dict model.SysDictType
	if err := r.db.Where("dict_type = ?", dictType).First(&dict).Error; err != nil {
		return nil, err
	}
	return &dict, nil
}

// Insert 新增字典类型记录，对标原项目 insertDictType
func (r *DictTypeRepo) Insert(dictType *model.SysDictType) error {
	return r.db.Create(dictType).Error
}

// Update 更新字典类型记录，对标原项目 updateDictType
func (r *DictTypeRepo) Update(dictType *model.SysDictType) error {
	cols := []string{"dict_name", "dict_type", "status", "update_by", "update_time", "remark"}
	return r.db.Model(&model.SysDictType{}).Select(cols).Where("dict_id = ?", dictType.DictID).Updates(dictType).Error
}

// DeleteByIDs 物理删除字典类型，对标原项目 deleteDictTypeByIds
func (r *DictTypeRepo) DeleteByIDs(dictIDs []int64) error {
	return r.db.Where("dict_id IN ?", dictIDs).Delete(&model.SysDictType{}).Error
}
