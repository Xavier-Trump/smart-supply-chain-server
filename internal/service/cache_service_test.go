package service

import (
	"context"
	"errors"
	"reflect"
	"strconv"
	"testing"

	"github.com/alicebob/miniredis/v2"
	goredis "github.com/redis/go-redis/v9"
)

func newCacheTestRedis(t *testing.T) (*miniredis.Miniredis, *goredis.Client) {
	t.Helper()
	redisServer := miniredis.RunT(t)
	client := goredis.NewClient(&goredis.Options{Addr: redisServer.Addr()})
	t.Cleanup(func() {
		_ = client.Close()
	})
	return redisServer, client
}

func requireCacheKeyState(t *testing.T, client *goredis.Client, key string, want bool) {
	t.Helper()
	count, err := client.Exists(context.Background(), key).Result()
	if err != nil {
		t.Fatalf("检查缓存键 %q 失败: %v", key, err)
	}
	if (count == 1) != want {
		t.Fatalf("缓存键 %q 存在状态错误，期望存在=%v，实际数量=%d", key, want, count)
	}
}

func TestCacheService_Names(t *testing.T) {
	svc := NewCacheService(nil)
	want := []CacheName{
		{CacheName: dictCachePrefix, Remark: "数据字典"},
		{CacheName: configCachePrefix, Remark: "配置信息"},
	}

	got := svc.Names()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("缓存名称错误，期望 %#v，实际 %#v", want, got)
	}
	got[0].Remark = "被调用方修改"
	if fresh := svc.Names(); !reflect.DeepEqual(fresh, want) {
		t.Fatalf("调用方修改了服务内部缓存名称，实际 %#v", fresh)
	}
}

func TestCacheService_Keys(t *testing.T) {
	ctx := context.Background()
	_, client := newCacheTestRedis(t)
	svc := NewCacheService(client)

	for key, value := range map[string]string{
		"sys_dict:z":              "1",
		"sys_dict:a":              "2",
		"sys_dict:":               "空后缀键",
		"sys_dict_extra:x":        "非前缀",
		"sys_config:site_name":    "供应链平台",
		"login_tokens:session-id": "会话",
	} {
		if err := client.Set(ctx, key, value, 0).Err(); err != nil {
			t.Fatalf("写入测试键 %q 失败: %v", key, err)
		}
	}

	keys, err := svc.Keys(ctx, dictCachePrefix)
	if err != nil {
		t.Fatalf("查询字典缓存键失败: %v", err)
	}
	want := []string{"sys_dict:a", "sys_dict:z"}
	if !reflect.DeepEqual(keys, want) {
		t.Fatalf("字典缓存键错误，期望 %#v，实际 %#v", want, keys)
	}

	keys, err = svc.Keys(ctx, configCachePrefix)
	if err != nil {
		t.Fatalf("查询配置缓存键失败: %v", err)
	}
	if want := []string{"sys_config:site_name"}; !reflect.DeepEqual(keys, want) {
		t.Fatalf("配置缓存键错误，期望 %#v，实际 %#v", want, keys)
	}

	for _, invalid := range []string{"", " ", "sys_dict", " sys_dict:", "sys_dict:*", "login_tokens:", "sys_dict:custom"} {
		if _, err := svc.Keys(ctx, invalid); !errors.Is(err, ErrCacheNameInvalid) {
			t.Errorf("非法 cacheName %q 应返回 ErrCacheNameInvalid，实际: %v", invalid, err)
		}
	}
}

func TestCacheService_Value(t *testing.T) {
	ctx := context.Background()
	_, client := newCacheTestRedis(t)
	svc := NewCacheService(client)

	dictValue := `[{"dictLabel":"男","dictValue":"0"}]`
	configValue := "Smart Supply Chain"
	if err := client.Set(ctx, "sys_dict:sys_user_sex", dictValue, 0).Err(); err != nil {
		t.Fatal(err)
	}
	if err := client.Set(ctx, "sys_config:site_name", configValue, 0).Err(); err != nil {
		t.Fatal(err)
	}

	got, err := svc.Value(ctx, dictCachePrefix, "sys_dict:sys_user_sex")
	if err != nil {
		t.Fatalf("读取字典缓存失败: %v", err)
	}
	want := &CacheValue{CacheName: dictCachePrefix, CacheKey: "sys_dict:sys_user_sex", CacheValue: dictValue}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("字典缓存值错误，期望 %#v，实际 %#v", want, got)
	}

	got, err = svc.Value(ctx, configCachePrefix, "sys_config:site_name")
	if err != nil {
		t.Fatalf("读取配置缓存失败: %v", err)
	}
	want = &CacheValue{CacheName: configCachePrefix, CacheKey: "sys_config:site_name", CacheValue: configValue}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("配置缓存值错误，期望 %#v，实际 %#v", want, got)
	}

	got, err = svc.Value(ctx, configCachePrefix, "sys_config:missing")
	if err != nil {
		t.Fatalf("读取不存在的受管缓存失败: %v", err)
	}
	want = &CacheValue{CacheName: configCachePrefix, CacheKey: "sys_config:missing", CacheValue: ""}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("不存在的缓存值错误，期望 %#v，实际 %#v", want, got)
	}

	tests := []struct {
		name      string
		cacheName string
		cacheKey  string
		wantErr   error
	}{
		{name: "空名称", cacheName: "", cacheKey: "sys_dict:a", wantErr: ErrCacheNameInvalid},
		{name: "其他前缀", cacheName: "login_tokens:", cacheKey: "login_tokens:a", wantErr: ErrCacheNameInvalid},
		{name: "伪造多级前缀", cacheName: "sys_dict:custom", cacheKey: "sys_dict:custom:a", wantErr: ErrCacheNameInvalid},
		{name: "空键", cacheName: dictCachePrefix, cacheKey: "", wantErr: ErrCacheKeyInvalid},
		{name: "仅前缀", cacheName: dictCachePrefix, cacheKey: dictCachePrefix, wantErr: ErrCacheKeyInvalid},
		{name: "跨前缀", cacheName: dictCachePrefix, cacheKey: "sys_config:site_name", wantErr: ErrCacheKeyInvalid},
		{name: "登录会话", cacheName: dictCachePrefix, cacheKey: "login_tokens:a", wantErr: ErrCacheKeyInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := svc.Value(ctx, tt.cacheName, tt.cacheKey); !errors.Is(err, tt.wantErr) {
				t.Fatalf("期望错误 %v，实际 %v", tt.wantErr, err)
			}
		})
	}
}

func TestCacheService_ClearKey(t *testing.T) {
	ctx := context.Background()
	_, client := newCacheTestRedis(t)
	svc := NewCacheService(client)

	keys := []string{
		"sys_dict:remove",
		"sys_dict:keep",
		"sys_config:keep",
		"login_tokens:session",
		"captcha_codes:captcha-id",
		"pwd_err_cnt:admin",
		"external:key",
	}
	for _, key := range keys {
		if err := client.Set(ctx, key, "value", 0).Err(); err != nil {
			t.Fatalf("写入测试键 %q 失败: %v", key, err)
		}
	}

	if err := svc.ClearKey(ctx, "sys_dict:remove"); err != nil {
		t.Fatalf("清除受管缓存键失败: %v", err)
	}
	requireCacheKeyState(t, client, "sys_dict:remove", false)
	if err := svc.ClearKey(ctx, "sys_dict:remove"); err != nil {
		t.Fatalf("重复清除缓存键应幂等成功: %v", err)
	}

	for _, invalid := range []string{
		"",
		"sys_dict:",
		"sys_config:",
		"sys_dict",
		"login_tokens:session",
		"captcha_codes:captcha-id",
		"pwd_err_cnt:admin",
		"external:key",
		" sys_dict:keep",
	} {
		if err := svc.ClearKey(ctx, invalid); !errors.Is(err, ErrCacheKeyInvalid) {
			t.Errorf("非法 cacheKey %q 应返回 ErrCacheKeyInvalid，实际: %v", invalid, err)
		}
	}

	for _, key := range []string{
		"sys_dict:keep",
		"sys_config:keep",
		"login_tokens:session",
		"captcha_codes:captcha-id",
		"pwd_err_cnt:admin",
		"external:key",
	} {
		requireCacheKeyState(t, client, key, true)
	}
}

func TestCacheService_ClearName(t *testing.T) {
	ctx := context.Background()
	_, client := newCacheTestRedis(t)
	svc := NewCacheService(client)

	for i := 0; i < 205; i++ {
		key := "sys_dict:item:" + strconv.Itoa(i)
		if err := client.Set(ctx, key, "dict", 0).Err(); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 130; i++ {
		key := "sys_config:item:" + strconv.Itoa(i)
		if err := client.Set(ctx, key, "config", 0).Err(); err != nil {
			t.Fatal(err)
		}
	}
	for _, key := range []string{
		"sys_dict:",
		"sys_config:",
		"sys_dict_extra:keep",
		"sys_config_extra:keep",
		"login_tokens:session",
		"captcha_codes:captcha-id",
		"pwd_err_cnt:admin",
		"external:key",
	} {
		if err := client.Set(ctx, key, "keep", 0).Err(); err != nil {
			t.Fatal(err)
		}
	}

	if err := svc.ClearName(ctx, dictCachePrefix); err != nil {
		t.Fatalf("按名称清除字典缓存失败: %v", err)
	}
	if err := svc.ClearName(ctx, dictCachePrefix); err != nil {
		t.Fatalf("重复按名称清除字典缓存应幂等成功: %v", err)
	}
	for i := 0; i < 205; i++ {
		requireCacheKeyState(t, client, "sys_dict:item:"+strconv.Itoa(i), false)
	}
	for i := 0; i < 130; i++ {
		requireCacheKeyState(t, client, "sys_config:item:"+strconv.Itoa(i), true)
	}
	for _, key := range []string{
		"sys_dict:",
		"sys_config:",
		"sys_dict_extra:keep",
		"sys_config_extra:keep",
		"login_tokens:session",
		"captcha_codes:captcha-id",
		"pwd_err_cnt:admin",
		"external:key",
	} {
		requireCacheKeyState(t, client, key, true)
	}

	if err := svc.ClearName(ctx, configCachePrefix); err != nil {
		t.Fatalf("按名称清除配置缓存失败: %v", err)
	}
	for i := 0; i < 130; i++ {
		requireCacheKeyState(t, client, "sys_config:item:"+strconv.Itoa(i), false)
	}
	requireCacheKeyState(t, client, "login_tokens:session", true)
	requireCacheKeyState(t, client, "sys_config:", true)

	for _, invalid := range []string{"", "sys_dict", "login_tokens:", "sys_dict:custom"} {
		if err := svc.ClearName(ctx, invalid); !errors.Is(err, ErrCacheNameInvalid) {
			t.Errorf("非法 cacheName %q 应返回 ErrCacheNameInvalid，实际: %v", invalid, err)
		}
	}
}

func TestCacheService_ClearAll(t *testing.T) {
	ctx := context.Background()
	_, client := newCacheTestRedis(t)
	svc := NewCacheService(client)

	managedKeys := []string{"sys_dict:a", "sys_dict:b", "sys_config:a", "sys_config:b"}
	protectedKeys := []string{
		"sys_dict:",
		"sys_config:",
		"sys_dict_extra:x",
		"sys_config_extra:x",
		"login_tokens:session",
		"captcha_codes:captcha-id",
		"pwd_err_cnt:admin",
		"external:key",
	}
	for _, key := range append(managedKeys, protectedKeys...) {
		if err := client.Set(ctx, key, "value", 0).Err(); err != nil {
			t.Fatalf("写入测试键 %q 失败: %v", key, err)
		}
	}

	if err := svc.ClearAll(ctx); err != nil {
		t.Fatalf("清除全部受管缓存失败: %v", err)
	}
	if err := svc.ClearAll(ctx); err != nil {
		t.Fatalf("重复清除全部受管缓存应幂等成功: %v", err)
	}
	for _, key := range managedKeys {
		requireCacheKeyState(t, client, key, false)
	}
	for _, key := range protectedKeys {
		requireCacheKeyState(t, client, key, true)
	}
}

func TestCacheService_Errors(t *testing.T) {
	ctx := context.Background()
	svc := NewCacheService(nil)
	if len(svc.Names()) != 2 {
		t.Fatal("缓存客户端未初始化时仍应返回固定缓存名称")
	}
	if _, err := svc.Keys(ctx, dictCachePrefix); !errors.Is(err, ErrCacheUnavailable) {
		t.Fatalf("Keys 应返回 ErrCacheUnavailable，实际: %v", err)
	}
	if _, err := svc.Value(ctx, dictCachePrefix, "sys_dict:a"); !errors.Is(err, ErrCacheUnavailable) {
		t.Fatalf("Value 应返回 ErrCacheUnavailable，实际: %v", err)
	}
	if err := svc.ClearKey(ctx, "sys_dict:a"); !errors.Is(err, ErrCacheUnavailable) {
		t.Fatalf("ClearKey 应返回 ErrCacheUnavailable，实际: %v", err)
	}
	if err := svc.ClearName(ctx, dictCachePrefix); !errors.Is(err, ErrCacheUnavailable) {
		t.Fatalf("ClearName 应返回 ErrCacheUnavailable，实际: %v", err)
	}
	if err := svc.ClearAll(ctx); !errors.Is(err, ErrCacheUnavailable) {
		t.Fatalf("ClearAll 应返回 ErrCacheUnavailable，实际: %v", err)
	}

	_, client := newCacheTestRedis(t)
	if err := client.Close(); err != nil {
		t.Fatalf("关闭测试客户端失败: %v", err)
	}
	svc = NewCacheService(client)
	if _, err := svc.Keys(ctx, dictCachePrefix); err == nil {
		t.Fatal("Redis 客户端关闭后 Keys 应返回错误")
	}
	if _, err := svc.Value(ctx, dictCachePrefix, "sys_dict:a"); err == nil {
		t.Fatal("Redis 客户端关闭后 Value 应返回错误")
	}
	if err := svc.ClearKey(ctx, "sys_dict:a"); err == nil {
		t.Fatal("Redis 客户端关闭后 ClearKey 应返回错误")
	}
	if err := svc.ClearName(ctx, dictCachePrefix); err == nil {
		t.Fatal("Redis 客户端关闭后 ClearName 应返回错误")
	}
	if err := svc.ClearAll(ctx); err == nil {
		t.Fatal("Redis 客户端关闭后 ClearAll 应返回错误")
	}
}
