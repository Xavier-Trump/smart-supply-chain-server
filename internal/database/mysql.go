// database 包负责数据库连接初始化与管理
package database

import (
	"fmt"
	"log"
	"time"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB 全局数据库实例，由 Init() 初始化
var DB *gorm.DB

// Init 根据配置连接 MariaDB/MySQL，并设置连接池参数
func Init(cfg config.DatabaseConfig) error {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=true&loc=Local",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.DBName,
		cfg.Charset,
	)

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		// 记录 SQL 模板，避免把用户密码哈希和系统参数值写入日志
		Logger: logger.New(log.Default(), logger.Config{
			LogLevel:             logger.Info,
			ParameterizedQueries: true,
			SlowThreshold:        200 * time.Millisecond,
		}),
	})
	if err != nil {
		return fmt.Errorf("连接数据库失败: %w", err)
	}

	sqlDB, err := DB.DB()
	if err != nil {
		return fmt.Errorf("获取底层 sql.DB 失败: %w", err)
	}
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Second)

	log.Println("数据库连接成功")
	return nil
}
