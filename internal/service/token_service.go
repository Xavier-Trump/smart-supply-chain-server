// service 包定义业务逻辑层
package service

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/config"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	goredis "github.com/redis/go-redis/v9"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"context"
)

// TokenService JWT Token 管理服务
type TokenService struct {
	client *goredis.Client
}

// NewTokenService 创建 Token 服务
func NewTokenService(client *goredis.Client) *TokenService {
	return &TokenService{client: client}
}

// LoginClaims JWT 载荷
type LoginClaims struct {
	LoginUserKey string `json:"login_user_key"`
	jwt.RegisteredClaims
}

// ParseToken 解析 JWT 字符串并返回 claims，供测试和中间件使用
func (s *TokenService) ParseToken(jwtStr string) (*LoginClaims, error) {
	token, err := jwt.ParseWithClaims(jwtStr, &LoginClaims{},
		func(token *jwt.Token) (interface{}, error) {
			return []byte(config.Cfg.Token.Secret), nil
		})
	if err != nil || !token.Valid {
		return nil, fmt.Errorf("无效的令牌: %w", err)
	}
	claims, ok := token.Claims.(*LoginClaims)
	if !ok {
		return nil, fmt.Errorf("无效的令牌载荷")
	}
	return claims, nil
}

// CreateToken 生成 JWT 并将会话信息存入 Redis
func (s *TokenService) CreateToken(loginUser *model.LoginUser) (string, error) {
	// 生成 UUID 作为会话标识
	tokenUUID := uuid.NewString()
	loginUser.Token = tokenUUID

	now := time.Now()
	cfg := config.Cfg.Token
	loginUser.LoginTime = now.UnixMilli()
	loginUser.ExpireTime = now.Add(time.Duration(cfg.ExpireTime) * time.Minute).UnixMilli()

	// 序列化 LoginUser 存入 Redis
	data, err := json.Marshal(loginUser)
	if err != nil {
		return "", fmt.Errorf("序列化登录用户失败: %w", err)
	}
	key := "login_tokens:" + tokenUUID
	if err := s.client.Set(context.Background(), key, data,
		time.Duration(cfg.ExpireTime)*time.Minute).Err(); err != nil {
		return "", fmt.Errorf("存储登录令牌到Redis失败: %w", err)
	}

	// 生成 JWT
	claims := LoginClaims{
		LoginUserKey: tokenUUID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   loginUser.UserName,
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(cfg.ExpireTime) * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS512, claims)
	jwtStr, err := token.SignedString([]byte(cfg.Secret))
	if err != nil {
		return "", fmt.Errorf("生成JWT失败: %w", err)
	}
	return jwtStr, nil
}

// RefreshToken 续期：距过期不足 20 分钟时刷新 Redis TTL
func (s *TokenService) RefreshToken(tokenUUID string) {
	key := "login_tokens:" + tokenUUID
	// 检查剩余 TTL
	ttl, err := s.client.TTL(context.Background(), key).Result()
	if err != nil {
		return
	}
	cfg := config.Cfg.Token
	threshold := 20 * time.Minute
	if ttl < threshold {
		s.client.Expire(context.Background(), key, time.Duration(cfg.ExpireTime)*time.Minute)
	}
}

// GetLoginUser 从 Redis 获取登录用户信息
func (s *TokenService) GetLoginUser(tokenUUID string) (*model.LoginUser, error) {
	key := "login_tokens:" + tokenUUID
	data, err := s.client.Get(context.Background(), key).Bytes()
	if err != nil {
		return nil, fmt.Errorf("登录令牌已过期或不存在: %w", err)
	}
	var loginUser model.LoginUser
	if err := json.Unmarshal(data, &loginUser); err != nil {
		return nil, fmt.Errorf("反序列化登录用户失败: %w", err)
	}
	return &loginUser, nil
}
