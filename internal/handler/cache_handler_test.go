package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	goredis "github.com/redis/go-redis/v9"
)

type cacheTestResponse struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

func newCacheTestHandler(t *testing.T) (*gin.Engine, *miniredis.Miniredis, *goredis.Client) {
	t.Helper()
	redisServer := miniredis.RunT(t)
	client := goredis.NewClient(&goredis.Options{Addr: redisServer.Addr()})
	t.Cleanup(func() {
		_ = client.Close()
	})

	h := NewCacheHandler(service.NewCacheService(client))
	router := gin.New()
	router.GET("/monitor/cache/getNames", h.Names)
	router.GET("/monitor/cache/getKeys", h.Keys)
	router.GET("/monitor/cache/getValue", h.Value)
	router.DELETE("/monitor/cache/clearCacheKey", h.ClearKey)
	router.DELETE("/monitor/cache/clearCacheName", h.ClearName)
	router.DELETE("/monitor/cache/clearCacheAll", h.ClearAll)
	return router, redisServer, client
}

func requestCache(t *testing.T, router http.Handler, method, target string) (int, []byte, cacheTestResponse) {
	t.Helper()
	request := httptest.NewRequest(method, target, nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	var result cacheTestResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatalf("解析响应失败: %v，响应体: %s", err, recorder.Body.String())
	}
	return recorder.Code, recorder.Body.Bytes(), result
}

func TestCacheHandler_NamesKeysAndValue(t *testing.T) {
	router, _, client := newCacheTestHandler(t)
	if err := client.Set(t.Context(), "sys_dict:sys_user_sex", `[{"label":"男"}]`, 0).Err(); err != nil {
		t.Fatal(err)
	}
	if err := client.Set(t.Context(), "sys_dict:sys_normal_disable", `[{"label":"正常"}]`, 0).Err(); err != nil {
		t.Fatal(err)
	}
	if err := client.Set(t.Context(), "sys_config:site_name", "Smart Supply Chain", 0).Err(); err != nil {
		t.Fatal(err)
	}

	httpStatus, _, result := requestCache(t, router, http.MethodGet, "/monitor/cache/getNames")
	if httpStatus != http.StatusOK || result.Code != 200 {
		t.Fatalf("缓存名称请求失败，HTTP=%d，业务码=%d，消息=%s", httpStatus, result.Code, result.Msg)
	}
	var names []service.CacheName
	if err := json.Unmarshal(result.Data, &names); err != nil {
		t.Fatal(err)
	}
	wantNames := []service.CacheName{
		{CacheName: "sys_dict:", Remark: "数据字典"},
		{CacheName: "sys_config:", Remark: "配置信息"},
	}
	if !reflect.DeepEqual(names, wantNames) {
		t.Fatalf("缓存名称错误，期望 %#v，实际 %#v", wantNames, names)
	}

	query := url.Values{"cacheName": {"sys_dict:"}}
	httpStatus, _, result = requestCache(t, router, http.MethodGet, "/monitor/cache/getKeys?"+query.Encode())
	if httpStatus != http.StatusOK || result.Code != 200 {
		t.Fatalf("缓存键请求失败，HTTP=%d，业务码=%d，消息=%s", httpStatus, result.Code, result.Msg)
	}
	var keys []string
	if err := json.Unmarshal(result.Data, &keys); err != nil {
		t.Fatal(err)
	}
	wantKeys := []string{"sys_dict:sys_normal_disable", "sys_dict:sys_user_sex"}
	if !reflect.DeepEqual(keys, wantKeys) {
		t.Fatalf("缓存键错误，期望 %#v，实际 %#v", wantKeys, keys)
	}

	query.Set("cacheKey", "sys_config:site_name")
	query.Set("cacheName", "sys_config:")
	httpStatus, _, result = requestCache(t, router, http.MethodGet, "/monitor/cache/getValue?"+query.Encode())
	if httpStatus != http.StatusOK || result.Code != 200 {
		t.Fatalf("缓存值请求失败，HTTP=%d，业务码=%d，消息=%s", httpStatus, result.Code, result.Msg)
	}
	var value service.CacheValue
	if err := json.Unmarshal(result.Data, &value); err != nil {
		t.Fatal(err)
	}
	wantValue := service.CacheValue{
		CacheName:  "sys_config:",
		CacheKey:   "sys_config:site_name",
		CacheValue: "Smart Supply Chain",
	}
	if !reflect.DeepEqual(value, wantValue) {
		t.Fatalf("缓存值错误，期望 %#v，实际 %#v", wantValue, value)
	}

	query.Set("cacheKey", "sys_config:missing")
	httpStatus, _, result = requestCache(t, router, http.MethodGet, "/monitor/cache/getValue?"+query.Encode())
	if httpStatus != http.StatusOK || result.Code != 200 {
		t.Fatalf("缺失缓存值请求失败，HTTP=%d，业务码=%d，消息=%s", httpStatus, result.Code, result.Msg)
	}
	if err := json.Unmarshal(result.Data, &value); err != nil {
		t.Fatal(err)
	}
	wantValue.CacheKey = "sys_config:missing"
	wantValue.CacheValue = ""
	if !reflect.DeepEqual(value, wantValue) {
		t.Fatalf("缺失缓存值错误，期望 %#v，实际 %#v", wantValue, value)
	}
}

func TestCacheHandler_ClearOperations(t *testing.T) {
	router, _, client := newCacheTestHandler(t)
	seed := map[string]string{
		"sys_dict:key1":     "dict1",
		"sys_dict:key2":     "dict2",
		"sys_config:key1":   "config1",
		"login_tokens:s123": "session",
		"captcha_codes:c1":  "captcha",
		"pwd_err_cnt:admin": "3",
		"external:key":      "keep",
	}
	for key, value := range seed {
		if err := client.Set(t.Context(), key, value, 0).Err(); err != nil {
			t.Fatal(err)
		}
	}

	deleteAndExpectSuccess := func(target string) {
		t.Helper()
		httpStatus, _, result := requestCache(t, router, http.MethodDelete, target)
		if httpStatus != http.StatusOK || result.Code != 200 {
			t.Fatalf("清除请求 %s 失败，HTTP=%d，业务码=%d，消息=%s", target, httpStatus, result.Code, result.Msg)
		}
	}
	requireExists := func(key string, want bool) {
		t.Helper()
		count, err := client.Exists(t.Context(), key).Result()
		if err != nil {
			t.Fatal(err)
		}
		if (count == 1) != want {
			t.Fatalf("缓存键 %q 存在状态错误，期望 %v，实际数量 %d", key, want, count)
		}
	}

	query := url.Values{"cacheKey": {"sys_dict:key1"}}
	deleteAndExpectSuccess("/monitor/cache/clearCacheKey?" + query.Encode())
	deleteAndExpectSuccess("/monitor/cache/clearCacheKey?" + query.Encode())
	requireExists("sys_dict:key1", false)
	requireExists("sys_dict:key2", true)

	query = url.Values{"cacheName": {"sys_dict:"}}
	deleteAndExpectSuccess("/monitor/cache/clearCacheName?" + query.Encode())
	deleteAndExpectSuccess("/monitor/cache/clearCacheName?" + query.Encode())
	requireExists("sys_dict:key2", false)
	requireExists("sys_config:key1", true)

	deleteAndExpectSuccess("/monitor/cache/clearCacheAll")
	deleteAndExpectSuccess("/monitor/cache/clearCacheAll")
	requireExists("sys_config:key1", false)
	for _, key := range []string{"login_tokens:s123", "captcha_codes:c1", "pwd_err_cnt:admin", "external:key"} {
		requireExists(key, true)
	}
}

func TestCacheHandler_InvalidParameters(t *testing.T) {
	router, _, client := newCacheTestHandler(t)
	if err := client.Set(t.Context(), "login_tokens:secret", "DO_NOT_LEAK", 0).Err(); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		method string
		target string
	}{
		{
			name:   "查询其他缓存键",
			method: http.MethodGet,
			target: "/monitor/cache/getKeys?" + url.Values{"cacheName": {"login_tokens:"}}.Encode(),
		},
		{
			name:   "查询伪造前缀",
			method: http.MethodGet,
			target: "/monitor/cache/getKeys?" + url.Values{"cacheName": {"sys_dict:*"}}.Encode(),
		},
		{
			name:   "跨前缀查询值",
			method: http.MethodGet,
			target: "/monitor/cache/getValue?" + url.Values{
				"cacheName": {"sys_dict:"},
				"cacheKey":  {"sys_config:item"},
			}.Encode(),
		},
		{
			name:   "清除登录会话",
			method: http.MethodDelete,
			target: "/monitor/cache/clearCacheKey?" + url.Values{"cacheKey": {"login_tokens:secret"}}.Encode(),
		},
		{
			name:   "按其他前缀清除",
			method: http.MethodDelete,
			target: "/monitor/cache/clearCacheName?" + url.Values{"cacheName": {"login_tokens:"}}.Encode(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			httpStatus, body, result := requestCache(t, router, tt.method, tt.target)
			if httpStatus != http.StatusOK || result.Code != 500 {
				t.Fatalf("非法参数应返回 HTTP 200 和业务码 500，实际 HTTP=%d，业务码=%d", httpStatus, result.Code)
			}
			for _, sensitive := range []string{"login_tokens", "DO_NOT_LEAK", "sys_config:item", "redis"} {
				if strings.Contains(strings.ToLower(string(body)), strings.ToLower(sensitive)) {
					t.Fatalf("错误响应泄露了敏感内容 %q: %s", sensitive, body)
				}
			}
		})
	}

	count, err := client.Exists(t.Context(), "login_tokens:secret").Result()
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatal("非法清除请求删除了不属于受管前缀的登录会话")
	}
}

func TestCacheHandler_BackendErrorsAreMasked(t *testing.T) {
	router, _, client := newCacheTestHandler(t)
	if err := client.Close(); err != nil {
		t.Fatalf("关闭测试客户端失败: %v", err)
	}

	tests := []struct {
		name   string
		method string
		target string
	}{
		{
			name:   "查询缓存键",
			method: http.MethodGet,
			target: "/monitor/cache/getKeys?" + url.Values{"cacheName": {"sys_dict:"}}.Encode(),
		},
		{
			name:   "查询缓存值",
			method: http.MethodGet,
			target: "/monitor/cache/getValue?" + url.Values{
				"cacheName": {"sys_dict:"},
				"cacheKey":  {"sys_dict:item"},
			}.Encode(),
		},
		{
			name:   "清除缓存键",
			method: http.MethodDelete,
			target: "/monitor/cache/clearCacheKey?" + url.Values{"cacheKey": {"sys_dict:item"}}.Encode(),
		},
		{
			name:   "按名称清除",
			method: http.MethodDelete,
			target: "/monitor/cache/clearCacheName?" + url.Values{"cacheName": {"sys_dict:"}}.Encode(),
		},
		{
			name:   "清除全部",
			method: http.MethodDelete,
			target: "/monitor/cache/clearCacheAll",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			httpStatus, body, result := requestCache(t, router, tt.method, tt.target)
			if httpStatus != http.StatusOK || result.Code != 500 || result.Msg != "系统繁忙，请稍后再试" {
				t.Fatalf("底层异常响应错误，HTTP=%d，业务码=%d，消息=%q", httpStatus, result.Code, result.Msg)
			}
			for _, hidden := range []string{"redis", "client", "closed", "sys_dict:item"} {
				if strings.Contains(strings.ToLower(string(body)), hidden) {
					t.Fatalf("底层异常响应泄露了 %q: %s", hidden, body)
				}
			}
		})
	}
}
