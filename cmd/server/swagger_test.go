package main

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/Xavier-Trump/smart-supply-chain-server/docs"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/config"
)

func TestRoutesMatchSwaggerDocument(t *testing.T) {
	previous := config.Cfg
	config.Cfg = &config.Config{}
	t.Cleanup(func() { config.Cfg = previous })
	router, _ := newRouter()

	var document struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal([]byte(docs.SwaggerInfo.ReadDoc()), &document); err != nil {
		t.Fatalf("解析 Swagger 文档失败: %v", err)
	}

	// 只转换 Gin 的参数写法，保留参数名、大小写和尾斜杠
	param := regexp.MustCompile(`/[:*]([^/]+)`)
	for _, route := range router.Routes() {
		if route.Path == "/swagger/*any" {
			continue
		}
		path := param.ReplaceAllString(route.Path, "/{$1}")
		method := strings.ToLower(route.Method)
		if _, ok := document.Paths[path][method]; !ok {
			t.Errorf("Swagger 缺少 %s %s", route.Method, path)
		}
		delete(document.Paths[path], method)
	}
	for path, methods := range document.Paths {
		for method := range methods {
			if method != "parameters" && method != "$ref" && !strings.HasPrefix(method, "x-") {
				t.Errorf("路由未注册 %s %s", strings.ToUpper(method), path)
			}
		}
	}
}
