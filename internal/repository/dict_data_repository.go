package repository

import (
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"gorm.io/gorm"
)

// DictDataFilter 字典数据列表查询筛选条件，对标原项目 SysDictDataMapper.selectDictDataList 的动态参数
type DictDataFilter struct {
	DictType  string // 字典类型精确匹配
	DictLabel string // 字典标签模糊搜索
	Status    string // 状态精确匹配
}

// DictDataRepo 字典数据数据访问层
type DictDataRepo struct {
	db *gorm.DB
}

// NewDictDataRepo 创建字典数据仓库
func NewDictDataRepo(db *gorm.DB) *DictDataRepo {
	return &DictDataRepo{db: db}
}

// WithDB 返回使用指定 db（通常是事务 tx）的字典数据仓库副本
func (r *DictDataRepo) WithDB(db *gorm.DB) *DictDataRepo {
	return &DictDataRepo{db: db}
}

// ListWithPage 分页查询字典数据列表，对标原项目 selectDictDataList
func (r *DictDataRepo) ListWithPage(page, pageSize int, filter DictDataFilter) ([]model.SysDictData, int64, error) {
	var list []model.SysDictData
	var total int64

	query := r.db.Model(&model.SysDictData{})
	if filter.DictType != "" {
		query = query.Where("dict_type = ?", filter.DictType)
	}
	if filter.DictLabel != "" {
		query = query.Where("dict_label LIKE ?", "%"+filter.DictLabel+"%")
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}

	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("dict_sort ASC, dict_code ASC").Find(&list).Error; err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

// ListByType 查询指定类型下启用的字典数据，按 dict_sort 升序
// 对标原项目 selectDictDataByType，供缓存未命中时回源和缓存刷新使用
func (r *DictDataRepo) ListByType(dictType string) ([]model.SysDictData, error) {
	var list []model.SysDictData
	err := r.db.Where("dict_type = ? AND status = ?", dictType, "0").
		Order("dict_sort ASC, dict_code ASC").Find(&list).Error
	if err != nil {
		return nil, err
	}
	return list, nil
}

// ListAllEnabled 查询所有启用的字典数据，按类型和排序升序
// 供缓存预热使用
func (r *DictDataRepo) ListAllEnabled() ([]model.SysDictData, error) {
	var list []model.SysDictData
	err := r.db.Where("status = ?", "0").
		Order("dict_type ASC, dict_sort ASC, dict_code ASC").Find(&list).Error
	if err != nil {
		return nil, err
	}
	return list, nil
}

// GetByID 根据主键查询字典数据，对标原项目 selectDictDataById
func (r *DictDataRepo) GetByID(dictCode int64) (*model.SysDictData, error) {
	var data model.SysDictData
	if err := r.db.Where("dict_code = ?", dictCode).First(&data).Error; err != nil {
		return nil, err
	}
	return &data, nil
}

// Insert 新增字典数据记录，对标原项目 insertDictData
func (r *DictDataRepo) Insert(data *model.SysDictData) error {
	return r.db.Create(data).Error
}

// Update 更新字典数据记录，对标原项目 updateDictData
func (r *DictDataRepo) Update(data *model.SysDictData) error {
	cols := []string{"dict_sort", "dict_label", "dict_value", "dict_type", "css_class",
		"list_class", "is_default", "status", "update_by", "update_time", "remark"}
	return r.db.Model(&model.SysDictData{}).Select(cols).Where("dict_code = ?", data.DictCode).Updates(data).Error
}

// DeleteByIDs 物理删除字典数据，对标原项目 deleteDictDataByIds
func (r *DictDataRepo) DeleteByIDs(dictCodes []int64) error {
	return r.db.Where("dict_code IN ?", dictCodes).Delete(&model.SysDictData{}).Error
}

// CountByType 统计指定字典类型下的数据条数，对标原项目 countDictDataByType
func (r *DictDataRepo) CountByType(dictType string) (int64, error) {
	var count int64
	err := r.db.Model(&model.SysDictData{}).Where("dict_type = ?", dictType).Count(&count).Error
	return count, err
}

// UpdateType 把字典数据从旧类型迁移到新类型
// 对标原项目 updateDictDataType，字典类型改名时同步字典数据
func (r *DictDataRepo) UpdateType(oldType, newType string) error {
	return r.db.Model(&model.SysDictData{}).
		Where("dict_type = ?", oldType).
		Update("dict_type", newType).Error
}
