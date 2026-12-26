package repository

import (
	"time"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ConfigFilter 参数配置列表和导出的公共筛选条件
type ConfigFilter struct {
	ConfigName string
	ConfigKey  string
	ConfigType string
	BeginTime  *time.Time // 起始日期零点
	EndTime    *time.Time // 结束日期次日零点，不含该时刻
}

// ConfigRepo 参数配置数据访问层
type ConfigRepo struct {
	db *gorm.DB
}

// NewConfigRepo 创建参数配置仓库
func NewConfigRepo(db *gorm.DB) *ConfigRepo {
	return &ConfigRepo{db: db}
}

// Transaction 在同一事务中完成锁定、校验和写入
func (r *ConfigRepo) Transaction(fn func(*ConfigRepo) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		return fn(NewConfigRepo(tx))
	})
}

func (r *ConfigRepo) query(filter ConfigFilter) *gorm.DB {
	query := r.db.Model(&model.SysConfig{})
	if filter.ConfigName != "" {
		query = query.Where("config_name LIKE ?", "%"+filter.ConfigName+"%")
	}
	if filter.ConfigKey != "" {
		query = query.Where("config_key LIKE ?", "%"+filter.ConfigKey+"%")
	}
	if filter.ConfigType != "" {
		query = query.Where("config_type = ?", filter.ConfigType)
	}
	if filter.BeginTime != nil {
		query = query.Where("create_time >= ?", *filter.BeginTime)
	}
	if filter.EndTime != nil {
		query = query.Where("create_time < ?", *filter.EndTime)
	}
	return query
}

// ListWithPage 分页查询系统参数
func (r *ConfigRepo) ListWithPage(page, pageSize int, filter ConfigFilter) ([]model.SysConfig, int64, error) {
	var list []model.SysConfig
	var total int64
	query := r.query(filter)
	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := query.Order("config_id ASC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list).Error
	return list, total, err
}

// ListAll 按筛选条件查询全部参数，供导出和刷新缓存使用
func (r *ConfigRepo) ListAll(filter ConfigFilter) ([]model.SysConfig, error) {
	var list []model.SysConfig
	err := r.query(filter).Order("config_id ASC").Find(&list).Error
	return list, err
}

// GetByID 根据主键查询参数详情
func (r *ConfigRepo) GetByID(configID int64) (*model.SysConfig, error) {
	var config model.SysConfig
	err := r.db.Where("config_id = ?", configID).First(&config).Error
	return &config, err
}

// GetByKey 按完整键名查询单个参数
func (r *ConfigRepo) GetByKey(key string) (*model.SysConfig, error) {
	var config model.SysConfig
	err := r.db.Where("config_key = ?", key).First(&config).Error
	return &config, err
}

// LockByIDs 按主键顺序锁定待修改或删除的参数，避免校验期间记录被其他事务改动
func (r *ConfigRepo) LockByIDs(ids []int64) ([]model.SysConfig, error) {
	var list []model.SysConfig
	err := r.db.Clauses(clause.Locking{Strength: "UPDATE"}).Where("config_id IN ?", ids).Order("config_id ASC").Find(&list).Error
	return list, err
}

// configWriteError 将数据库唯一索引冲突转换为统一错误，兼容未开启全局错误翻译的连接
func (r *ConfigRepo) configWriteError(err error) error {
	if translator, ok := r.db.Dialector.(gorm.ErrorTranslator); ok && err != nil {
		return translator.Translate(err)
	}
	return err
}

// Insert 新增参数配置
func (r *ConfigRepo) Insert(config *model.SysConfig) error {
	return r.configWriteError(r.db.Create(config).Error)
}

// Update 更新参数配置，保留原创建信息
func (r *ConfigRepo) Update(config *model.SysConfig) error {
	cols := []string{"config_name", "config_key", "config_value", "config_type", "remark", "update_by", "update_time"}
	return r.configWriteError(r.db.Select(cols).Updates(config).Error)
}

// DeleteByIDs 批量删除参数配置
func (r *ConfigRepo) DeleteByIDs(ids []int64) error {
	return r.db.Where("config_id IN ?", ids).Delete(&model.SysConfig{}).Error
}
