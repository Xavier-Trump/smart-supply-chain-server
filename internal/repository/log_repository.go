package repository

import (
	"errors"
	"time"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// LogFilter 登录日志和操作日志共用的查询条件
type LogFilter struct {
	IP            string
	Name          string
	Status        string
	Title         string
	BusinessType  *int // 0 表示其他操作，nil 表示不过滤
	BeginTime     time.Time
	EndTime       time.Time // 结束时间的下一秒，不含该边界
	OrderByColumn string
	Ascending     bool
}

// ErrLogOrderColumn 请求的排序字段不在当前日志的白名单中
var ErrLogOrderColumn = errors.New("日志排序字段不正确")

// LogRepo 登录日志和操作日志数据访问层
type LogRepo struct {
	db *gorm.DB
}

// NewLogRepo 创建日志仓库
func NewLogRepo(db *gorm.DB) *LogRepo {
	return &LogRepo{db: db}
}

// InsertLogin 写入一次登录结果
func (r *LogRepo) InsertLogin(record *model.SysLogininfor) error {
	return r.db.Create(record).Error
}

// InsertOperation 写入一次后台操作结果
func (r *LogRepo) InsertOperation(record *model.SysOperLog) error {
	return r.db.Create(record).Error
}

// ListLogins 按登录地址、用户名称、状态和时间查询登录日志
func (r *LogRepo) ListLogins(page, size int, filter LogFilter) ([]model.SysLogininfor, int64, error) {
	query := r.db.Model(&model.SysLogininfor{})
	if filter.IP != "" {
		query = query.Where("ipaddr LIKE ?", "%"+filter.IP+"%")
	}
	if filter.Name != "" {
		query = query.Where("user_name LIKE ?", "%"+filter.Name+"%")
	}
	columns := map[string]string{"": "login_time", "loginTime": "login_time", "userName": "user_name"}
	return queryLogs[model.SysLogininfor](query, page, size, filter, columns, "info_id")
}

// ListOperations 查询操作日志，详情字段只向有查询权限的用户返回
func (r *LogRepo) ListOperations(page, size int, filter LogFilter, detail bool) ([]model.SysOperLog, int64, error) {
	query := r.db.Model(&model.SysOperLog{})
	if !detail {
		query = query.Omit("method", "request_method", "oper_url", "oper_param", "json_result", "error_msg")
	}
	if filter.IP != "" {
		query = query.Where("oper_ip LIKE ?", "%"+filter.IP+"%")
	}
	if filter.Name != "" {
		query = query.Where("oper_name LIKE ?", "%"+filter.Name+"%")
	}
	if filter.Title != "" {
		query = query.Where("title LIKE ?", "%"+filter.Title+"%")
	}
	if filter.BusinessType != nil {
		query = query.Where("business_type = ?", *filter.BusinessType)
	}
	columns := map[string]string{"": "oper_time", "operTime": "oper_time", "operName": "oper_name", "costTime": "cost_time"}
	return queryLogs[model.SysOperLog](query, page, size, filter, columns, "oper_id")
}

// queryLogs 统一时间范围、排序和分页，导出时 size 为 0，省去总数查询
func queryLogs[T any](query *gorm.DB, page, size int, filter LogFilter, columns map[string]string, idColumn string) ([]T, int64, error) {
	column, ok := columns[filter.OrderByColumn]
	if !ok {
		return nil, 0, ErrLogOrderColumn
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	timeColumn := columns[""]
	if !filter.BeginTime.IsZero() {
		query = query.Where(timeColumn+" >= ?", filter.BeginTime)
	}
	if !filter.EndTime.IsZero() {
		query = query.Where(timeColumn+" < ?", filter.EndTime)
	}
	var total int64
	if size > 0 {
		if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
			return nil, 0, err
		}
		query = query.Offset((page - 1) * size).Limit(size)
	}
	// 同一秒可能出现多条记录，按主键二次排序保证分页稳定
	query = query.Order(clause.OrderByColumn{Column: clause.Column{Name: column}, Desc: !filter.Ascending}).
		Order(clause.OrderByColumn{Column: clause.Column{Name: idColumn}, Desc: true})
	var rows []T
	if err := query.Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// DeleteLogins 批量删除指定登录日志
func (r *LogRepo) DeleteLogins(ids []int64) error {
	return r.db.Where("info_id IN ?", ids).Delete(&model.SysLogininfor{}).Error
}

// DeleteOperations 批量删除指定操作日志
func (r *LogRepo) DeleteOperations(ids []int64) error {
	return r.db.Where("oper_id IN ?", ids).Delete(&model.SysOperLog{}).Error
}

// CleanLogins 清空登录日志，保留主键自增序列
func (r *LogRepo) CleanLogins() error {
	return r.db.Where("1 = 1").Delete(&model.SysLogininfor{}).Error
}

// CleanOperations 清空操作日志，保留主键自增序列
func (r *LogRepo) CleanOperations() error {
	return r.db.Where("1 = 1").Delete(&model.SysOperLog{}).Error
}
