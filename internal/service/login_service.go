package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/config"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	goredis "github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

type loginClientKey struct{}

// loginClient 本次登录的终端信息，供在线用户列表回显
type loginClient struct {
	browser  string
	os       string
	location string
}

// WithLoginClient 复用登录日志解析出的终端信息，避免重复解析请求头
func WithLoginClient(ctx context.Context, browser, os, location string) context.Context {
	client := loginClient{browser: browser, os: os, location: location}
	return context.WithValue(ctx, loginClientKey{}, client)
}

// 登录和 Excel 导入共用长度限制，避免导入后无法登录
func validLoginUsername(username string) bool {
	return len(username) >= 2 && len(username) <= 20
}

func validLoginPassword(password string) bool {
	return len(password) >= 5 && len(password) <= 20
}

// LoginService 登录业务逻辑
type LoginService struct {
	userRepo    UserRepoInterface
	tokenSvc    *TokenService
	redisClient *goredis.Client
	roleRepo    *repository.RoleRepo
	menuRepo    *repository.MenuRepo
}

// NewLoginService 创建登录服务
func NewLoginService(
	userRepo UserRepoInterface,
	tokenSvc *TokenService,
	redisClient *goredis.Client,
	roleRepo *repository.RoleRepo,
	menuRepo *repository.MenuRepo,
) *LoginService {
	return &LoginService{
		userRepo:    userRepo,
		tokenSvc:    tokenSvc,
		redisClient: redisClient,
		roleRepo:    roleRepo,
		menuRepo:    menuRepo,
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
	if !validLoginUsername(body.Username) {
		return "", fmt.Errorf("用户名必须在2-20个字符之间")
	}
	if !validLoginPassword(body.Password) {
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

	// 5. 构建 LoginUser，注入真实的角色和权限，对标原项目 SysPermissionService
	client, _ := ctx.Value(loginClientKey{}).(loginClient)
	loginUser := &model.LoginUser{
		UserID:        user.UserID,
		UserName:      user.UserName,
		NickName:      user.NickName,
		DeptID:        user.DeptID,
		IPAddr:        ipaddr,
		LoginLocation: client.location,
		Browser:       client.browser,
		OS:            client.os,
	}
	if user.IsAdmin() {
		loginUser.Roles = []string{"admin"}
		loginUser.Permissions = []string{"*:*:*"}
	} else {
		roleKeys, perms, roleInfos, err := s.resolveUserPermissions(user.UserID)
		if err != nil {
			return "", fmt.Errorf("查询用户权限失败: %w", err)
		}
		loginUser.Roles = roleKeys
		loginUser.Permissions = perms
		loginUser.RoleInfos = roleInfos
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

// resolveUserPermissions 查询用户的角色和权限，对标原项目 SysPermissionService
func (s *LoginService) resolveUserPermissions(userID int64) (roles []string, perms []string, roleInfos []model.RoleInfo, err error) {
	// 如果 roleRepo 或 menuRepo 为 nil（测试中未注入），返回空权限
	if s.roleRepo == nil || s.menuRepo == nil {
		return nil, nil, nil, nil
	}
	// 查用户所有角色
	roleIDs, err := s.roleRepo.GetRoleIDsByUserID(userID)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("查询用户角色失败: %w", err)
	}

	var roleKeys []string
	permSet := make(map[string]bool)

	for _, roleID := range roleIDs {
		role, err := s.roleRepo.GetByID(roleID)
		if err != nil {
			continue // 角色已被删除则跳过
		}
		if role.Status != "0" {
			continue // 停用的角色不生效
		}
		roleKeys = append(roleKeys, role.RoleKey)
		roleInfos = append(roleInfos, model.RoleInfo{
			RoleID:    role.RoleID,
			RoleKey:   role.RoleKey,
			DataScope: role.DataScope,
		})
		permsList, err := s.menuRepo.SelectMenuPermsByRoleID(roleID)

		if err != nil {
			continue
		}
		for _, p := range permsList {
			if p != "" {
				permSet[p] = true
			}
		}
	}

	var result []string
	for p := range permSet {
		result = append(result, p)
	}

	return roleKeys, result, roleInfos, nil
}
