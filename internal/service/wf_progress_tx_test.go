package service_test

import (
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"gorm.io/gorm"
)

// TestCompleteTask_Rollback 办理人已变化或历史写入失败，均不得继续创建下一个任务
func TestCompleteTask_Rollback(t *testing.T) {
	writeErr := errors.New("历史写入失败")
	for _, tt := range []struct {
		name string
		rows int64
		want error
	}{
		{"办理人发生变化", 0, gorm.ErrRecordNotFound},
		{"审批历史写入失败", 1, writeErr},
	} {
		t.Run(tt.name, func(t *testing.T) {
			svc, mock := newSqlMockService(t)
			expectTaskByID(mock, model.Task{ID: "t", ProcessInstanceID: "p", TaskDefinitionKey: "approve", Assignee: "101", Status: model.TaskStatusTodo})
			mock.ExpectBegin()
			mock.ExpectQuery("SELECT .* FROM `wf_process_instance` .* FOR UPDATE").WithArgs("p", 1).
				WillReturnRows(sqlmock.NewRows([]string{"id", "status"}).AddRow("p", model.InstanceStatusRunning))
			mock.ExpectExec(regexp.QuoteMeta("UPDATE `wf_task` SET `end_time`=?,`status`=? WHERE id = ? AND status = ? AND assignee = ? AND delegation_state = ?")).
				WithArgs(sqlmock.AnyArg(), model.TaskStatusDone, "t", model.TaskStatusTodo, "101", model.DelegationNormal).
				WillReturnResult(sqlmock.NewResult(1, tt.rows))
			if tt.rows > 0 {
				mock.ExpectExec("INSERT INTO `wf_historic_activity`").WillReturnError(writeErr)
			}
			mock.ExpectRollback()
			c := newTaskTestContext(&model.LoginUser{UserID: 101})
			if err := svc.CompleteTask(c, "t", "同意", nil); !errors.Is(err, tt.want) {
				t.Fatalf("审批错误 = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestPreviewNextNodes_FormChanges(t *testing.T) {
	svc, mock := newSqlMockService(t)
	expectTaskByID(mock, model.Task{ID: "t", ProcessInstanceID: "p", TaskDefinitionKey: "apply", Assignee: "101", Status: model.TaskStatusTodo})
	mock.ExpectQuery("SELECT .* FROM `wf_process_instance`").WithArgs("p", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "proc_def_id", "start_user_id"}).AddRow("p", "d", 101))
	expectProcessVariables(mock, "p", [][]string{{"v1", "p", "days", "2"}, {"v2", "p", "tags", `["urgent"]`}})
	graph := `<definitions><process id="leave">
 <startEvent id="start"/><userTask id="apply"/><exclusiveGateway id="route"/>
 <userTask id="manager" assignee="103"/><endEvent id="end"/>
 <sequenceFlow id="s1" sourceRef="apply" targetRef="route"/>
 <sequenceFlow id="s2" sourceRef="route" targetRef="manager"><conditionExpression>${days > 3 and INITIATOR == 101 and "urgent" in tags}</conditionExpression></sequenceFlow>
 <sequenceFlow id="s3" sourceRef="route" targetRef="end"/>
 </process></definitions>`
	mock.ExpectQuery("SELECT .* FROM `wf_process_definition`").WithArgs("d", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "bpmn_xml"}).AddRow("d", graph))
	mock.ExpectQuery("SELECT .* FROM `wf_task`").WithArgs("p", model.TaskStatusTodo).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("t"))
	c := newTaskTestContext(&model.LoginUser{UserID: 101})
	c.Set("previewVariables", map[string]interface{}{"days": float64(5), "INITIATOR": float64(999)})
	nodes, err := svc.PreviewNextNodes(c, "t")
	if err != nil || len(nodes) != 1 || nodes[0].Assignee != "103" {
		t.Fatalf("预览 = %v, %v", nodes, err)
	}
}

func TestGetFlowRecord_OnlyRealPendingTasks(t *testing.T) {
	svc, mock := newSqlMockService(t)
	now := time.Now()
	mock.ExpectQuery("SELECT .* FROM `wf_process_instance`").WithArgs("p", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("p"))
	mock.ExpectQuery("SELECT .* FROM `wf_historic_activity`").WithArgs("p").
		WillReturnRows(sqlmock.NewRows([]string{"id", "activity_type", "start_time", "end_time"}).
			AddRow("stale", model.ActivityTypeUserTask, now, nil).
			AddRow("done", model.ActivityTypeUserTask, now, now))
	mock.ExpectQuery("SELECT .* FROM `wf_task`").WithArgs("p", model.TaskStatusTodo).
		WillReturnRows(sqlmock.NewRows([]string{"id", "create_time"}).AddRow("pending", now.Add(time.Minute)))
	records, err := svc.GetFlowRecord("p")
	if err != nil || len(records) != 2 || records[0].TaskID != "pending" || records[0].FinishTime != nil || records[1].TaskID != "done" {
		t.Fatalf("流转记录 = %v, %v", records, err)
	}
}
