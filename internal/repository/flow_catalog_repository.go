package repository

import (
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ExpressionFilter 流程表达式列表和导出的公共筛选条件
type ExpressionFilter struct {
	Name       string
	Expression string
	DataType   string
	Status     *int
}

// ListenerFilter 流程监听器列表和导出的公共筛选条件
type ListenerFilter struct {
	Name      string
	Type      string
	EventType string
	ValueType string
	Value     string
	Status    *int
}

// FlowCatalogRepo 流程表达式和监听器数据访问层
type FlowCatalogRepo struct {
	db *gorm.DB
}

// NewFlowCatalogRepo 创建流程配置仓库
func NewFlowCatalogRepo(db *gorm.DB) *FlowCatalogRepo {
	return &FlowCatalogRepo{db: db}
}

func (r *FlowCatalogRepo) expressionQuery(filter ExpressionFilter) *gorm.DB {
	query := r.db.Model(&model.SysExpression{})
	if filter.Name != "" {
		query = query.Where("name LIKE ?", "%"+filter.Name+"%")
	}
	if filter.Expression != "" {
		query = query.Where("expression = ?", filter.Expression)
	}
	if filter.DataType != "" {
		query = query.Where("data_type = ?", filter.DataType)
	}
	if filter.Status != nil {
		query = query.Where("status = ?", *filter.Status)
	}
	return query
}

// ListExpressions 分页查询流程表达式
func (r *FlowCatalogRepo) ListExpressions(page, pageSize int, filter ExpressionFilter) ([]model.SysExpression, int64, error) {
	var total int64
	query := r.expressionQuery(filter)
	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var expressions []model.SysExpression
	err := query.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&expressions).Error
	return expressions, total, err
}

// ListAllExpressions 查询符合条件的全部流程表达式
func (r *FlowCatalogRepo) ListAllExpressions(filter ExpressionFilter) ([]model.SysExpression, error) {
	var expressions []model.SysExpression
	err := r.expressionQuery(filter).Order("id ASC").Find(&expressions).Error
	return expressions, err
}

// GetExpressionByID 根据编号查询流程表达式
func (r *FlowCatalogRepo) GetExpressionByID(id int64) (*model.SysExpression, error) {
	var expression model.SysExpression
	err := r.db.Where("id = ?", id).First(&expression).Error
	return &expression, err
}

// InsertExpression 新增流程表达式
func (r *FlowCatalogRepo) InsertExpression(expression *model.SysExpression) error {
	return r.db.Create(expression).Error
}

// UpdateExpression 锁定目标记录并更新可编辑字段，省略的状态和备注保持原值
func (r *FlowCatalogRepo) UpdateExpression(body *model.ExpressionBody, updateBy int64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var expression model.SysExpression
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").
			Where("id = ?", body.ID).First(&expression).Error
		if err != nil {
			return err
		}
		fields := map[string]any{
			"name":       body.Name,
			"expression": body.Expression,
			"data_type":  body.DataType,
			"update_by":  updateBy,
		}
		if body.Status != nil {
			fields["status"] = *body.Status
		}
		if body.Remark != nil {
			fields["remark"] = *body.Remark
		}
		return tx.Model(&expression).Updates(fields).Error
	})
}

// DeleteExpressionsByIDs 删除全部指定流程表达式，任意编号失效时回滚本批次
func (r *FlowCatalogRepo) DeleteExpressionsByIDs(ids []int64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		result := tx.Where("id IN ?", ids).Delete(&model.SysExpression{})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != int64(len(ids)) {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}

func (r *FlowCatalogRepo) listenerQuery(filter ListenerFilter) *gorm.DB {
	query := r.db.Model(&model.SysListener{})
	if filter.Name != "" {
		query = query.Where("name LIKE ?", "%"+filter.Name+"%")
	}
	if filter.Type != "" {
		query = query.Where("type = ?", filter.Type)
	}
	if filter.EventType != "" {
		query = query.Where("event_type = ?", filter.EventType)
	}
	if filter.ValueType != "" {
		query = query.Where("value_type = ?", filter.ValueType)
	}
	if filter.Value != "" {
		query = query.Where("value = ?", filter.Value)
	}
	if filter.Status != nil {
		query = query.Where("status = ?", *filter.Status)
	}
	return query
}

// ListListeners 分页查询流程监听器
func (r *FlowCatalogRepo) ListListeners(page, pageSize int, filter ListenerFilter) ([]model.SysListener, int64, error) {
	var total int64
	query := r.listenerQuery(filter)
	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var listeners []model.SysListener
	err := query.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&listeners).Error
	return listeners, total, err
}

// ListAllListeners 查询符合条件的全部流程监听器
func (r *FlowCatalogRepo) ListAllListeners(filter ListenerFilter) ([]model.SysListener, error) {
	var listeners []model.SysListener
	err := r.listenerQuery(filter).Order("id ASC").Find(&listeners).Error
	return listeners, err
}

// GetListenerByID 根据编号查询流程监听器
func (r *FlowCatalogRepo) GetListenerByID(id int64) (*model.SysListener, error) {
	var listener model.SysListener
	err := r.db.Where("id = ?", id).First(&listener).Error
	return &listener, err
}

// InsertListener 新增流程监听器
func (r *FlowCatalogRepo) InsertListener(listener *model.SysListener) error {
	return r.db.Create(listener).Error
}

// UpdateListener 锁定目标记录并更新可编辑字段，省略的状态和备注保持原值
func (r *FlowCatalogRepo) UpdateListener(body *model.ListenerBody, updateBy int64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var listener model.SysListener
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").
			Where("id = ?", body.ID).First(&listener).Error
		if err != nil {
			return err
		}
		fields := map[string]any{
			"name":       body.Name,
			"type":       body.Type,
			"event_type": body.EventType,
			"value_type": body.ValueType,
			"value":      body.Value,
			"update_by":  updateBy,
		}
		if body.Status != nil {
			fields["status"] = *body.Status
		}
		if body.Remark != nil {
			fields["remark"] = *body.Remark
		}
		return tx.Model(&listener).Updates(fields).Error
	})
}

// DeleteListenersByIDs 删除全部指定流程监听器，任意编号失效时回滚本批次
func (r *FlowCatalogRepo) DeleteListenersByIDs(ids []int64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		result := tx.Where("id IN ?", ids).Delete(&model.SysListener{})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != int64(len(ids)) {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}
