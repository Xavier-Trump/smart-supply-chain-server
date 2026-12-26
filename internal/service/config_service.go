package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/gin-gonic/gin"
	goredis "github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

var (
	ErrConfigNotFound     = errors.New("参数配置不存在")
	ErrConfigKeyDuplicate = errors.New("参数键名已存在")
	ErrConfigBuiltIn      = errors.New("系统内置参数不能删除")
	ErrConfigBlank        = errors.New("参数名称、键名和键值不能为空")
)

const configCachePrefix = "sys_config:"

// ConfigService 参数配置业务服务
type ConfigService struct {
	repo    *repository.ConfigRepo
	client  *goredis.Client
	cacheMu sync.RWMutex // 读缓存和回填期间阻止写操作，避免旧值覆盖新值
}

// NewConfigService 创建参数配置服务
func NewConfigService(repo *repository.ConfigRepo, client *goredis.Client) *ConfigService {
	return &ConfigService{repo: repo, client: client}
}

// ListConfigs 分页查询参数配置
func (s *ConfigService) ListConfigs(page, pageSize int, filter repository.ConfigFilter) (*response.PageResult, error) {
	list, total, err := s.repo.ListWithPage(page, pageSize, filter)
	if err != nil {
		return nil, fmt.Errorf("查询参数列表失败: %w", err)
	}
	return response.Page(total, list), nil
}

// ExportConfigs 导出全部匹配的参数配置
func (s *ConfigService) ExportConfigs(filter repository.ConfigFilter) ([]model.SysConfig, error) {
	return s.repo.ListAll(filter)
}

// GetConfig 根据编号查询参数配置
func (s *ConfigService) GetConfig(id int64) (*model.SysConfig, error) {
	config, err := s.repo.GetByID(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrConfigNotFound
	}
	return config, err
}

// GetConfigByKey 对标原项目 selectConfigByKey，只返回指定键对应的值，缺失时返回空串
func (s *ConfigService) GetConfigByKey(key string) (string, error) {
	s.cacheMu.RLock()
	defer s.cacheMu.RUnlock()
	if s.client != nil {
		value, err := s.client.Get(context.Background(), configCachePrefix+key).Result()
		if err == nil {
			return value, nil
		}
		if !errors.Is(err, goredis.Nil) {
			log.Printf("[ERROR] 读取参数缓存失败: %v", err)
		}
	}
	config, err := s.repo.GetByKey(key)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("按键名查询参数失败: %w", err)
	}
	// 数据库排序规则可能忽略大小写，避免同一配置以不同键名缓存
	if config.ConfigKey != key {
		return "", nil
	}
	s.updateCache(nil, config)
	return config.ConfigValue, nil
}

// applyConfig 校验并填充可编辑字段，键值保留原有首尾空格
func applyConfig(config *model.SysConfig, body *model.CreateConfigBody) error {
	config.ConfigName = strings.TrimSpace(body.ConfigName)
	config.ConfigKey = strings.TrimSpace(body.ConfigKey)
	config.ConfigValue = body.ConfigValue
	if config.ConfigName == "" || config.ConfigKey == "" || strings.TrimSpace(config.ConfigValue) == "" {
		return ErrConfigBlank
	}
	if body.ConfigType != "" {
		config.ConfigType = body.ConfigType
	}
	if body.Remark != nil {
		config.Remark = body.Remark
	}
	return nil
}

// CreateConfig 新增参数，使用唯一索引处理并发写入相同键名的情况
func (s *ConfigService) CreateConfig(c *gin.Context, body *model.CreateConfigBody) error {
	user, err := getLoginUser(c)
	if err != nil {
		return err
	}
	config := model.SysConfig{CreateBy: user.UserName, ConfigType: "N"}
	if err := applyConfig(&config, body); err != nil {
		return err
	}
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()
	if err := s.repo.Insert(&config); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return ErrConfigKeyDuplicate
		}
		return fmt.Errorf("新增参数配置失败: %w", err)
	}
	s.updateCache(nil, &config)
	return nil
}

// UpdateConfig 修改参数，事务提交后再清除旧键并刷新新值
func (s *ConfigService) UpdateConfig(c *gin.Context, body *model.UpdateConfigBody) error {
	user, err := getLoginUser(c)
	if err != nil {
		return err
	}
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()
	var config model.SysConfig
	var staleKeys []string
	err = s.repo.Transaction(func(repo *repository.ConfigRepo) error {
		list, err := repo.LockByIDs([]int64{body.ConfigID})
		if err != nil {
			return err
		}
		if len(list) == 0 {
			return ErrConfigNotFound
		}
		config = list[0]
		if err := applyConfig(&config, &body.CreateConfigBody); err != nil {
			return err
		}
		config.UpdateBy = user.UserName
		if config.ConfigKey != list[0].ConfigKey {
			staleKeys = []string{configCachePrefix + list[0].ConfigKey}
		}
		return repo.Update(&config)
	})
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return ErrConfigKeyDuplicate
	}
	if err != nil {
		return err
	}
	s.updateCache(staleKeys, &config)
	return nil
}

// DeleteConfigs 批量删除前整体校验，内置参数或不存在的编号会阻止整批删除
func (s *ConfigService) DeleteConfigs(ids []int64) error {
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()
	ids = slices.Compact(slices.Sorted(slices.Values(ids)))
	staleKeys := make([]string, 0, len(ids))
	err := s.repo.Transaction(func(repo *repository.ConfigRepo) error {
		list, err := repo.LockByIDs(ids)
		if err != nil {
			return err
		}
		if len(list) == 0 || len(list) != len(ids) {
			return ErrConfigNotFound
		}
		for _, config := range list {
			if config.ConfigType == "Y" {
				return ErrConfigBuiltIn
			}
			staleKeys = append(staleKeys, configCachePrefix+config.ConfigKey)
		}
		return repo.DeleteByIDs(ids)
	})
	if err != nil {
		return err
	}
	s.updateCache(staleKeys, nil)
	return nil
}

// updateCache 在同一个 Redis 事务内删除旧键、回填新值，过期时间用于缓存异常时兜底
func (s *ConfigService) updateCache(staleKeys []string, config *model.SysConfig) {
	if s.client == nil {
		return
	}
	ctx := context.Background()
	_, err := s.client.TxPipelined(ctx, func(pipe goredis.Pipeliner) error {
		if len(staleKeys) > 0 {
			pipe.Del(ctx, staleKeys...)
		}
		if config != nil {
			pipe.Set(ctx, configCachePrefix+config.ConfigKey, config.ConfigValue, time.Hour)
		}
		return nil
	})
	if err != nil {
		log.Printf("[ERROR] 更新参数缓存失败: %v", err)
	}
}

// RefreshConfigCache 先读库，再一次性替换参数缓存，保留其他业务的缓存键
func (s *ConfigService) RefreshConfigCache() error {
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()
	if s.client == nil {
		return errors.New("参数缓存不可用")
	}
	list, err := s.repo.ListAll(repository.ConfigFilter{})
	if err != nil {
		return fmt.Errorf("加载参数配置失败: %w", err)
	}
	ctx := context.Background()
	iter := s.client.Scan(ctx, 0, configCachePrefix+"*", 100).Iterator()
	var keys []string
	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
	}
	if err := iter.Err(); err != nil {
		return err
	}
	_, err = s.client.TxPipelined(ctx, func(pipe goredis.Pipeliner) error {
		if len(keys) > 0 {
			pipe.Del(ctx, keys...)
		}
		for _, config := range list {
			pipe.Set(ctx, configCachePrefix+config.ConfigKey, config.ConfigValue, time.Hour)
		}
		return nil
	})
	return err
}
