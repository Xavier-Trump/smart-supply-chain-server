package service

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// newConfigTestService 用内存 SQL 和 Redis 校验数据库事务及实际缓存内容
func newConfigTestService(t *testing.T) (*ConfigService, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Error(err)
		}
		_ = db.Close()
	})
	orm, err := gorm.Open(mysql.New(mysql.Config{Conn: db, SkipInitializeWithVersion: true}), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	client, cleanup := newTestRedisClient(t)
	t.Cleanup(cleanup)
	return NewConfigService(repository.NewConfigRepo(orm), client), mock
}

// 键名冲突由唯一索引拦截，原缓存值应保留
func TestConfigDuplicateKey(t *testing.T) {
	svc, mock := newConfigTestService(t)
	c, _ := newUserTestContext(&model.LoginUser{UserName: "tester"})
	svc.updateCache(nil, &model.SysConfig{ConfigKey: "app.name", ConfigValue: "原值"})
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO .sys_config.").WillReturnError(gorm.ErrDuplicatedKey)
	mock.ExpectRollback()
	err := svc.CreateConfig(c, &model.CreateConfigBody{ConfigName: "名称", ConfigKey: "app.name", ConfigValue: "新值"})
	if !errors.Is(err, ErrConfigKeyDuplicate) {
		t.Fatalf("应返回键名冲突，实际返回 %v", err)
	}
	if value, err := svc.GetConfigByKey("app.name"); err != nil || value != "原值" {
		t.Fatalf("重复新增影响了原参数: %v", err)
	}
}

// 混合批量删除不能先删除非内置参数再报错
func TestConfigDeleteBuiltIn(t *testing.T) {
	svc, mock := newConfigTestService(t)
	svc.updateCache(nil, &model.SysConfig{ConfigKey: "regular", ConfigValue: "保留"})
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT .* FROM .sys_config. WHERE config_id IN .* FOR UPDATE").WithArgs(1, 2).
		WillReturnRows(sqlmock.NewRows([]string{"config_id", "config_type", "config_key"}).AddRow(1, "N", "regular").AddRow(2, "Y", "builtIn"))
	mock.ExpectRollback()
	if err := svc.DeleteConfigs([]int64{2, 1, 1}); !errors.Is(err, ErrConfigBuiltIn) {
		t.Fatalf("应拒绝删除内置参数，实际返回 %v", err)
	}
	if value, err := svc.GetConfigByKey("regular"); err != nil || value != "保留" {
		t.Fatalf("回滚后原缓存丢失: %v", err)
	}
}

// 仅在改名事务提交后切换新旧缓存键
func TestConfigRenameCache(t *testing.T) {
	for _, commit := range []bool{true, false} {
		name := "提交"
		if !commit {
			name = "回滚"
		}
		t.Run(name, func(t *testing.T) {
			svc, mock := newConfigTestService(t)
			c, _ := newUserTestContext(&model.LoginUser{UserName: "tester"})
			svc.updateCache(nil, &model.SysConfig{ConfigKey: "old", ConfigValue: "原值"})
			mock.ExpectBegin()
			mock.ExpectQuery("SELECT .* FROM .sys_config. WHERE config_id IN .* FOR UPDATE").WithArgs(3).
				WillReturnRows(sqlmock.NewRows([]string{"config_id", "config_key", "config_type"}).AddRow(3, "old", "Y"))
			write := mock.ExpectExec("UPDATE .sys_config. SET .* WHERE .config_id. = ").WithArgs("示例", "new", "新值", "Y", "tester", sqlmock.AnyArg(), nil, 3)
			if commit {
				write.WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectCommit()
			} else {
				write.WillReturnError(gorm.ErrDuplicatedKey)
				mock.ExpectRollback()
			}
			err := svc.UpdateConfig(c, &model.UpdateConfigBody{ConfigID: 3, CreateConfigBody: model.CreateConfigBody{ConfigName: "示例", ConfigKey: "new", ConfigValue: "新值"}})
			kept, removed, value := "new", "old", "新值"
			if commit {
				if err != nil {
					t.Fatal(err)
				}
			} else {
				if !errors.Is(err, ErrConfigKeyDuplicate) {
					t.Fatalf("改名失败应返回键名冲突: %v", err)
				}
				kept, removed, value = "old", "new", "原值"
			}
			if got, err := svc.GetConfigByKey(kept); err != nil || got != value {
				t.Fatalf("保留的缓存键值有误: %v", err)
			}
			if count, err := svc.client.Exists(t.Context(), configCachePrefix+removed).Result(); err != nil || count != 0 {
				t.Fatalf("无效缓存键仍存在: %v", err)
			}
		})
	}
}

// 缓存未命中时只查完整键名，刷新参数不会触及其他缓存
func TestConfigLookupAndRefresh(t *testing.T) {
	svc, mock := newConfigTestService(t)
	ctx := t.Context()
	if err := svc.client.Set(ctx, "sys_dict:keep", "保留", 0).Err(); err != nil {
		t.Fatal(err)
	}
	mock.ExpectQuery("SELECT .* FROM .sys_config. WHERE config_key = ").WithArgs("app.title", 1).
		WillReturnRows(sqlmock.NewRows([]string{"config_key", "config_value"}).AddRow("app.title", "标题"))
	for range 2 {
		if got, err := svc.GetConfigByKey("app.title"); err != nil || got != "标题" {
			t.Fatalf("按键查询失败: %v", err)
		}
	}
	mock.ExpectQuery("SELECT .* FROM .sys_config. ORDER BY config_id ASC").WillReturnRows(sqlmock.NewRows([]string{"config_key", "config_value"}).AddRow("app.enabled", "true"))
	if err := svc.RefreshConfigCache(); err != nil {
		t.Fatal(err)
	}
	if value, err := svc.GetConfigByKey("app.enabled"); err != nil || value != "true" {
		t.Fatalf("刷新后新参数未缓存: %v", err)
	}
	if count, err := svc.client.Exists(ctx, configCachePrefix+"app.title").Result(); err != nil || count != 0 {
		t.Fatalf("刷新后旧参数仍存在: %v", err)
	}
	if value, err := svc.client.Get(ctx, "sys_dict:keep").Result(); err != nil || value != "保留" {
		t.Fatalf("其他缓存受影响: %v", err)
	}
}
