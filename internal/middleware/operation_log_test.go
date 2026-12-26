package middleware

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/gin-gonic/gin"
)

type operationRecorder struct {
	entries []model.SysOperLog
	err     error
}

func (r *operationRecorder) InsertOperation(entry *model.SysOperLog) error {
	r.entries = append(r.entries, *entry)
	return r.err
}

func operationRouter(repo *operationRecorder) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("userName", "tester")
		setLoginUser(c, &model.LoginUser{UserName: "tester", Token: "secret-session"})
		c.Next()
	}, OperationLog(repo))
	return r
}

// 请求中含会话、密码、查询参数，日志只记录路由模板与业务码
func TestOperationLogFailure(t *testing.T) {
	repo := &operationRecorder{}
	r := operationRouter(repo)
	r.DELETE("/monitor/online/:tokenId", func(c *gin.Context) {
		c.JSON(http.StatusOK, response.Error("secret-error"))
	})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/monitor/online/secret-id?name=secret-user", strings.NewReader(`{"password":"secret-pass"}`))
	req.Header.Set("Authorization", "Bearer secret-token")
	r.ServeHTTP(w, req)

	if len(repo.entries) != 1 || w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "secret-error") {
		t.Fatal("操作应只记录一次，响应应原样返回")
	}
	entry := repo.entries[0]
	if entry.OperURL != "/monitor/online/:tokenId" || entry.Title != "在线用户" || entry.BusinessType != 7 || entry.OperName != "tester" {
		t.Fatal("操作路由、类型或账号不正确")
	}
	if entry.Status != 1 || entry.JSONResult != `{"code":500}` || entry.ErrorMsg != "操作失败" {
		t.Fatal("HTTP 200 中的业务失败应记为异常")
	}
	if raw, err := json.Marshal(entry); err != nil || strings.Contains(string(raw), "secret") {
		t.Fatal("操作日志包含敏感信息或无法序列化")
	}
}

func TestOperationLogPermissionDenied(t *testing.T) {
	repo := &operationRecorder{}
	r := operationRouter(repo)
	r.POST("/system/dict/data", RequirePermission("system:dict:add"), func(c *gin.Context) {
		t.Fatal("无权限时不应执行处理器")
	})
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/system/dict/data", nil))
	if len(repo.entries) != 1 || repo.entries[0].Status != 1 || repo.entries[0].ErrorMsg != "没有访问权限" {
		t.Fatal("权限拒绝未记为操作失败")
	}
}

// 只读请求不写审计，解锁使用 GET 也应记录，导出文件不能被审计中间件改写
func TestOperationLogRoutes(t *testing.T) {
	repo := &operationRecorder{err: errors.New("secret-store")}
	r := operationRouter(repo)
	ok := func(c *gin.Context) { c.JSON(http.StatusOK, response.Success("secret-data")) }
	r.GET("/monitor/operlog/list", ok)
	r.POST("/flowable/task/nextFlowNode", ok)
	r.GET("/monitor/logininfor/unlock/:userName", ok)
	r.POST("/system/post/export", func(c *gin.Context) {
		c.Data(http.StatusOK, "application/octet-stream", []byte("secret-file"))
	})
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/monitor/operlog/list", nil))
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/flowable/task/nextFlowNode", nil))
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/monitor/logininfor/unlock/secret-name", nil))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/system/post/export", nil))
	if len(repo.entries) != 2 || repo.entries[0].Title != "账户解锁" || repo.entries[0].JSONResult != `{"code":200}` {
		t.Fatal("只读、解锁或导出的操作日志不符合预期")
	}
	export := repo.entries[1]
	if export.Status != 0 || export.BusinessType != 5 || export.JSONResult != "" || w.Body.String() != "secret-file" {
		t.Fatal("导出文件或日志写入失败处理不正确")
	}
	r.POST("/logout", ok)
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/logout", nil))
	if len(repo.entries) != 3 || repo.entries[2].Title != "退出登录" || repo.entries[2].BusinessType != 0 {
		t.Fatal("主动退出应归类为其他操作")
	}
}
