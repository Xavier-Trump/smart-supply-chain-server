package config

import (
	"fmt"
	"os"

	"github.com/spf13/viper"
)

// Cfg 全局配置实例，由 Load() 初始化
var Cfg *Config

// Config 应用的所有配置项
type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Redis    RedisConfig    `mapstructure:"redis"`
	Captcha  CaptchaConfig  `mapstructure:"captcha"`
	Token    TokenConfig    `mapstructure:"token"`
	User     UserConfig     `mapstructure:"user"`
}

// TokenConfig JWT Token 配置
type TokenConfig struct {
	Header     string `mapstructure:"header"`      // HTTP Header 名
	Secret     string `mapstructure:"secret"`      // JWT 签名密钥
	ExpireTime int    `mapstructure:"expire-time"` // 过期时间（分钟）
}

// CaptchaConfig 验证码配置
type CaptchaConfig struct {
	Type    string `mapstructure:"type"`    // 验证码类型：math（算术）或 char（字符）
	Enabled bool   `mapstructure:"enabled"` // 是否启用验证码
}

// ServerConfig HTTP 服务相关配置
type ServerConfig struct {
	Port int    `mapstructure:"port"` // 监听端口
	Mode string `mapstructure:"mode"` // 运行模式：debug / release / test
}

// DatabaseConfig MariaDB 数据库连接配置
type DatabaseConfig struct {
	Host            string `mapstructure:"host"`
	Port            int    `mapstructure:"port"`
	User            string `mapstructure:"user"`
	Password        string `mapstructure:"password"`
	DBName          string `mapstructure:"dbname"`
	Charset         string `mapstructure:"charset"`
	MaxIdleConns    int    `mapstructure:"max-idle-conns"`    // 最大空闲连接数
	MaxOpenConns    int    `mapstructure:"max-open-conns"`    // 最大打开连接数
	ConnMaxLifetime int    `mapstructure:"conn-max-lifetime"` // 连接最大存活时间（秒）
}

// UserConfig 用户相关配置
type UserConfig struct {
	Password UserPasswordConfig `mapstructure:"password"`
}

// UserPasswordConfig 密码策略配置
type UserPasswordConfig struct {
	MaxRetryCount int `mapstructure:"max-retry-count"` // 最大重试次数
	LockTime      int `mapstructure:"lock-time"`       // 锁定时间（分钟）
}

// RedisConfig Redis 连接配置
type RedisConfig struct {
	Host         string `mapstructure:"host"`
	Port         int    `mapstructure:"port"`
	Password     string `mapstructure:"password"`
	DB           int    `mapstructure:"db"`             // Redis 数据库编号
	PoolSize     int    `mapstructure:"pool-size"`      // 连接池大小
	MinIdleConns int    `mapstructure:"min-idle-conns"` // 最小空闲连接数
}

// Load 从指定路径读取 YAML 配置文件，解析后存入全局变量 Cfg
func Load(path string) error {
	v := viper.New()
	v.SetConfigFile(path)
	if err := v.ReadInConfig(); err != nil {
		return fmt.Errorf("读取配置文件失败: %w", err)
	}
	// 容器环境覆盖连接参数，本地开发仍可直接使用 config.yaml。
	for key, name := range map[string]string{
		"database.host": "SSC_DB_HOST", "database.port": "SSC_DB_PORT",
		"database.user": "SSC_DB_USER", "database.password": "SSC_DB_PASSWORD",
		"redis.host": "SSC_REDIS_HOST", "redis.password": "SSC_REDIS_PASSWORD",
		"token.secret": "SSC_TOKEN_SECRET",
	} {
		if err := v.BindEnv(key, name); err != nil {
			return err
		}
	}
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return fmt.Errorf("解析配置文件失败: %w", err)
	}
	if os.Getenv("SSC_INIT") == "true" {
		if len(os.Getenv("SSC_TOKEN_SECRET")) < 32 || os.Getenv("SSC_DB_PASSWORD") == "" || os.Getenv("SSC_REDIS_PASSWORD") == "" {
			return fmt.Errorf("容器初始化需要数据库和 Redis 密码，以及至少 32 字节的 SSC_TOKEN_SECRET")
		}
		cfg.Server.Mode = "release"
	}
	Cfg = &cfg
	return nil
}
