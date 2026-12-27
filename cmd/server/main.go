// smart-supply-chain-server 智慧供应链管理系统后端服务
// 基于 Gin + GORM + JWT，提供 RBAC 权限管理、BPMN 工作流引擎、动态表单等功能
//
// 启动方式：go run ./cmd/server
//
// Swagger 文档地址：http://localhost:8080/swagger/index.html
// 文档由 swag init 从本文件与 handler 的注解自动生成（docs 目录）
// 重新生成文档：swag init -g cmd/server/main.go
package main

// @title 智慧供应链管理系统 API
// @version 1.0
// @description 智慧供应链管理系统后端接口文档（Go + Gin 重写版）
// @description 工作流引擎 API 对标原项目 Flowable 流程定义/实例/任务三组接口
// @description 所有需认证接口须在请求头携带 Authorization: Bearer {token}（除登录、验证码、健康检查、头像读取、Swagger 文档外）
// @host localhost:8080
// @BasePath /
// @schemes http
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @tokenUrl /login

import (
	"fmt"
	"log"
	"net/http"
	"os"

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
	// 导入 docs 包以注册 swagger 文档（docs.go 的 init 会调用 swag.Register）
	_ "github.com/Xavier-Trump/smart-supply-chain-server/docs"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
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
	if err := database.DB.AutoMigrate(
		&model.SysUser{}, &model.SysDept{},
		&model.SysRole{}, &model.SysUserRole{}, &model.SysRoleMenu{}, &model.SysRoleDept{},
		&model.SysMenu{},
		&model.SysPost{}, &model.SysUserPost{},
		// 工作流引擎表（第二阶段 Day 5）
		&model.Deployment{},
		&model.ProcessDefinition{},
		&model.ProcessInstance{},
		&model.Task{},
		&model.HistoricActivity{},
		&model.ProcessVariable{},
		// 动态表单表（第三阶段 Day 11.1）
		&model.Form{},
		&model.DeployForm{},
		// 系统管理和监控表（第四阶段 Day 13）
		&model.SysDictType{},
		&model.SysDictData{},
		&model.SysConfig{},
		&model.SysNotice{},
		&model.SysExpression{},
		&model.SysListener{},
		&model.SysLogininfor{},
		&model.SysOperLog{},
		// 定时任务和执行日志（第五阶段 Day 19）
		&model.SysJob{}, &model.SysJobLog{},
	); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}

	// 整套容器首次启动时初始化空库，已有环境按需执行增量菜单脚本。
	if os.Getenv("SSC_INIT") == "true" {
		if err := database.SeedEmpty(database.DB, os.Getenv("SSC_ADMIN_PASSWORD")); err != nil {
			log.Fatalf("初始化系统数据失败: %v", err)
		}
	}

	// 连接 Redis
	if err := redis.Init(config.Cfg.Redis); err != nil {
		log.Fatalf("Redis 初始化失败: %v", err)
	}

	r, jobSvc := newRouter()
	if err := jobSvc.Start(); err != nil {
		log.Fatalf("恢复定时任务失败: %v", err)
	}
	defer jobSvc.Stop()
	r.Run(fmt.Sprintf(":%d", config.Cfg.Server.Port))
}

// newRouter 组装服务和路由，定时任务由 main 启动
func newRouter() (*gin.Engine, *service.JobService) {
	// 初始化验证码服务
	captchaStore := captcha.NewRedisStore(redis.Client)
	captchaService := captcha.NewService(captchaStore)
	captchaHandler := handler.NewCaptchaHandler(captchaService)

	// 初始化仓库和服务
	userRepo := repository.NewUserRepo(database.DB)
	userSvc := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userSvc)
	deptRepo := repository.NewDeptRepo(database.DB)
	deptSvc := service.NewDeptService(deptRepo)
	deptHandler := handler.NewDeptHandler(deptSvc)
	roleRepo := repository.NewRoleRepo(database.DB)
	roleSvc := service.NewRoleService(roleRepo)
	roleHandler := handler.NewRoleHandler(roleSvc, userSvc, deptSvc)
	menuRepo := repository.NewMenuRepo(database.DB)
	menuSvc := service.NewMenuService(menuRepo)
	menuHandler := handler.NewMenuHandler(menuSvc)
	profileHandler := handler.NewProfileHandler(menuSvc, userRepo)
	postRepo := repository.NewPostRepo(database.DB)
	postSvc := service.NewPostService(postRepo)
	postHandler := handler.NewPostHandler(postSvc)
	tokenSvc := service.NewTokenService(redis.Client)
	loginSvc := service.NewLoginService(userRepo, tokenSvc, redis.Client, roleRepo, menuRepo)
	logRepo := repository.NewLogRepo(database.DB)
	loginHandler := handler.NewLoginHandler(loginSvc, logRepo)
	// 工作流引擎服务（第二阶段 Day 5-6）
	wfDefRepo := repository.NewWfDefinitionRepo(database.DB)
	wfDefSvc := service.NewWfDefinitionService(wfDefRepo)
	wfDefHandler := handler.NewWfDefinitionHandler(wfDefSvc)
	wfInstRepo := repository.NewWfInstanceRepo(database.DB)
	// 自定义表达式函数工厂（Day 9.6）——把用户/角色仓库注入，供 flowEl 查询部门负责人
	flowElBuilder := service.NewFlowElBuilder(userRepo, roleRepo)
	wfInstSvc := service.NewWfInstanceService(wfInstRepo, wfDefRepo, flowElBuilder)
	wfInstHandler := handler.NewWfInstanceHandler(wfInstSvc)
	wfTaskRepo := repository.NewWfTaskRepo(database.DB)
	wfTaskSvc := service.NewWfTaskService(wfTaskRepo, wfInstRepo, wfDefRepo, userRepo, deptRepo, flowElBuilder)
	wfTaskHandler := handler.NewWfTaskHandler(wfTaskSvc)
	// 动态表单服务（第三阶段 Day 11.2）
	formRepo := repository.NewFormRepo(database.DB)
	// 表单挂载仓库声明提前：Day 11.5/11.6 的表单服务需要它查发起/回显表单
	deployFormRepo := repository.NewDeployFormRepo(database.DB)
	formSvc := service.NewFormService(formRepo, deployFormRepo, wfTaskRepo, wfInstRepo, wfDefRepo)
	formHandler := handler.NewFormHandler(formSvc)
	// 表单挂载服务（第三阶段 Day 11.3）
	deployFormSvc := service.NewDeployFormService(deployFormRepo, formRepo, wfDefRepo)
	deployFormHandler := handler.NewDeployFormHandler(deployFormSvc)
	// 数据字典服务（第四阶段 Day 13.3）
	dictTypeRepo := repository.NewDictTypeRepo(database.DB)
	dictDataRepo := repository.NewDictDataRepo(database.DB)
	dictSvc := service.NewDictService(dictTypeRepo, dictDataRepo, redis.Client)
	dictTypeHandler := handler.NewDictTypeHandler(dictSvc)
	dictDataHandler := handler.NewDictDataHandler(dictSvc)
	// 参数设置、通知公告（第四阶段 Day 13.4）
	configRepo := repository.NewConfigRepo(database.DB)
	configSvc := service.NewConfigService(configRepo, redis.Client)
	configHandler := handler.NewConfigHandler(configSvc)
	noticeRepo := repository.NewNoticeRepo(database.DB)
	noticeSvc := service.NewNoticeService(noticeRepo)
	noticeHandler := handler.NewNoticeHandler(noticeSvc)
	flowCatalogRepo := repository.NewFlowCatalogRepo(database.DB)
	flowCatalogSvc := service.NewFlowCatalogService(flowCatalogRepo)
	flowCatalogHandler := handler.NewFlowCatalogHandler(flowCatalogSvc)
	// 登录日志、操作日志和在线会话（第四阶段 Day 13.5–13.6）
	logSvc := service.NewLogService(logRepo, redis.Client)
	logHandler := handler.NewLogHandler(logSvc)
	onlineSvc := service.NewOnlineService(redis.Client, deptRepo)
	onlineHandler := handler.NewOnlineHandler(onlineSvc)
	serverHandler := handler.NewServerHandler(service.NewServerService())
	cacheHandler := handler.NewCacheHandler(service.NewCacheService(redis.Client))
	jobSvc := service.NewJobService(repository.NewJobRepo(database.DB), map[string]func() error{
		"refreshDictCache":   dictSvc.RefreshDictCache,
		"refreshConfigCache": configSvc.RefreshConfigCache,
	})
	jobHandler := handler.NewJobHandler(jobSvc)
	genHandler := handler.NewGenHandler(service.NewGenService(repository.NewGenRepo(database.DB)))
	// 个人中心（第四阶段 Day 13.7）
	profileRepo := repository.NewProfileRepo(database.DB)
	profileSvc := service.NewProfileService(profileRepo)
	userProfileHandler := handler.NewUserProfileHandler(profileSvc)

	// 初始化认证中间件
	authMiddleware := middleware.NewAuthMiddleware(tokenSvc)

	// 注册路由
	if config.Cfg.Server.Mode == gin.ReleaseMode {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	// 访问日志只记录路由模板，避免写入查询参数和在线会话标识
	r.Use(func(c *gin.Context) {
		c.Next()
		log.Printf("[HTTP] %s %s %d", c.Request.Method, c.FullPath(), c.Writer.Status())
	}, gin.Recovery())
	if err := r.SetTrustedProxies([]string{"127.0.0.1", "::1"}); err != nil {
		log.Fatalf("设置可信代理失败: %v", err)
	}

	// 公开路由（无需认证）
	r.GET("/health", health)
	r.GET("/captchaImage", captchaHandler.CaptchaImage)
	r.POST("/login", loginHandler.Login)
	r.GET("/profile/avatar/:filename", userProfileHandler.AvatarFile)

	// Swagger UI 文档（公开访问，无需认证）
	// 文档数据源：/swagger/doc.json（由 swag init 生成，供前端与调试工具直接拉取）
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 需认证路由组
	auth := r.Group("")
	auth.Use(authMiddleware.RequireAuth, middleware.OperationLog(logRepo))
	auth.POST("/logout", onlineHandler.Logout)
	auth.GET("/getInfo", profileHandler.GetInfo)
	auth.GET("/getRouters", profileHandler.GetRouters)
	// 个人中心只操作当前登录用户，固定路径先于 /system/user/:userId 注册
	auth.GET("/system/user/profile", userProfileHandler.GetProfile)
	auth.PUT("/system/user/profile", userProfileHandler.UpdateProfile)
	auth.PUT("/system/user/profile/updatePwd", userProfileHandler.UpdatePwd)
	auth.POST("/system/user/profile/avatar", userProfileHandler.Avatar)
	auth.GET("/system/user/list", middleware.RequirePermission("system:user:list"), userHandler.List)
	auth.POST("/system/user", middleware.RequirePermission("system:user:add"), userHandler.Add)
	auth.PUT("/system/user", middleware.RequirePermission("system:user:edit"), userHandler.Edit)
	auth.PUT("/system/user/resetPwd", middleware.RequirePermission("system:user:resetPwd"), userHandler.ResetPwd)
	auth.PUT("/system/user/changeStatus", middleware.RequirePermission("system:user:edit"), userHandler.ChangeStatus)
	auth.POST("/system/user/export", middleware.RequirePermission("system:user:export"), userHandler.Export)
	auth.POST("/system/user/importData", middleware.RequirePermission("system:user:import"), userHandler.ImportData)
	auth.POST("/system/user/importTemplate", middleware.RequirePermission("system:user:import"), userHandler.ImportTemplate)
	auth.GET("/system/user/:userId", middleware.RequirePermission("system:user:query"), userHandler.GetInfo)
	auth.GET("/system/user/", middleware.RequirePermission("system:user:query"), userHandler.GetInfo)
	auth.DELETE("/system/user/:userIds", middleware.RequirePermission("system:user:remove"), userHandler.Remove)
	auth.GET("/system/dept/list", middleware.RequirePermission("system:dept:list"), deptHandler.List)
	auth.GET("/system/dept/treeselect", middleware.RequirePermission("system:dept:list"), deptHandler.TreeSelect)
	auth.GET("/system/dept/list/exclude/:deptId", middleware.RequirePermission("system:dept:list"), deptHandler.ExcludeChild)
	auth.GET("/system/dept/:deptId", middleware.RequirePermission("system:dept:query"), deptHandler.GetInfo)
	auth.POST("/system/dept", middleware.RequirePermission("system:dept:add"), deptHandler.Add)
	auth.PUT("/system/dept", middleware.RequirePermission("system:dept:edit"), deptHandler.Edit)
	auth.DELETE("/system/dept/:deptId", middleware.RequirePermission("system:dept:remove"), deptHandler.Remove)
	auth.GET("/system/role/list", middleware.RequirePermission("system:role:list"), roleHandler.List)
	auth.GET("/system/role/optionselect", middleware.RequirePermission("system:role:query"), roleHandler.OptionSelect)
	auth.GET("/system/role/deptTree/:roleId", middleware.RequirePermission("system:role:query"), roleHandler.DeptTree)
	auth.GET("/system/role/authUser/allocatedList", middleware.RequirePermission("system:role:list"), roleHandler.AllocatedList)
	auth.GET("/system/role/authUser/unallocatedList", middleware.RequirePermission("system:role:list"), roleHandler.UnallocatedList)
	auth.GET("/system/role/:roleId", middleware.RequirePermission("system:role:query"), roleHandler.GetInfo)
	auth.POST("/system/role", middleware.RequirePermission("system:role:add"), roleHandler.Add)
	auth.PUT("/system/role", middleware.RequirePermission("system:role:edit"), roleHandler.Edit)
	auth.PUT("/system/role/dataScope", middleware.RequirePermission("system:role:edit"), roleHandler.DataScope)
	auth.PUT("/system/role/changeStatus", middleware.RequirePermission("system:role:edit"), roleHandler.ChangeStatus)
	auth.PUT("/system/role/authUser/cancel", middleware.RequirePermission("system:role:edit"), roleHandler.CancelAuthUser)
	auth.PUT("/system/role/authUser/cancelAll", middleware.RequirePermission("system:role:edit"), roleHandler.CancelAuthUserAll)
	auth.PUT("/system/role/authUser/selectAll", middleware.RequirePermission("system:role:edit"), roleHandler.SelectAuthUserAll)
	auth.DELETE("/system/role/:roleIds", middleware.RequirePermission("system:role:remove"), roleHandler.Remove)
	auth.POST("/system/role/export", middleware.RequirePermission("system:role:export"), roleHandler.Export)
	auth.GET("/system/menu/list", middleware.RequirePermission("system:menu:list"), menuHandler.List)
	auth.GET("/system/menu/treeselect", menuHandler.TreeSelect)
	auth.GET("/system/menu/roleMenuTreeselect/:roleId", middleware.RequirePermission("system:role:query"), menuHandler.RoleMenuTreeSelect)
	auth.GET("/system/menu/:menuId", middleware.RequirePermission("system:menu:query"), menuHandler.GetInfo)
	auth.POST("/system/menu", middleware.RequirePermission("system:menu:add"), menuHandler.Add)
	auth.PUT("/system/menu", middleware.RequirePermission("system:menu:edit"), menuHandler.Edit)
	auth.DELETE("/system/menu/:menuId", middleware.RequirePermission("system:menu:remove"), menuHandler.Remove)
	auth.GET("/system/post/list", middleware.RequirePermission("system:post:list"), postHandler.List)
	auth.GET("/system/post/optionselect", postHandler.OptionSelect)
	auth.GET("/system/post/:postId", middleware.RequirePermission("system:post:query"), postHandler.GetInfo)
	auth.POST("/system/post", middleware.RequirePermission("system:post:add"), postHandler.Add)
	auth.PUT("/system/post", middleware.RequirePermission("system:post:edit"), postHandler.Edit)
	auth.DELETE("/system/post/:postIds", middleware.RequirePermission("system:post:remove"), postHandler.Remove)
	auth.POST("/system/post/export", middleware.RequirePermission("system:post:export"), postHandler.Export)

	// 数据字典路由（第四阶段 Day 13.3）
	// 注意：固定路径必须在 :dictId / :dictIds / :dictCode / :dictCodes 通配路由之前注册（Gin 路由规则）
	// /system/dict/data/type/:dictType 必须在 /system/dict/data/:dictCode 之前注册
	auth.GET("/system/dict/type/list", middleware.RequirePermission("system:dict:list"), dictTypeHandler.List)
	auth.POST("/system/dict/type/export", middleware.RequirePermission("system:dict:export"), dictTypeHandler.Export)
	auth.GET("/system/dict/type/optionselect", dictTypeHandler.OptionSelect)
	auth.DELETE("/system/dict/type/refreshCache", middleware.RequirePermission("system:dict:remove"), dictTypeHandler.RefreshCache)
	auth.GET("/system/dict/type/:dictId", middleware.RequirePermission("system:dict:query"), dictTypeHandler.GetInfo)
	auth.POST("/system/dict/type", middleware.RequirePermission("system:dict:add"), dictTypeHandler.Add)
	auth.PUT("/system/dict/type", middleware.RequirePermission("system:dict:edit"), dictTypeHandler.Edit)
	auth.DELETE("/system/dict/type/:dictIds", middleware.RequirePermission("system:dict:remove"), dictTypeHandler.Remove)
	auth.GET("/system/dict/data/list", middleware.RequirePermission("system:dict:list"), dictDataHandler.List)
	auth.POST("/system/dict/data/export", middleware.RequirePermission("system:dict:export"), dictDataHandler.Export)
	// 该接口仅登录即可访问，供前端字典标签回显使用，不加权限中间件
	auth.GET("/system/dict/data/type/:dictType", dictDataHandler.GetDataByType)
	auth.GET("/system/dict/data/:dictCode", middleware.RequirePermission("system:dict:query"), dictDataHandler.GetInfo)
	auth.POST("/system/dict/data", middleware.RequirePermission("system:dict:add"), dictDataHandler.Add)
	auth.PUT("/system/dict/data", middleware.RequirePermission("system:dict:edit"), dictDataHandler.Edit)
	auth.DELETE("/system/dict/data/:dictCodes", middleware.RequirePermission("system:dict:remove"), dictDataHandler.Remove)

	// 参数设置和通知公告（第四阶段 Day 13.4）
	auth.GET("/system/config/list", middleware.RequirePermission("system:config:list"), configHandler.List)
	auth.POST("/system/config/export", middleware.RequirePermission("system:config:export"), configHandler.Export)
	auth.GET("/system/config/configKey/:configKey", middleware.RequirePermission("system:config:query"), configHandler.ConfigKey)
	auth.DELETE("/system/config/refreshCache", middleware.RequirePermission("system:config:remove"), configHandler.RefreshCache)
	auth.GET("/system/config/:configId", middleware.RequirePermission("system:config:query"), configHandler.GetInfo)
	auth.POST("/system/config", middleware.RequirePermission("system:config:add"), configHandler.Add)
	auth.PUT("/system/config", middleware.RequirePermission("system:config:edit"), configHandler.Edit)
	auth.DELETE("/system/config/:configIds", middleware.RequirePermission("system:config:remove"), configHandler.Remove)
	auth.GET("/system/notice/list", middleware.RequirePermission("system:notice:list"), noticeHandler.List)
	auth.GET("/system/notice/:noticeId", middleware.RequirePermission("system:notice:query"), noticeHandler.GetInfo)
	auth.POST("/system/notice", middleware.RequirePermission("system:notice:add"), noticeHandler.Add)
	auth.PUT("/system/notice", middleware.RequirePermission("system:notice:edit"), noticeHandler.Edit)
	auth.DELETE("/system/notice/:noticeIds", middleware.RequirePermission("system:notice:remove"), noticeHandler.Remove)

	// 流程表达式和监听器管理
	auth.GET("/system/expression/list", middleware.RequirePermission("system:expression:list"), flowCatalogHandler.ListExpressions)
	auth.GET("/system/expression/:id", middleware.RequirePermission("system:expression:query"), flowCatalogHandler.GetExpression)
	auth.POST("/system/expression", middleware.RequirePermission("system:expression:add"), flowCatalogHandler.AddExpression)
	auth.PUT("/system/expression", middleware.RequirePermission("system:expression:edit"), flowCatalogHandler.EditExpression)
	auth.DELETE("/system/expression/:ids", middleware.RequirePermission("system:expression:remove"), flowCatalogHandler.RemoveExpressions)
	auth.POST("/system/expression/export", middleware.RequirePermission("system:expression:export"), flowCatalogHandler.ExportExpressions)
	auth.GET("/system/listener/list", middleware.RequirePermission("system:listener:list"), flowCatalogHandler.ListListeners)
	auth.GET("/system/listener/:id", middleware.RequirePermission("system:listener:query"), flowCatalogHandler.GetListener)
	auth.POST("/system/listener", middleware.RequirePermission("system:listener:add"), flowCatalogHandler.AddListener)
	auth.PUT("/system/listener", middleware.RequirePermission("system:listener:edit"), flowCatalogHandler.EditListener)
	auth.DELETE("/system/listener/:ids", middleware.RequirePermission("system:listener:remove"), flowCatalogHandler.RemoveListeners)
	auth.POST("/system/listener/export", middleware.RequirePermission("system:listener:export"), flowCatalogHandler.ExportListeners)

	// 日志查询、清理与在线会话管理（第四阶段 Day 13.5–13.6）
	auth.GET("/monitor/logininfor/list", middleware.RequirePermission("monitor:logininfor:list"), logHandler.LoginList)
	auth.POST("/monitor/logininfor/export", middleware.RequirePermission("monitor:logininfor:export"), logHandler.LoginExport)
	auth.GET("/monitor/logininfor/unlock/:userName", middleware.RequirePermission("monitor:logininfor:unlock"), logHandler.Unlock)
	auth.DELETE("/monitor/logininfor/clean", middleware.RequirePermission("monitor:logininfor:remove"), logHandler.LoginClean)
	auth.DELETE("/monitor/logininfor/:infoIds", middleware.RequirePermission("monitor:logininfor:remove"), logHandler.LoginRemove)
	auth.GET("/monitor/operlog/list", middleware.RequirePermission("monitor:operlog:list"), logHandler.OperList)
	auth.POST("/monitor/operlog/export", middleware.RequirePermission("monitor:operlog:export"), logHandler.OperExport)
	auth.DELETE("/monitor/operlog/clean", middleware.RequirePermission("monitor:operlog:remove"), logHandler.OperClean)
	auth.DELETE("/monitor/operlog/:operIds", middleware.RequirePermission("monitor:operlog:remove"), logHandler.OperRemove)
	auth.GET("/monitor/online/list", middleware.RequirePermission("monitor:online:list"), onlineHandler.List)
	auth.DELETE("/monitor/online/:tokenId", middleware.RequirePermission("monitor:online:forceLogout"), onlineHandler.ForceLogout)
	auth.GET("/monitor/server", middleware.RequirePermission("monitor:server:list"), serverHandler.GetInfo)
	auth.GET("/monitor/cache/getNames", middleware.RequirePermission("monitor:cache:list"), cacheHandler.Names)
	auth.GET("/monitor/cache/getKeys", middleware.RequirePermission("monitor:cache:list"), cacheHandler.Keys)
	auth.GET("/monitor/cache/getValue", middleware.RequirePermission("monitor:cache:list"), cacheHandler.Value)
	auth.DELETE("/monitor/cache/clearCacheKey", middleware.RequirePermission("monitor:cache:remove"), cacheHandler.ClearKey)
	auth.DELETE("/monitor/cache/clearCacheName", middleware.RequirePermission("monitor:cache:remove"), cacheHandler.ClearName)
	auth.DELETE("/monitor/cache/clearCacheAll", middleware.RequirePermission("monitor:cache:remove"), cacheHandler.ClearAll)

	// 定时任务与执行日志
	auth.GET("/monitor/job/list", middleware.RequirePermission("monitor:job:list"), jobHandler.List)
	auth.GET("/monitor/job/:jobId", middleware.RequirePermission("monitor:job:query"), jobHandler.GetInfo)
	auth.POST("/monitor/job", middleware.RequirePermission("monitor:job:add"), jobHandler.Add)
	auth.PUT("/monitor/job", middleware.RequirePermission("monitor:job:edit"), jobHandler.Edit)
	auth.PUT("/monitor/job/changeStatus", middleware.RequirePermission("monitor:job:changeStatus"), jobHandler.ChangeStatus)
	auth.PUT("/monitor/job/run", middleware.RequirePermission("monitor:job:changeStatus"), jobHandler.Run)
	auth.DELETE("/monitor/job/:jobIds", middleware.RequirePermission("monitor:job:remove"), jobHandler.Remove)
	auth.POST("/monitor/job/export", middleware.RequirePermission("monitor:job:export"), jobHandler.Export)
	auth.GET("/monitor/jobLog/list", middleware.RequirePermission("monitor:job:list"), jobHandler.LogList)
	auth.GET("/monitor/jobLog/:jobLogId", middleware.RequirePermission("monitor:job:query"), jobHandler.LogInfo)
	auth.DELETE("/monitor/jobLog/clean", middleware.RequirePermission("monitor:job:remove"), jobHandler.LogClean)
	auth.DELETE("/monitor/jobLog/:jobLogIds", middleware.RequirePermission("monitor:job:remove"), jobHandler.LogRemove)
	auth.POST("/monitor/jobLog/export", middleware.RequirePermission("monitor:job:export"), jobHandler.LogExport)

	// 代码生成器只读取表结构，预览、下载分别鉴权
	gen := auth.Group("/tool/gen", middleware.RequirePermission("tool:gen:list"))
	gen.GET("/tables", genHandler.Tables)
	gen.GET("/table/:tableName", genHandler.Table)
	gen.POST("/preview", middleware.RequirePermission("tool:gen:preview"), genHandler.Preview)
	gen.POST("/download", middleware.RequirePermission("tool:gen:code"), genHandler.Download)

	// 工作流引擎路由（第二阶段 Day 5-6）
	// 流程定义管理 —— 固定路径必须在 :id 通配路由之前注册
	auth.POST("/flowable/definition/import", middleware.RequirePermission("flowable:definition:import"), wfDefHandler.ImportFile)
	auth.POST("/flowable/definition/import/json", middleware.RequirePermission("flowable:definition:import"), wfDefHandler.ImportJSON)
	auth.GET("/flowable/definition/read/xml/:id", middleware.RequirePermission("flowable:definition:query"), wfDefHandler.ReadXML)
	auth.GET("/flowable/definition/readImage/:id", middleware.RequirePermission("flowable:definition:query"), wfDefHandler.ReadImage)
	auth.GET("/flowable/definition/list", middleware.RequirePermission("flowable:definition:list"), wfDefHandler.List)
	auth.GET("/flowable/definition/activeList", middleware.RequirePermission("flowable:definition:list"), wfDefHandler.ActiveList)
	auth.GET("/flowable/definition/versions/:key", middleware.RequirePermission("flowable:definition:query"), wfDefHandler.VersionHistory)
	auth.GET("/flowable/definition/:id", middleware.RequirePermission("flowable:definition:query"), wfDefHandler.GetInfo)
	auth.DELETE("/flowable/definition/:deploymentIDs", middleware.RequirePermission("flowable:definition:remove"), wfDefHandler.Remove)
	auth.PUT("/flowable/definition/updateState", middleware.RequirePermission("flowable:definition:edit"), wfDefHandler.UpdateState)

	// 流程实例管理（Day 6）
	auth.POST("/flowable/instance/startBy/:procDefId", middleware.RequirePermission("flowable:instance:start"), wfInstHandler.StartBy)
	auth.GET("/flowable/instance/myProcess", middleware.RequirePermission("flowable:instance:list"), wfInstHandler.MyProcess)
	auth.GET("/flowable/instance/:instanceId", middleware.RequirePermission("flowable:instance:query"), wfInstHandler.GetInfo)
	auth.POST("/flowable/instance/cancel", middleware.RequirePermission("flowable:instance:cancel"), wfInstHandler.Cancel)
	auth.POST("/flowable/instance/revoke", middleware.RequirePermission("flowable:instance:cancel"), wfInstHandler.Revoke)
	auth.DELETE("/flowable/instance/:instanceIds", middleware.RequirePermission("flowable:instance:remove"), wfInstHandler.Remove)

	// 流程任务管理（Day 7）
	auth.GET("/flowable/task/todoList", middleware.RequirePermission("flowable:task:list"), wfTaskHandler.TodoList)
	auth.GET("/flowable/task/finishedList", middleware.RequirePermission("flowable:task:list"), wfTaskHandler.FinishedList)
	auth.GET("/flowable/task/flowRecord", middleware.RequirePermission("flowable:task:list"), wfTaskHandler.FlowRecord)
	auth.POST("/flowable/task/complete", middleware.RequirePermission("flowable:task:complete"), wfTaskHandler.Complete)
	auth.POST("/flowable/task/reject", middleware.RequirePermission("flowable:task:complete"), wfTaskHandler.Reject)
	auth.POST("/flowable/task/return", middleware.RequirePermission("flowable:task:complete"), wfTaskHandler.Return)
	auth.POST("/flowable/task/returnList", middleware.RequirePermission("flowable:task:query"), wfTaskHandler.ReturnList)
	auth.POST("/flowable/task/delegateTask", middleware.RequirePermission("flowable:task:complete"), wfTaskHandler.DelegateTask)
	auth.POST("/flowable/task/resolveTask", middleware.RequirePermission("flowable:task:complete"), wfTaskHandler.ResolveTask)
	auth.POST("/flowable/task/assignTask", middleware.RequirePermission("flowable:task:complete"), wfTaskHandler.TransferTask)
	auth.POST("/flowable/task/addSign", middleware.RequirePermission("flowable:task:complete"), wfTaskHandler.AddSign)
	auth.POST("/flowable/task/removeSign", middleware.RequirePermission("flowable:task:complete"), wfTaskHandler.RemoveSign)
	auth.POST("/flowable/task/claim", middleware.RequirePermission("flowable:task:complete"), wfTaskHandler.Claim)
	auth.POST("/flowable/task/unClaim", middleware.RequirePermission("flowable:task:complete"), wfTaskHandler.Unclaim)
	auth.POST("/flowable/task/nextFlowNode", middleware.RequirePermission("flowable:task:query"), wfTaskHandler.NextFlowNode)
	auth.POST("/flowable/task/nextFlowNodeByStart", middleware.RequirePermission("flowable:task:query"), wfTaskHandler.NextFlowNodeByStart)
	auth.GET("/flowable/task/:taskId", middleware.RequirePermission("flowable:task:query"), wfTaskHandler.GetTaskByID)

	// 动态表单路由（第三阶段 Day 11.2）
	// 注意：GET /flowable/form/:formId 必须在 /flowable/form/list 与 /flowable/form/formList 之后注册（Gin 通配路由规则）
	// Day 11.5/11.6：startFormData 与 taskFormData 也必须在 :formId 通配路由之前注册
	auth.GET("/flowable/form/list", middleware.RequirePermission("flowable:form:list"), formHandler.List)
	auth.GET("/flowable/form/formList", middleware.RequirePermission("flowable:form:list"), formHandler.FormList)
	auth.GET("/flowable/form/startFormData", middleware.RequirePermission("flowable:form:query"), formHandler.GetStartFormData)
	auth.GET("/flowable/form/taskFormData", middleware.RequirePermission("flowable:form:query"), formHandler.GetTaskFormData)
	auth.GET("/flowable/form/:formId", middleware.RequirePermission("flowable:form:query"), formHandler.GetInfo)
	auth.POST("/flowable/form", middleware.RequirePermission("flowable:form:add"), formHandler.Add)
	auth.PUT("/flowable/form", middleware.RequirePermission("flowable:form:edit"), formHandler.Edit)
	auth.DELETE("/flowable/form/:formIds", middleware.RequirePermission("flowable:form:remove"), formHandler.Remove)
	auth.POST("/flowable/form/export", middleware.RequirePermission("flowable:form:export"), formHandler.Export)
	auth.POST("/flowable/form/addDeployForm", middleware.RequirePermission("flowable:form:add"), deployFormHandler.AddDeployForm)

	return r, jobSvc
}

// health 返回 HTTP 服务状态
// @Summary 健康检查
// @Tags 服务状态
// @Produce json
// @Success 200 {object} response.Response
// @Router /health [get]
func health(c *gin.Context) {
	c.JSON(http.StatusOK, response.Success(nil))
}
