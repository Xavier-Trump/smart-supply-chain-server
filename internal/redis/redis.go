// redis 包负责 Redis 连接初始化与管理
package redis

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/config"
	goredis "github.com/redis/go-redis/v9"
)

// Client Redis 全局客户端，由 Init() 初始化
var Client *goredis.Client

// Init 根据配置连接 Redis，并进行连通性检测
func Init(cfg config.RedisConfig) error {
	Client = goredis.NewClient(&goredis.Options{
		Addr:         fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     cfg.PoolSize,
		MinIdleConns: cfg.MinIdleConns,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := Client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("Redis 连接失败: %w", err)
	}
	log.Println("Redis 连接成功")
	return nil
}
