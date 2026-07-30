package service

import (
	"errors"
	"fmt"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/gin-gonic/gin"
)

// ErrPostNameDuplicate 岗位名称已存在
var ErrPostNameDuplicate = errors.New("岗位名称已存在")

// ErrPostCodeDuplicate 岗位编码已存在
var ErrPostCodeDuplicate = errors.New("岗位编码已存在")

// ErrPostAssigned 岗位已分配用户，不允许删除
var ErrPostAssigned = errors.New("岗位已分配用户,不允许删除")

// PostService 岗位业务服务
type PostService struct {
	repo *repository.PostRepo
}

// NewPostService 创建岗位服务
func NewPostService(repo *repository.PostRepo) *PostService {
	return &PostService{repo: repo}
}

// ListPosts 分页查询岗位列表，对标原项目 selectPostList
func (s *PostService) ListPosts(page, pageSize int, filter repository.PostFilter) (*response.PageResult, error) {
	posts, total, err := s.repo.List(page, pageSize, filter)
	if err != nil {
		return nil, fmt.Errorf("查询岗位列表失败: %w", err)
	}
	return response.Page(total, posts), nil
}

// GetAllPosts 返回所有岗位（用于下拉选项），对标原项目 selectPostAll
func (s *PostService) GetAllPosts() ([]model.SysPost, error) {
	return s.repo.ListAll(repository.PostFilter{})
}

// GetAllPostsFiltered 按筛选条件返回所有岗位（用于导出），对标原项目 selectPostList 不分页
func (s *PostService) GetAllPostsFiltered(filter repository.PostFilter) ([]model.SysPost, error) {
	return s.repo.ListAll(filter)
}

// GetPostDetail 查询岗位详情，对标原项目 selectPostById
func (s *PostService) GetPostDetail(postID int64) (*model.SysPost, error) {
	return s.repo.GetByID(postID)
}

// InsertPost 新增岗位，对标原项目 insertPost
func (s *PostService) InsertPost(c *gin.Context, body *model.CreatePostBody) error {
	loginUser, err := getLoginUser(c)
	if err != nil {
		return err
	}

	if existing, _ := s.repo.CheckPostNameUnique(body.PostName, 0); existing != nil {
		return ErrPostNameDuplicate
	}
	if existing, _ := s.repo.CheckPostCodeUnique(body.PostCode, 0); existing != nil {
		return ErrPostCodeDuplicate
	}

	status := body.Status
	if status == "" {
		status = "0"
	}

	post := model.SysPost{
		PostCode: body.PostCode,
		PostName: body.PostName,
		PostSort: body.PostSort,
		Status:   status,
		CreateBy: loginUser.UserName,
		Remark:   body.Remark,
	}

	return s.repo.Insert(&post)
}

// UpdatePost 编辑岗位，对标原项目 updatePost
func (s *PostService) UpdatePost(c *gin.Context, body *model.UpdatePostBody) error {
	loginUser, err := getLoginUser(c)
	if err != nil {
		return err
	}

	if existing, _ := s.repo.CheckPostNameUnique(body.PostName, body.PostID); existing != nil {
		return ErrPostNameDuplicate
	}
	if existing, _ := s.repo.CheckPostCodeUnique(body.PostCode, body.PostID); existing != nil {
		return ErrPostCodeDuplicate
	}

	post := model.SysPost{
		PostID:   body.PostID,
		PostCode: body.PostCode,
		PostName: body.PostName,
		PostSort: body.PostSort,
		Status:   body.Status,
		UpdateBy: loginUser.UserName,
		Remark:   body.Remark,
	}

	return s.repo.Update(&post)
}

// DeletePosts 物理删除岗位，对标原项目 deletePostByIds
func (s *PostService) DeletePosts(postIDs []int64) error {
	for _, postID := range postIDs {
		post, err := s.repo.GetByID(postID)
		if err != nil {
			return fmt.Errorf("查询岗位 %d 失败: %w", postID, err)
		}
		count, err := s.repo.CountUserPostByID(postID)
		if err != nil {
			return fmt.Errorf("查询岗位 %d 用户数失败: %w", postID, err)
		}
		if count > 0 {
			return fmt.Errorf("%s已分配用户,不能删除", post.PostName)
		}
	}
	return s.repo.DeleteByIDs(postIDs)
}
