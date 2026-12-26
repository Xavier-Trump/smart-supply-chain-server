package repository

import (
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// NoticeFilter 通知公告列表筛选条件
type NoticeFilter struct {
	NoticeTitle string
	NoticeType  string
	CreateBy    string
}

// NoticeRepo 通知公告数据访问层
type NoticeRepo struct {
	db *gorm.DB
}

// NewNoticeRepo 创建通知公告仓库
func NewNoticeRepo(db *gorm.DB) *NoticeRepo {
	return &NoticeRepo{db: db}
}

// List 分页查询公告摘要，正文由有详情权限的用户单独读取
func (r *NoticeRepo) List(page, pageSize int, filter NoticeFilter) ([]model.SysNotice, int64, error) {
	query := r.db.Model(&model.SysNotice{})
	if filter.NoticeTitle != "" {
		query = query.Where("notice_title LIKE ?", "%"+filter.NoticeTitle+"%")
	}
	if filter.NoticeType != "" {
		query = query.Where("notice_type = ?", filter.NoticeType)
	}
	if filter.CreateBy != "" {
		query = query.Where("create_by LIKE ?", "%"+filter.CreateBy+"%")
	}
	var total int64
	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var notices []model.SysNotice
	err := query.Select("notice_id", "notice_title", "notice_type", "status", "create_by", "create_time").
		Order("notice_id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&notices).Error
	return notices, total, err
}

// GetByID 获取公告详情
func (r *NoticeRepo) GetByID(id int64) (*model.SysNotice, error) {
	var notice model.SysNotice
	if err := r.db.Where("notice_id = ?", id).First(&notice).Error; err != nil {
		return nil, err
	}
	return &notice, nil
}

// Insert 新增公告
func (r *NoticeRepo) Insert(notice *model.SysNotice) error {
	return r.db.Create(notice).Error
}

// Update 锁定目标记录，避免并发删除和无变化更新都返回零行时误判
func (r *NoticeRepo) Update(body *model.UpdateNoticeBody, updateBy string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var notice model.SysNotice
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("notice_id").
			Where("notice_id = ?", body.NoticeID).First(&notice).Error
		if err != nil {
			return err
		}
		fields := map[string]any{
			"notice_title": body.NoticeTitle,
			"notice_type":  body.NoticeType,
			"update_by":    updateBy,
		}
		if body.NoticeContent != nil {
			fields["notice_content"] = *body.NoticeContent
		}
		if body.Status != "" {
			fields["status"] = body.Status
		}
		return tx.Model(&notice).Updates(fields).Error
	})
}

// DeleteByIDs 删除全部指定公告，任意编号失效时回滚本批次
func (r *NoticeRepo) DeleteByIDs(ids []int64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		result := tx.Where("notice_id IN ?", ids).Delete(&model.SysNotice{})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != int64(len(ids)) {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}
