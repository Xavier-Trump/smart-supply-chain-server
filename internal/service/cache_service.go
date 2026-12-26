package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

const cacheScanCount = 100

var (
	// ErrCacheNameInvalid 缓存名称不在受管前缀范围内
	ErrCacheNameInvalid = errors.New("cacheName 参数格式错误")

	// ErrCacheKeyInvalid 缓存键不属于指定的受管前缀
	ErrCacheKeyInvalid = errors.New("cacheKey 参数格式错误")

	// ErrCacheUnavailable 缓存客户端未初始化
	ErrCacheUnavailable = errors.New("缓存服务不可用")
)

// CacheName 可管理的缓存名称及说明
type CacheName struct {
	CacheName string `json:"cacheName"`
	Remark    string `json:"remark"`
}

// CacheValue 指定缓存键及其字符串值
type CacheValue struct {
	CacheName  string `json:"cacheName"`
	CacheKey   string `json:"cacheKey"`
	CacheValue string `json:"cacheValue"`
}

// managedCacheNames 监控端只允许查看和清理业务字典、配置信息缓存
var managedCacheNames = [...]CacheName{
	{CacheName: dictCachePrefix, Remark: "数据字典"},
	{CacheName: configCachePrefix, Remark: "配置信息"},
}

// CacheService Redis 缓存监控服务
type CacheService struct {
	client *goredis.Client
}

// NewCacheService 创建 Redis 缓存监控服务
func NewCacheService(client *goredis.Client) *CacheService {
	return &CacheService{client: client}
}

// Names 返回受管缓存名称，调用方修改返回切片不会影响服务内部配置
func (s *CacheService) Names() []CacheName {
	names := make([]CacheName, len(managedCacheNames))
	copy(names, managedCacheNames[:])
	return names
}

// Keys 使用 SCAN 分批获取指定受管缓存下的完整键名，去重并排序
func (s *CacheService) Keys(ctx context.Context, cacheName string) ([]string, error) {
	if !isManagedCacheName(cacheName) {
		return nil, ErrCacheNameInvalid
	}
	if s.client == nil {
		return nil, ErrCacheUnavailable
	}

	unique := make(map[string]struct{})
	iter := s.client.Scan(ctx, 0, cacheName+"*", cacheScanCount).Iterator()
	for iter.Next(ctx) {
		key := iter.Val()
		if isManagedKeyForPrefix(cacheName, key) {
			unique[key] = struct{}{}
		}
	}
	if err := iter.Err(); err != nil {
		return nil, fmt.Errorf("扫描缓存键失败: %w", err)
	}
	keys := make([]string, 0, len(unique))
	for key := range unique {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys, nil
}

// Value 读取指定受管键的字符串值，键不存在时返回空字符串
func (s *CacheService) Value(ctx context.Context, cacheName, cacheKey string) (*CacheValue, error) {
	if err := validateManagedPair(cacheName, cacheKey); err != nil {
		return nil, err
	}
	if s.client == nil {
		return nil, ErrCacheUnavailable
	}

	value, err := s.client.Get(ctx, cacheKey).Result()
	if err != nil && !errors.Is(err, goredis.Nil) {
		return nil, fmt.Errorf("读取缓存值失败: %w", err)
	}
	return &CacheValue{
		CacheName:  cacheName,
		CacheKey:   cacheKey,
		CacheValue: value,
	}, nil
}

// ClearKey 删除单个受管缓存键，键不存在时仍视为成功
func (s *CacheService) ClearKey(ctx context.Context, cacheKey string) error {
	if !isManagedKey(cacheKey) {
		return ErrCacheKeyInvalid
	}
	if s.client == nil {
		return ErrCacheUnavailable
	}
	if err := s.client.Del(ctx, cacheKey).Err(); err != nil {
		return fmt.Errorf("删除缓存键失败: %w", err)
	}
	return nil
}

// ClearName 先完成扫描，再分批删除，避免并发写入时反复追删新键
func (s *CacheService) ClearName(ctx context.Context, cacheName string) error {
	keys, err := s.Keys(ctx, cacheName)
	if err != nil {
		return err
	}
	for batch := range slices.Chunk(keys, cacheScanCount) {
		if err := s.client.Del(ctx, batch...).Err(); err != nil {
			return fmt.Errorf("批量删除缓存键失败: %w", err)
		}
	}
	return nil
}

// ClearAll 依次清理全部业务缓存，保留会话、验证码等其他键
func (s *CacheService) ClearAll(ctx context.Context) error {
	for _, cache := range managedCacheNames {
		if err := s.ClearName(ctx, cache.CacheName); err != nil {
			return err
		}
	}
	return nil
}

// replace 在同一事务内清除旧键并回填最新值，将刷新失败传递给任务日志
func (s *CacheService) replace(prefix string, values map[string]string) error {
	ctx := context.Background()
	keys, err := s.Keys(ctx, prefix)
	if err != nil {
		return err
	}
	_, err = s.client.TxPipelined(ctx, func(pipe goredis.Pipeliner) error {
		for batch := range slices.Chunk(keys, cacheScanCount) {
			pipe.Del(ctx, batch...)
		}
		for key, value := range values {
			pipe.Set(ctx, prefix+key, value, time.Hour)
		}
		return nil
	})
	return err
}

// isManagedCacheName 缓存名称必须与固定前缀完全一致，不接受路径式多级前缀
func isManagedCacheName(cacheName string) bool {
	for _, cache := range managedCacheNames {
		if cache.CacheName == cacheName {
			return true
		}
	}
	return false
}

// isManagedKeyForPrefix 完整键必须归属指定前缀，且前缀后还有实际键内容
func isManagedKeyForPrefix(cacheName, cacheKey string) bool {
	return strings.HasPrefix(cacheKey, cacheName) && len(cacheKey) > len(cacheName)
}

// isManagedKey 判断完整键是否属于任一受管前缀
func isManagedKey(cacheKey string) bool {
	for _, cache := range managedCacheNames {
		if isManagedKeyForPrefix(cache.CacheName, cacheKey) {
			return true
		}
	}
	return false
}

// validateManagedPair 防止缓存名称与键伪造为不同前缀的组合
func validateManagedPair(cacheName, cacheKey string) error {
	if !isManagedCacheName(cacheName) {
		return ErrCacheNameInvalid
	}
	if !isManagedKeyForPrefix(cacheName, cacheKey) {
		return ErrCacheKeyInvalid
	}
	return nil
}
