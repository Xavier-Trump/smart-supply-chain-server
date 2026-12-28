package database

import (
	"fmt"
	"os"
	"strings"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// SeedEmpty 仅对空用户表执行首次初始化，重启时保留已有账号、密码及授权。
func SeedEmpty(db *gorm.DB, password string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&model.SysUser{}).Count(&count).Error; err != nil {
			return err
		}
		if count != 0 {
			return nil
		}
		if len(password) < 12 || len(password) > 20 {
			return fmt.Errorf("初始管理员密码 SSC_ADMIN_PASSWORD 需要 12 至 20 字节")
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		// 先写入管理员，开发种子脚本的 WHERE NOT EXISTS 会跳过示例账号。
		admin := model.SysUser{UserID: 1, UserName: "admin", NickName: "管理员", Password: string(hash), CreateBy: "admin"}
		if err := tx.Create(&admin).Error; err != nil {
			return err
		}
		scripts, err := seedScriptNames("sql")
		if err != nil {
			return err
		}
		for _, name := range scripts {
			script, err := os.ReadFile("sql/" + name)
			if err != nil {
				return err
			}
			// 仓库中的初始化语句均以行末分号结束，逐条执行以复用同一事务。
			var statement strings.Builder
			for line := range strings.SplitSeq(string(script), "\n") {
				line = strings.TrimSpace(line)
				if line == "" || strings.HasPrefix(line, "--") {
					continue
				}
				statement.WriteString(line)
				statement.WriteByte('\n')
				if strings.HasSuffix(line, ";") {
					if err := tx.Exec(statement.String()).Error; err != nil {
						return fmt.Errorf("执行 %s: %w", name, err)
					}
					statement.Reset()
				}
			}
			if statement.Len() != 0 {
				return fmt.Errorf("%s 包含未结束的 SQL 语句", name)
			}
		}
		return nil
	})
}

func seedScriptNames(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("读取初始化脚本目录失败: %w", err)
	}
	scripts := make([]string, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".sql") {
			continue
		}
		if len(name) < 5 || name[3] != '_' ||
			name[0] < '0' || name[0] > '9' ||
			name[1] < '0' || name[1] > '9' ||
			name[2] < '0' || name[2] > '9' {
			return nil, fmt.Errorf("初始化脚本 %s 必须以三位数字和下划线开头", name)
		}
		scripts = append(scripts, name)
	}
	if len(scripts) == 0 {
		return nil, fmt.Errorf("初始化脚本目录 %s 中没有 SQL 文件", dir)
	}
	return scripts, nil
}
