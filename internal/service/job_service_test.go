package service

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/robfig/cron/v3"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const (
	testJobTarget    = "refreshDictCache"
	testJobException = "缓存刷新失败，请检查数据库和 Redis 连接"
)

func newJobSQLMockService(t *testing.T, targets map[string]func() error) (*JobService, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("创建 sqlmock 失败: %v", err)
	}
	t.Cleanup(func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("sqlmock 期望未全部命中: %v", err)
		}
		_ = db.Close()
	})
	orm, err := gorm.Open(
		mysql.New(mysql.Config{Conn: db, SkipInitializeWithVersion: true}),
		&gorm.Config{Logger: logger.Default.LogMode(logger.Silent)},
	)
	if err != nil {
		t.Fatalf("初始化 GORM 失败: %v", err)
	}
	svc := NewJobService(repository.NewJobRepo(orm), targets)
	t.Cleanup(svc.Stop)
	return svc, mock
}

func jobFixture(id int64) model.SysJob {
	return model.SysJob{
		JobID:          id,
		JobName:        "缓存刷新",
		JobGroup:       "DEFAULT",
		InvokeTarget:   testJobTarget,
		CronExpression: "0 0 0 1 1 *",
		Concurrent:     "1",
		Status:         "0",
	}
}

func scheduleJobForTest(t *testing.T, svc *JobService, job model.SysJob) cron.EntryID {
	t.Helper()
	schedule, err := svc.validate(&job)
	if err != nil {
		t.Fatalf("构造测试调度失败: %v", err)
	}
	svc.mu.Lock()
	svc.replaceLocked(job, schedule)
	entryID, ok := svc.entries[job.JobID]
	svc.mu.Unlock()
	if !ok {
		t.Fatal("测试任务未写入调度表")
	}
	return entryID
}

func expectJobGet(mock sqlmock.Sqlmock, job model.SysJob) {
	mock.ExpectQuery("SELECT .* FROM .sys_job. WHERE job_id = ").
		WithArgs(job.JobID, 1).
		WillReturnRows(sqlmock.NewRows([]string{
			"job_id", "job_name", "job_group", "invoke_target",
			"cron_expression", "concurrent", "status", "remark",
		}).AddRow(
			job.JobID, job.JobName, job.JobGroup, job.InvokeTarget,
			job.CronExpression, job.Concurrent, job.Status, job.Remark,
		))
}

func expectJobInsert(mock sqlmock.Sqlmock, job model.SysJob, wantErr error) {
	mock.ExpectBegin()
	result := mock.ExpectExec("INSERT INTO .sys_job.").
		WithArgs(
			job.JobName,
			job.JobGroup,
			job.InvokeTarget,
			job.CronExpression,
			job.Concurrent,
			job.Status,
			job.CreateBy,
			sqlmock.AnyArg(),
			job.UpdateBy,
			sqlmock.AnyArg(),
			job.Remark,
		)
	if wantErr != nil {
		result.WillReturnError(wantErr)
		mock.ExpectRollback()
		return
	}
	result.WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
}

func expectJobUpdate(mock sqlmock.Sqlmock, job model.SysJob, wantErr error) {
	mock.ExpectBegin()
	result := mock.ExpectExec("UPDATE .sys_job. SET").
		WithArgs(
			job.JobName,
			job.JobGroup,
			job.InvokeTarget,
			job.CronExpression,
			job.Concurrent,
			job.Status,
			job.UpdateBy,
			sqlmock.AnyArg(),
			job.Remark,
			job.JobID,
		)
	if wantErr != nil {
		result.WillReturnError(wantErr)
		mock.ExpectRollback()
		return
	}
	result.WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
}

func expectJobDelete(mock sqlmock.Sqlmock, wantErr error) {
	mock.ExpectBegin()
	result := mock.ExpectExec("DELETE FROM .sys_job. WHERE job_id IN")
	if wantErr != nil {
		result.WillReturnError(wantErr)
		mock.ExpectRollback()
		return
	}
	result.WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
}

func expectJobLog(mock sqlmock.Sqlmock, job model.SysJob, message, status, exception string) {
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO .sys_job_log.").
		WithArgs(
			job.JobID,
			job.JobName,
			job.JobGroup,
			job.InvokeTarget,
			message,
			status,
			exception,
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
		).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
}

func waitJobSignal(t *testing.T, ch <-chan struct{}, action string) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(2 * time.Second):
		t.Fatalf("等待%s超时", action)
	}
}

func TestJob_CronAndTargetValidation(t *testing.T) {
	svc := NewJobService(nil, map[string]func() error{
		testJobTarget: func() error { return nil },
	})

	for _, expression := range []string{
		"0 0 2 * * ?",
		"*/15 * * * * *",
		" 0 0 0 1 1 * ",
	} {
		job := jobFixture(0)
		job.CronExpression = expression
		if _, err := svc.validate(&job); err != nil {
			t.Errorf("合法六段 Cron %q 被拒绝: %v", expression, err)
		}
	}

	for _, tt := range []struct {
		name       string
		expression string
		wantErr    error
	}{
		{name: "五段", expression: "0 0 2 * *", wantErr: ErrJobCron},
		{name: "七段", expression: "0 0 2 * * ? *", wantErr: ErrJobCron},
		{name: "秒越界", expression: "60 0 2 * * ?", wantErr: ErrJobCron},
		{name: "时区后缀", expression: "0 0 2 * * TZ=UTC", wantErr: ErrJobCron},
	} {
		t.Run(tt.name, func(t *testing.T) {
			job := jobFixture(0)
			job.CronExpression = tt.expression
			if _, err := svc.validate(&job); !errors.Is(err, tt.wantErr) {
				t.Fatalf("期望错误 %v，实际 %v", tt.wantErr, err)
			}
		})
	}

	job := jobFixture(0)
	job.InvokeTarget = "execShell"
	if _, err := svc.validate(&job); !errors.Is(err, ErrJobTarget) {
		t.Fatalf("未知调用目标应返回 ErrJobTarget，实际 %v", err)
	}
}

func TestJob_CreateAlwaysPaused(t *testing.T) {
	svc, mock := newJobSQLMockService(t, map[string]func() error{
		testJobTarget: func() error { return nil },
	})
	job := jobFixture(0)
	job.Status = "0"
	expectedInsert := job
	expectedInsert.Status = "1"
	expectedInsert.CreateBy = "creator"
	expectJobInsert(mock, expectedInsert, nil)

	if err := svc.Create(&job, "creator"); err != nil {
		t.Fatalf("新增任务失败: %v", err)
	}
	if job.Status != "1" {
		t.Fatalf("新增任务即使请求启用也必须保持暂停，实际状态 %q", job.Status)
	}
	if _, ok := svc.entries[job.JobID]; ok || len(svc.cron.Entries()) != 0 {
		t.Fatal("暂停的新增任务不应创建调度计划")
	}
}

func TestJob_UpdatePreservesExistingStatus(t *testing.T) {
	for _, tt := range []struct {
		name           string
		existingStatus string
		requestStatus  string
		wantScheduled  bool
	}{
		{name: "暂停任务不能经编辑启用", existingStatus: "1", requestStatus: "0", wantScheduled: false},
		{name: "运行任务不能经编辑暂停", existingStatus: "0", requestStatus: "1", wantScheduled: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			svc, mock := newJobSQLMockService(t, map[string]func() error{
				testJobTarget: func() error { return nil },
			})
			existing := jobFixture(11)
			existing.Status = tt.existingStatus
			var oldEntry cron.EntryID
			if existing.Status == "0" {
				oldEntry = scheduleJobForTest(t, svc, existing)
			}

			candidate := existing
			candidate.JobName = "编辑后的任务"
			candidate.CronExpression = "0 0 2 * * ?"
			candidate.Status = tt.requestStatus
			expectedUpdate := candidate
			expectedUpdate.Status = existing.Status
			expectedUpdate.UpdateBy = "editor"
			expectJobGet(mock, existing)
			expectJobUpdate(mock, expectedUpdate, nil)

			if err := svc.Update(&candidate, "editor"); err != nil {
				t.Fatalf("编辑任务失败: %v", err)
			}
			if candidate.Status != existing.Status {
				t.Fatalf("编辑必须保留原状态 %q，实际 %q", existing.Status, candidate.Status)
			}

			svc.mu.Lock()
			entryID, scheduled := svc.entries[existing.JobID]
			svc.mu.Unlock()
			if scheduled != tt.wantScheduled {
				t.Fatalf("调度状态错误，期望已调度=%v，实际=%v", tt.wantScheduled, scheduled)
			}
			if tt.wantScheduled && entryID == oldEntry {
				t.Fatal("成功编辑运行任务后应替换调度计划")
			}
			wantEntries := 0
			if tt.wantScheduled {
				wantEntries = 1
			}
			if got := len(svc.cron.Entries()); got != wantEntries {
				t.Fatalf("Cron 条目数量错误，实际 %d", got)
			}
		})
	}
}

func TestJob_UpdateWriteErrorKeepsSchedule(t *testing.T) {
	svc, mock := newJobSQLMockService(t, map[string]func() error{
		testJobTarget: func() error { return nil },
	})
	existing := jobFixture(21)
	oldEntry := scheduleJobForTest(t, svc, existing)

	candidate := existing
	candidate.JobName = "不会提交的任务"
	candidate.CronExpression = "0 0 2 * * ?"
	expectedUpdate := candidate
	expectedUpdate.UpdateBy = "editor"
	writeErr := errors.New("write rejected")
	expectJobGet(mock, existing)
	expectJobUpdate(mock, expectedUpdate, writeErr)

	if err := svc.Update(&candidate, "editor"); !errors.Is(err, writeErr) {
		t.Fatalf("写入失败应原样返回仓库错误，实际 %v", err)
	}

	svc.mu.Lock()
	entryID, ok := svc.entries[existing.JobID]
	svc.mu.Unlock()
	entries := svc.cron.Entries()
	if !ok || entryID != oldEntry || len(entries) != 1 || entries[0].ID != oldEntry {
		t.Fatal("仓库写入失败后不应移除或替换已有调度计划")
	}
}

func TestJob_ChangeStatusControlsSchedule(t *testing.T) {
	var targetCalls atomic.Int32
	svc, mock := newJobSQLMockService(t, map[string]func() error{
		testJobTarget: func() error {
			targetCalls.Add(1)
			return nil
		},
	})
	job := jobFixture(31)
	job.Status = "1"

	enabled := job
	enabled.Status, enabled.UpdateBy = "0", "operator"
	expectJobGet(mock, job)
	expectJobUpdate(mock, enabled, nil)
	if err := svc.ChangeStatus(job.JobID, "0", "operator"); err != nil {
		t.Fatalf("启用任务失败: %v", err)
	}
	svc.mu.Lock()
	entryID, ok := svc.entries[job.JobID]
	svc.mu.Unlock()
	if !ok || len(svc.cron.Entries()) != 1 {
		t.Fatal("ChangeStatus 启用后应创建调度计划")
	}
	oldEntry := svc.cron.Entry(entryID)

	paused := job
	paused.Status, paused.UpdateBy = "1", "operator"
	expectJobGet(mock, job)
	expectJobUpdate(mock, paused, nil)
	if err := svc.ChangeStatus(job.JobID, "1", "operator"); err != nil {
		t.Fatalf("暂停任务失败: %v", err)
	}
	svc.mu.Lock()
	_, stillScheduled := svc.entries[job.JobID]
	svc.mu.Unlock()
	if stillScheduled || len(svc.cron.Entries()) != 0 {
		t.Fatal("ChangeStatus 暂停后应取消调度计划")
	}

	oldEntry.Job.Run()
	if targetCalls.Load() != 0 {
		t.Fatal("已取消的旧调度回调不应继续执行任务")
	}
}

func TestJob_DeleteFailureKeepsScheduleAndSuccessCancels(t *testing.T) {
	var targetCalls atomic.Int32
	svc, mock := newJobSQLMockService(t, map[string]func() error{
		testJobTarget: func() error {
			targetCalls.Add(1)
			return nil
		},
	})
	job := jobFixture(41)
	entryID := scheduleJobForTest(t, svc, job)
	oldEntry := svc.cron.Entry(entryID)

	writeErr := errors.New("delete rejected")
	expectJobDelete(mock, writeErr)
	if err := svc.Delete([]int64{job.JobID}); !errors.Is(err, writeErr) {
		t.Fatalf("删除写入失败应返回仓库错误，实际 %v", err)
	}
	svc.mu.Lock()
	keptID, kept := svc.entries[job.JobID]
	svc.mu.Unlock()
	if !kept || keptID != entryID || len(svc.cron.Entries()) != 1 {
		t.Fatal("仓库删除失败后不应取消已有调度计划")
	}

	expectJobDelete(mock, nil)
	if err := svc.Delete([]int64{job.JobID}); err != nil {
		t.Fatalf("删除任务失败: %v", err)
	}
	svc.mu.Lock()
	_, stillScheduled := svc.entries[job.JobID]
	svc.mu.Unlock()
	if stillScheduled || len(svc.cron.Entries()) != 0 {
		t.Fatal("删除成功后应取消调度计划")
	}

	oldEntry.Job.Run()
	if targetCalls.Load() != 0 {
		t.Fatal("已删除任务的旧调度回调不应继续执行")
	}
}

func TestJob_DisallowConcurrentSharesLockWithManualRun(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	var releaseOnce sync.Once
	releaseTarget := func() {
		releaseOnce.Do(func() { close(release) })
	}
	t.Cleanup(releaseTarget)

	var targetCalls atomic.Int32
	svc, mock := newJobSQLMockService(t, map[string]func() error{
		testJobTarget: func() error {
			if targetCalls.Add(1) == 1 {
				close(started)
			}
			<-release
			return nil
		},
	})
	job := jobFixture(51)
	job.Concurrent = "1"
	entryID := scheduleJobForTest(t, svc, job)
	scheduled := svc.cron.Entry(entryID)

	expectJobGet(mock, job)
	expectJobLog(mock, job, "定时执行成功", "0", "")
	completed := make(chan struct{})
	go func() {
		defer close(completed)
		scheduled.Job.Run()
	}()
	waitJobSignal(t, started, "定时任务开始")

	if err := svc.Run(job.JobID); !errors.Is(err, ErrJobRunning) {
		t.Fatalf("定时任务占用执行锁时手动运行应被拒绝，实际 %v", err)
	}
	svc.mu.Lock()
	running := svc.running[job.JobID]
	svc.mu.Unlock()
	if running != 1 || targetCalls.Load() != 1 {
		t.Fatalf("并发计数或执行次数错误，running=%d，调用=%d", running, targetCalls.Load())
	}

	releaseTarget()
	waitJobSignal(t, completed, "定时任务完成")
	svc.mu.Lock()
	_, stillRunning := svc.running[job.JobID]
	svc.mu.Unlock()
	if stillRunning {
		t.Fatal("任务完成后执行计数未释放")
	}
}

func TestJob_FailureAndPanicRecordAndRelease(t *testing.T) {
	for _, tt := range []struct {
		name   string
		target func() error
	}{
		{name: "返回错误", target: func() error { return errors.New("task failed") }},
		{name: "发生 panic", target: func() error { panic("task panic") }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			svc, mock := newJobSQLMockService(t, map[string]func() error{
				testJobTarget: tt.target,
			})
			job := jobFixture(61)
			expectJobGet(mock, job)
			expectJobLog(mock, job, "手动执行失败", "1", testJobException)

			if err := svc.Run(job.JobID); !errors.Is(err, ErrJobFailed) {
				t.Fatalf("任务失败应返回 ErrJobFailed，实际 %v", err)
			}
			svc.mu.Lock()
			_, stillRunning := svc.running[job.JobID]
			svc.mu.Unlock()
			if stillRunning {
				t.Fatal("执行失败或 panic 后执行计数未释放")
			}
		})
	}
}
