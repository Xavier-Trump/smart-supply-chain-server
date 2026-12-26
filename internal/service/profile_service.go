package service

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	ErrProfileLogin        = errors.New("认证失败，无法访问系统资源")
	ErrProfileInvalid      = errors.New("昵称或手机号码格式错误")
	ErrProfilePassword     = errors.New("旧密码错误")
	ErrProfileSamePassword = errors.New("新密码不能与旧密码相同")
	ErrProfileNewPassword  = errors.New("新密码至少 6 个字符，最多 20 字节，不能全为空白或包含非法字符")
	ErrProfileAvatar       = errors.New("请上传 5 MB 以内且宽高不超过 2048 像素的 JPG 或 PNG 图片")
	profilePhone           = regexp.MustCompile(`^1[3-9][0-9]{9}$`)
)

// ProfileService 当前登录用户的个人资料服务
type ProfileService struct {
	repo *repository.ProfileRepo
}

// NewProfileService 创建个人中心服务
func NewProfileService(repo *repository.ProfileRepo) *ProfileService {
	return &ProfileService{repo: repo}
}

// profileUserID 个人中心仅从登录会话获取用户编号
func profileUserID(c *gin.Context) (int64, error) {
	user, err := getLoginUser(c)
	if err != nil || user == nil || user.UserID <= 0 {
		return 0, ErrProfileLogin
	}
	return user.UserID, nil
}

// GetProfile 查询本人资料和所属部门、岗位、角色
func (s *ProfileService) GetProfile(c *gin.Context) (*model.ProfileDetail, error) {
	userID, err := profileUserID(c)
	if err != nil {
		return nil, err
	}
	return s.repo.GetProfile(userID)
}

// UpdateProfile 核验本人资料，排除自己后再校验手机号和邮箱唯一性
func (s *ProfileService) UpdateProfile(c *gin.Context, body *model.ProfileBody) error {
	userID, err := profileUserID(c)
	if err != nil {
		return err
	}
	body.NickName = strings.TrimSpace(body.NickName)
	if body.NickName == "" || !profilePhone.MatchString(body.Phonenumber) {
		return ErrProfileInvalid
	}
	return s.repo.UpdateProfile(userID, body, func(users *repository.UserRepo) error {
		if _, err := users.CheckPhoneUnique(body.Phonenumber, userID); err == nil {
			return ErrPhoneDuplicate
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if _, err := users.CheckEmailUnique(body.Email, userID); err == nil {
			return ErrEmailDuplicate
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		return nil
	})
}

// UpdatePwd 校验当前密码后再生成新密码摘要
func (s *ProfileService) UpdatePwd(c *gin.Context, body *model.ProfilePasswordBody) error {
	userID, err := profileUserID(c)
	if err != nil {
		return err
	}
	// 登录服务按字节数校验上限，避免多字节密码修改成功后无法登录
	if utf8.RuneCountInString(body.NewPassword) < 6 || len(body.NewPassword) > 20 ||
		strings.ContainsAny(body.NewPassword, `<>"'|\`) || strings.TrimSpace(body.NewPassword) == "" {
		return ErrProfileNewPassword
	}
	hash, err := s.repo.GetPassword(userID)
	if err != nil {
		return err
	}
	if len(body.OldPassword) > 72 || bcrypt.CompareHashAndPassword([]byte(hash), []byte(body.OldPassword)) != nil {
		return ErrProfilePassword
	}
	if body.NewPassword == body.OldPassword {
		return ErrProfileSamePassword
	}
	newHash, err := bcrypt.GenerateFromPassword([]byte(body.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	updated, err := s.repo.UpdatePassword(userID, hash, string(newHash))
	if err != nil {
		return err
	}
	if !updated {
		return ErrProfilePassword
	}
	return nil
}
