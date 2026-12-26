package handler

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

type loginRecorder struct {
	entries []model.SysLogininfor
	err     error
}

func (r *loginRecorder) InsertLogin(entry *model.SysLogininfor) error {
	r.entries = append(r.entries, *entry)
	return r.err
}

// 登录成功、绑定失败和服务异常均只写一条日志，敏感参数不进入日志
func TestLoginLog(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const body = `{"username":"tester","password":"secret-pass","code":"secret-code","uuid":"secret-key"}`
	for _, tc := range []struct {
		name    string
		body    string
		svcErr  error
		logErr  error
		user    string
		status  string
		message string
	}{
		{"登录成功", body, nil, nil, "tester", "0", "登录成功"},
		{"日志写入失败", body, nil, errors.New("secret-store"), "tester", "0", "登录成功"},
		{"缺少密码", `{"username":"tester"}`, nil, nil, "tester", "1", "请求参数错误"},
		{"非法账号", `{"username":"tester\nsecret"}`, nil, nil, "", "1", "请求参数错误"},
		{"验证码错误", body, errors.New("验证码错误"), nil, "tester", "1", "验证码错误"},
		{"密码锁定", body, errors.New("密码错误次数超过限制，请10分钟后再试"), nil, "tester", "1", "密码错误次数超过限制，请10分钟后再试"},
		{"底层异常", body, errors.New("secret-error"), nil, "tester", "1", "系统繁忙，请稍后再试"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &loginRecorder{err: tc.logErr}
			h := NewLoginHandler(&mockLoginService{token: "secret-token", err: tc.svcErr}, repo)
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(tc.body))
			c.Request.RemoteAddr = "[::ffff:10.0.0.2]:1234"
			c.Request.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0) Chrome/120 Safari/537 Edg/120 secret-browser")
			h.Login(c)

			if len(repo.entries) != 1 {
				t.Fatalf("登录日志条数 %d，期望 1", len(repo.entries))
			}
			entry := repo.entries[0]
			if entry.UserName != tc.user || entry.Status != tc.status || entry.Msg != tc.message {
				t.Fatal("登录结果或账号记录错误")
			}
			if entry.Browser != "Edge" || entry.OS != "Windows" || entry.IPAddr != "10.0.0.2" || entry.LoginLocation != "内网IP" {
				t.Fatal("终端信息解析错误")
			}
			if raw, err := json.Marshal(entry); err != nil || strings.Contains(string(raw), "secret") {
				t.Fatal("登录日志包含敏感信息或无法序列化")
			}
			var result loginResp
			if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			if tc.status == "0" && (result.Code != response.CodeSuccess || result.Token != "secret-token") {
				t.Fatal("登录成功应保留原响应中的令牌")
			}
			if tc.status == "1" && (result.Code != response.CodeError || result.Msg != tc.message) {
				t.Fatal("失败响应应返回安全提示")
			}
		})
	}
}
