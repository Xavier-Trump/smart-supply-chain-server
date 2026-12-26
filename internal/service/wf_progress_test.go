package service

import (
	"strings"
	"testing"
	"time"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/bpmn"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
)

func TestStartUserTasks_ExclusiveGateway(t *testing.T) {
	graph, err := bpmn.Parse(`<definitions><process id="leave">
 <startEvent id="start"/>
 <userTask id="apply" assignee="${INITIATOR}"/>
 <exclusiveGateway id="route"/>
 <userTask id="normal" assignee="102"/>
 <userTask id="urgent" dataType="dynamic"/>
 <sequenceFlow id="s1" sourceRef="start" targetRef="apply"/>
 <sequenceFlow id="s2" sourceRef="apply" targetRef="route"/>
 <sequenceFlow id="fallback" sourceRef="route" targetRef="normal"/>
 <sequenceFlow id="condition" sourceRef="route" targetRef="urgent"><conditionExpression>${days > 3}</conditionExpression></sequenceFlow>
 </process></definitions>`)
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		days           float64
		node, assignee string
	}{
		{1, "normal", "102"}, {5, "urgent", "103"},
	} {
		env := map[string]interface{}{"days": tt.days, "approval": "103"}
		skipped, nodes, err := startUserTasks(graph, env)
		if err != nil || skipped == nil || skipped.ID != "apply" || len(nodes) != 1 || nodes[0].ID != tt.node {
			t.Fatalf("发起 %v 天得到 %v, %v, %v", tt.days, skipped, nodes, err)
		}
		info, err := nodeAssignments(nodes, env, env, nil)
		if err != nil || info[0].Assignee != tt.assignee {
			t.Fatalf("审批人 = %v, %v", info, err)
		}
	}
	// 实际办理人和动态审批任务即使位于首个节点也应进入待办
	first := graph.GetFlowElement("apply")
	for _, assignee := range []string{"102", ""} {
		first.Assignee = assignee
		if assignee == "" {
			first.DataType = bpmn.DataTypeDynamic
		}
		skipped, nodes, err := startUserTasks(graph, nil)
		if err != nil || skipped != nil || len(nodes) != 1 || nodes[0] != first {
			t.Fatalf("首个审批节点被误跳过: %v, %v", nodes, err)
		}
	}
}

func TestNodeAssignments_CandidatesAndCollection(t *testing.T) {
	nodes := []*bpmn.FlowElement{
		{UserType: bpmn.UserTypeCandidateGroups, DataType: bpmn.DataTypeDynamic},
		{MultiInstance: &bpmn.MultiInstanceLoopCharacteristics{Collection: "${approvers}"}},
	}
	env := map[string]interface{}{"approval": "2,3", "approvers": []interface{}{float64(105), "106", "105"}}
	info, err := nodeAssignments(nodes, env, env, func(role string) []string { return []string{"10" + role, "101"} })
	if err != nil || len(info) != 2 || info[0].Candidates != "102,101,103" || info[1].Vars != "approvers" || info[1].Assignee != "105,106" {
		t.Fatalf("选人结果 = %+v, %v", info, err)
	}
}

func TestNextUserTasks_JoinAndCycle(t *testing.T) {
	graph, err := bpmn.Parse(`<definitions><process id="parallel">
 <startEvent id="start"/>
 <userTask id="a"/><userTask id="b"/><userTask id="c"/>
 <parallelGateway id="join"/><userTask id="last"/>
 <sequenceFlow id="s1" sourceRef="a" targetRef="join"/>
 <sequenceFlow id="s2" sourceRef="b" targetRef="c"/>
 <sequenceFlow id="s3" sourceRef="c" targetRef="join"/>
 <sequenceFlow id="s4" sourceRef="join" targetRef="last"/>
 </process></definitions>`)
	if err != nil {
		t.Fatal(err)
	}
	nodes, err := nextUserTasks(graph, "a", nil, []model.Task{{TaskDefinitionKey: "b"}})
	if err != nil || len(nodes) != 0 {
		t.Fatalf("并行分支未完成时提前推进: %v, %v", nodes, err)
	}
	nodes, err = nextUserTasks(graph, "c", nil, nil)
	if err != nil || len(nodes) != 1 || nodes[0].ID != "last" {
		t.Fatalf("并行分支完成后未汇合: %v, %v", nodes, err)
	}
	graph.GetSequenceFlow("s4").TargetRef = "join"
	if _, err := nextUserTasks(graph, "a", nil, nil); err == nil {
		t.Fatal("网关循环没有返回错误")
	}
}

// TestVisitedParents_IgnoresTransferDelegateResolve 验证当前节点的转办、委派和归还记录不干扰父节点定位
func TestVisitedParents_IgnoresTransferDelegateResolve(t *testing.T) {
	ended := time.Now()
	currentID := "task_review"
	parentIDSet := map[string]bool{"task_apply": true}
	history := []model.HistoricActivity{
		{ActivityID: "start", ActivityType: model.ActivityTypeStartEvent},
		{ActivityID: "task_apply", ActivityType: model.ActivityTypeUserTask, EndTime: &ended},
		{ActivityID: currentID, ActivityType: model.ActivityTypeUserTask},
		{ActivityID: currentID, ActivityType: model.ActivityTypeUserTask, EndTime: &ended, Comment: "张三 将任务转办给 李四"},
		{ActivityID: currentID, ActivityType: model.ActivityTypeUserTask, EndTime: &ended, Comment: "张三 将任务委派给 李四"},
		{ActivityID: currentID, ActivityType: model.ActivityTypeUserTask, EndTime: &ended, Comment: "任务由 李四 归还给原办理人"},
	}

	got := visitedParents(history, currentID, parentIDSet)
	if len(got) != 1 || got[0] != "task_apply" {
		t.Fatalf("visitedParents = %v, want [task_apply]", got)
	}
}

// TestVisitedParents_StopsAtPreviousRound 验证遇到上一轮当前节点后不再收集更早的父节点
func TestVisitedParents_StopsAtPreviousRound(t *testing.T) {
	ended := time.Now()
	currentID := "task_review"
	parentIDSet := map[string]bool{
		"task_old":    true,
		"task_recent": true,
	}
	history := []model.HistoricActivity{
		{ActivityID: "task_old", ActivityType: model.ActivityTypeUserTask, EndTime: &ended},
		{ActivityID: currentID, ActivityType: model.ActivityTypeUserTask},
		{ActivityID: "task_recent", ActivityType: model.ActivityTypeUserTask, EndTime: &ended},
		{ActivityID: currentID, ActivityType: model.ActivityTypeUserTask},
	}

	got := visitedParents(history, currentID, parentIDSet)
	if len(got) != 1 || got[0] != "task_recent" {
		t.Fatalf("visitedParents = %v, want [task_recent]", got)
	}
}

// TestNodeAssignments_DynamicSelectionOnly 验证动态指派和会签集合只读取本次选择
func TestNodeAssignments_DynamicSelectionOnly(t *testing.T) {
	nodes := []*bpmn.FlowElement{
		{ID: "dynamic", Name: "动态审批", UserType: bpmn.UserTypeAssignee, DataType: bpmn.DataTypeDynamic},
		{
			ID:            "countersign",
			Name:          "多人会签",
			MultiInstance: &bpmn.MultiInstanceLoopCharacteristics{Collection: "${approvers}"},
		},
	}
	history := map[string]interface{}{
		"approval":  "101",
		"approvers": []interface{}{"201", "202"},
	}

	got, err := nodeAssignments(nodes, history, nil, nil)
	if err != nil {
		t.Fatalf("nodeAssignments 未选择时报错: %v", err)
	}
	if len(got) != 2 || got[0].Assignee != "" || got[1].Assignee != "" {
		t.Fatalf("未选择时不应继承历史指派: %+v", got)
	}
	if got[1].Type != "multiInstance" || got[1].Vars != "approvers" {
		t.Fatalf("会签节点信息 = %+v", got[1])
	}

	selected := map[string]interface{}{
		"approval":  "103",
		"approvers": []interface{}{"203", "204", "203"},
	}
	got, err = nodeAssignments(nodes, history, selected, nil)
	if err != nil || got[0].Assignee != "103" || got[1].Assignee != "203,204" {
		t.Fatalf("本次选择未生效: %+v, %v", got, err)
	}

	reselected := map[string]interface{}{
		"approval":  "104",
		"approvers": []interface{}{"205"},
	}
	got, err = nodeAssignments(nodes, history, reselected, nil)
	if err != nil || got[0].Assignee != "104" || got[1].Assignee != "205" {
		t.Fatalf("重新选择未生效: %+v, %v", got, err)
	}
}

// TestCheckMultiInstance_RejectsUnsupportedModes 验证带完成条件或串行会签明确拒绝
func TestCheckMultiInstance_RejectsUnsupportedModes(t *testing.T) {
	tests := []struct {
		name string
		loop *bpmn.MultiInstanceLoopCharacteristics
		want string
	}{
		{
			name: "串行会签",
			loop: &bpmn.MultiInstanceLoopCharacteristics{IsSequential: true, Collection: "${approvers}"},
			want: "串行会签",
		},
		{
			name: "会签完成条件",
			loop: &bpmn.MultiInstanceLoopCharacteristics{
				Collection:          "${approvers}",
				CompletionCondition: "${nrOfCompletedInstances >= 2}",
			},
			want: "会签完成条件",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node := &bpmn.FlowElement{ID: "countersign", Name: "多人会签", MultiInstance: tt.loop}
			err := checkMultiInstance(node)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("checkMultiInstance err = %v, want 包含 %q", err, tt.want)
			}

			_, err = nodeAssignments(
				[]*bpmn.FlowElement{node},
				nil,
				map[string]interface{}{"approvers": []interface{}{"101"}},
				nil,
			)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("nodeAssignments err = %v, want 包含 %q", err, tt.want)
			}
		})
	}
}
