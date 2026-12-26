// testdata_wf_task_day10_test.go — Day 10.2 补充单元测试
// 覆盖 Day 8/9/10.1 新增 service 方法的纯函数与前置校验路径
// 原则：不连数据库。凡依赖 repo 的用例均通过 go-sqlmock 构造内存 SQL 模拟
package service_test

import (
	"errors"
	"reflect"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/bpmn"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// =============================================================================
// 纯函数测试：flowCommentTypeOf
// =============================================================================

// TestFlowCommentTypeOf 验证审批意见文本到意见类别码的推断
// 覆盖：驳回前缀、退回前缀、委派关键词、归还关键词、转办关键词、默认正常
func TestFlowCommentTypeOf(t *testing.T) {
	tests := []struct {
		name    string
		comment string
		want    string
	}{
		{"驳回前缀", "驳回: 材料不齐全，请补齐", "3"},
		{"退回前缀", "退回: 请重新填写", "2"},
		{"委派关键词", "张三 将任务委派给 李四", "4"},
		{"归还关键词", "任务由 李四 归还给原办理人", "4"},
		{"转办关键词", "张三 将任务转办给 李四", "5"},
		{"默认正常", "同意", "1"},
		{"空意见", "", "1"},
		{"驳回关键词无前缀", "此单被驳回处理", "1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := service.FlowCommentTypeOf(tt.comment)
			if got != tt.want {
				t.Errorf("FlowCommentTypeOf(%q) = %q, want %q", tt.comment, got, tt.want)
			}
		})
	}
}

// =============================================================================
// 纯函数测试：flowActivityTypeName
// =============================================================================

// TestFlowActivityTypeName 验证历史活动类型到中文名的映射
// 覆盖：五种已知类型 + 未知类型原样返回
func TestFlowActivityTypeName(t *testing.T) {
	tests := []struct {
		name string
		typ  string
		want string
	}{
		{"开始事件", model.ActivityTypeStartEvent, "发起"},
		{"结束事件", model.ActivityTypeEndEvent, "结束"},
		{"用户任务", model.ActivityTypeUserTask, "审批"},
		{"排他网关", model.ActivityTypeExclusiveGateway, "排他网关"},
		{"并行网关", model.ActivityTypeParallelGateway, "并行网关"},
		{"未知类型原样返回", "serviceTask", "serviceTask"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := service.FlowActivityTypeName(tt.typ)
			if got != tt.want {
				t.Errorf("FlowActivityTypeName(%q) = %q, want %q", tt.typ, got, tt.want)
			}
		})
	}
}

// =============================================================================
// 纯函数测试：toInt64
// =============================================================================

// TestToInt64 验证接口值到 int64 的类型归一
// 覆盖：float64/int64/int/string/非法字符串/nil/其它类型
func TestToInt64(t *testing.T) {
	tests := []struct {
		name string
		in   interface{}
		want int64
	}{
		{"float64", float64(101), 101},
		{"float64带小数", float64(3.99), 3},
		{"int64", int64(-5), -5},
		{"int", 42, 42},
		{"字符串", "100", 100},
		{"非法字符串", "abc", 0},
		{"空字符串", "", 0},
		{"nil", nil, 0},
		{"bool", true, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := service.ToInt64(tt.in); got != tt.want {
				t.Errorf("ToInt64(%v) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

// =============================================================================
// 纯函数补充边界：getDate / containsAssignee / splitByComma
// =============================================================================

// TestGetDate_Boundary 补充 getDate 边界用例
// 覆盖：不足1秒、整数天与小时混合、毫秒取整、负值
func TestGetDate_Boundary(t *testing.T) {
	tests := []struct {
		name string
		ms   int64
		want string
	}{
		{"不足1秒", 999, "0秒"},
		{"整1天", 86400000, "1天0小时0分钟"},
		{"1天2小时3分钟", 86400000 + 2*3600000 + 3*60000, "1天2小时3分钟"},
		{"含秒尾数分钟不显示秒", 61000, "1分钟"},
		{"负数", -5000, "0秒"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := service.GetDate(tt.ms); got != tt.want {
				t.Errorf("GetDate(%d) = %q, want %q", tt.ms, got, tt.want)
			}
		})
	}
}

// TestContainsAssignee_Boundary 补充 containsAssignee 边界用例
// 覆盖：空串、尾逗号、多空格空白、子串不完全匹配
func TestContainsAssignee_Boundary(t *testing.T) {
	tests := []struct {
		name     string
		assignee string
		userID   string
		want     bool
	}{
		{"空assignee", "", "101", false},
		{"尾逗号", "101,103,", "103", true},
		{"多空格", " 101 ,  103  ", "103", true},
		{"子串不匹配", "1010", "101", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := service.ContainsAssignee(tt.assignee, tt.userID); got != tt.want {
				t.Errorf("ContainsAssignee(%q, %q) = %v, want %v", tt.assignee, tt.userID, got, tt.want)
			}
		})
	}
}

// TestSplitByComma_Boundary 补充 splitByComma 边界用例
// 覆盖：空串、全空白串、连续逗号、尾逗号
func TestSplitByComma_Boundary(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{"空串", "", []string{""}},
		{"全空白", "   ", []string{""}},
		{"连续逗号", "101,,103", []string{"101", "", "103"}},
		{"尾逗号", "101,103,", []string{"101", "103", ""}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := service.SplitByComma(tt.in); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SplitByComma(%q) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

// =============================================================================
// 哨兵错误测试：ErrRejectManyToMany
// =============================================================================

// TestErrRejectManyToMany_Sentinel 验证多对多驳回哨兵错误的构造与匹配
// 生产代码中该错误由 RejectTask 的多对多校验分支返回，这里直接验证哨兵本身可用
func TestErrRejectManyToMany_Sentinel(t *testing.T) {
	t.Run("errors.Is匹配", func(t *testing.T) {
		got := service.ErrRejectManyToMany
		if !errors.Is(got, service.ErrRejectManyToMany) {
			t.Errorf("errors.Is(%v, ErrRejectManyToMany) = false", got)
		}
	})
	t.Run("错误文案", func(t *testing.T) {
		if service.ErrRejectManyToMany.Error() != "任务出现多对多情况，无法撤回" {
			t.Errorf("ErrRejectManyToMany = %q", service.ErrRejectManyToMany.Error())
		}
	})
	t.Run("包装后仍可匹配", func(t *testing.T) {
		wrapped := errors.Join(service.ErrRejectManyToMany, errors.New("context"))
		if !errors.Is(wrapped, service.ErrRejectManyToMany) {
			t.Errorf("包装后的错误无法通过 errors.Is 匹配到 ErrRejectManyToMany")
		}
	})
}

// =============================================================================
// 纯函数测试：filterInnermostTargets
// =============================================================================

// 串行多级链路：start → task_apply → task_manager → task_approve（当前）
// 目标集合含祖先关系 task_apply/task_manager 时，应只保留最内层 task_manager
const bpmnXMLChain = `<?xml version="1.0" encoding="UTF-8"?>
<definitions xmlns="http://www.omg.org/spec/BPMN/20100524/MODEL">
<process id="proc_chain" name="串行链">
<startEvent id="start" name="开始"/>
<endEvent id="end" name="结束"/>
<userTask id="task_apply" name="申请"/>
<userTask id="task_manager" name="经理审批"/>
<userTask id="task_approve" name="总监审批"/>
<sequenceFlow id="sf1" sourceRef="start" targetRef="task_apply"/>
<sequenceFlow id="sf2" sourceRef="task_apply" targetRef="task_manager"/>
<sequenceFlow id="sf3" sourceRef="task_manager" targetRef="task_approve"/>
<sequenceFlow id="sf4" sourceRef="task_approve" targetRef="end"/>
</process>
</definitions>`

// TestFilterInnermostTargets 验证驳回目标的最内层过滤
// 覆盖：仅最内层保留、单目标原样返回、未知节点ID不报错
func TestFilterInnermostTargets(t *testing.T) {
	bpmnModel, err := bpmn.Parse(bpmnXMLChain)
	if err != nil {
		t.Fatalf("解析测试 BPMN 失败: %v", err)
	}

	tests := []struct {
		name      string
		targetIds []string
		want      []string
	}{
		{"串行多目标只保留最内层", []string{"task_apply", "task_manager"}, []string{"task_manager"}},
		{"单目标原样返回", []string{"task_manager"}, []string{"task_manager"}},
		{"目标含未知节点", []string{"task_manager", "not_exists"}, []string{"task_manager", "not_exists"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := service.FilterInnermostTargets(bpmnModel, tt.targetIds)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("FilterInnermostTargets(%v) = %v, want %v", tt.targetIds, got, tt.want)
			}
		})
	}
}

// =============================================================================
// repo 依赖方法的前置校验与哨兵错误路径（sqlmock 模拟，不连库）
// =============================================================================

// newSqlMockService 构造带内存 sqlmock 的 WfTaskService 及配套仓库
// 测试结束时自动校验 mock 期望是否全部命中
func newSqlMockService(t *testing.T) (*service.WfTaskService, sqlmock.Sqlmock) {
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
	svc := service.NewWfTaskService(
		repository.NewWfTaskRepo(gormDB),
		repository.NewWfInstanceRepo(gormDB),
		repository.NewWfDefinitionRepo(gormDB),
		repository.NewUserRepo(gormDB),
		repository.NewDeptRepo(gormDB),
		nil,
	)
	return svc, mock
}

// expectTaskByID 预置 wf_task 表按 id 查询的单行结果
// LIMIT 由 gorm 参数化（LIMIT ?），正则中用 \? 匹配
func expectTaskByID(mock sqlmock.Sqlmock, task model.Task) {
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `wf_task` WHERE id = ? ORDER BY `wf_task`.`id` LIMIT ?")).
		WithArgs(task.ID, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "proc_inst_id", "task_def_key", "name", "assignee", "owner", "delegation_state", "candidates", "status", "create_time", "end_time"}).
			AddRow(task.ID, task.ProcessInstanceID, task.TaskDefinitionKey, task.Name, task.Assignee, task.Owner, task.DelegationState, task.Candidates, task.Status, task.CreateTime, task.EndTime))
}

// expectTaskNotFound 预置 wf_task 表按 id 查询无结果
func expectTaskNotFound(mock sqlmock.Sqlmock, taskID string) {
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `wf_task` WHERE id = ? ORDER BY `wf_task`.`id` LIMIT ?")).
		WithArgs(taskID, 1).
		WillReturnError(gorm.ErrRecordNotFound)
}

// expectUserByID 预置 sys_user 表按 id 查询的单行结果
func expectUserByID(mock sqlmock.Sqlmock, user model.SysUser) {
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `sys_user` WHERE user_id = ? AND del_flag = ? ORDER BY `sys_user`.`user_id` LIMIT ?")).
		WithArgs(user.UserID, "0", 1).
		WillReturnRows(sqlmock.NewRows([]string{"user_id", "dept_id", "nick_name"}).
			AddRow(user.UserID, user.DeptID, user.NickName))
}

// expectUserNotFound 预置 sys_user 表按 id 查询无结果
func expectUserNotFound(mock sqlmock.Sqlmock, userID int64) {
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `sys_user` WHERE user_id = ? AND del_flag = ? ORDER BY `sys_user`.`user_id` LIMIT ?")).
		WithArgs(userID, "0", 1).
		WillReturnError(gorm.ErrRecordNotFound)
}

// expectDeptByID 预置 sys_dept 表按 id 查询的单行结果
func expectDeptByID(mock sqlmock.Sqlmock, deptID int64, deptName string) {
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `sys_dept` WHERE dept_id = ? ORDER BY `sys_dept`.`dept_id` LIMIT ?")).
		WithArgs(deptID, 1).
		WillReturnRows(sqlmock.NewRows([]string{"dept_id", "dept_name"}).
			AddRow(deptID, deptName))
}

// newTaskTestContext 创建带 LoginUser 的 gin 测试 context
func newTaskTestContext(lu *model.LoginUser) *gin.Context {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(nil)
	c.Set("loginUser", lu)
	return c
}

// TestGetFlowRecord_EmptyProcInsID 验证流程实例ID为空时返回哨兵错误
func TestGetFlowRecord_EmptyProcInsID(t *testing.T) {
	svc, _ := newSqlMockService(t)
	got, err := svc.GetFlowRecord("")
	if !errors.Is(err, service.ErrFlowRecordInstEmpty) {
		t.Errorf("GetFlowRecord(\"\") err = %v, want ErrFlowRecordInstEmpty", err)
	}
	if got != nil {
		t.Errorf("GetFlowRecord(\"\") = %v, want nil", got)
	}
}

// TestGetFlowRecord_InstNotFound 验证流程实例不存在时返回哨兵错误
func TestGetFlowRecord_InstNotFound(t *testing.T) {
	svc, mock := newSqlMockService(t)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `wf_process_instance` WHERE id = ? ORDER BY `wf_process_instance`.`id` LIMIT ?")).
		WithArgs("pi_not_exist", 1).
		WillReturnError(gorm.ErrRecordNotFound)
	_, err := svc.GetFlowRecord("pi_not_exist")
	if !errors.Is(err, service.ErrProcessInstanceNotFound) {
		t.Errorf("GetFlowRecord err = %v, want ErrProcessInstanceNotFound", err)
	}
}

// TestGetTaskInfo_NotFound 验证任务不存在时返回 ErrTaskNotFound 哨兵
func TestGetTaskInfo_NotFound(t *testing.T) {
	svc, mock := newSqlMockService(t)
	expectTaskNotFound(mock, "task_not_exist")
	_, err := svc.GetTaskInfo("task_not_exist")
	if !errors.Is(err, service.ErrTaskNotFound) {
		t.Errorf("GetTaskInfo err = %v, want ErrTaskNotFound", err)
	}
}

// TestGetTaskInfo_OK 验证任务存在时原样返回
func TestGetTaskInfo_OK(t *testing.T) {
	svc, mock := newSqlMockService(t)
	createTime := time.Now().Add(-10 * time.Minute)
	expectTaskByID(mock, model.Task{
		ID:                "task_1",
		ProcessInstanceID: "pi_1",
		TaskDefinitionKey: "task_apply",
		Name:              "申请",
		Assignee:          "101",
		Status:            model.TaskStatusTodo,
		CreateTime:        &createTime,
	})
	task, err := svc.GetTaskInfo("task_1")
	if err != nil {
		t.Fatalf("GetTaskInfo err = %v", err)
	}
	if task.ID != "task_1" || task.Name != "申请" {
		t.Errorf("GetTaskInfo 返回 = %+v", task)
	}
}

// TestResolveTask_NotDelegated 验证非委派状态任务归还时报错
// 前置校验路径：校验完任务存在与办理人后，进入 resolveTaskInternal 的委派状态校验
func TestResolveTask_NotDelegated(t *testing.T) {
	svc, mock := newSqlMockService(t)
	createTime := time.Now().Add(-10 * time.Minute)
	expectTaskByID(mock, model.Task{
		ID:                "task_1",
		ProcessInstanceID: "pi_1",
		TaskDefinitionKey: "task_apply",
		Name:              "申请",
		Assignee:          "101",
		DelegationState:   model.DelegationNormal,
		Status:            model.TaskStatusTodo,
		CreateTime:        &createTime,
	})
	c := newTaskTestContext(&model.LoginUser{UserID: 101})
	err := svc.ResolveTask(c, "task_1")
	if err == nil || err.Error() != "任务未处于委派状态，无需归还" {
		t.Errorf("ResolveTask err = %v, want 任务未处于委派状态", err)
	}
}

// TestResolveTask_NoOwner 验证委派状态但缺 owner 记录时归还报错
func TestResolveTask_NoOwner(t *testing.T) {
	svc, mock := newSqlMockService(t)
	createTime := time.Now().Add(-10 * time.Minute)
	expectTaskByID(mock, model.Task{
		ID:                "task_1",
		ProcessInstanceID: "pi_1",
		TaskDefinitionKey: "task_apply",
		Name:              "申请",
		Assignee:          "102",
		Owner:             "",
		DelegationState:   model.DelegationPending,
		Status:            model.TaskStatusTodo,
		CreateTime:        &createTime,
	})
	c := newTaskTestContext(&model.LoginUser{UserID: 102})
	err := svc.ResolveTask(c, "task_1")
	if err == nil || err.Error() != "任务缺少原办理人记录，无法归还" {
		t.Errorf("ResolveTask err = %v, want 任务缺少原办理人记录", err)
	}
}

// TestResolveTask_OK 验证委派任务正常归还
// 校验 UpdateTaskResolve 的 UPDATE 被真实执行，且归还历史被写入
func TestResolveTask_OK(t *testing.T) {
	svc, mock := newSqlMockService(t)
	createTime := time.Now().Add(-10 * time.Minute)
	expectTaskByID(mock, model.Task{
		ID:                "task_1",
		ProcessInstanceID: "pi_1",
		TaskDefinitionKey: "task_apply",
		Name:              "申请",
		Assignee:          "102",
		Owner:             "101",
		DelegationState:   model.DelegationPending,
		Status:            model.TaskStatusTodo,
		CreateTime:        &createTime,
	})
	// UpdateTaskResolve 内部先回查任务再 UPDATE（LIMIT 被参数化）
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `wf_task` WHERE id = ? ORDER BY `wf_task`.`id` LIMIT ?")).
		WithArgs("task_1", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "proc_inst_id", "task_def_key", "name", "assignee", "owner", "delegation_state", "candidates", "status", "create_time", "end_time"}).
			AddRow("task_1", "pi_1", "task_apply", "申请", "102", "101", 1, "", 1, &createTime, nil))
	// UpdateTaskResolve 在事务中执行回查 + UPDATE
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `wf_task` SET `assignee`=?,`delegation_state`=?,`owner`=? WHERE id = ?")).
		WithArgs("101", 0, "", "task_1").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	// 归还历史写入
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `wf_historic_activity`")).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	c := newTaskTestContext(&model.LoginUser{UserID: 102, NickName: "李四"})
	if err := svc.ResolveTask(c, "task_1"); err != nil {
		t.Fatalf("ResolveTask err = %v", err)
	}
}

// TestClaimTask_NotCandidate 验证非候选人认领报错
func TestClaimTask_NotCandidate(t *testing.T) {
	svc, mock := newSqlMockService(t)
	createTime := time.Now().Add(-10 * time.Minute)
	expectTaskByID(mock, model.Task{
		ID:                "task_1",
		ProcessInstanceID: "pi_1",
		TaskDefinitionKey: "task_apply",
		Name:              "申请",
		Assignee:          "",
		Candidates:        "101,103",
		Status:            model.TaskStatusTodo,
		CreateTime:        &createTime,
	})
	c := newTaskTestContext(&model.LoginUser{UserID: 999})
	err := svc.ClaimTask(c, "task_1")
	if err == nil || err.Error() != "你不是该任务的候选人，无法认领" {
		t.Errorf("ClaimTask err = %v, want 你不是该任务的候选人", err)
	}
}

// TestClaimTask_AlreadyClaimed 验证任务已被他人认领时报错
func TestClaimTask_AlreadyClaimed(t *testing.T) {
	svc, mock := newSqlMockService(t)
	createTime := time.Now().Add(-10 * time.Minute)
	expectTaskByID(mock, model.Task{
		ID:                "task_1",
		ProcessInstanceID: "pi_1",
		TaskDefinitionKey: "task_apply",
		Name:              "申请",
		Assignee:          "103",
		Status:            model.TaskStatusTodo,
		CreateTime:        &createTime,
	})
	c := newTaskTestContext(&model.LoginUser{UserID: 101})
	err := svc.ClaimTask(c, "task_1")
	if err == nil || err.Error() != "任务已被他人认领" {
		t.Errorf("ClaimTask err = %v, want 任务已被他人认领", err)
	}
}

// TestClaimTask_AlreadyMine 验证已认领给自己时幂等成功且不产生 SQL
func TestClaimTask_AlreadyMine(t *testing.T) {
	svc, mock := newSqlMockService(t)
	createTime := time.Now().Add(-10 * time.Minute)
	expectTaskByID(mock, model.Task{
		ID:                "task_1",
		ProcessInstanceID: "pi_1",
		TaskDefinitionKey: "task_apply",
		Name:              "申请",
		Assignee:          "101",
		Status:            model.TaskStatusTodo,
		CreateTime:        &createTime,
	})
	c := newTaskTestContext(&model.LoginUser{UserID: 101})
	if err := svc.ClaimTask(c, "task_1"); err != nil {
		t.Errorf("ClaimTask 已认领给自己 err = %v, want nil", err)
	}
}

// TestClaimTask_OK 验证候选人正常认领
// 校验 ClaimTask 的条件 UPDATE 被真实执行
func TestClaimTask_OK(t *testing.T) {
	svc, mock := newSqlMockService(t)
	createTime := time.Now().Add(-10 * time.Minute)
	expectTaskByID(mock, model.Task{
		ID:                "task_1",
		ProcessInstanceID: "pi_1",
		TaskDefinitionKey: "task_apply",
		Name:              "申请",
		Assignee:          "",
		Candidates:        "101,103",
		Status:            model.TaskStatusTodo,
		CreateTime:        &createTime,
	})
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `wf_task` SET `assignee`=? WHERE id = ? AND status = ? AND assignee = ? AND FIND_IN_SET(?, candidates) > 0")).
		WithArgs("101", "task_1", model.TaskStatusTodo, "", "101").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	c := newTaskTestContext(&model.LoginUser{UserID: 101})
	if err := svc.ClaimTask(c, "task_1"); err != nil {
		t.Fatalf("ClaimTask err = %v", err)
	}
}

// TestUnclaimTask_NoCandidates 验证无候选人的个人任务不能取消认领
func TestUnclaimTask_NoCandidates(t *testing.T) {
	svc, mock := newSqlMockService(t)
	createTime := time.Now().Add(-10 * time.Minute)
	expectTaskByID(mock, model.Task{
		ID:                "task_1",
		ProcessInstanceID: "pi_1",
		TaskDefinitionKey: "task_apply",
		Name:              "申请",
		Assignee:          "101",
		Status:            model.TaskStatusTodo,
		CreateTime:        &createTime,
	})
	c := newTaskTestContext(&model.LoginUser{UserID: 101})
	err := svc.UnclaimTask(c, "task_1")
	if err == nil || err.Error() != "任务没有候选人，不能取消认领" {
		t.Errorf("UnclaimTask err = %v, want 任务没有候选人", err)
	}
}

// TestUnclaimTask_NotAssignee 验证非办理人不能取消他人的认领
func TestUnclaimTask_NotAssignee(t *testing.T) {
	svc, mock := newSqlMockService(t)
	createTime := time.Now().Add(-10 * time.Minute)
	expectTaskByID(mock, model.Task{
		ID:                "task_1",
		ProcessInstanceID: "pi_1",
		TaskDefinitionKey: "task_apply",
		Name:              "申请",
		Assignee:          "103",
		Candidates:        "101,103",
		Status:            model.TaskStatusTodo,
		CreateTime:        &createTime,
	})
	c := newTaskTestContext(&model.LoginUser{UserID: 101})
	err := svc.UnclaimTask(c, "task_1")
	if err == nil || err.Error() != "你不是当前任务的办理人，无法取消认领" {
		t.Errorf("UnclaimTask err = %v, want 你不是当前任务的办理人", err)
	}
}

// TestUnclaimTask_OK 验证取消认领成功且 assignee 被清空
func TestUnclaimTask_OK(t *testing.T) {
	svc, mock := newSqlMockService(t)
	createTime := time.Now().Add(-10 * time.Minute)
	expectTaskByID(mock, model.Task{
		ID:                "task_1",
		ProcessInstanceID: "pi_1",
		TaskDefinitionKey: "task_apply",
		Name:              "申请",
		Assignee:          "101",
		Candidates:        "101,103",
		Status:            model.TaskStatusTodo,
		CreateTime:        &createTime,
	})
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `wf_task` SET `assignee`=? WHERE id = ? AND status = ? AND assignee = ? AND candidates <> ''")).
		WithArgs("", "task_1", model.TaskStatusTodo, "101").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	c := newTaskTestContext(&model.LoginUser{UserID: 101})
	if err := svc.UnclaimTask(c, "task_1"); err != nil {
		t.Fatalf("UnclaimTask err = %v", err)
	}
}

// TestAddSign_UserIDFormatError 验证加签用户ID非法时报错（无需查用户库）
func TestAddSign_UserIDFormatError(t *testing.T) {
	svc, mock := newSqlMockService(t)
	createTime := time.Now().Add(-10 * time.Minute)
	expectTaskByID(mock, model.Task{
		ID:                "task_1",
		ProcessInstanceID: "pi_1",
		TaskDefinitionKey: "task_apply",
		Name:              "申请",
		Assignee:          "101",
		Status:            model.TaskStatusTodo,
		CreateTime:        &createTime,
	})
	c := newTaskTestContext(&model.LoginUser{UserID: 101})
	err := svc.AddSign(c, "task_1", []string{"abc"})
	if err == nil || err.Error() != "加签用户ID格式不正确" {
		t.Errorf("AddSign err = %v, want 加签用户ID格式不正确", err)
	}
}

// TestAddSign_SelfSign 验证不能加签给自己
func TestAddSign_SelfSign(t *testing.T) {
	svc, mock := newSqlMockService(t)
	createTime := time.Now().Add(-10 * time.Minute)
	expectTaskByID(mock, model.Task{
		ID:                "task_1",
		ProcessInstanceID: "pi_1",
		TaskDefinitionKey: "task_apply",
		Name:              "申请",
		Assignee:          "101",
		Status:            model.TaskStatusTodo,
		CreateTime:        &createTime,
	})
	c := newTaskTestContext(&model.LoginUser{UserID: 101})
	err := svc.AddSign(c, "task_1", []string{"101"})
	if err == nil || err.Error() != "不能加签给自己" {
		t.Errorf("AddSign err = %v, want 不能加签给自己", err)
	}
}

// TestAddSign_UserNotFound 验证加签用户不存在时返回 ErrSignUserNotFound 哨兵
func TestAddSign_UserNotFound(t *testing.T) {
	svc, mock := newSqlMockService(t)
	createTime := time.Now().Add(-10 * time.Minute)
	expectTaskByID(mock, model.Task{
		ID:                "task_1",
		ProcessInstanceID: "pi_1",
		TaskDefinitionKey: "task_apply",
		Name:              "申请",
		Assignee:          "101",
		Status:            model.TaskStatusTodo,
		CreateTime:        &createTime,
	})
	expectUserNotFound(mock, 999)
	c := newTaskTestContext(&model.LoginUser{UserID: 101})
	err := svc.AddSign(c, "task_1", []string{"999"})
	if !errors.Is(err, service.ErrSignUserNotFound) {
		t.Errorf("AddSign err = %v, want ErrSignUserNotFound", err)
	}
}

// TestAddSign_AllDuplicated 验证全部加签用户已是会签成员时报错
func TestAddSign_AllDuplicated(t *testing.T) {
	svc, mock := newSqlMockService(t)
	createTime := time.Now().Add(-10 * time.Minute)
	expectTaskByID(mock, model.Task{
		ID:                "task_1",
		ProcessInstanceID: "pi_1",
		TaskDefinitionKey: "task_apply",
		Name:              "申请",
		Assignee:          "101,103",
		Status:            model.TaskStatusTodo,
		CreateTime:        &createTime,
	})
	// 103 已存在于会签列表，仍会先查库确认用户存在
	expectUserByID(mock, model.SysUser{UserID: 103, NickName: "王五"})
	c := newTaskTestContext(&model.LoginUser{UserID: 101})
	err := svc.AddSign(c, "task_1", []string{"103"})
	if err == nil || err.Error() != "加签用户已存在，无需重复加签" {
		t.Errorf("AddSign err = %v, want 加签用户已存在", err)
	}
}

// TestAddSign_OK 验证正常加签
// 校验 AppendTaskAssignees 的 UPDATE 被真实执行，且加签历史被写入
func TestAddSign_OK(t *testing.T) {
	svc, mock := newSqlMockService(t)
	createTime := time.Now().Add(-10 * time.Minute)
	expectTaskByID(mock, model.Task{
		ID:                "task_1",
		ProcessInstanceID: "pi_1",
		TaskDefinitionKey: "task_apply",
		Name:              "申请",
		Assignee:          "101",
		Status:            model.TaskStatusTodo,
		CreateTime:        &createTime,
	})
	expectUserByID(mock, model.SysUser{UserID: 103, NickName: "王五"})
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `wf_task` SET `assignee`=CASE WHEN assignee IS NULL OR assignee = '' THEN ? ELSE CONCAT(assignee, ',', ?) END WHERE id = ?")).
		WithArgs("103", "103", "task_1").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `wf_historic_activity`")).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	c := newTaskTestContext(&model.LoginUser{UserID: 101, NickName: "张三"})
	if err := svc.AddSign(c, "task_1", []string{"103"}); err != nil {
		t.Fatalf("AddSign err = %v", err)
	}
}

// TestRemoveSign_IDFormatError 验证被减签用户ID非法时报错
func TestRemoveSign_IDFormatError(t *testing.T) {
	svc, mock := newSqlMockService(t)
	createTime := time.Now().Add(-10 * time.Minute)
	expectTaskByID(mock, model.Task{
		ID:                "task_1",
		ProcessInstanceID: "pi_1",
		TaskDefinitionKey: "task_apply",
		Name:              "申请",
		Assignee:          "101",
		Status:            model.TaskStatusTodo,
		CreateTime:        &createTime,
	})
	c := newTaskTestContext(&model.LoginUser{UserID: 101})
	err := svc.RemoveSign(c, "task_1", "abc")
	if err == nil || err.Error() != "被减签用户ID格式不正确" {
		t.Errorf("RemoveSign err = %v, want 被减签用户ID格式不正确", err)
	}
}

// TestRemoveSign_NotInMembers 验证被减签用户不是会签成员时返回 ErrRemoveUserNotIn 哨兵
func TestRemoveSign_NotInMembers(t *testing.T) {
	svc, mock := newSqlMockService(t)
	createTime := time.Now().Add(-10 * time.Minute)
	expectTaskByID(mock, model.Task{
		ID:                "task_1",
		ProcessInstanceID: "pi_1",
		TaskDefinitionKey: "task_apply",
		Name:              "申请",
		Assignee:          "101,103",
		Status:            model.TaskStatusTodo,
		CreateTime:        &createTime,
	})
	expectUserByID(mock, model.SysUser{UserID: 105, NickName: "赵六"})
	c := newTaskTestContext(&model.LoginUser{UserID: 101})
	err := svc.RemoveSign(c, "task_1", "105")
	if !errors.Is(err, service.ErrRemoveUserNotIn) {
		t.Errorf("RemoveSign err = %v, want ErrRemoveUserNotIn", err)
	}
}

// TestRemoveSign_AllMembersRemoved 验证减签后仍保留至少一名审批人（正常减签路径）
// assignee 为多成员列表，减掉非本人成员后仍剩本人，属合法减签
func TestRemoveSign_AllMembersRemoved(t *testing.T) {
	svc, mock := newSqlMockService(t)
	createTime := time.Now().Add(-10 * time.Minute)
	expectTaskByID(mock, model.Task{
		ID:                "task_1",
		ProcessInstanceID: "pi_1",
		TaskDefinitionKey: "task_apply",
		Name:              "申请",
		Assignee:          "101,103",
		Status:            model.TaskStatusTodo,
		CreateTime:        &createTime,
	})
	expectUserByID(mock, model.SysUser{UserID: 103, NickName: "王五"})
	// RemoveTaskAssignees 内部先回查 assignee 再在事务中 UPDATE
	mock.ExpectQuery(regexp.QuoteMeta("SELECT `assignee` FROM `wf_task` WHERE id = ? ORDER BY `wf_task`.`id` LIMIT ?")).
		WithArgs("task_1", 1).
		WillReturnRows(sqlmock.NewRows([]string{"assignee"}).AddRow("101,103"))
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `wf_task` SET `assignee`=? WHERE id = ?")).
		WithArgs("101", "task_1").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `wf_historic_activity`")).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	c := newTaskTestContext(&model.LoginUser{UserID: 101, NickName: "张三"})
	if err := svc.RemoveSign(c, "task_1", "103"); err != nil {
		t.Fatalf("RemoveSign err = %v", err)
	}
}

// TestTransferTask_BadAssigneeID 验证转办新办理人ID非法时报错（无需查用户库）
func TestTransferTask_BadAssigneeID(t *testing.T) {
	svc, mock := newSqlMockService(t)
	createTime := time.Now().Add(-10 * time.Minute)
	expectTaskByID(mock, model.Task{
		ID:                "task_1",
		ProcessInstanceID: "pi_1",
		TaskDefinitionKey: "task_apply",
		Name:              "申请",
		Assignee:          "101",
		Status:            model.TaskStatusTodo,
		CreateTime:        &createTime,
	})
	c := newTaskTestContext(&model.LoginUser{UserID: 101})
	err := svc.TransferTask(c, "task_1", "abc")
	if err == nil || err.Error() != "新办理人ID格式不正确" {
		t.Errorf("TransferTask err = %v, want 新办理人ID格式不正确", err)
	}
}

// TestTransferTask_UserNotFound 验证转办目标用户不存在时报错
func TestTransferTask_UserNotFound(t *testing.T) {
	svc, mock := newSqlMockService(t)
	createTime := time.Now().Add(-10 * time.Minute)
	expectTaskByID(mock, model.Task{
		ID:                "task_1",
		ProcessInstanceID: "pi_1",
		TaskDefinitionKey: "task_apply",
		Name:              "申请",
		Assignee:          "101",
		Status:            model.TaskStatusTodo,
		CreateTime:        &createTime,
	})
	expectUserNotFound(mock, 999)
	c := newTaskTestContext(&model.LoginUser{UserID: 101})
	err := svc.TransferTask(c, "task_1", "999")
	if err == nil || err.Error() != "新办理人不存在" {
		t.Errorf("TransferTask err = %v, want 新办理人不存在", err)
	}
}

// TestTransferTask_ToSelf 验证不能转办给自己
func TestTransferTask_ToSelf(t *testing.T) {
	svc, mock := newSqlMockService(t)
	createTime := time.Now().Add(-10 * time.Minute)
	expectTaskByID(mock, model.Task{
		ID:                "task_1",
		ProcessInstanceID: "pi_1",
		TaskDefinitionKey: "task_apply",
		Name:              "申请",
		Assignee:          "101",
		Status:            model.TaskStatusTodo,
		CreateTime:        &createTime,
	})
	expectUserByID(mock, model.SysUser{UserID: 101, NickName: "张三"})
	c := newTaskTestContext(&model.LoginUser{UserID: 101})
	err := svc.TransferTask(c, "task_1", "101")
	if err == nil || err.Error() != "不能转办给自己" {
		t.Errorf("TransferTask err = %v, want 不能转办给自己", err)
	}
}

// TestTransferTask_OK 验证正常转办
// 校验 UpdateTaskAssignee 的 UPDATE 被真实执行，且转办历史被写入
func TestTransferTask_OK(t *testing.T) {
	svc, mock := newSqlMockService(t)
	createTime := time.Now().Add(-10 * time.Minute)
	expectTaskByID(mock, model.Task{
		ID:                "task_1",
		ProcessInstanceID: "pi_1",
		TaskDefinitionKey: "task_apply",
		Name:              "申请",
		Assignee:          "101",
		Status:            model.TaskStatusTodo,
		CreateTime:        &createTime,
	})
	expectUserByID(mock, model.SysUser{UserID: 103, NickName: "王五"})
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `wf_task` SET `assignee`=? WHERE id = ?")).
		WithArgs("103", "task_1").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `wf_historic_activity`")).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	c := newTaskTestContext(&model.LoginUser{UserID: 101, NickName: "张三"})
	if err := svc.TransferTask(c, "task_1", "103"); err != nil {
		t.Fatalf("TransferTask err = %v", err)
	}
}

// TestDelegateTask_ToSelf 验证不能委派给自己
func TestDelegateTask_ToSelf(t *testing.T) {
	svc, mock := newSqlMockService(t)
	createTime := time.Now().Add(-10 * time.Minute)
	expectTaskByID(mock, model.Task{
		ID:                "task_1",
		ProcessInstanceID: "pi_1",
		TaskDefinitionKey: "task_apply",
		Name:              "申请",
		Assignee:          "101",
		Status:            model.TaskStatusTodo,
		CreateTime:        &createTime,
	})
	expectUserByID(mock, model.SysUser{UserID: 101, NickName: "张三"})
	c := newTaskTestContext(&model.LoginUser{UserID: 101})
	err := svc.DelegateTask(c, "task_1", "101")
	if err == nil || err.Error() != "不能委派给自己" {
		t.Errorf("DelegateTask err = %v, want 不能委派给自己", err)
	}
}

// TestDelegateTask_BadUserID 验证被委派人ID非法时报错（无需查用户库）
func TestDelegateTask_BadUserID(t *testing.T) {
	svc, mock := newSqlMockService(t)
	createTime := time.Now().Add(-10 * time.Minute)
	expectTaskByID(mock, model.Task{
		ID:                "task_1",
		ProcessInstanceID: "pi_1",
		TaskDefinitionKey: "task_apply",
		Name:              "申请",
		Assignee:          "101",
		Status:            model.TaskStatusTodo,
		CreateTime:        &createTime,
	})
	c := newTaskTestContext(&model.LoginUser{UserID: 101})
	err := svc.DelegateTask(c, "task_1", "abc")
	if err == nil || err.Error() != "被委派人ID格式不正确" {
		t.Errorf("DelegateTask err = %v, want 被委派人ID格式不正确", err)
	}
}

// TestDelegateTask_OK 验证正常委派
// 校验 UpdateTaskDelegate 的 UPDATE 被真实执行（owner/assignee/delegation_state），且委派历史被写入
func TestDelegateTask_OK(t *testing.T) {
	svc, mock := newSqlMockService(t)
	createTime := time.Now().Add(-10 * time.Minute)
	expectTaskByID(mock, model.Task{
		ID:                "task_1",
		ProcessInstanceID: "pi_1",
		TaskDefinitionKey: "task_apply",
		Name:              "申请",
		Assignee:          "101",
		Status:            model.TaskStatusTodo,
		CreateTime:        &createTime,
	})
	expectUserByID(mock, model.SysUser{UserID: 102, NickName: "李四"})
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `wf_task` SET `assignee`=?,`delegation_state`=?,`owner`=? WHERE id = ?")).
		WithArgs("102", 1, "101", "task_1").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `wf_historic_activity`")).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	c := newTaskTestContext(&model.LoginUser{UserID: 101, NickName: "张三"})
	if err := svc.DelegateTask(c, "task_1", "102"); err != nil {
		t.Fatalf("DelegateTask err = %v", err)
	}
}

// TestReturnTask_StatusError 验证已办任务不能退回
func TestReturnTask_StatusError(t *testing.T) {
	svc, mock := newSqlMockService(t)
	createTime := time.Now().Add(-10 * time.Minute)
	expectTaskByID(mock, model.Task{
		ID:                "task_1",
		ProcessInstanceID: "pi_1",
		TaskDefinitionKey: "task_apply",
		Name:              "申请",
		Assignee:          "101",
		Status:            model.TaskStatusDone,
		CreateTime:        &createTime,
	})
	c := newTaskTestContext(&model.LoginUser{UserID: 101})
	err := svc.ReturnTask(c, "task_1", "task_start", "请重填")
	if err == nil || err.Error() != "任务已被处理，不能重复审批" {
		t.Errorf("ReturnTask err = %v, want 任务已被处理", err)
	}
}

// TestRejectTask_StatusError 验证已办任务不能驳回
func TestRejectTask_StatusError(t *testing.T) {
	svc, mock := newSqlMockService(t)
	createTime := time.Now().Add(-10 * time.Minute)
	expectTaskByID(mock, model.Task{
		ID:                "task_1",
		ProcessInstanceID: "pi_1",
		TaskDefinitionKey: "task_apply",
		Name:              "申请",
		Assignee:          "101",
		Status:            model.TaskStatusDone,
		CreateTime:        &createTime,
	})
	c := newTaskTestContext(&model.LoginUser{UserID: 101})
	err := svc.RejectTask(c, "task_1", "不同意")
	if err == nil || err.Error() != "任务已被处理，不能重复审批" {
		t.Errorf("RejectTask err = %v, want 任务已被处理", err)
	}
}

// TestGetFinishedList_NotLogin 验证未登录时查询已办列表报错（getLoginUser 前置）
func TestGetFinishedList_NotLogin(t *testing.T) {
	svc, _ := newSqlMockService(t)
	c, _ := gin.CreateTestContext(nil)
	_, _, err := svc.GetFinishedList(c, "", 1, 10)
	if err == nil || err.Error() != "未登录" {
		t.Errorf("GetFinishedList err = %v, want 未登录", err)
	}
}
