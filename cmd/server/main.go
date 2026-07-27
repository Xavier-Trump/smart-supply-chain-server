// smart-supply-chain-server 智慧供应链管理系统后端服务
// 基于 Gin + GORM + JWT，提供 RBAC 权限管理、BPMN 工作流引擎、动态表单等功能
//
// 启动方式：go run cmd/server/main.go
package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/captcha"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/config"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/database"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/handler"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/middleware"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/redis"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/gin-gonic/gin"
)

func main() {
	// 加载配置
	if err := config.Load("config/config.yaml"); err != nil {
		log.Fatalf("配置加载失败: %v", err)
	}

	// 连接数据库并自动迁移
	if err := database.Init(config.Cfg.Database); err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	if err := database.DB.AutoMigrate(&model.SysUser{}); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}

	// 连接 Redis
	if err := redis.Init(config.Cfg.Redis); err != nil {
		log.Fatalf("Redis 初始化失败: %v", err)
	}

	// 初始化验证码服务
	captchaStore := captcha.NewRedisStore(redis.Client)
	captchaService := captcha.NewService(captchaStore)
	captchaHandler := handler.NewCaptchaHandler(captchaService)

	// 初始化仓库和服务
	userRepo := repository.NewUserRepo(database.DB)
	tokenSvc := service.NewTokenService(redis.Client)
	loginSvc := service.NewLoginService(userRepo, tokenSvc, redis.Client)
	loginHandler := handler.NewLoginHandler(loginSvc)

	// 初始化认证中间件
	authMiddleware := middleware.NewAuthMiddleware(tokenSvc)

	// 注册路由
	r := gin.Default()

	// 公开路由（无需认证）
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, response.Success(nil))
	})
	r.GET("/captchaImage", captchaHandler.CaptchaImage)
	r.POST("/login", loginHandler.Login)

	// 需认证路由组
	auth := r.Group("")
	auth.Use(authMiddleware.RequireAuth)
	// 后续受保护的路由注册在 auth 上，例如:
	// auth.GET("/system/user/list", userHandler.List)
	_ = auth

	// 启动服务
	r.Run(fmt.Sprintf(":%d", config.Cfg.Server.Port))
}
