package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/config"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/middleware"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"
)

// 使用真实认证中间件和内存 Redis 验证权限、单会话强退和主动退出
func TestOnlineHandler_SessionLifecycle(t *testing.T) {
	previous := config.Cfg
	t.Cleanup(func() { config.Cfg = previous })
	config.Cfg = &config.Config{Token: config.TokenConfig{Header: "Authorization", Secret: uuid.NewString(), ExpireTime: 30}}
	server := miniredis.RunT(t)
	client := goredis.NewClient(&goredis.Options{Addr: server.Addr()})
	defer client.Close()
	tokens := service.NewTokenService(client)
	h := NewOnlineHandler(service.NewOnlineService(client, nil))
	router := gin.New()
	router.Use(middleware.NewAuthMiddleware(tokens).RequireAuth)
	router.GET("/monitor/online/list", middleware.RequirePermission("monitor:online:list"), h.List)
	router.DELETE("/monitor/online/:tokenId", middleware.RequirePermission("monitor:online:forceLogout"), h.ForceLogout)
	router.POST("/logout", h.Logout)

	login := func(user *model.LoginUser) string {
		t.Helper()
		jwt, err := tokens.CreateToken(user)
		if err != nil {
			t.Fatal(err)
		}
		return jwt
	}
	admin := &model.LoginUser{UserID: 1, UserName: "admin", Permissions: []string{"*:*:*"}}
	adminJWT := login(admin)
	user := &model.LoginUser{UserID: 2, UserName: "alice", Roles: []string{"staff"}, Permissions: []string{"monitor:online:list"}}
	firstJWT := login(user)
	firstID := user.Token
	secondJWT := login(user)

	request := func(method, path, jwt string, wantCode int) []byte {
		t.Helper()
		req := httptest.NewRequest(method, path, nil)
		req.Header.Set("Authorization", "Bearer "+jwt)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		var result response.Response
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if w.Code != http.StatusOK || result.Code != wantCode {
			t.Fatalf("HTTP 状态 %d，业务码 %d，期望业务码 %d", w.Code, result.Code, wantCode)
		}
		return w.Body.Bytes()
	}
	listURL := "/monitor/online/list?userName=alice"
	data := request(http.MethodGet, listURL, adminJWT, 200)
	var page struct {
		Total int                `json:"total"`
		Rows  []model.OnlineUser `json:"rows"`
	}
	if err := json.Unmarshal(data, &page); err != nil || page.Total != 2 || len(page.Rows) != 2 {
		t.Fatal("同一用户的两个终端应分别展示")
	}
	for _, hidden := range []string{adminJWT, firstJWT, secondJWT, `"token"`, "roles", "permissions", "roleInfos"} {
		if strings.Contains(string(data), hidden) {
			t.Fatal("在线列表包含不应展示的认证信息")
		}
	}
	forceURL := "/monitor/online/" + firstID
	request(http.MethodDelete, forceURL, secondJWT, 403)
	request(http.MethodGet, listURL, firstJWT, 200)
	request(http.MethodDelete, "/monitor/online/invalid", adminJWT, 500)
	request(http.MethodDelete, forceURL, adminJWT, 200)
	request(http.MethodDelete, forceURL, adminJWT, 200)
	request(http.MethodGet, listURL, firstJWT, 401)
	request(http.MethodGet, listURL, secondJWT, 200)
	// 主动退出不能通过传参指定其他用户的会话
	request(http.MethodPost, "/logout?tokenId="+admin.Token, secondJWT, 200)
	request(http.MethodGet, listURL, secondJWT, 401)
	request(http.MethodGet, listURL, adminJWT, 200)
}
