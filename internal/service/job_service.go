package service

import (
	"errors"
	"log"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
)

var (
	ErrJobNotFound = errors.New("任务或执行日志不存在")
	ErrJobInvalid  = errors.New("任务名称、分组、状态、并发选项或备注不正确")
	ErrJobCron     = errors.New("请填写有效的六段 Cron 表达式（秒 分 时 日 月 周）")
	ErrJobTarget   = errors.New("不支持该任务调用目标")
	ErrJobRunning  = errors.New("任务正在执行，禁止重复运行")
	ErrJobFailed   = errors.New("任务执行失败，请查看执行日志")
)

// JobService 单进程调度，任务配置和执行记录持久化到数据库
type JobService struct {
	repo    *repository.JobRepo
	cron    *cron.Cron
	targets map[string]func() error
	// 配置写入和调度表变更串行处理，执行实际任务时释放锁
	mu      sync.Mutex
	entries map[int64]cron.EntryID
	running map[int64]int
}

func NewJobService(repo *repository.JobRepo, targets map[string]func() error) *JobService {
	return &JobService{
		repo: repo, cron: cron.New(), targets: targets,
		entries: make(map[int64]cron.EntryID), running: make(map[int64]int),
	}
}

var jobParser = cron.NewParser(cron.Second | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)

// 只执行显式注册的 Go 函数，数据库中的调用目标不能作为命令或表达式执行
func (s *JobService) validate(job *model.SysJob) (cron.Schedule, error) {
	job.JobName = strings.TrimSpace(job.JobName)
	job.CronExpression = strings.TrimSpace(job.CronExpression)
	if job.JobName == "" || utf8.RuneCountInString(job.JobName) > 64 || utf8.RuneCountInString(job.Remark) > 500 ||
		(job.JobGroup != "DEFAULT" && job.JobGroup != "SYSTEM") ||
		(job.Concurrent != "0" && job.Concurrent != "1") || (job.Status != "0" && job.Status != "1") {
		return nil, ErrJobInvalid
	}
	if s.targets[job.InvokeTarget] == nil {
		return nil, ErrJobTarget
	}
	fields := strings.Fields(job.CronExpression)
	if len(job.CronExpression) > 255 || len(fields) != 6 || strings.Contains(job.CronExpression, "=") {
		return nil, ErrJobCron
	}
	for i, field := range fields {
		if strings.Contains(field, "?") && (field != "?" || (i != 3 && i != 5)) {
			return nil, ErrJobCron
		}
	}
	schedule, err := jobParser.Parse(job.CronExpression)
	if err != nil || schedule.Next(time.Now()).IsZero() {
		return nil, ErrJobCron
	}
	return schedule, nil
}

// Start 启动时恢复正常状态的任务，停机期间错过的触发点不补跑
func (s *JobService) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	jobs, _, err := s.repo.List(repository.JobFilter{Status: "0"}, 1, 0)
	if err != nil {
		return err
	}
	for _, job := range jobs {
		schedule, err := s.validate(&job)
		if err != nil {
			log.Printf("[ERROR] 无法恢复定时任务 %d: %v", job.JobID, err)
			continue
		}
		s.replaceLocked(job, schedule)
	}
	s.cron.Start()
	return nil
}

func (s *JobService) Stop() {
	<-s.cron.Stop().Done()
}

func (s *JobService) removeLocked(id int64) {
	if entry, ok := s.entries[id]; ok {
		s.cron.Remove(entry)
		delete(s.entries, id)
	}
}

func (s *JobService) replaceLocked(job model.SysJob, schedule cron.Schedule) {
	s.removeLocked(job.JobID)
	if job.Status == "1" {
		return
	}
	var entry cron.EntryID
	entry = s.cron.Schedule(schedule, cron.FuncJob(func() {
		s.mu.Lock()
		// 已进入队列的旧回调也要检查版本，避免暂停、编辑或删除后误触发
		if s.entries[job.JobID] != entry {
			s.mu.Unlock()
			return
		}
		err := s.reserveLocked(job)
		s.mu.Unlock()
		if err != nil {
			return
		}
		// 执行结果由 execute 统一写入日志
		_ = s.execute(job, "定时执行")
	}))
	s.entries[job.JobID] = entry
}

func (s *JobService) Create(job *model.SysJob, actor string) error {
	job.JobID, job.CreateBy, job.UpdateBy = 0, actor, ""
	job.CreateTime, job.UpdateTime, job.NextValidTime = nil, nil, nil
	// 对标原项目，新增任务默认暂停，启用必须单独校验状态变更权限
	job.Status = "1"
	if job.Concurrent == "" {
		job.Concurrent = "1"
	}
	if job.JobGroup == "" {
		job.JobGroup = "DEFAULT"
	}
	schedule, err := s.validate(job)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.repo.Insert(job); err != nil {
		return err
	}
	s.replaceLocked(*job, schedule)
	return nil
}

func (s *JobService) Update(job *model.SysJob, actor string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, err := s.get(job.JobID)
	if err != nil {
		return err
	}
	job.Status = current.Status
	return s.updateLocked(job, actor)
}

func (s *JobService) ChangeStatus(id int64, status, actor string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	job, err := s.get(id)
	if err != nil {
		return err
	}
	job.Status = status
	return s.updateLocked(job, actor)
}

func (s *JobService) updateLocked(job *model.SysJob, actor string) error {
	schedule, err := s.validate(job)
	if err != nil {
		return err
	}
	job.UpdateBy = actor
	if err := s.repo.Update(job); err != nil {
		return err
	}
	s.replaceLocked(*job, schedule)
	return nil
}

func (s *JobService) Delete(ids []int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.repo.Delete(ids); err != nil {
		return err
	}
	for _, id := range ids {
		s.removeLocked(id)
	}
	return nil
}

// 手动执行和定时触发共用同一份并发计数，禁止并发时跳过重叠触发
func (s *JobService) reserveLocked(job model.SysJob) error {
	if s.targets[job.InvokeTarget] == nil {
		return ErrJobTarget
	}
	if job.Concurrent == "1" && s.running[job.JobID] > 0 {
		return ErrJobRunning
	}
	s.running[job.JobID]++
	return nil
}

// Run 按数据库中的任务执行一次，允许手动验证暂停中的任务
func (s *JobService) Run(id int64) error {
	s.mu.Lock()
	job, err := s.get(id)
	if err == nil {
		err = s.reserveLocked(*job)
	}
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return s.execute(*job, "手动执行")
}

func (s *JobService) execute(job model.SysJob, trigger string) (err error) {
	start := time.Now()
	defer func() {
		s.mu.Lock()
		s.running[job.JobID]--
		if s.running[job.JobID] == 0 {
			delete(s.running, job.JobID)
		}
		s.mu.Unlock()
		if recover() != nil {
			err = ErrJobFailed
		}
		record := model.SysJobLog{
			JobID: job.JobID, JobName: job.JobName, JobGroup: job.JobGroup, InvokeTarget: job.InvokeTarget,
			Status: "0", JobMessage: trigger + "成功", CreateTime: &start, Duration: time.Since(start).Milliseconds(),
		}
		if err != nil {
			log.Printf("[ERROR] 执行任务 %d 失败: %T", job.JobID, err)
			record.Status, record.JobMessage = "1", trigger+"失败"
			record.ExceptionInfo = "缓存刷新失败，请检查数据库和 Redis 连接"
			err = ErrJobFailed
		}
		if saveErr := s.repo.InsertLog(&record); saveErr != nil {
			log.Printf("[ERROR] 保存任务 %d 日志失败: %v", job.JobID, saveErr)
			err = saveErr
		}
	}()
	return s.targets[job.InvokeTarget]()
}

func (s *JobService) get(id int64) (*model.SysJob, error) {
	job, err := s.repo.Get(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrJobNotFound
	}
	return job, err
}

func (s *JobService) Get(id int64) (*model.SysJob, error) {
	job, err := s.get(id)
	if err == nil {
		s.setNextTime(job)
	}
	return job, err
}

func (s *JobService) setNextTime(job *model.SysJob) {
	if job.Status != "0" {
		return
	}
	s.mu.Lock()
	entry, ok := s.entries[job.JobID]
	s.mu.Unlock()
	if ok {
		next := s.cron.Entry(entry).Next
		if !next.IsZero() {
			job.NextValidTime = &next
		}
	}
}

func (s *JobService) List(filter repository.JobFilter, page, size int) ([]model.SysJob, int64, error) {
	jobs, total, err := s.repo.List(filter, page, size)
	for i := range jobs {
		s.setNextTime(&jobs[i])
	}
	return jobs, total, err
}

func (s *JobService) GetLog(id int64) (*model.SysJobLog, error) {
	record, err := s.repo.GetLog(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrJobNotFound
	}
	return record, err
}

func (s *JobService) ListLogs(filter repository.JobFilter, page, size int) ([]model.SysJobLog, int64, error) {
	return s.repo.ListLogs(filter, page, size)
}

func (s *JobService) DeleteLogs(ids []int64) error {
	return s.repo.DeleteLogs(ids)
}

func (s *JobService) CleanLogs() error {
	return s.repo.CleanLogs()
}
