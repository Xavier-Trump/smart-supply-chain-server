package captcha

import (
	"context"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

// RedisStore 基于 Redis 的验证码存储器，实现 base64Captcha.Store 接口
type RedisStore struct {
	client *goredis.Client
	ttl    time.Duration
}

// NewRedisStore 创建 Redis 验证码存储器
func NewRedisStore(client *goredis.Client) *RedisStore {
	return &RedisStore{
		client: client,
		ttl:    2 * time.Minute,
	}
}

// Set 存储验证码答案到 Redis
func (s *RedisStore) Set(id string, value string) {
	s.client.Set(context.Background(), "captcha_codes:"+id, value, s.ttl)
}

// Get 获取验证码答案，clear 为 true 时同时删除 key
func (s *RedisStore) Get(id string, clear bool) string {
	ctx := context.Background()
	key := "captcha_codes:" + id
	val, err := s.client.Get(ctx, key).Result()
	if err != nil {
		return ""
	}
	if clear {
		s.client.Del(ctx, key)
	}
	return val
}

// Verify 验证答案是否正确，clear 为 true 时验证后删除 key
func (s *RedisStore) Verify(id string, answer string, clear bool) bool {
	val := s.Get(id, clear)
	return val != "" && val == answer
}
