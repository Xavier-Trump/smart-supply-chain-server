// wf_regression_day12_test.go — Day 12 回归测试
// 覆盖两个已修复 bug：
//  1. wf_task/wf_historic_activity/wf_process_variable 的 id 列 varchar(64)→varchar(255)
//  2. （Bug 2 在 form_service_test.go 补测，见 TestGetTaskFormData_SameFormFieldNotOverwritten）
//
// Bug 1 的双重防线：
//   - 模型 gorm tag 断言：三个表的 ID 列必须声明为 varchar(255)
//   - CompleteTask 全链路 sqlmock：真实走 ID 生成逻辑，断言新生成 ID 前缀正确且长度不超 255
//     使用 39 字符流程实例ID，生成 ID 长度必然超过旧 varchar(64) 上限，还原线上故障场景
package service_test

import (
	"database/sql/driver"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
)

// procInstID 39 字符的流程实例ID（key_毫秒时间戳_uuid8 的真实格式）
// 用于构造超过旧 varchar(64) 上限的长 ID 场景
const procInstID = "day12_form_demo_1754991234567_a1b2c3d45"

// procDefID 流程定义ID（key:version:uuid8 格式）
const procDefID = "day12_form_demo:1:a1b2c3d4"

// =============================================================================
// Bug 1 防线一：模型 gorm tag 断言
// =============================================================================

// idGormTag 提取模型结构体字段的 gorm tag，未找到字段时返回空串
func idGormTag(v interface{}) string {
	t := reflect.TypeOf(v)
	field, ok := t.FieldByName("ID")
	if !ok {
		return ""
	}
	return field.Tag.Get("gorm")
}

// TestWfLongIDColumnWidth 断言三张长ID表的 id 列 gorm tag 均为 varchar(255)
// 回归 Bug 1：原先为 varchar(64)，task_/act_/var_ 前缀 + 39位实例ID + 节点ID + 纳秒时间戳会超长
func TestWfLongIDColumnWidth(t *testing.T) {
	tests := []struct {
		name string
		tag  string
	}{
		{"wf_task", idGormTag(model.Task{})},
		{"wf_historic_activity", idGormTag(model.HistoricActivity{})},
		{"wf_process_variable", idGormTag(model.ProcessVariable{})},
	}
	for _, tt := range tests {
		if !strings.Contains(tt.tag, "type:varchar(255)") {
			t.Errorf("%s 的 id 列 gorm tag = %q, 应包含 type:varchar(255)", tt.name, tt.tag)
		}
	}
}

// =============================================================================
// Bug 1 防线二：CompleteTask 全链路 ID 生成断言
// =============================================================================

// idCapture 捕获实际传入的 ID 参数并校验前缀，实现 sqlmock.Argument 接口
// 对任意字符串返回 true（让 mock 流程继续），前缀与长度断言在调用后统一执行
type idCapture struct {
	captured *string // 捕获到的实际 ID
	prefix   string  // 期望前缀
}

func (m *idCapture) Match(v driver.Value) bool {
	s, ok := v.(string)
	if !ok {
		return false
	}
	*m.captured = s
	return true
}

// TestCompleteTask_GeneratedLongIDs_OK 验证审批通过时新生成的 act/var ID 前缀正确且不超 255
// 回归 Bug 1：39 字符流程实例ID 场景下生成 ID 必然超 64，修复前会写库失败
// 覆盖三个生成点：审批历史 ID(act_...)、流程变量 ID(var_...)、流程结束历史 ID(act_..._end_)
func TestCompleteTask_GeneratedLongIDs_OK(t *testing.T) {
	svc, mock := newSqlMockService(t)
	createTime := time.Now().Add(-10 * time.Minute)
	taskID := "task_" + procInstID + "_task_approve_" + "1754991234567890123"

	// 1. 查询当前任务
	expectTaskByID(mock, model.Task{
		ID:                taskID,
		ProcessInstanceID: procInstID,
		TaskDefinitionKey: "task_approve",
		Name:              "总监审批",
		Assignee:          "101",
		Status:            model.TaskStatusTodo,
		CreateTime:        &createTime,
	})

	// 2. 在同一事务内锁定运行中的实例
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `wf_process_instance` WHERE id = ? ORDER BY `wf_process_instance`.`id` LIMIT ? FOR UPDATE")).
		WithArgs(procInstID, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "proc_def_id", "business_key", "start_user_id", "start_time", "end_time", "status", "delete_reason"}).
			AddRow(procInstID, procDefID, "", 101, &createTime, nil, model.InstanceStatusRunning, ""))
	// 3. 完成任务 → UPDATE wf_task
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `wf_task` SET `end_time`=?,`status`=? WHERE id = ? AND status = ? AND assignee = ? AND delegation_state = ?")).
		WithArgs(sqlmock.AnyArg(), model.TaskStatusDone, taskID, model.TaskStatusTodo, "101", model.DelegationNormal).
		WillReturnResult(sqlmock.NewResult(1, 1))

	// 4. 记录审批通过历史 → INSERT wf_historic_activity
	actID := ""
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `wf_historic_activity`")).
		WithArgs(&idCapture{captured: &actID, prefix: "act_" + procInstID + "_task_approve_"},
			procInstID, "task_approve", "总监审批", model.ActivityTypeUserTask, "101",
			sqlmock.AnyArg(), sqlmock.AnyArg(), "同意").
		WillReturnResult(sqlmock.NewResult(1, 1))

	// 5. 保存新传入流程变量 → INSERT wf_process_variable
	varID := ""
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `wf_process_variable`")).
		WithArgs(&idCapture{captured: &varID, prefix: "var_" + procInstID + "_amount_"},
			procInstID, "amount", "500").
		WillReturnResult(sqlmock.NewResult(1, 1))

	// 6. 合并全部流程变量（网关条件求值用）
	expectProcessVariables(mock, procInstID, [][]string{
		{"pv_1", procInstID, "amount", "500"},
	})

	// 7. 查询流程定义和其他待办
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `wf_process_definition` WHERE id = ? ORDER BY `wf_process_definition`.`id` LIMIT ?")).
		WithArgs(procDefID, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "process_key", "name", "version", "deployment_id", "bpmn_xml", "status", "create_time", "update_time"}).
			AddRow(procDefID, "day12_form_demo", "演示", 1, "deploy_1", bpmnXMLChain, model.ProcessStatusActive, nil, nil))

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `wf_task` WHERE proc_inst_id = ? AND status = ?")).
		WithArgs(procInstID, model.TaskStatusTodo).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	// 8. 无下一节点 → 结束流程实例（UPDATE）+ 记录结束历史（INSERT）
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `wf_process_instance` SET `end_time`=?,`status`=? WHERE id = ?")).
		WithArgs(sqlmock.AnyArg(), model.InstanceStatusCompleted, procInstID).
		WillReturnResult(sqlmock.NewResult(1, 1))
	endActID := ""
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `wf_historic_activity`")).
		WithArgs(&idCapture{captured: &endActID, prefix: "act_" + procInstID + "_end_"},
			procInstID, "__end__", "流程结束", model.ActivityTypeEndEvent, "",
			sqlmock.AnyArg(), sqlmock.AnyArg(), "").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	c := newTaskTestContext(&model.LoginUser{UserID: 101, NickName: "张三"})
	if err := svc.CompleteTask(c, taskID, "同意", map[string]interface{}{"amount": 500}); err != nil {
		t.Fatalf("CompleteTask err = %v", err)
	}

	// 统一断言三个新生成 ID：前缀正确、长度超过旧 varchar(64) 上限、且不超 varchar(255)
	for _, id := range []string{actID, varID, endActID} {
		if len(id) <= 64 {
			t.Errorf("生成的 ID %q 长度 %d 未超过旧 varchar(64) 上限，无法覆盖 Bug 1 场景", id, len(id))
		}
		if len(id) > 255 {
			t.Errorf("生成的 ID %q 长度 %d 超过 varchar(255) 上限", id, len(id))
		}
	}
	// 前缀逐一核对，防止节点ID/变量名拼接错误
	if !strings.HasPrefix(actID, "act_"+procInstID+"_task_approve_") {
		t.Errorf("审批历史 ID = %q, 前缀应为 act_%s_task_approve_", actID, procInstID)
	}
	if !strings.HasPrefix(varID, "var_"+procInstID+"_amount_") {
		t.Errorf("流程变量 ID = %q, 前缀应为 var_%s_amount_", varID, procInstID)
	}
	if !strings.HasPrefix(endActID, "act_"+procInstID+"_end_") {
		t.Errorf("结束历史 ID = %q, 前缀应为 act_%s_end_", endActID, procInstID)
	}
}
