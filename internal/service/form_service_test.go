// form_service_test.go — Day 11.7 动态表单 service 层边界测试
// 覆盖 11.2/11.3/11.5/11.6 新增的 GetStartFormData 与 GetTaskFormData 全部分支
// 原则：不连数据库。凡依赖 repo 的用例均通过 go-sqlmock 构造内存 SQL 模拟
package service_test

import (
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// =============================================================================
// 公共构造：sqlmock 内存库 + FormService
// =============================================================================

// newFormSqlMockService 构造带内存 sqlmock 的 FormService 及全部 5 个仓库
// 测试结束时自动校验 mock 期望是否全部命中并关闭数据库
func newFormSqlMockService(t *testing.T) (*service.FormService, sqlmock.Sqlmock) {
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
	svc := service.NewFormService(
		repository.NewFormRepo(gormDB),
		repository.NewDeployFormRepo(gormDB),
		repository.NewWfTaskRepo(gormDB),
		repository.NewWfInstanceRepo(gormDB),
		repository.NewWfDefinitionRepo(gormDB),
	)
	return svc, mock
}

// expectDeployFormByDeployID 预置 sys_deploy_form 表按 deploy_id 查询的单行结果
// LIMIT 由 gorm 参数化（LIMIT ?），正则中用 \? 匹配
func expectDeployFormByDeployID(mock sqlmock.Sqlmock, deployID string, formID uint) {
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `sys_deploy_form` WHERE deploy_id = ? ORDER BY `sys_deploy_form`.`id` LIMIT ?")).
		WithArgs(deployID, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "form_id", "deploy_id"}).
			AddRow(1, formID, deployID))
}

// expectDeployFormNotFound 预置 sys_deploy_form 表按 deploy_id 查询无结果
func expectDeployFormNotFound(mock sqlmock.Sqlmock, deployID string) {
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `sys_deploy_form` WHERE deploy_id = ? ORDER BY `sys_deploy_form`.`id` LIMIT ?")).
		WithArgs(deployID, 1).
		WillReturnError(gorm.ErrRecordNotFound)
}

// expectFormByID 预置 sys_form 表按 form_id 查询的单行结果
// 列顺序与 model.Form 的字段一致：form_id, form_name, form_content, create_time, update_time
func expectFormByID(mock sqlmock.Sqlmock, formID uint, content string) {
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `sys_form` WHERE form_id = ? ORDER BY `sys_form`.`form_id` LIMIT ?")).
		WithArgs(formID, 1).
		WillReturnRows(sqlmock.NewRows([]string{"form_id", "form_name", "form_content", "create_time", "update_time"}).
			AddRow(formID, "报销单", content, nil, nil))
}

// expectFormNotFound 预置 sys_form 表按 form_id 查询无结果
func expectFormNotFound(mock sqlmock.Sqlmock, formID uint) {
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `sys_form` WHERE form_id = ? ORDER BY `sys_form`.`form_id` LIMIT ?")).
		WithArgs(formID, 1).
		WillReturnError(gorm.ErrRecordNotFound)
}

// expectTaskByFormKey 预置 wf_task 表按 id 查询的单行结果（含 form_key 列）
func expectTaskByFormKey(mock sqlmock.Sqlmock, taskID string, procInstID string, formKey string) {
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `wf_task` WHERE id = ? ORDER BY `wf_task`.`id` LIMIT ?")).
		WithArgs(taskID, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "proc_inst_id", "task_def_key", "name", "assignee", "owner", "delegation_state", "candidates", "form_key", "status", "create_time", "end_time"}).
			AddRow(taskID, procInstID, "task_apply", "申请", "101", "", 0, "", formKey, model.TaskStatusTodo, time.Now(), nil))
}

// expectTaskByFormKeyNotFound 预置 wf_task 表按 id 查询无结果
func expectTaskByFormKeyNotFound(mock sqlmock.Sqlmock, taskID string) {
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `wf_task` WHERE id = ? ORDER BY `wf_task`.`id` LIMIT ?")).
		WithArgs(taskID, 1).
		WillReturnError(gorm.ErrRecordNotFound)
}

// expectProcessVariables 预置 wf_process_variable 表按 proc_inst_id 查询的全部变量行
func expectProcessVariables(mock sqlmock.Sqlmock, procInstID string, rows [][]string) {
	expect := mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `wf_process_variable` WHERE proc_inst_id = ?")).
		WithArgs(procInstID)
	rs := sqlmock.NewRows([]string{"id", "proc_inst_id", "name", "value"})
	for _, row := range rows {
		rs.AddRow(row[0], row[1], row[2], row[3])
	}
	expect.WillReturnRows(rs)
}

// =============================================================================
// GetStartFormData 用例
// =============================================================================

// TestGetStartFormData_EmptyDeployID 验证 deployId 为空时返回 ErrDeployIDRequired
func TestGetStartFormData_EmptyDeployID(t *testing.T) {
	svc, _ := newFormSqlMockService(t)
	got, err := svc.GetStartFormData("")
	if !errors.Is(err, service.ErrDeployIDRequired) {
		t.Errorf("GetStartFormData(\"\") err = %v, want ErrDeployIDRequired", err)
	}
	if got != nil {
		t.Errorf("GetStartFormData(\"\") = %v, want nil", got)
	}
}

// TestGetStartFormData_NotMounted 验证流程定义未挂载表单时返回 ErrFormNotConfigured
func TestGetStartFormData_NotMounted(t *testing.T) {
	svc, mock := newFormSqlMockService(t)
	expectDeployFormNotFound(mock, "deploy_1")
	got, err := svc.GetStartFormData("deploy_1")
	if !errors.Is(err, service.ErrFormNotConfigured) {
		t.Errorf("GetStartFormData err = %v, want ErrFormNotConfigured", err)
	}
	if got != nil {
		t.Errorf("GetStartFormData = %v, want nil", got)
	}
}

// TestGetStartFormData_FormNotFound 验证挂载记录存在但表单模板被删时返回 ErrFormNotFound
func TestGetStartFormData_FormNotFound(t *testing.T) {
	svc, mock := newFormSqlMockService(t)
	expectDeployFormByDeployID(mock, "deploy_1", 99)
	expectFormNotFound(mock, 99)
	got, err := svc.GetStartFormData("deploy_1")
	if !errors.Is(err, service.ErrFormNotFound) {
		t.Errorf("GetStartFormData err = %v, want ErrFormNotFound", err)
	}
	if got != nil {
		t.Errorf("GetStartFormData = %v, want nil", got)
	}
}

// TestGetStartFormData_InvalidJSON 验证表单内容为非法 JSON 时返回 ErrFormJSONInvalid
func TestGetStartFormData_InvalidJSON(t *testing.T) {
	svc, mock := newFormSqlMockService(t)
	expectDeployFormByDeployID(mock, "deploy_1", 1)
	expectFormByID(mock, 1, "not-json")
	got, err := svc.GetStartFormData("deploy_1")
	if !errors.Is(err, service.ErrFormJSONInvalid) {
		t.Errorf("GetStartFormData err = %v, want ErrFormJSONInvalid", err)
	}
	if got != nil {
		t.Errorf("GetStartFormData = %v, want nil", got)
	}
}

// TestGetStartFormData_OK 验证正常返回解析后的表单内容 map
func TestGetStartFormData_OK(t *testing.T) {
	svc, mock := newFormSqlMockService(t)
	const formContent = `{"widgetList":[{"id":"reason","type":"input"}]}`
	expectDeployFormByDeployID(mock, "deploy_1", 1)
	expectFormByID(mock, 1, formContent)
	got, err := svc.GetStartFormData("deploy_1")
	if err != nil {
		t.Fatalf("GetStartFormData err = %v", err)
	}
	widgets, ok := got["widgetList"].([]interface{})
	if !ok {
		t.Fatalf("widgetList 类型 = %T, want []interface{}", got["widgetList"])
	}
	if len(widgets) != 1 {
		t.Errorf("widgetList 长度 = %d, want 1", len(widgets))
	}
}

// =============================================================================
// GetTaskFormData 用例
// =============================================================================

// TestGetTaskFormData_TaskNotFound 验证任务不存在时返回 ErrTaskNotFound 哨兵
func TestGetTaskFormData_TaskNotFound(t *testing.T) {
	svc, mock := newFormSqlMockService(t)
	expectTaskByFormKeyNotFound(mock, "task_not_exist")
	got, err := svc.GetTaskFormData("task_not_exist")
	if !errors.Is(err, service.ErrTaskNotFound) {
		t.Errorf("GetTaskFormData err = %v, want ErrTaskNotFound", err)
	}
	if got != nil {
		t.Errorf("GetTaskFormData = %v, want nil", got)
	}
}

// TestGetTaskFormData_NoFormKey_NoHistory 验证任务无 formKey 且无 formJson 变量时返回空表单
func TestGetTaskFormData_NoFormKey_NoHistory(t *testing.T) {
	svc, mock := newFormSqlMockService(t)
	expectTaskByFormKey(mock, "task_1", "pi_1", "")
	expectProcessVariables(mock, "pi_1", nil)
	got, err := svc.GetTaskFormData("task_1")
	if err != nil {
		t.Fatalf("GetTaskFormData err = %v", err)
	}
	formJSON, ok := got["formJson"].(map[string]interface{})
	if !ok {
		t.Fatalf("formJson 类型 = %T, want map[string]interface{}", got["formJson"])
	}
	widgets, ok := formJSON["widgetList"].([]interface{})
	if !ok {
		t.Fatalf("widgetList 类型 = %T, want []interface{}", formJSON["widgetList"])
	}
	if len(widgets) != 0 {
		t.Errorf("widgetList 长度 = %d, want 0", len(widgets))
	}
}

// TestGetTaskFormData_HistoryDisabled 验证历史字段 options.disabled 被置为 true（只读保护）
func TestGetTaskFormData_HistoryDisabled(t *testing.T) {
	svc, mock := newFormSqlMockService(t)
	expectTaskByFormKey(mock, "task_1", "pi_1", "")
	expectProcessVariables(mock, "pi_1", [][]string{
		{"pv_1", "pi_1", "formJson", `{"widgetList":[{"id":"reason","options":{"required":true}}]}`},
	})
	got, err := svc.GetTaskFormData("task_1")
	if err != nil {
		t.Fatalf("GetTaskFormData err = %v", err)
	}
	formJSON := got["formJson"].(map[string]interface{})
	widgets := formJSON["widgetList"].([]interface{})
	if len(widgets) != 1 {
		t.Fatalf("widgetList 长度 = %d, want 1", len(widgets))
	}
	opts := widgets[0].(map[string]interface{})["options"].(map[string]interface{})
	if opts["disabled"] != true {
		t.Errorf("历史字段 disabled = %v, want true", opts["disabled"])
	}
}

// TestGetTaskFormData_FormKeyInvalid 验证任务 formKey 非数字时返回 ErrTaskFormKeyEmpty
// 无需查表单表，仅执行任务与流程变量查询
func TestGetTaskFormData_FormKeyInvalid(t *testing.T) {
	svc, mock := newFormSqlMockService(t)
	expectTaskByFormKey(mock, "task_1", "pi_1", "abc")
	expectProcessVariables(mock, "pi_1", nil)
	got, err := svc.GetTaskFormData("task_1")
	if !errors.Is(err, service.ErrTaskFormKeyEmpty) {
		t.Errorf("GetTaskFormData err = %v, want ErrTaskFormKeyEmpty", err)
	}
	if got != nil {
		t.Errorf("GetTaskFormData = %v, want nil", got)
	}
}

// TestGetTaskFormData_NewFormNotFound 验证任务绑定的新表单不存在时返回 ErrFormNotFound
func TestGetTaskFormData_NewFormNotFound(t *testing.T) {
	svc, mock := newFormSqlMockService(t)
	expectTaskByFormKey(mock, "task_1", "pi_1", "99")
	expectProcessVariables(mock, "pi_1", nil)
	expectFormNotFound(mock, 99)
	got, err := svc.GetTaskFormData("task_1")
	if !errors.Is(err, service.ErrFormNotFound) {
		t.Errorf("GetTaskFormData err = %v, want ErrFormNotFound", err)
	}
	if got != nil {
		t.Errorf("GetTaskFormData = %v, want nil", got)
	}
}

// TestGetTaskFormData_NewFormInvalidJSON 验证新表单内容非法时返回 ErrFormJSONInvalid
func TestGetTaskFormData_NewFormInvalidJSON(t *testing.T) {
	svc, mock := newFormSqlMockService(t)
	expectTaskByFormKey(mock, "task_1", "pi_1", "1")
	expectProcessVariables(mock, "pi_1", nil)
	expectFormByID(mock, 1, "not-json")
	got, err := svc.GetTaskFormData("task_1")
	if !errors.Is(err, service.ErrFormJSONInvalid) {
		t.Errorf("GetTaskFormData err = %v, want ErrFormJSONInvalid", err)
	}
	if got != nil {
		t.Errorf("GetTaskFormData = %v, want nil", got)
	}
}

// TestGetTaskFormData_SameFormFieldNotOverwritten Day12 回归：新表单字段ID与历史字段重叠时不覆盖历史值
// 历史变量里 title="采购服务器申请"，新表单（与发起节点同表单）也含 title 字段
// 断言返回的 title 仍为历史字符串而非 nil（修复前第 6.d 步 allVars[fid]=nil 会覆盖历史值）
func TestGetTaskFormData_SameFormFieldNotOverwritten(t *testing.T) {
	svc, mock := newFormSqlMockService(t)
	// 审批节点 formKey 绑定与发起节点相同的表单（formID=2）
	expectTaskByFormKey(mock, "task_1", "pi_1", "2")
	// 历史变量：formJson（历史表单）+ title（发起时已填字段，与审批节点表单字段重叠）
	expectProcessVariables(mock, "pi_1", [][]string{
		{"pv_1", "pi_1", "formJson", `{"widgetList":[{"id":"title","options":{"required":true}}]}`},
		{"pv_2", "pi_1", "title", "采购服务器申请"},
	})
	// 审批节点新表单含与历史重叠的 title 字段 + 全新的 remark 字段
	const formContent = `{"widgetList":[{"id":"title","type":"input"},{"id":"remark","type":"textarea"}]}`
	expectFormByID(mock, 2, formContent)
	got, err := svc.GetTaskFormData("task_1")
	if err != nil {
		t.Fatalf("GetTaskFormData err = %v", err)
	}
	// 历史已填值不被预置 null 覆盖
	if got["title"] != "采购服务器申请" {
		t.Errorf("title 变量 = %v, want 采购服务器申请（历史值不应被覆盖）", got["title"])
	}
	// 历史变量中不存在的新字段仍预置为 nil（图片上传组件兼容）
	if got["remark"] != nil {
		t.Errorf("remark 变量 = %v, want nil", got["remark"])
	}
	// 合并后的 widgetList = 历史 title + 新表单 title + remark（字段允许重叠，历史只读保护后叠加）
	formJSON := got["formJson"].(map[string]interface{})
	widgets := formJSON["widgetList"].([]interface{})
	if len(widgets) != 3 {
		t.Errorf("widgetList 长度 = %d, want 3", len(widgets))
	}
}

// TestGetTaskFormData_MergeOK 验证历史字段与新表单字段合并
// 1 个历史字段（disabled=true） + 2 个新字段 → widgetList 长度 3
// 新字段在流程变量里预置为 null，formJson 为嵌套 map 而非字符串
func TestGetTaskFormData_MergeOK(t *testing.T) {
	svc, mock := newFormSqlMockService(t)
	expectTaskByFormKey(mock, "task_1", "pi_1", "2")
	expectProcessVariables(mock, "pi_1", [][]string{
		{"pv_1", "pi_1", "formJson", `{"widgetList":[{"id":"reason","options":{"required":true}}]}`},
	})
	const formContent = `{"widgetList":[{"id":"amount","type":"number"},{"id":"remark","type":"textarea"}]}`
	expectFormByID(mock, 2, formContent)
	got, err := svc.GetTaskFormData("task_1")
	if err != nil {
		t.Fatalf("GetTaskFormData err = %v", err)
	}
	formJSON, ok := got["formJson"].(map[string]interface{})
	if !ok {
		t.Fatalf("formJson 类型 = %T, want map[string]interface{}", got["formJson"])
	}
	widgets := formJSON["widgetList"].([]interface{})
	if len(widgets) != 3 {
		t.Fatalf("widgetList 长度 = %d, want 3", len(widgets))
	}
	// 历史字段只读保护生效
	opts := widgets[0].(map[string]interface{})["options"].(map[string]interface{})
	if opts["disabled"] != true {
		t.Errorf("历史字段 disabled = %v, want true", opts["disabled"])
	}
	// 新字段变量预置为 null
	if got["amount"] != nil {
		t.Errorf("amount 变量 = %v, want nil", got["amount"])
	}
	if got["remark"] != nil {
		t.Errorf("remark 变量 = %v, want nil", got["remark"])
	}
	// formJson 键的值是嵌套 map 而非字符串
	if _, ok := got["formJson"].(map[string]interface{}); !ok {
		t.Errorf("got[formJson] 类型 = %T, want map[string]interface{}", got["formJson"])
	}
}
