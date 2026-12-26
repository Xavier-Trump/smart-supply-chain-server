package repository_test

import (
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// newWfDefinitionRepoMock 构造带 sqlmock 的流程定义仓库
func newWfDefinitionRepoMock(t *testing.T) (*repository.WfDefinitionRepo, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("创建 sqlmock 失败: %v", err)
	}
	t.Cleanup(func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("sqlmock 期望未全部命中: %v", err)
		}
	})
	t.Cleanup(func() {
		_ = db.Close()
	})

	gormDB, err := gorm.Open(mysql.New(mysql.Config{
		Conn:                      db,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{})
	if err != nil {
		t.Fatalf("创建 gorm 连接失败: %v", err)
	}
	return repository.NewWfDefinitionRepo(gormDB), mock
}

// TestWfDefinitionRepoDeleteDeployments_RollsBackWhenInstanceExists 验证存在实例时加锁后整批回滚
func TestWfDefinitionRepoDeleteDeployments_RollsBackWhenInstanceExists(t *testing.T) {
	repo, mock := newWfDefinitionRepoMock(t)
	deploymentIDs := []string{"deploy_1", "deploy_2"}

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT `id` FROM `wf_process_definition` WHERE deployment_id IN (?,?) ORDER BY id FOR UPDATE")).
		WithArgs("deploy_1", "deploy_2").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("def_1").AddRow("def_2"))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `wf_process_instance` WHERE proc_def_id IN (?,?)")).
		WithArgs("def_1", "def_2").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectRollback()

	err := repo.DeleteDeployments(deploymentIDs)
	if !errors.Is(err, repository.ErrDefinitionInUse) {
		t.Fatalf("DeleteDeployments err = %v, want %v", err, repository.ErrDefinitionInUse)
	}
}

// TestWfDefinitionRepoDeleteDeployments_CleansUpUnusedDefinitions 验证无实例时清理关联、定义和部署
func TestWfDefinitionRepoDeleteDeployments_CleansUpUnusedDefinitions(t *testing.T) {
	repo, mock := newWfDefinitionRepoMock(t)
	deploymentIDs := []string{"deploy_1", "deploy_2"}

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT `id` FROM `wf_process_definition` WHERE deployment_id IN (?,?) ORDER BY id FOR UPDATE")).
		WithArgs("deploy_1", "deploy_2").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("def_1").AddRow("def_2"))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `wf_process_instance` WHERE proc_def_id IN (?,?)")).
		WithArgs("def_1", "def_2").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectExec(regexp.QuoteMeta("DELETE FROM `sys_deploy_form` WHERE deploy_id IN (?,?)")).
		WithArgs("def_1", "def_2").
		WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectExec(regexp.QuoteMeta("DELETE FROM `wf_process_definition` WHERE deployment_id IN (?,?)")).
		WithArgs("deploy_1", "deploy_2").
		WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectExec(regexp.QuoteMeta("DELETE FROM `wf_deployment` WHERE id IN (?,?)")).
		WithArgs("deploy_1", "deploy_2").
		WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectCommit()

	if err := repo.DeleteDeployments(deploymentIDs); err != nil {
		t.Fatalf("DeleteDeployments err = %v", err)
	}
}

// TestWfDefinitionRepoDeleteDeployments_RollsBackOnWriteFailure 验证任一写入失败时事务回滚
func TestWfDefinitionRepoDeleteDeployments_RollsBackOnWriteFailure(t *testing.T) {
	tests := []struct {
		name      string
		failStage string
	}{
		{name: "删除表单关联失败", failStage: "deploy_form"},
		{name: "删除流程定义失败", failStage: "definition"},
		{name: "删除部署失败", failStage: "deployment"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, mock := newWfDefinitionRepoMock(t)
			writeErr := errors.New("模拟写入失败")

			mock.ExpectBegin()
			mock.ExpectQuery(regexp.QuoteMeta("SELECT `id` FROM `wf_process_definition` WHERE deployment_id IN (?,?) ORDER BY id FOR UPDATE")).
				WithArgs("deploy_1", "deploy_2").
				WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("def_1").AddRow("def_2"))
			mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `wf_process_instance` WHERE proc_def_id IN (?,?)")).
				WithArgs("def_1", "def_2").
				WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

			switch tt.failStage {
			case "deploy_form":
				mock.ExpectExec(regexp.QuoteMeta("DELETE FROM `sys_deploy_form` WHERE deploy_id IN (?,?)")).
					WithArgs("def_1", "def_2").
					WillReturnError(writeErr)
			case "definition":
				mock.ExpectExec(regexp.QuoteMeta("DELETE FROM `sys_deploy_form` WHERE deploy_id IN (?,?)")).
					WithArgs("def_1", "def_2").
					WillReturnResult(sqlmock.NewResult(0, 2))
				mock.ExpectExec(regexp.QuoteMeta("DELETE FROM `wf_process_definition` WHERE deployment_id IN (?,?)")).
					WithArgs("deploy_1", "deploy_2").
					WillReturnError(writeErr)
			case "deployment":
				mock.ExpectExec(regexp.QuoteMeta("DELETE FROM `sys_deploy_form` WHERE deploy_id IN (?,?)")).
					WithArgs("def_1", "def_2").
					WillReturnResult(sqlmock.NewResult(0, 2))
				mock.ExpectExec(regexp.QuoteMeta("DELETE FROM `wf_process_definition` WHERE deployment_id IN (?,?)")).
					WithArgs("deploy_1", "deploy_2").
					WillReturnResult(sqlmock.NewResult(0, 2))
				mock.ExpectExec(regexp.QuoteMeta("DELETE FROM `wf_deployment` WHERE id IN (?,?)")).
					WithArgs("deploy_1", "deploy_2").
					WillReturnError(writeErr)
			}
			mock.ExpectRollback()

			err := repo.DeleteDeployments([]string{"deploy_1", "deploy_2"})
			if !errors.Is(err, writeErr) {
				t.Fatalf("DeleteDeployments err = %v, want %v", err, writeErr)
			}
		})
	}
}
