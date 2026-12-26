package service

import (
	"errors"
	"math"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var (
	ErrNoticeNotFound  = errors.New("公告不存在")
	ErrNoticeInvalidID = errors.New("公告编号格式错误")
	ErrNoticePage      = errors.New("分页参数格式错误")
	ErrNoticeTitle     = errors.New("公告标题不能为空且不能超过50个字符")
	ErrNoticeText      = errors.New("公告标题和正文仅支持纯文本")
	ErrNoticeType      = errors.New("公告类型必须为通知或公告")
	ErrNoticeStatus    = errors.New("公告状态必须为正常或关闭")
)

// 识别标签起始符，允许正文中出现普通比较表达式
var noticeMarkup = regexp.MustCompile(`<[/!?a-zA-Z][^>]*>`)

// NoticeService 通知公告业务服务
type NoticeService struct {
	repo *repository.NoticeRepo
}

// NewNoticeService 创建通知公告服务
func NewNoticeService(repo *repository.NoticeRepo) *NoticeService {
	return &NoticeService{repo: repo}
}

// ListNotices 按标题、创建者和类型分页查询公告
func (s *NoticeService) ListNotices(page, pageSize int, filter repository.NoticeFilter) (*response.PageResult, error) {
	if page < 1 || pageSize < 1 || page-1 > math.MaxInt/pageSize {
		return nil, ErrNoticePage
	}
	if filter.NoticeType != "" && filter.NoticeType != "1" && filter.NoticeType != "2" {
		return nil, ErrNoticeType
	}
	rows, total, err := s.repo.List(page, pageSize, filter)
	if err != nil {
		return nil, err
	}
	return response.Page(total, rows), nil
}

// GetNotice 查询公告详情
func (s *NoticeService) GetNotice(id int64) (*model.SysNotice, error) {
	if id <= 0 {
		return nil, ErrNoticeInvalidID
	}
	notice, err := s.repo.GetByID(id)
	return notice, noticeError(err)
}

func noticeError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNoticeNotFound
	}
	return err
}

func validateNotice(body *model.CreateNoticeBody) error {
	body.NoticeTitle = strings.TrimSpace(body.NoticeTitle)
	if body.NoticeTitle == "" || utf8.RuneCountInString(body.NoticeTitle) > 50 {
		return ErrNoticeTitle
	}
	if noticeMarkup.MatchString(body.NoticeTitle) || (body.NoticeContent != nil && noticeMarkup.MatchString(*body.NoticeContent)) {
		return ErrNoticeText
	}
	if body.NoticeType != "1" && body.NoticeType != "2" {
		return ErrNoticeType
	}
	if body.Status != "" && body.Status != "0" && body.Status != "1" {
		return ErrNoticeStatus
	}
	return nil
}

// CreateNotice 新增公告，默认正常状态，创建人取自会话
func (s *NoticeService) CreateNotice(c *gin.Context, body *model.CreateNoticeBody) error {
	user, err := getLoginUser(c)
	if err != nil {
		return err
	}
	if err := validateNotice(body); err != nil {
		return err
	}
	notice := model.SysNotice{
		NoticeTitle: body.NoticeTitle,
		NoticeType:  body.NoticeType,
		Status:      body.Status,
		CreateBy:    user.UserName,
	}
	if notice.Status == "" {
		notice.Status = "0"
	}
	if body.NoticeContent != nil {
		notice.NoticeContent = *body.NoticeContent
	}
	return s.repo.Insert(&notice)
}

// UpdateNotice 编辑公告，保留未提交的状态和正文
func (s *NoticeService) UpdateNotice(c *gin.Context, body *model.UpdateNoticeBody) error {
	user, err := getLoginUser(c)
	if err != nil {
		return err
	}
	if body.NoticeID <= 0 {
		return ErrNoticeInvalidID
	}
	if err := validateNotice(&body.CreateNoticeBody); err != nil {
		return err
	}
	return noticeError(s.repo.Update(body, user.UserName))
}

// DeleteNotices 校验并去重后批量删除公告
func (s *NoticeService) DeleteNotices(ids []int64) error {
	if len(ids) == 0 {
		return ErrNoticeInvalidID
	}
	seen := make(map[int64]bool, len(ids))
	unique := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			return ErrNoticeInvalidID
		}
		if !seen[id] {
			seen[id] = true
			unique = append(unique, id)
		}
	}
	return noticeError(s.repo.DeleteByIDs(unique))
}
