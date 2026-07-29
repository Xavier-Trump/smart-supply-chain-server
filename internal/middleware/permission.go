package middleware

import (
	"net/http"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/gin-gonic/gin"
)

// RequirePermission 权限校验中间件，对标 @PreAuthorize("@ss.hasPermi('xxx')")
// perms 为所需的权限字符串列表，如 ["system:user:list"] 或 ["system:user:edit", "system:user:add"]
// 当前阶段：有 "*:*:*" 通配权限的用户（admin）直接放行，否则检查精确匹配
func RequirePermission(perms ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		val, exists := c.Get("loginUser")
		if !exists {
			c.AbortWithStatusJSON(http.StatusOK, response.Error("认证失败，无法访问系统资源"))
			return
		}
		loginUser, ok := val.(*model.LoginUser)
		if !ok {
			c.AbortWithStatusJSON(http.StatusOK, response.Error("认证失败，无法访问系统资源"))
			return
		}

		// 检查是否有通配权限（admin）
		for _, p := range loginUser.Permissions {
			if p == "*:*:*" {
				c.Next()
				return
			}
		}

		// 检查精确匹配
		for _, required := range perms {
			for _, p := range loginUser.Permissions {
				if p == required {
					c.Next()
					return
				}
			}
		}

		c.AbortWithStatusJSON(http.StatusOK, response.ErrorWithCode(403, "没有访问权限"))
	}
}
