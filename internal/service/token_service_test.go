package service

import (
	"context"
	"testing"
	"time"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/config"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/alicebob/miniredis/v2"
	goredis "github.com/redis/go-redis/v9"
)

// newTokenTestClient 是一个便捷构造器，为 token 测试创建 miniredis-backed client
func newTokenTestClient(t *testing.T) (*goredis.Client, func()) {
	t.Helper()
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("start miniredis: %v", err)
	}
	client := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
	cleanup := func() {
		client.Close()
		mr.Close()
	}
	return client, cleanup
}

// setupTokenConfig 初始化 token 测试所需的全局配置
func setupTokenConfig() {
	config.Cfg = &config.Config{
		Token: config.TokenConfig{
			Secret:     "test-jwt-secret",
			ExpireTime: 30,
		},
	}
}

func TestCreateToken_StoresSessionInRedis(t *testing.T) {
	setupTokenConfig()

	client, cleanup := newTokenTestClient(t)
	defer cleanup()

	svc := NewTokenService(client)
	lu := &model.LoginUser{
		UserID:   42,
		UserName: "tester",
		NickName: "TestUser",
	}

	jwtStr, err := svc.CreateToken(lu)
	if err != nil {
		t.Fatalf("CreateToken: %v", err)
	}
	if jwtStr == "" {
		t.Fatal("expected non-empty JWT string")
	}
	if lu.Token == "" {
		t.Fatal("LoginUser.Token (UUID) should be set after CreateToken")
	}
	if lu.LoginTime == 0 {
		t.Fatal("LoginUser.LoginTime should be set")
	}
	if lu.ExpireTime == 0 {
		t.Fatal("LoginUser.ExpireTime should be set")
	}

	// 验证 Redis 中的 key 存在
	redisKey := "login_tokens:" + lu.Token
	exists, _ := client.Exists(context.Background(), redisKey).Result()
	if exists != 1 {
		t.Fatalf("redis key %s should exist", redisKey)
	}
}

func TestCreateToken_JWTIsParseable(t *testing.T) {
	setupTokenConfig()

	client, cleanup := newTokenTestClient(t)
	defer cleanup()

	svc := NewTokenService(client)
	lu := &model.LoginUser{
		UserID:   10,
		UserName: "parsetest",
		NickName: "Parse",
		Roles:    []string{"admin"},
	}

	jwtStr, err := svc.CreateToken(lu)
	if err != nil {
		t.Fatalf("CreateToken: %v", err)
	}

	// 用 ParseToken 解码
	claims, err := svc.ParseToken(jwtStr)
	if err != nil {
		t.Fatalf("ParseToken: %v", err)
	}
	if claims.LoginUserKey == "" {
		t.Fatal("LoginUserKey should not be empty")
	}
	if claims.Subject != "parsetest" {
		t.Errorf("expected subject 'parsetest', got %q", claims.Subject)
	}
}

func TestGetLoginUser_ReturnsSession(t *testing.T) {
	setupTokenConfig()

	client, cleanup := newTokenTestClient(t)
	defer cleanup()

	svc := NewTokenService(client)
	lu := &model.LoginUser{
		UserID:   55,
		UserName: "getter",
		NickName: "Getter",
		IPAddr:   "10.10.10.10",
	}

	jwtStr, err := svc.CreateToken(lu)
	if err != nil {
		t.Fatalf("CreateToken: %v", err)
	}
	claims, err := svc.ParseToken(jwtStr)
	if err != nil {
		t.Fatalf("ParseToken: %v", err)
	}

	retrieved, err := svc.GetLoginUser(claims.LoginUserKey)
	if err != nil {
		t.Fatalf("GetLoginUser: %v", err)
	}
	if retrieved.UserID != 55 {
		t.Errorf("expected UserID 55, got %d", retrieved.UserID)
	}
	if retrieved.UserName != "getter" {
		t.Errorf("expected UserName 'getter', got %q", retrieved.UserName)
	}
	if retrieved.IPAddr != "10.10.10.10" {
		t.Errorf("expected IPAddr '10.10.10.10', got %q", retrieved.IPAddr)
	}
}

func TestGetLoginUser_ExpiredSession(t *testing.T) {
	setupTokenConfig()

	client, cleanup := newTokenTestClient(t)
	defer cleanup()

	svc := NewTokenService(client)
	lu := &model.LoginUser{
		UserID:   1,
		UserName: "expired",
		NickName: "Gone",
	}

	jwtStr, err := svc.CreateToken(lu)
	if err != nil {
		t.Fatalf("CreateToken: %v", err)
	}
	claims, err := svc.ParseToken(jwtStr)
	if err != nil {
		t.Fatalf("ParseToken: %v", err)
	}

	// 手动删除 Redis 中的 key 模拟过期
	redisKey := "login_tokens:" + claims.LoginUserKey
	client.Del(context.Background(), redisKey)

	_, err = svc.GetLoginUser(claims.LoginUserKey)
	if err == nil {
		t.Fatal("expected error for expired session")
	}
}

func TestGetLoginUser_UnknownKey(t *testing.T) {
	setupTokenConfig()

	client, cleanup := newTokenTestClient(t)
	defer cleanup()

	svc := NewTokenService(client)
	_, err := svc.GetLoginUser("non-existent-uuid")
	if err == nil {
		t.Fatal("expected error for unknown key")
	}
}

func TestRefreshToken_WhenTtlBelowThreshold(t *testing.T) {
	setupTokenConfig()
	// 使用较短的过期时间方便快速验证
	config.Cfg.Token.ExpireTime = 2 // 2 分钟

	client, cleanup := newTokenTestClient(t)
	defer cleanup()

	svc := NewTokenService(client)
	lu := &model.LoginUser{
		UserID:   30,
		UserName: "refresher",
		NickName: "Refresh",
	}

	_, err := svc.CreateToken(lu)
	if err != nil {
		t.Fatalf("CreateToken: %v", err)
	}
	redisKey := "login_tokens:" + lu.Token

	// 直接通过 client.Expire 将 key 设为一个短 TTL
	client.Expire(context.Background(), redisKey, 5*time.Second)

	svc.RefreshToken(lu.Token)

	// TTL 应该被刷新到 ExpireTime 分钟
	ttlAfter, err := client.TTL(context.Background(), redisKey).Result()
	if err != nil {
		t.Fatalf("TTL after refresh: %v", err)
	}
	if ttlAfter <= 5*time.Second {
		t.Errorf("expected TTL to be refreshed, got %v", ttlAfter)
	}
	t.Logf("TTL after refresh: %v", ttlAfter)
}

func TestRefreshToken_WhenTtlAboveThreshold(t *testing.T) {
	setupTokenConfig()
	config.Cfg.Token.ExpireTime = 30 // 30 分钟

	client, cleanup := newTokenTestClient(t)
	defer cleanup()

	svc := NewTokenService(client)
	lu := &model.LoginUser{
		UserID:   30,
		UserName: "longlived",
		NickName: "Long",
	}

	_, err := svc.CreateToken(lu)
	if err != nil {
		t.Fatalf("CreateToken: %v", err)
	}
	redisKey := "login_tokens:" + lu.Token

	origTTL := client.TTL(context.Background(), redisKey).Val()

	// TTL 应该远大于阈值（30 分钟 > 20 分钟阈值）
	svc.RefreshToken(lu.Token)

	ttlAfter := client.TTL(context.Background(), redisKey).Val()
	// 由于 TTL 高于阈值，不应被刷新；差值应很小（仅耗时差）
	diff := origTTL - ttlAfter
	if diff < 0 {
		diff = -diff
	}
	if diff > 5*time.Second {
		t.Errorf("TTL changed significantly despite being above threshold: orig=%v, after=%v, diff=%v", origTTL, ttlAfter, diff)
	}
}

func TestRefreshToken_UnknownKey(t *testing.T) {
	setupTokenConfig()

	client, cleanup := newTokenTestClient(t)
	defer cleanup()

	svc := NewTokenService(client)
	// 不应 panic，静默返回
	svc.RefreshToken("non-existent-key")
}

func TestParseToken_InvalidSignature(t *testing.T) {
	setupTokenConfig()

	client, cleanup := newTokenTestClient(t)
	defer cleanup()

	svc := NewTokenService(client)
	// 用一个不同 secret 签的 token
	originalSecret := config.Cfg.Token.Secret
	config.Cfg.Token.Secret = "wrong-secret"
	lu := &model.LoginUser{UserID: 1, UserName: "x", NickName: "X"}
	jwtStr, _ := svc.CreateToken(lu)
	config.Cfg.Token.Secret = originalSecret

	_, err := svc.ParseToken(jwtStr)
	if err == nil {
		t.Fatal("expected error for invalid signature")
	}
}

func TestParseToken_EmptyString(t *testing.T) {
	setupTokenConfig()

	client, cleanup := newTokenTestClient(t)
	defer cleanup()

	svc := NewTokenService(client)
	_, err := svc.ParseToken("")
	if err == nil {
		t.Fatal("expected error for empty token")
	}
}
