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
		scripts := []string{
			"day4_dev_seed.sql", "day12_form_menu.sql", "day13_dept_menu.sql", "day13_post_menu.sql",
			"day13_dict_menu.sql", "day13_dict_seed.sql", "day13_system_menu.sql", "day14_flow_menu.sql",
			"day14_catalog_menu.sql", "day18_excel_menu.sql", "day19_monitor_menu.sql", "day20_gen_menu.sql",
			"user_reset_pwd_menu.sql",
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
