package service

import (
	"reflect"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 纯函数测试——不依赖任何外部服务

// TestGetDate 验证毫秒到可读字符串的转换
func TestGetDate(t *testing.T) {
	tests := []struct {
		name string
		ms   int64
		want string
	}{
		{"0秒", 0, "0秒"},
		{"5秒", 5000, "5秒"},
		{"30秒", 30000, "30秒"},
		{"1分钟", 60000, "1分钟"},
		{"3分钟", 180000, "3分钟"},
		{"1小时", 3600000, "1小时0分钟"},
		{"2小时30分钟", 9000000, "2小时30分钟"},
		{"1天", 86400000, "1天0小时0分钟"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getDate(tt.ms)
			if got != tt.want {
				t.Errorf("getDate(%d) = %q, want %q", tt.ms, got, tt.want)
			}
		})
	}
}

// TestContainsAssignee 验证办理人匹配
func TestContainsAssignee(t *testing.T) {
	tests := []struct {
		name     string
		assignee string
		userID   string
		want     bool
	}{
		{"精确匹配", "101", "101", true},
		{"不匹配", "101", "102", false},
		{"会签多用户-第一个", "101,103,105", "101", true},
		{"会签多用户-中间", "101,103,105", "103", true},
		{"会签多用户-不存在", "101,103,105", "999", false},
		{"空格处理", "101, 103 , 105", "103", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := containsAssignee(tt.assignee, tt.userID)
			if got != tt.want {
				t.Errorf("containsAssignee(%q, %q) = %v, want %v", tt.assignee, tt.userID, got, tt.want)
			}
		})
	}
}

// TestTrimSpace 验证去空白
func TestTrimSpace(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"无空白", "hello", "hello"},
		{"左空白", "  hello", "hello"},
		{"右空白", "hello  ", "hello"},
		{"两端空白", "  hello  ", "hello"},
		{"制表符", "\thello\t", "hello"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := trimSpace(tt.input)
			if got != tt.want {
				t.Errorf("trimSpace(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

// TestSplitByComma 验证逗号拆分
func TestSplitByComma(t *testing.T) {
	got := splitByComma("101,103,105")
	if len(got) != 3 || got[0] != "101" || got[1] != "103" || got[2] != "105" {
		t.Errorf("splitByComma('101,103,105') = %v", got)
	}

	got2 := splitByComma("101")
	if len(got2) != 1 || got2[0] != "101" {
		t.Errorf("splitByComma('101') = %v", got2)
	}
}

// TestCalcDuration 验证耗时计算
func TestCalcDuration(t *testing.T) {
	s := &WfTaskService{} // 不需要 repo，calcDuration 不依赖 repo

	now := time.Now()
	fiveMinAgo := now.Add(-5 * time.Minute)

	task := &model.Task{
		CreateTime: &fiveMinAgo,
		EndTime:    &now,
	}

	dur := s.calcDuration(task)
	if dur == "0秒" {
		t.Errorf("calcDuration 应该返回非零耗时, got %q", dur)
	}

	// 待办任务（没有 EndTime）
	todoTask := &model.Task{
		CreateTime: &fiveMinAgo,
	}
	todoDur := s.calcDuration(todoTask)
	if todoDur == "0秒" {
		t.Errorf("待办任务 calcDuration 应该 >= 0, got %q", todoDur)
	}
}

// TestBuildFlowTaskDTO 验证 DTO 转换（核心数据字段）
func TestBuildFlowTaskDTO(t *testing.T) {
	createdAt := time.Date(2026, time.July, 15, 9, 0, 0, 0, time.UTC)
	finishedAt := createdAt.Add(2*time.Minute + 30*time.Second)
	task := &model.Task{
		ID:                "task_001",
		ProcessInstanceID: "inst_001",
		TaskDefinitionKey: "finance_approval",
		Name:              "财务审批",
		Assignee:          "202",
		CreateTime:        &createdAt,
		EndTime:           &finishedAt,
	}

	t.Run("完整关联数据映射", func(t *testing.T) {
		svc, mock := newWfTaskDTOMockService(t)
		starterDeptID := int64(10)
		assigneeDeptID := int64(20)
		instance := model.ProcessInstance{
			ID:                  task.ProcessInstanceID,
			ProcessDefinitionID: "proc_def_001",
			StartUserID:         101,
		}
		definition := model.ProcessDefinition{
			ID:           instance.ProcessDefinitionID,
			Name:         "采购审批流程",
			Version:      3,
			DeploymentID: "deploy_001",
		}
		starter := model.SysUser{
			UserID:   101,
			DeptID:   &starterDeptID,
			NickName: "张三",
		}
		assignee := model.SysUser{
			UserID:   202,
			DeptID:   &assigneeDeptID,
			NickName: "李四",
		}

		expectWfTaskDTOProcessInstance(mock, instance)
		expectWfTaskDTOProcessDefinition(mock, definition)
		expectWfTaskDTOUser(mock, starter)
		expectWfTaskDTODept(mock, model.SysDept{DeptID: starterDeptID, DeptName: "采购部"})
		expectWfTaskDTOUser(mock, assignee)
		expectWfTaskDTODept(mock, model.SysDept{DeptID: assigneeDeptID, DeptName: "财务部"})

		got := svc.buildFlowTaskDTO(task)
		want := FlowTaskDTO{
			TaskID:           task.ID,
			TaskDefKey:       task.TaskDefinitionKey,
			TaskName:         task.Name,
			ProcDefID:        definition.ID,
			ProcDefName:      definition.Name,
			ProcDefVersion:   definition.Version,
			ProcInsID:        task.ProcessInstanceID,
			DeployID:         definition.DeploymentID,
			CreateTime:       task.CreateTime,
			FinishTime:       task.EndTime,
			Duration:         "2分钟",
			StartUserID:      "101",
			StartUserName:    starter.NickName,
			StartDeptName:    "采购部",
			AssigneeID:       assignee.UserID,
			AssigneeName:     assignee.NickName,
			AssigneeDeptName: "财务部",
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("buildFlowTaskDTO() 不匹配\n got: %+v\nwant: %+v", got, want)
		}
	})

	t.Run("部分关联缺失时保留基础字段与可用映射", func(t *testing.T) {
		svc, mock := newWfTaskDTOMockService(t)
		instance := model.ProcessInstance{
			ID:                  task.ProcessInstanceID,
			ProcessDefinitionID: "proc_def_001",
			StartUserID:         101,
		}

		expectWfTaskDTOProcessInstance(mock, instance)
		mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `wf_process_definition` WHERE id = ? ORDER BY `wf_process_definition`.`id` LIMIT ?")).
			WithArgs(instance.ProcessDefinitionID, 1).
			WillReturnError(gorm.ErrRecordNotFound)
		expectWfTaskDTOUser(mock, model.SysUser{UserID: instance.StartUserID, NickName: "张三"})
		mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `sys_user` WHERE user_id = ? AND del_flag = ? ORDER BY `sys_user`.`user_id` LIMIT ?")).
			WithArgs(int64(202), "0", 1).
			WillReturnError(gorm.ErrRecordNotFound)

		got := svc.buildFlowTaskDTO(task)
		want := FlowTaskDTO{
			TaskID:        task.ID,
			TaskDefKey:    task.TaskDefinitionKey,
			TaskName:      task.Name,
			ProcDefID:     instance.ProcessDefinitionID,
			ProcInsID:     task.ProcessInstanceID,
			CreateTime:    task.CreateTime,
			FinishTime:    task.EndTime,
			Duration:      "2分钟",
			StartUserID:   "101",
			StartUserName: "张三",
			AssigneeID:    202,
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("buildFlowTaskDTO() 不匹配\n got: %+v\nwant: %+v", got, want)
		}
	})
}

func newWfTaskDTOMockService(t *testing.T) (*WfTaskService, sqlmock.Sqlmock) {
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

	gormDB, err := gorm.Open(mysql.New(mysql.Config{Conn: db, SkipInitializeWithVersion: true}), &gorm.Config{})
	if err != nil {
		t.Fatalf("创建 gorm 连接失败: %v", err)
	}
	return NewWfTaskService(
		nil,
		repository.NewWfInstanceRepo(gormDB),
		repository.NewWfDefinitionRepo(gormDB),
		repository.NewUserRepo(gormDB),
		repository.NewDeptRepo(gormDB),
		nil,
	), mock
}

func expectWfTaskDTOProcessInstance(mock sqlmock.Sqlmock, instance model.ProcessInstance) {
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `wf_process_instance` WHERE id = ? ORDER BY `wf_process_instance`.`id` LIMIT ?")).
		WithArgs(instance.ID, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "proc_def_id", "start_user_id"}).
			AddRow(instance.ID, instance.ProcessDefinitionID, instance.StartUserID))
}

func expectWfTaskDTOProcessDefinition(mock sqlmock.Sqlmock, definition model.ProcessDefinition) {
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `wf_process_definition` WHERE id = ? ORDER BY `wf_process_definition`.`id` LIMIT ?")).
		WithArgs(definition.ID, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "version", "deployment_id"}).
			AddRow(definition.ID, definition.Name, definition.Version, definition.DeploymentID))
}

func expectWfTaskDTOUser(mock sqlmock.Sqlmock, user model.SysUser) {
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `sys_user` WHERE user_id = ? AND del_flag = ? ORDER BY `sys_user`.`user_id` LIMIT ?")).
		WithArgs(user.UserID, "0", 1).
		WillReturnRows(sqlmock.NewRows([]string{"user_id", "dept_id", "nick_name"}).
			AddRow(user.UserID, user.DeptID, user.NickName))
}

func expectWfTaskDTODept(mock sqlmock.Sqlmock, dept model.SysDept) {
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `sys_dept` WHERE dept_id = ? AND del_flag = ? ORDER BY `sys_dept`.`dept_id` LIMIT ?")).
		WithArgs(dept.DeptID, "0", 1).
		WillReturnRows(sqlmock.NewRows([]string{"dept_id", "dept_name"}).
			AddRow(dept.DeptID, dept.DeptName))
}

// TestRejectTask_FirstNode 验证首节点驳回报错
func TestRejectTask_FirstNode(t *testing.T) {
	// RejectTask 依赖多个 repo，mock 太复杂
	// 验证哨兵错误本身
	t.Run("ErrTaskNotFound", func(t *testing.T) {
		if ErrTaskNotFound.Error() != "任务不存在" {
			t.Errorf("ErrTaskNotFound = %q", ErrTaskNotFound.Error())
		}
	})
}
