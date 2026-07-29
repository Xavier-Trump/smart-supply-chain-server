package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/config"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	goredis "github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

// UserRepoInterface 定义 LoginService 对用户仓库的依赖接口，便于单元测试 mock
type UserRepoInterface interface {
	GetByUserName(userName string) (*model.SysUser, error)
}

// LoginService 登录业务逻辑
type LoginService struct {
	userRepo    UserRepoInterface
	tokenSvc    *TokenService
	redisClient *goredis.Client
}

// NewLoginService 创建登录服务
func NewLoginService(
	userRepo UserRepoInterface,
	tokenSvc *TokenService,
	redisClient *goredis.Client,
) *LoginService {
	return &LoginService{
		userRepo:    userRepo,
		tokenSvc:    tokenSvc,
		redisClient: redisClient,
	}
}

// Login 执行登录，返回 JWT 字符串
func (s *LoginService) Login(ctx context.Context, body *model.LoginBody, ipaddr string) (string, error) {
	// 1. 验证码校验
	if config.Cfg.Captcha.Enabled {
		if body.UUID == "" || body.Code == "" {
			return "", fmt.Errorf("验证码不能为空")
		}
		key := "captcha_codes:" + body.UUID
		storedCode, err := s.redisClient.Get(ctx, key).Result()
		if err != nil || storedCode == "" {
			return "", fmt.Errorf("验证码已过期")
		}
		// 不区分大小写比对后删除
		if !strings.EqualFold(storedCode, body.Code) {
			return "", fmt.Errorf("验证码错误")
		}
		s.redisClient.Del(ctx, key)
	}

	// 1.5 密码重试次数检查
	if config.Cfg.User.Password.MaxRetryCount > 0 {
		retryKey := "pwd_err_cnt:" + body.Username
		cnt, _ := s.redisClient.Get(ctx, retryKey).Int()
		if cnt >= config.Cfg.User.Password.MaxRetryCount {
			return "", fmt.Errorf("密码错误次数超过限制，请%d分钟后再试", config.Cfg.User.Password.LockTime)
		}
	}

	// 1.8 用户名密码长度校验
	if len(body.Username) < 2 || len(body.Username) > 20 {
		return "", fmt.Errorf("用户名必须在2-20个字符之间")
	}
	if len(body.Password) < 5 || len(body.Password) > 20 {
		return "", fmt.Errorf("密码必须在5-20个字符之间")
	}

	// 2. 查询用户
	user, err := s.userRepo.GetByUserName(body.Username)
	if err != nil {
		return "", fmt.Errorf("用户不存在或已删除")
	}

	// 3. 状态检查
	if user.Status == "1" {
		return "", fmt.Errorf("用户已被停用")
	}

	// 4. 密码验证
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(body.Password)); err != nil {
		if config.Cfg.User.Password.MaxRetryCount > 0 {
			retryKey := "pwd_err_cnt:" + body.Username
			s.redisClient.Incr(ctx, retryKey)
			s.redisClient.Expire(ctx, retryKey, time.Duration(config.Cfg.User.Password.LockTime)*time.Minute)
		}
		return "", fmt.Errorf("密码错误")
	}

	// 5. 构建 LoginUser
	loginUser := &model.LoginUser{
		UserID:   user.UserID,
		UserName: user.UserName,
		NickName: user.NickName,
		DeptID:   user.DeptID,
		IPAddr:   ipaddr,
	}
	if user.IsAdmin() {
		loginUser.Roles = []string{"admin"}
		loginUser.Permissions = []string{"*:*:*"}
	}

	// 6. 生成 JWT
	token, err := s.tokenSvc.CreateToken(loginUser)
	if err != nil {
		return "", err
	}

	// 7. 清除密码重试计数
	if config.Cfg.User.Password.MaxRetryCount > 0 {
		s.redisClient.Del(ctx, "pwd_err_cnt:"+body.Username)
	}

	return token, nil
}
