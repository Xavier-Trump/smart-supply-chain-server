package repository_test

import (
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// newWfTaskRepoMock 构造带 sqlmock 的任务仓库
func newWfTaskRepoMock(t *testing.T) (*repository.WfTaskRepo, sqlmock.Sqlmock) {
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
	return repository.NewWfTaskRepo(gormDB), mock
}

// TestWfTaskRepoListTodoTasks_UsesExactUserMatch 验证待办可见性按用户ID精确匹配
func TestWfTaskRepoListTodoTasks_UsesExactUserMatch(t *testing.T) {
	repo, mock := newWfTaskRepoMock(t)
	const where = "WHERE wf_task.status = ? AND (FIND_IN_SET(?, wf_task.assignee) > 0 OR (wf_task.assignee = '' AND FIND_IN_SET(?, wf_task.candidates) > 0))"

	mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `wf_task` "+where)).
		WithArgs(model.TaskStatusTodo, "1", "1").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `wf_task` "+where+" ORDER BY wf_task.create_time DESC LIMIT ?")).
		WithArgs(model.TaskStatusTodo, "1", "1", 10).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("task_1"))

	tasks, total, err := repo.ListTodoTasks(1, "", 1, 10)
	if err != nil {
		t.Fatalf("ListTodoTasks err = %v", err)
	}
	if total != 1 || len(tasks) != 1 || tasks[0].ID != "task_1" {
		t.Errorf("ListTodoTasks = total:%d tasks:%+v, want 1 task_1", total, tasks)
	}
}

// TestWfTaskRepoClaimTask_Success 验证满足条件的原子认领
func TestWfTaskRepoClaimTask_Success(t *testing.T) {
	repo, mock := newWfTaskRepoMock(t)
	const update = "UPDATE `wf_task` SET `assignee`=? WHERE id = ? AND status = ? AND assignee = ? AND FIND_IN_SET(?, candidates) > 0"

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(update)).
		WithArgs("101", "task_1", model.TaskStatusTodo, "", "101").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	if err := repo.ClaimTask("task_1", "101"); err != nil {
		t.Fatalf("ClaimTask err = %v", err)
	}
}

// TestWfTaskRepoClaimTask_Conflict 验证并发认领时零行更新返回记录不存在
func TestWfTaskRepoClaimTask_Conflict(t *testing.T) {
	repo, mock := newWfTaskRepoMock(t)
	const update = "UPDATE `wf_task` SET `assignee`=? WHERE id = ? AND status = ? AND assignee = ? AND FIND_IN_SET(?, candidates) > 0"

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(update)).
		WithArgs("101", "task_1", model.TaskStatusTodo, "", "101").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectCommit()

	err := repo.ClaimTask("task_1", "101")
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("ClaimTask err = %v, want %v", err, gorm.ErrRecordNotFound)
	}
}

// TestWfTaskRepoUnclaimTask_Success 验证当前办理人的条件取消认领
func TestWfTaskRepoUnclaimTask_Success(t *testing.T) {
	repo, mock := newWfTaskRepoMock(t)
	const update = "UPDATE `wf_task` SET `assignee`=? WHERE id = ? AND status = ? AND assignee = ? AND candidates <> ''"

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(update)).
		WithArgs("", "task_1", model.TaskStatusTodo, "101").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	if err := repo.UnclaimTask("task_1", "101"); err != nil {
		t.Fatalf("UnclaimTask err = %v", err)
	}
}

// TestWfTaskRepoUnclaimTask_Conflict 验证办理人变化时不能取消认领
func TestWfTaskRepoUnclaimTask_Conflict(t *testing.T) {
	repo, mock := newWfTaskRepoMock(t)
	const update = "UPDATE `wf_task` SET `assignee`=? WHERE id = ? AND status = ? AND assignee = ? AND candidates <> ''"

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(update)).
		WithArgs("", "task_1", model.TaskStatusTodo, "101").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectCommit()

	err := repo.UnclaimTask("task_1", "101")
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("UnclaimTask err = %v, want %v", err, gorm.ErrRecordNotFound)
	}
}

// TestWfTaskRepoUpdateTaskAssignee_Preserved 验证转办仍使用无条件更新方法
func TestWfTaskRepoUpdateTaskAssignee_Preserved(t *testing.T) {
	repo, mock := newWfTaskRepoMock(t)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `wf_task` SET `assignee`=? WHERE id = ?")).
		WithArgs("202", "task_1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	if err := repo.UpdateTaskAssignee("task_1", "202"); err != nil {
		t.Fatalf("UpdateTaskAssignee err = %v", err)
	}
}
