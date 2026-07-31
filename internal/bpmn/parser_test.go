package bpmn

import (
	"fmt"
	"testing"
)

// TestParse_FlowableFormat 验证 flowable: 命名空间前缀格式的解析
// 这是 bpmn-js 实际生成的格式——审批人信息使用 flowable:assignee 等属性
func TestParse_FlowableFormat(t *testing.T) {
	xmlContent := `<?xml version="1.0" encoding="UTF-8"?>
<definitions xmlns="http://www.omg.org/spec/BPMN/20100524/MODEL"
             xmlns:flowable="http://flowable.org/bpmn"
             xmlns:bpmndi="http://www.omg.org/spec/BPMN/20100524/DI">
  <process id="leaveProcess" name="请假流程">
    <startEvent id="start" name="开始" />
    <userTask id="task_apply" name="填写请假单"
              flowable:assignee="${INITIATOR}"
              flowable:userType="assignee"
              flowable:dataType="fixed" />
    <exclusiveGateway id="gateway_days" name="判断天数" />
    <userTask id="task_manager" name="部门经理审批"
              flowable:candidateGroups="dept_manager"
              flowable:userType="candidateGroups"
              flowable:dataType="fixed" />
    <userTask id="task_boss" name="总经理审批"
              flowable:assignee="admin"
              flowable:userType="assignee"
              flowable:dataType="fixed" />
    <endEvent id="end" name="结束" />
    <sequenceFlow id="flow1" sourceRef="start" targetRef="task_apply" />
    <sequenceFlow id="flow2" sourceRef="task_apply" targetRef="gateway_days" />
    <sequenceFlow id="flow3" sourceRef="gateway_days" targetRef="task_manager">
      <conditionExpression>${days &lt;= 3}</conditionExpression>
    </sequenceFlow>
    <sequenceFlow id="flow4" sourceRef="gateway_days" targetRef="task_boss">
      <conditionExpression>${days &gt; 3}</conditionExpression>
    </sequenceFlow>
    <sequenceFlow id="flow5" sourceRef="task_manager" targetRef="end" />
    <sequenceFlow id="flow6" sourceRef="task_boss" targetRef="end" />
  </process>
</definitions>`

	model, err := Parse(xmlContent)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}

	if model.ProcessID != "leaveProcess" {
		t.Errorf("流程ID = %q", model.ProcessID)
	}
	if len(model.FlowElements) != 6 {
		t.Errorf("节点数量 = %d, want 6", len(model.FlowElements))
	}
	if len(model.SequenceFlows) != 6 {
		t.Errorf("连线数量 = %d, want 6", len(model.SequenceFlows))
	}

	// 验证 flowable:assignee 被正确解析
	taskApply := model.FlowElements["task_apply"]
	if taskApply == nil || taskApply.Assignee != "${INITIATOR}" {
		t.Errorf("task_apply.assignee = %q, want ${INITIATOR}", taskApply.Assignee)
	}
	if taskApply.UserType != "assignee" {
		t.Errorf("task_apply.userType = %q, want assignee", taskApply.UserType)
	}
	if taskApply.DataType != "fixed" {
		t.Errorf("task_apply.dataType = %q, want fixed", taskApply.DataType)
	}

	// 验证 flowable:candidateGroups 被正确解析
	taskManager := model.FlowElements["task_manager"]
	if taskManager == nil || len(taskManager.CandidateGroups) != 1 || taskManager.CandidateGroups[0] != "dept_manager" {
		t.Errorf("task_manager.candidateGroups = %v, want [dept_manager]", taskManager.CandidateGroups)
	}
	if taskManager.UserType != "candidateGroups" {
		t.Errorf("task_manager.userType = %q, want candidateGroups", taskManager.UserType)
	}

	// 验证 flowable:assignee 固定值
	taskBoss := model.FlowElements["task_boss"]
	if taskBoss == nil || taskBoss.Assignee != "admin" {
		t.Errorf("task_boss.assignee = %q, want admin", taskBoss.Assignee)
	}

	// 验证条件表达式
	flow3 := model.GetSequenceFlow("flow3")
	if flow3 == nil || flow3.ConditionExpression != "${days <= 3}" {
		t.Errorf("flow3.condition = %q, want ${days <= 3}", flow3.ConditionExpression)
	}

	fmt.Println("=== flowable: 前缀格式解析 OK ===")
	for id, el := range model.FlowElements {
		fmt.Printf("  [%s] %s (%s) assignee=%q candidateUsers=%v candidateGroups=%v userType=%s dataType=%s\n",
			id, el.Name, el.Type, el.Assignee, el.CandidateUsers, el.CandidateGroups, el.UserType, el.DataType)
	}
}

// TestParse_MultiInstance 验证多实例（会签）的解析
func TestParse_MultiInstance(t *testing.T) {
	xmlContent := `<?xml version="1.0" encoding="UTF-8"?>
<definitions xmlns="http://www.omg.org/spec/BPMN/20100524/MODEL"
             xmlns:flowable="http://flowable.org/bpmn">
  <process id="countersignProcess" name="会签流程">
    <startEvent id="start" name="开始" />
    <userTask id="task_countersign" name="多人会签"
              flowable:assignee="${approver}"
              flowable:userType="assignee"
              flowable:dataType="dynamic">
      <multiInstanceLoopCharacteristics isSequential="false"
                                        flowable:collection="${approvers}"
                                        flowable:elementVariable="approver">
        <completionCondition>${nrOfCompletedInstances &gt;= 2}</completionCondition>
      </multiInstanceLoopCharacteristics>
    </userTask>
    <endEvent id="end" name="结束" />
    <sequenceFlow id="flow1" sourceRef="start" targetRef="task_countersign" />
    <sequenceFlow id="flow2" sourceRef="task_countersign" targetRef="end" />
  </process>
</definitions>`

	model, err := Parse(xmlContent)
	if err != nil {
		t.Fatalf("会签流程解析失败: %v", err)
	}

	task := model.FlowElements["task_countersign"]
	if task == nil {
		t.Fatal("找不到会签节点")
	}
	if task.MultiInstance == nil {
		t.Fatal("会签节点缺少 multiInstance 配置")
	}

	mi := task.MultiInstance
	if mi.IsSequential != false {
		t.Errorf("isSequential = %v, want false（并行会签）", mi.IsSequential)
	}
	if mi.Collection != "${approvers}" {
		t.Errorf("collection = %q, want ${approvers}", mi.Collection)
	}
	if mi.ElementVariable != "approver" {
		t.Errorf("elementVariable = %q, want approver", mi.ElementVariable)
	}
	if mi.CompletionCondition != "${nrOfCompletedInstances >= 2}" {
		t.Errorf("completionCondition = %q, want ${nrOfCompletedInstances >= 2}", mi.CompletionCondition)
	}

	fmt.Println("=== 会签解析 OK ===")
	fmt.Printf("  节点: [%s] %s\n", task.ID, task.Name)
	fmt.Printf("  多实例: sequential=%v collection=%s element=%s completion=%s\n",
		mi.IsSequential, mi.Collection, mi.ElementVariable, mi.CompletionCondition)
}

// TestParse_ExpressionID 验证动态表达式引用（expId）
func TestParse_ExpressionID(t *testing.T) {
	xmlContent := `<?xml version="1.0" encoding="UTF-8"?>
<definitions xmlns="http://www.omg.org/spec/BPMN/20100524/MODEL"
             xmlns:flowable="http://flowable.org/bpmn">
  <process id="exprProcess" name="表达式流程">
    <startEvent id="start" name="开始" />
    <userTask id="task_dept" name="部门负责人审批"
              flowable:userType="assignee"
              flowable:dataType="dynamic"
              flowable:expId="123" />
    <endEvent id="end" name="结束" />
    <sequenceFlow id="flow1" sourceRef="start" targetRef="task_dept" />
    <sequenceFlow id="flow2" sourceRef="task_dept" targetRef="end" />
  </process>
</definitions>`

	model, err := Parse(xmlContent)
	if err != nil {
		t.Fatalf("表达式流程解析失败: %v", err)
	}

	task := model.FlowElements["task_dept"]
	if task == nil {
		t.Fatal("找不到表达式节点")
	}
	if task.UserType != "assignee" {
		t.Errorf("userType = %q", task.UserType)
	}
	if task.DataType != "dynamic" {
		t.Errorf("dataType = %q, want dynamic", task.DataType)
	}
	if task.ExpressionID != "123" {
		t.Errorf("expId = %q, want 123", task.ExpressionID)
	}

	fmt.Println("=== 表达式引用解析 OK ===")
	fmt.Printf("  userType=%s dataType=%s expId=%s\n", task.UserType, task.DataType, task.ExpressionID)
}
