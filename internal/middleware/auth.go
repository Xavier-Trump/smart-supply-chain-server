// middleware 包定义 Gin 中间件
package middleware

import (
	"net/http"
	"strings"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/config"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// TokenProvider 定义 TokenService 对认证中间件暴露的接口
type TokenProvider interface {
	GetLoginUser(tokenUUID string) (*model.LoginUser, error)
	RefreshToken(tokenUUID string)
}

// AuthMiddleware JWT 认证中间件
type AuthMiddleware struct {
	tokenSvc TokenProvider
}

// NewAuthMiddleware 创建认证中间件
func NewAuthMiddleware(tokenSvc TokenProvider) *AuthMiddleware {
	return &AuthMiddleware{tokenSvc: tokenSvc}
}

// RequireAuth 从 Header 取 Token → 校验 → 注入上下文，未登录返回 401
func (m *AuthMiddleware) RequireAuth(c *gin.Context) {
	// 1. 取 Authorization 头
	authHeader := c.GetHeader(config.Cfg.Token.Header)
	if authHeader == "" {
		c.AbortWithStatusJSON(http.StatusOK,
			response.ErrorWithCode(response.CodeUnauthorized, "认证失败，无法访问系统资源"))
		return
	}

	// 2. 去 Bearer 前缀
	if !strings.HasPrefix(authHeader, "Bearer ") {
		c.AbortWithStatusJSON(http.StatusOK,
			response.ErrorWithCode(response.CodeUnauthorized, "认证失败，无法访问系统资源"))
		return
	}
	tokenString := strings.TrimPrefix(authHeader, "Bearer ")

	// 3. 解析 JWT
	token, err := jwt.ParseWithClaims(tokenString, &service.LoginClaims{},
		func(token *jwt.Token) (interface{}, error) {
			return []byte(config.Cfg.Token.Secret), nil
		})
	if err != nil || !token.Valid {
		c.AbortWithStatusJSON(http.StatusOK,
			response.ErrorWithCode(response.CodeUnauthorized, "认证失败，无法访问系统资源"))
		return
	}

	// 4. 提取 login_user_key，从 Redis 获取 LoginUser
	claims, ok := token.Claims.(*service.LoginClaims)
	if !ok {
		c.AbortWithStatusJSON(http.StatusOK,
			response.ErrorWithCode(response.CodeUnauthorized, "认证失败，无法访问系统资源"))
		return
	}
	loginUser, err := m.tokenSvc.GetLoginUser(claims.LoginUserKey)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusOK,
			response.ErrorWithCode(response.CodeUnauthorized, "认证失败，无法访问系统资源"))
		return
	}

	// 4.5 续期 Token（距过期不足 20 分钟时刷新）
	m.tokenSvc.RefreshToken(claims.LoginUserKey)

	// 5. 注入上下文，后续 handler 通过 c.Get 获取
	c.Set("userId", loginUser.UserID)
	c.Set("userName", loginUser.UserName)
	c.Set("loginUser", loginUser)

	c.Next()
}
