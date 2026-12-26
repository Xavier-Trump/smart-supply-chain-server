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

const completedTaskSQL = "SELECT `proc_inst_id` FROM `wf_historic_activity` WHERE id = ? AND activity_type = ? AND end_time IS NOT NULL ORDER BY `wf_historic_activity`.`id` LIMIT ?"

// expectCompletedTaskInstanceID 预置已办活动编号对应的历史活动记录
func expectCompletedTaskInstanceID(mock sqlmock.Sqlmock, activityID, procInstID string) {
	mock.ExpectQuery(regexp.QuoteMeta(completedTaskSQL)).
		WithArgs(activityID, model.ActivityTypeUserTask, 1).
		WillReturnRows(sqlmock.NewRows([]string{"proc_inst_id"}).AddRow(procInstID))
}

// expectCompletedTaskNotFound 预置已办活动查询无匹配记录
func expectCompletedTaskNotFound(mock sqlmock.Sqlmock, activityID string) {
	mock.ExpectQuery(regexp.QuoteMeta(completedTaskSQL)).
		WithArgs(activityID, model.ActivityTypeUserTask, 1).
		WillReturnRows(sqlmock.NewRows([]string{"proc_inst_id"}))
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
	expectCompletedTaskNotFound(mock, "task_not_exist")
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

// TestGetTaskFormData_HistoryReadOnly 验证已办活动编号回显全部可见输入类型并保持只读
func TestGetTaskFormData_HistoryReadOnly(t *testing.T) {
	svc, mock := newFormSqlMockService(t)
	expectTaskByFormKeyNotFound(mock, "ha_done")
	expectCompletedTaskInstanceID(mock, "ha_done", "pi_done")
	const formJson = `{"widgetList":[
		{"id":"title","type":"input","options":{"label":"标题"}},
		{"id":"reason","type":"textarea","options":{"label":"事由"}},
		{"id":"amount","type":"number","options":{"label":"金额"}},
		{"id":"category","type":"select","options":{"label":"类型"}},
		{"id":"applyDate","type":"date","options":{"label":"日期"}},
		{"id":"urgent","type":"radio","options":{"label":"是否加急"}},
		{"id":"docs","type":"checkbox","options":{"label":"材料"}}
	]}`
	expectProcessVariables(mock, "pi_done", [][]string{
		{"pv_1", "pi_done", "formJson", formJson},
		{"pv_2", "pi_done", "title", "服务器采购"},
		{"pv_3", "pi_done", "reason", "补货"},
		{"pv_4", "pi_done", "amount", "12800"},
		{"pv_5", "pi_done", "category", "purchase"},
		{"pv_6", "pi_done", "applyDate", "2026-12-26"},
		{"pv_7", "pi_done", "urgent", "yes"},
		{"pv_8", "pi_done", "docs", `["invoice"]`},
		{"pv_9", "pi_done", "extra", "不在表单字段内"},
	})
	got, err := svc.GetTaskFormData("ha_done")
	if err != nil {
		t.Fatalf("GetTaskFormData err = %v", err)
	}
	if len(got) != 8 {
		t.Fatalf("返回字段数 = %d, want 8, got = %v", len(got), got)
	}
	want := map[string]interface{}{
		"title":     "服务器采购",
		"reason":    "补货",
		"amount":    float64(12800),
		"category":  "purchase",
		"applyDate": "2026-12-26",
		"urgent":    "yes",
	}
	for key, expected := range want {
		if got[key] != expected {
			t.Errorf("got[%s] = %#v, want %#v", key, got[key], expected)
		}
	}
	docs, ok := got["docs"].([]interface{})
	if !ok || len(docs) != 1 || docs[0] != "invoice" {
		t.Errorf("got[docs] = %#v, want [invoice]", got["docs"])
	}
	if _, exists := got["extra"]; exists {
		t.Errorf("非表单字段不应回显: %v", got["extra"])
	}
	formJSON, ok := got["formJson"].(map[string]interface{})
	if !ok {
		t.Fatalf("formJson 类型 = %T, want map[string]interface{}", got["formJson"])
	}
	widgets, ok := formJSON["widgetList"].([]interface{})
	if !ok || len(widgets) != 7 {
		t.Fatalf("widgetList = %#v, want 7 个部件", formJSON["widgetList"])
	}
	for _, raw := range widgets {
		widget := raw.(map[string]interface{})
		opts := widget["options"].(map[string]interface{})
		if opts["disabled"] != true {
			t.Errorf("部件 %v 的 options.disabled = %v, want true", widget["id"], opts["disabled"])
		}
	}
}

// TestGetTaskFormData_HistoryCardFields 验证卡片子字段被递归回显并保持只读，说明文字和容器变量隔离
func TestGetTaskFormData_HistoryCardFields(t *testing.T) {
	svc, mock := newFormSqlMockService(t)
	expectTaskByFormKeyNotFound(mock, "ha_card")
	expectCompletedTaskInstanceID(mock, "ha_card", "pi_card")
	const formJson = `{"widgetList":[
		{"id":"card1","type":"card","options":{"label":"基本信息"},"widgetList":[
			{"id":"itemName","type":"input","options":{"label":"物品"}},
			{"id":"quantity","type":"number"},
			{"id":"hiddenChild","type":"input","options":{"hidden":true}}
		]},
		{"id":"tip","type":"html-text","options":{"htmlContent":"<p>使用说明</p>"}},
		{"id":"reason","type":"textarea","options":{"label":"事由"}},
		{"id":"divider1","type":"divider","options":{}}
	]}`
	expectProcessVariables(mock, "pi_card", [][]string{
		{"pv_1", "pi_card", "formJson", formJson},
		{"pv_2", "pi_card", "card1", "容器自身变量"},
		{"pv_3", "pi_card", "itemName", "服务器"},
		{"pv_4", "pi_card", "quantity", "2"},
		{"pv_5", "pi_card", "hiddenChild", "隐藏子字段"},
		{"pv_6", "pi_card", "tip", "说明文字变量"},
		{"pv_7", "pi_card", "reason", "补货"},
		{"pv_8", "pi_card", "divider1", "非输入控件变量"},
	})
	got, err := svc.GetTaskFormData("ha_card")
	if err != nil {
		t.Fatalf("GetTaskFormData err = %v", err)
	}
	if len(got) != 4 || got["itemName"] != "服务器" || got["quantity"] != float64(2) || got["reason"] != "补货" {
		t.Fatalf("卡片子字段回显异常: %#v", got)
	}
	for _, skipped := range []string{"card1", "hiddenChild", "tip", "divider1"} {
		if _, exists := got[skipped]; exists {
			t.Errorf("不应回显 %s: %v", skipped, got[skipped])
		}
	}
	formJSON := got["formJson"].(map[string]interface{})
	widgets := formJSON["widgetList"].([]interface{})
	card := widgets[0].(map[string]interface{})
	if card["options"].(map[string]interface{})["disabled"] != true {
		t.Error("卡片容器未设置只读")
	}
	children := card["widgetList"].([]interface{})
	if len(children) != 3 {
		t.Fatalf("卡片子部件数 = %d, want 3", len(children))
	}
	for _, raw := range children {
		child := raw.(map[string]interface{})
		opts, ok := child["options"].(map[string]interface{})
		if !ok || opts["disabled"] != true {
			t.Errorf("子部件 %v 未设置只读: %#v", child["id"], child["options"])
		}
	}
	reason := widgets[2].(map[string]interface{})
	if reason["options"].(map[string]interface{})["disabled"] != true {
		t.Error("普通历史字段未设置只读")
	}
}

// TestGetTaskFormData_HistoryHiddenAndControlVariables 验证隐藏字段、保留标识和流程控制变量均不回显
func TestGetTaskFormData_HistoryHiddenAndControlVariables(t *testing.T) {
	svc, mock := newFormSqlMockService(t)
	expectTaskByFormKeyNotFound(mock, "ha_control")
	expectCompletedTaskInstanceID(mock, "ha_control", "pi_control")
	const formJson = `{"widgetList":[
		{"id":"reason","type":"input","options":{}},
		{"id":"secret","type":"input","options":{"hidden":true}},
		{"id":"hiddenCard","type":"card","options":{"hidden":true},"widgetList":[
			{"id":"hiddenCardChild","type":"input","options":{}}
		]},
		{"id":"INITIATOR","type":"input","options":{}},
		{"id":"formJson","type":"input","options":{}},
		{"id":"approval","type":"input","options":{}},
		{"id":"approvers","type":"input","options":{}},
		{"id":"__proto__","type":"input","options":{}},
		{"id":"constructor","type":"input","options":{}},
		{"id":"prototype","type":"input","options":{}}
	]}`
	expectProcessVariables(mock, "pi_control", [][]string{
		{"pv_1", "pi_control", "formJson", formJson},
		{"pv_2", "pi_control", "reason", "采购"},
		{"pv_3", "pi_control", "secret", "秘密"},
		{"pv_4", "pi_control", "hiddenCard", "隐藏卡片"},
		{"pv_5", "pi_control", "hiddenCardChild", "隐藏卡片子字段"},
		{"pv_6", "pi_control", "INITIATOR", "101"},
		{"pv_7", "pi_control", "approval", "102"},
		{"pv_8", "pi_control", "approvers", `["102"]`},
		{"pv_9", "pi_control", "__proto__", "x"},
		{"pv_10", "pi_control", "constructor", "y"},
		{"pv_11", "pi_control", "prototype", "z"},
		{"pv_12", "pi_control", "days", "3"},
	})
	got, err := svc.GetTaskFormData("ha_control")
	if err != nil {
		t.Fatalf("GetTaskFormData err = %v", err)
	}
	if len(got) != 2 || got["reason"] != "采购" {
		t.Fatalf("可见字段应仅有 reason 与 formJson: %#v", got)
	}
	for _, skipped := range []string{"secret", "hiddenCard", "hiddenCardChild", "INITIATOR", "approval", "approvers", "__proto__", "constructor", "prototype", "days"} {
		if _, exists := got[skipped]; exists {
			t.Errorf("控制或隐藏变量 %s 不应回显: %v", skipped, got[skipped])
		}
	}
	if _, ok := got["formJson"].(map[string]interface{}); !ok {
		t.Fatalf("formJson 被原始变量覆盖，类型 = %T", got["formJson"])
	}
}

// TestGetTaskFormData_HistoryEmptyForm 验证已办活动没有表单变量时返回空表单
func TestGetTaskFormData_HistoryEmptyForm(t *testing.T) {
	svc, mock := newFormSqlMockService(t)
	expectTaskByFormKeyNotFound(mock, "ha_empty")
	expectCompletedTaskInstanceID(mock, "ha_empty", "pi_empty")
	expectProcessVariables(mock, "pi_empty", nil)
	got, err := svc.GetTaskFormData("ha_empty")
	if err != nil {
		t.Fatalf("GetTaskFormData err = %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("空表单返回键数 = %d, want 1, got = %v", len(got), got)
	}
	formJSON, ok := got["formJson"].(map[string]interface{})
	if !ok {
		t.Fatalf("formJson 类型 = %T, want map[string]interface{}", got["formJson"])
	}
	widgets, ok := formJSON["widgetList"].([]interface{})
	if !ok || len(widgets) != 0 {
		t.Fatalf("空表单 widgetList = %#v, want 空切片", formJSON["widgetList"])
	}
}

// TestGetTaskFormData_HistoryQueryErrors 验证任务、历史活动与变量查询异常均保留原因并向上返回
func TestGetTaskFormData_HistoryQueryErrors(t *testing.T) {
	t.Run("任务查询异常", func(t *testing.T) {
		svc, mock := newFormSqlMockService(t)
		dbErr := errors.New("任务查询失败")
		mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `wf_task` WHERE id = ? ORDER BY `wf_task`.`id` LIMIT ?")).
			WithArgs("task_err", 1).
			WillReturnError(dbErr)
		got, err := svc.GetTaskFormData("task_err")
		if !errors.Is(err, dbErr) || errors.Is(err, service.ErrTaskNotFound) {
			t.Errorf("err = %v, want 包装任务查询异常", err)
		}
		if got != nil {
			t.Errorf("got = %v, want nil", got)
		}
	})
	t.Run("历史活动查询异常", func(t *testing.T) {
		svc, mock := newFormSqlMockService(t)
		dbErr := errors.New("历史活动查询失败")
		expectTaskByFormKeyNotFound(mock, "ha_err")
		mock.ExpectQuery(regexp.QuoteMeta(completedTaskSQL)).
			WithArgs("ha_err", model.ActivityTypeUserTask, 1).
			WillReturnError(dbErr)
		got, err := svc.GetTaskFormData("ha_err")
		if !errors.Is(err, dbErr) || errors.Is(err, service.ErrTaskNotFound) {
			t.Errorf("err = %v, want 包装历史活动查询异常", err)
		}
		if got != nil {
			t.Errorf("got = %v, want nil", got)
		}
	})
	t.Run("流程变量查询异常", func(t *testing.T) {
		svc, mock := newFormSqlMockService(t)
		dbErr := errors.New("流程变量查询失败")
		expectTaskByFormKeyNotFound(mock, "ha_vars_err")
		expectCompletedTaskInstanceID(mock, "ha_vars_err", "pi_vars_err")
		mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `wf_process_variable` WHERE proc_inst_id = ?")).
			WithArgs("pi_vars_err").
			WillReturnError(dbErr)
		got, err := svc.GetTaskFormData("ha_vars_err")
		if !errors.Is(err, dbErr) || errors.Is(err, service.ErrTaskNotFound) {
			t.Errorf("err = %v, want 包装流程变量查询异常", err)
		}
		if got != nil {
			t.Errorf("got = %v, want nil", got)
		}
	})
}

// TestGetTaskFormData_HistoryRejectsInvalidActivity 验证非法、非用户或未结束活动不能作为已办表单入口
func TestGetTaskFormData_HistoryRejectsInvalidActivity(t *testing.T) {
	for _, tc := range []struct {
		name   string
		taskID string
	}{
		{"空活动编号", ""},
		{"非用户活动", "start_event_1"},
		{"未结束用户活动", "pending_activity_1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc, mock := newFormSqlMockService(t)
			expectTaskByFormKeyNotFound(mock, tc.taskID)
			expectCompletedTaskNotFound(mock, tc.taskID)
			got, err := svc.GetTaskFormData(tc.taskID)
			if !errors.Is(err, service.ErrTaskNotFound) {
				t.Errorf("GetTaskFormData err = %v, want ErrTaskNotFound", err)
			}
			if got != nil {
				t.Errorf("GetTaskFormData = %v, want nil", got)
			}
		})
	}
}
