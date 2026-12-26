// Day 13.3 字典类型和字典数据并发写入的事务与缓存边界测试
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

// newDictTestService 使用 sqlmock 检查事务顺序，用内存 Redis 验证实际缓存读写
func newDictTestService(t *testing.T) (*DictService, sqlmock.Sqlmock) {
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
	return NewDictService(repository.NewDictTypeRepo(orm), repository.NewDictDataRepo(orm), client), mock
}

// 类型改名或删除后，旧页面提交新增、编辑都应回滚
func TestDictDataMissingType(t *testing.T) {
	for _, action := range []string{"新增", "编辑"} {
		t.Run(action, func(t *testing.T) {
			svc, mock := newDictTestService(t)
			c, _ := newUserTestContext(&model.LoginUser{UserName: "tester"})
			mock.ExpectBegin()
			mock.ExpectQuery("SELECT .* FROM .sys_dict_type. WHERE dict_type = .* FOR UPDATE").
				WithArgs("missing", 1).WillReturnError(gorm.ErrRecordNotFound)
			mock.ExpectRollback()

			var err error
			if action == "新增" {
				err = svc.CreateDictData(c, &model.CreateDictDataBody{DictType: "missing", DictLabel: "标签", DictValue: "1"})
			} else {
				err = svc.UpdateDictData(c, &model.UpdateDictDataBody{DictCode: 1, DictType: "missing", DictLabel: "标签", DictValue: "1"})
			}
			if !errors.Is(err, ErrDictTypeNotFound) {
				t.Fatalf("应拒绝已失效的类型，实际返回 %v", err)
			}
		})
	}
}

// 跨类型移动时保留可选字段，提交后清理旧缓存并回填目标类型
func TestDictDataMove(t *testing.T) {
	svc, mock := newDictTestService(t)
	c, _ := newUserTestContext(&model.LoginUser{UserName: "tester"})
	svc.setTypeCache("old", []model.SysDictData{{DictCode: 7, DictType: "old"}})
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT .* FROM .sys_dict_type. WHERE dict_type = .* FOR UPDATE").WithArgs("new", 1).
		WillReturnRows(sqlmock.NewRows([]string{"dict_id", "dict_type"}).AddRow(2, "new"))
	mock.ExpectQuery("SELECT .* FROM .sys_dict_data. WHERE dict_code = .* FOR UPDATE").WithArgs(7, 1).
		WillReturnRows(sqlmock.NewRows([]string{"dict_code", "dict_type", "status", "is_default", "css_class", "list_class", "remark"}).
			AddRow(7, "old", "0", "Y", "red", "danger", "保留"))
	mock.ExpectExec("UPDATE .sys_dict_data. SET .* WHERE dict_code = ").
		WithArgs(0, "标签", "1", "new", "", "danger", "Y", "0", "tester", sqlmock.AnyArg(), "保留", 7).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	mock.ExpectQuery("SELECT .* FROM .sys_dict_data. WHERE dict_type = .* ORDER BY dict_sort ASC, dict_code ASC").
		WithArgs("new", "0").WillReturnRows(sqlmock.NewRows([]string{"dict_code", "dict_type"}).AddRow(7, "new"))
	mock.ExpectQuery("SELECT .* FROM .sys_dict_data.").WithArgs("old", "0").WillReturnRows(sqlmock.NewRows([]string{"dict_code"}))

	empty := ""
	err := svc.UpdateDictData(c, &model.UpdateDictDataBody{
		DictCode: 7, DictType: "new", DictLabel: "标签", DictValue: "1", CssClass: &empty,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := svc.getTypeCache("old"); ok {
		t.Fatal("旧类型已无数据，应清除缓存")
	}
	if list, ok := svc.getTypeCache("new"); !ok || len(list) != 1 || list[0].DictCode != 7 {
		t.Fatal("目标类型未回填已移动的数据")
	}
}

// 同一批次中的任一类型包含数据，整批回滚且保留缓存
func TestDictDeleteTypesHasData(t *testing.T) {
	svc, mock := newDictTestService(t)
	svc.setTypeCache("second", []model.SysDictData{{DictCode: 7, DictType: "second"}})
	mock.ExpectBegin()
	for i, name := range []string{"first", "second"} {
		mock.ExpectQuery("SELECT .* FROM .sys_dict_type. WHERE dict_id = .* FOR UPDATE").WithArgs(i+1, 1).
			WillReturnRows(sqlmock.NewRows([]string{"dict_id", "dict_type"}).AddRow(i+1, name))
	}
	mock.ExpectQuery("SELECT count.* FROM .sys_dict_data.").WithArgs("first").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery("SELECT count.* FROM .sys_dict_data.").WithArgs("second").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectRollback()
	if err := svc.DeleteDictTypes([]int64{2, 1}); !errors.Is(err, ErrDictTypeHasData) {
		t.Fatalf("应禁止删除已有数据的字典类型，实际返回 %v", err)
	}
	if _, ok := svc.getTypeCache("second"); !ok {
		t.Fatal("事务回滚后缓存应保留")
	}
}

// 改名事务提交后即使刷新失败，也不能返回已失效的字典项
func TestDictRenameRefreshFailure(t *testing.T) {
	svc, mock := newDictTestService(t)
	c, _ := newUserTestContext(&model.LoginUser{UserName: "tester"})
	for _, name := range []string{"old", "new"} {
		svc.setTypeCache(name, []model.SysDictData{{DictType: name}})
	}
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT .* FROM .sys_dict_type. WHERE dict_id = .* FOR UPDATE").WithArgs(1, 1).
		WillReturnRows(sqlmock.NewRows([]string{"dict_id", "dict_type", "status"}).AddRow(1, "old", "1"))
	mock.ExpectQuery("SELECT .* FROM .sys_dict_type. WHERE dict_type = ").WithArgs("new", 1).WillReturnError(gorm.ErrRecordNotFound)
	mock.ExpectExec("UPDATE .sys_dict_data. SET .* WHERE dict_type = ").
		WithArgs("new", sqlmock.AnyArg(), "old").WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectExec("UPDATE .sys_dict_type. SET .* WHERE dict_id = ").
		WithArgs("类型", "new", "1", "tester", sqlmock.AnyArg(), nil, 1).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	mock.ExpectQuery("SELECT .* FROM .sys_dict_data.").WithArgs("new", "0").WillReturnError(errors.New("回源失败"))
	if err := svc.UpdateDictType(c, &model.UpdateDictTypeBody{DictID: 1, DictType: "new", DictName: "类型"}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"old", "new"} {
		if _, ok := svc.getTypeCache(name); ok {
			t.Errorf("类型 %s 仍返回过期缓存", name)
		}
	}
}
