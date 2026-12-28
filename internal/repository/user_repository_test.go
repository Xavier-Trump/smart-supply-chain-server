//go:build integration

// user_repository_test.go — 集成测试，验证 List 查询的 SQL 语句
package repository_test

import (
	"testing"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/config"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/database"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
)

func TestList(t *testing.T) {
	// 加载配置
	if err := config.Load("../../config/config.yaml"); err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}

	// 连接数据库
	if err := database.Init(config.Cfg.Database); err != nil {
		t.Fatalf("连接数据库失败: %v", err)
	}

	// 创建 UserRepo
	repo := repository.NewUserRepo(database.DB)

	// 场景一：无筛选条件，查第1页，每页5条
	t.Log("===== 场景一：无筛选，page=1, pageSize=5 =====")
	users, total, err := repo.List(1, 5, repository.UserFilter{})
	if err != nil {
		t.Fatalf("List 失败: %v", err)
	}
	t.Logf("total=%d, 返回行数=%d", total, len(users))
	for _, u := range users {
		t.Logf("  userId=%d, userName=%s, status=%s", u.UserID, u.UserName, u.Status)
	}

	// 场景二：带筛选条件
	t.Log("===== 场景二：筛选 userName 含 'a', page=1, pageSize=3 =====")
	users2, total2, err := repo.List(1, 3, repository.UserFilter{UserName: "a"})
	if err != nil {
		t.Fatalf("List 失败: %v", err)
	}
	t.Logf("total=%d, 返回行数=%d", total2, len(users2))

	// 场景三：筛选状态
	t.Log("===== 场景三：筛选 status='0', page=1, pageSize=10 =====")
	users3, total3, err := repo.List(1, 10, repository.UserFilter{Status: "0"})
	if err != nil {
		t.Fatalf("List 失败: %v", err)
	}
	t.Logf("total=%d, 返回行数=%d", total3, len(users3))
}
