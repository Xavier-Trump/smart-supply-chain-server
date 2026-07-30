package repository

import (
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"gorm.io/gorm"
)

// PostFilter 岗位列表查询筛选条件，对标原项目 SysPostMapper.selectPostList 的动态参数
type PostFilter struct {
	PostCode string // 岗位编码模糊搜索
	PostName string // 岗位名称模糊搜索
	Status   string // 状态精确匹配
}

// PostRepo 岗位数据访问层
type PostRepo struct {
	db *gorm.DB
}

// NewPostRepo 创建岗位仓库
func NewPostRepo(db *gorm.DB) *PostRepo {
	return &PostRepo{db: db}
}

// List 分页查询岗位列表，对标原项目 selectPostList
func (r *PostRepo) List(page, pageSize int, filter PostFilter) ([]model.SysPost, int64, error) {
	var posts []model.SysPost
	var total int64

	query := r.db.Model(&model.SysPost{})
	if filter.PostCode != "" {
		query = query.Where("post_code LIKE ?", "%"+filter.PostCode+"%")
	}
	if filter.PostName != "" {
		query = query.Where("post_name LIKE ?", "%"+filter.PostName+"%")
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}

	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("post_sort ASC").Find(&posts).Error; err != nil {
		return nil, 0, err
	}

	return posts, total, nil
}

// ListAll 查询所有岗位，对标原项目 selectPostAll
func (r *PostRepo) ListAll(filter PostFilter) ([]model.SysPost, error) {
	var posts []model.SysPost
	query := r.db.Model(&model.SysPost{})
	if filter.PostCode != "" {
		query = query.Where("post_code LIKE ?", "%"+filter.PostCode+"%")
	}
	if filter.PostName != "" {
		query = query.Where("post_name LIKE ?", "%"+filter.PostName+"%")
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if err := query.Order("post_sort ASC").Find(&posts).Error; err != nil {
		return nil, err
	}
	return posts, nil
}

// GetByID 根据主键查询岗位，对标原项目 selectPostById
func (r *PostRepo) GetByID(postID int64) (*model.SysPost, error) {
	var post model.SysPost
	err := r.db.Where("post_id = ?", postID).First(&post).Error
	if err != nil {
		return nil, err
	}
	return &post, nil
}

// CheckPostNameUnique 检查岗位名称是否唯一，对标原项目 checkPostNameUnique
func (r *PostRepo) CheckPostNameUnique(postName string, excludePostID int64) (*model.SysPost, error) {
	var post model.SysPost
	query := r.db.Where("post_name = ?", postName)
	if excludePostID != 0 {
		query = query.Where("post_id != ?", excludePostID)
	}
	err := query.First(&post).Error
	if err != nil {
		return nil, err
	}
	return &post, nil
}

// CheckPostCodeUnique 检查岗位编码是否唯一，对标原项目 checkPostCodeUnique
func (r *PostRepo) CheckPostCodeUnique(postCode string, excludePostID int64) (*model.SysPost, error) {
	var post model.SysPost
	query := r.db.Where("post_code = ?", postCode)
	if excludePostID != 0 {
		query = query.Where("post_id != ?", excludePostID)
	}
	err := query.First(&post).Error
	if err != nil {
		return nil, err
	}
	return &post, nil
}

// CountUserPostByID 检查岗位是否被用户引用，对标原项目 countUserPostById
func (r *PostRepo) CountUserPostByID(postID int64) (int64, error) {
	var count int64
	err := r.db.Model(&model.SysUserPost{}).Where("post_id = ?", postID).Count(&count).Error
	return count, err
}

// Insert 新增岗位记录，对标原项目 insertPost
func (r *PostRepo) Insert(post *model.SysPost) error {
	return r.db.Create(post).Error
}

// Update 更新岗位记录，对标原项目 updatePost
func (r *PostRepo) Update(post *model.SysPost) error {
	cols := []string{"post_code", "post_name", "post_sort", "status", "remark", "update_by", "update_time"}
	return r.db.Model(&model.SysPost{}).Select(cols).Where("post_id = ?", post.PostID).Updates(post).Error
}

// DeleteByIDs 物理删除岗位，对标原项目 deletePostByIds
func (r *PostRepo) DeleteByIDs(postIDs []int64) error {
	return r.db.Where("post_id IN ?", postIDs).Delete(&model.SysPost{}).Error
}
