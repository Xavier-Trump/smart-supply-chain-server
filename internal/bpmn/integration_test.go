package bpmn

import (
	"fmt"
	"testing"
)

// ═══════════════════════════════════════════════════════════════
// 5.6 集成测试：用典型 BPMN 场景验证解析器全链路
// ═══════════════════════════════════════════════════════════════

// TestIntegration_SimpleApproval 场景一：简单串行审批
//
//	发起人填写 → 部门经理审批 → 结束
//
// 验证点：解析正确性、图导航、无网关的线性流程
func TestIntegration_SimpleApproval(t *testing.T) {
	xml := `<?xml version="1.0" encoding="UTF-8"?>
<definitions xmlns="http://www.omg.org/spec/BPMN/20100524/MODEL"
             xmlns:flowable="http://flowable.org/bpmn">
  <process id="simpleApproval" name="简单审批流程">
    <startEvent id="start" name="开始" />
    <userTask id="task_apply" name="发起人填写"
              flowable:assignee="${INITIATOR}"
              flowable:userType="assignee"
              flowable:dataType="fixed" />
    <userTask id="task_approve" name="部门经理审批"
              flowable:candidateGroups="dept_manager"
              flowable:userType="candidateGroups"
              flowable:dataType="fixed" />
    <endEvent id="end" name="结束" />
    <sequenceFlow id="flow1" sourceRef="start" targetRef="task_apply" />
    <sequenceFlow id="flow2" sourceRef="task_apply" targetRef="task_approve" />
    <sequenceFlow id="flow3" sourceRef="task_approve" targetRef="end" />
  </process>
</definitions>`

	model, err := Parse(xml)
	if err != nil {
		t.Fatalf("简单审批流程解析失败: %v", err)
	}

	// 验证基础数据
	assertEqual(t, model.ProcessID, "simpleApproval", "流程ID")
	assertEqual(t, model.ProcessName, "简单审批流程", "流程名称")
	assertEqual(t, len(model.FlowElements), 4, "节点数量")   // start + 2 userTask + end
	assertEqual(t, len(model.SequenceFlows), 3, "连线数量")  // 3 条连线

	// 验证线性拓扑：start → task_apply → task_approve → end
	start := model.GetStartEvent()
	if start == nil {
		t.Fatal("找不到开始事件")
	}

	// 从 start 出发，走完整链路
	current := start.ID
	expectedPath := []string{"task_apply", "task_approve", "end"}
	for i, expected := range expectedPath {
		next := model.GetNextNodes(current)
		if len(next) != 1 {
			t.Errorf("第 %d 步 (%s): 下一节点数 = %d, want 1", i+1, current, len(next))
			break
		}
		if next[0].ID != expected {
			t.Errorf("第 %d 步: %s → %q, want %q", i+1, current, next[0].ID, expected)
			break
		}
		current = next[0].ID
	}

	// 验证审批人配置
	taskApply := model.FlowElements["task_apply"]
	if taskApply.Assignee != "${INITIATOR}" {
		t.Errorf("task_apply.assignee = %q", taskApply.Assignee)
	}
	taskApprove := model.FlowElements["task_approve"]
	if len(taskApprove.CandidateGroups) != 1 || taskApprove.CandidateGroups[0] != "dept_manager" {
		t.Errorf("task_approve.candidateGroups = %v", taskApprove.CandidateGroups)
	}

	fmt.Println("=== 场景一：简单串行审批 OK ===")
	fmt.Printf("  路径: start → task_apply → task_approve → end\n")
}

// TestIntegration_ConditionalBranch 场景二：条件分支（排他网关）
//
//	发起人填写 → 判断天数 → [≤3天] 部门经理 → 结束
//	                      → [>3天] 总经理 → 结束
//
// 验证点：条件表达式求值、网关分支决策
func TestIntegration_ConditionalBranch(t *testing.T) {
	model, _ := Parse(leaveProcessXML)

	// 拓扑验证
	assertEqual(t, len(model.FlowElements), 6, "节点数量")

	// 网关有两个出口
	gateway := model.FlowElements["gateway_days"]
	if gateway.Type != ElementTypeExclusiveGateway {
		t.Fatalf("gateway_days 应为 exclusiveGateway，实际为 %s", gateway.Type)
	}
	outFlows := model.GetOutgoingSequenceFlows("gateway_days")
	if len(outFlows) != 2 {
		t.Fatalf("网关出口连线数 = %d, want 2", len(outFlows))
	}

	// 两条出口连线的条件表达式要正确
	flow3 := model.GetOutgoingSequenceFlowTo("gateway_days", "task_manager")
	flow4 := model.GetOutgoingSequenceFlowTo("gateway_days", "task_boss")
	if flow3 == nil || flow4 == nil {
		t.Fatal("网关条件连线缺失")
	}
	if flow3.ConditionExpression != "${days <= 3}" {
		t.Errorf("flow3 条件 = %q", flow3.ConditionExpression)
	}
	if flow4.ConditionExpression != "${days > 3}" {
		t.Errorf("flow4 条件 = %q", flow4.ConditionExpression)
	}

	// 条件求值测试
	vars := map[string]interface{}{"days": 2}
	next := model.FindNextNodesByCondition("gateway_days", vars)
	if len(next) != 1 || next[0].ID != "task_manager" {
		t.Errorf("days=2: 走错分支 → %v, want [task_manager]", nodeIDs(next))
	}

	vars["days"] = 7
	next = model.FindNextNodesByCondition("gateway_days", vars)
	if len(next) != 1 || next[0].ID != "task_boss" {
		t.Errorf("days=7: 走错分支 → %v, want [task_boss]", nodeIDs(next))
	}

	// 验证 task_manager 的 CandidateGroups
	taskManager := model.FlowElements["task_manager"]
	if len(taskManager.CandidateGroups) != 1 || taskManager.CandidateGroups[0] != "dept_manager" {
		t.Errorf("task_manager.candidateGroups = %v", taskManager.CandidateGroups)
	}

	fmt.Println("=== 场景二：条件分支 OK ===")
	fmt.Printf("  days=2: gateway → task_manager（部门经理审批）\n")
	fmt.Printf("  days=7: gateway → task_boss（总经理审批）\n")
}

// TestIntegration_Countersign 场景三：并行会签
//
//	发起 → 多人会签（并行） → 汇总 → 结束
//
// 验证点：多实例配置解析、并行网关节点的出口/入口连线
func TestIntegration_Countersign(t *testing.T) {
	xml := `<?xml version="1.0" encoding="UTF-8"?>
<definitions xmlns="http://www.omg.org/spec/BPMN/20100524/MODEL"
             xmlns:flowable="http://flowable.org/bpmn">
  <process id="countersignProcess" name="会签审批流程">
    <startEvent id="start" name="开始" />
    <userTask id="task_apply" name="发起人填写"
              flowable:assignee="${INITIATOR}"
              flowable:userType="assignee"
              flowable:dataType="fixed" />
    <parallelGateway id="gateway_fork" name="并行分支" />
    <userTask id="task_sign1" name="审批人A"
              flowable:assignee="${signUser1}"
              flowable:userType="assignee"
              flowable:dataType="dynamic" />
    <userTask id="task_sign2" name="审批人B"
              flowable:assignee="${signUser2}"
              flowable:userType="assignee"
              flowable:dataType="dynamic" />
    <userTask id="task_sign3" name="审批人C"
              flowable:assignee="${signUser3}"
              flowable:userType="assignee"
              flowable:dataType="dynamic" />
    <parallelGateway id="gateway_join" name="并行汇合" />
    <userTask id="task_summary" name="汇总处理"
              flowable:assignee="${INITIATOR}"
              flowable:userType="assignee"
              flowable:dataType="fixed" />
    <endEvent id="end" name="结束" />
    <sequenceFlow id="flow1" sourceRef="start" targetRef="task_apply" />
    <sequenceFlow id="flow2" sourceRef="task_apply" targetRef="gateway_fork" />
    <sequenceFlow id="flow3" sourceRef="gateway_fork" targetRef="task_sign1" />
    <sequenceFlow id="flow4" sourceRef="gateway_fork" targetRef="task_sign2" />
    <sequenceFlow id="flow5" sourceRef="gateway_fork" targetRef="task_sign3" />
    <sequenceFlow id="flow6" sourceRef="task_sign1" targetRef="gateway_join" />
    <sequenceFlow id="flow7" sourceRef="task_sign2" targetRef="gateway_join" />
    <sequenceFlow id="flow8" sourceRef="task_sign3" targetRef="gateway_join" />
    <sequenceFlow id="flow9" sourceRef="gateway_join" targetRef="task_summary" />
    <sequenceFlow id="flow10" sourceRef="task_summary" targetRef="end" />
  </process>
</definitions>`

	model, err := Parse(xml)
	if err != nil {
		t.Fatalf("会签流程解析失败: %v", err)
	}

	// 验证节点总数：start + 5 userTask + 2 parallelGateway + end = 9
	assertEqual(t, len(model.FlowElements), 9, "节点数量")
	assertEqual(t, len(model.SequenceFlows), 10, "连线数量")

	// 验证并行网关 fork —— 有 3 条出口，0 条入口（通过 flow2 进入）
	fork := model.FlowElements["gateway_fork"]
	if fork.Type != ElementTypeParallelGateway {
		t.Errorf("gateway_fork 类型 = %q, want parallelGateway", fork.Type)
	}
	forkOut := model.GetOutgoingSequenceFlows("gateway_fork")
	if len(forkOut) != 3 {
		t.Errorf("gateway_fork 出口连线数 = %d, want 3", len(forkOut))
	}
	// 验证三条分支的出口目标
	forkTargets := make(map[string]bool)
	for _, sf := range forkOut {
		forkTargets[sf.TargetRef] = true
	}
	for _, expected := range []string{"task_sign1", "task_sign2", "task_sign3"} {
		if !forkTargets[expected] {
			t.Errorf("gateway_fork 缺少出口到 %s", expected)
		}
	}

	// 验证并行网关 join —— 有 3 条入口，1 条出口
	join := model.FlowElements["gateway_join"]
	if join.Type != ElementTypeParallelGateway {
		t.Errorf("gateway_join 类型 = %q, want parallelGateway", join.Type)
	}
	joinIn := model.GetIncomingSequenceFlows("gateway_join")
	if len(joinIn) != 3 {
		t.Errorf("gateway_join 入口连线数 = %d, want 3", len(joinIn))
	}
	joinOut := model.GetOutgoingSequenceFlows("gateway_join")
	if len(joinOut) != 1 || joinOut[0].TargetRef != "task_summary" {
		t.Errorf("gateway_join 出口 = %v, want [task_summary]", flowIDs(joinOut))
	}

	// 并行网关无条件表达式 → 所有分支都通过
	vars := map[string]interface{}{}
	next := model.FindNextNodesByCondition("gateway_fork", vars)
	if len(next) != 3 {
		t.Errorf("并行网关 fork 下一节点数 = %d, want 3（所有分支同时走）", len(next))
	}

	fmt.Println("=== 场景三：并行会签 OK ===")
	fmt.Printf("  fork → %v（3个并行的审批节点）\n", nodeIDs(next))
	fmt.Printf("  join ← %v（3个入口汇合到汇总）\n", nodeIDs(model.GetNextNodes("gateway_join")))
}

// TestIntegration_MultiInstanceCountersign 场景四：多实例会签（flowable 格式）
//
//	发起 → 多人会签（multiInstance） → 结束
//
// 验证点：多实例配置的完整解析——串行/并行、审批人集合、完成条件
func TestIntegration_MultiInstanceCountersign(t *testing.T) {
	xml := `<?xml version="1.0" encoding="UTF-8"?>
<definitions xmlns="http://www.omg.org/spec/BPMN/20100524/MODEL"
             xmlns:flowable="http://flowable.org/bpmn">
  <process id="multiCountersign" name="多实例会签流程">
    <startEvent id="start" name="开始" />
    <userTask id="task_countersign" name="多人会签审批"
              flowable:assignee="${approver}"
              flowable:userType="assignee"
              flowable:dataType="dynamic">
      <multiInstanceLoopCharacteristics isSequential="false"
                                        flowable:collection="${approvers}"
                                        flowable:elementVariable="approver">
        <completionCondition>${nrOfCompletedInstances >= 2}</completionCondition>
      </multiInstanceLoopCharacteristics>
    </userTask>
    <endEvent id="end" name="结束" />
    <sequenceFlow id="flow1" sourceRef="start" targetRef="task_countersign" />
    <sequenceFlow id="flow2" sourceRef="task_countersign" targetRef="end" />
  </process>
</definitions>`

	model, err := Parse(xml)
	if err != nil {
		t.Fatalf("多实例会签流程解析失败: %v", err)
	}

	task := model.FlowElements["task_countersign"]
	if task == nil {
		t.Fatal("找不到会签节点 task_countersign")
	}

	mi := task.MultiInstance
	if mi == nil {
		t.Fatal("会签节点缺少 multiInstance 配置")
	}
	if mi.IsSequential {
		t.Error("isSequential = true, want false（并行会签）")
	}
	if mi.Collection != "${approvers}" {
		t.Errorf("collection = %q", mi.Collection)
	}
	if mi.ElementVariable != "approver" {
		t.Errorf("elementVariable = %q", mi.ElementVariable)
	}
	if mi.CompletionCondition != "${nrOfCompletedInstances >= 2}" {
		t.Errorf("completionCondition = %q", mi.CompletionCondition)
	}

	fmt.Println("=== 场景四：多实例会签 OK ===")
	fmt.Printf("  审批人集合: %s, 迭代变量: %s\n", mi.Collection, mi.ElementVariable)
	fmt.Printf("  完成条件: %s（任意2人审批即通过）\n", mi.CompletionCondition)
}

// TestIntegration_ComplexExpression 场景五：复杂表达式——审批金额 + 部门判断
//
//	金额≤5000 → 部门经理审批
//	金额>5000 ∧ 部门=技术部 → 技术总监审批
//	金额>5000 ∧ 部门≠技术部 → 总经理审批
func TestIntegration_ComplexExpression(t *testing.T) {
	xml := `<?xml version="1.0" encoding="UTF-8"?>
<definitions xmlns="http://www.omg.org/spec/BPMN/20100524/MODEL"
             xmlns:flowable="http://flowable.org/bpmn">
  <process id="complexApprove" name="复杂审批流程">
    <startEvent id="start" name="开始" />
    <userTask id="task_apply" name="发起人填写"
              flowable:assignee="${INITIATOR}"
              flowable:userType="assignee"
              flowable:dataType="fixed" />
    <exclusiveGateway id="gateway_amount" name="判断金额" />
    <userTask id="task_manager" name="部门经理审批"
              flowable:candidateGroups="dept_manager"
              flowable:userType="candidateGroups"
              flowable:dataType="fixed" />
    <exclusiveGateway id="gateway_dept" name="判断部门" />
    <userTask id="task_tech_director" name="技术总监审批"
              flowable:assignee="tech_director"
              flowable:userType="assignee"
              flowable:dataType="fixed" />
    <userTask id="task_boss" name="总经理审批"
              flowable:assignee="admin"
              flowable:userType="assignee"
              flowable:dataType="fixed" />
    <endEvent id="end" name="结束" />
    <sequenceFlow id="flow1" sourceRef="start" targetRef="task_apply" />
    <sequenceFlow id="flow2" sourceRef="task_apply" targetRef="gateway_amount" />
    <sequenceFlow id="flow3" sourceRef="gateway_amount" targetRef="task_manager">
      <conditionExpression>${amount &lt;= 5000}</conditionExpression>
    </sequenceFlow>
    <sequenceFlow id="flow4" sourceRef="gateway_amount" targetRef="gateway_dept">
      <conditionExpression>${amount &gt; 5000}</conditionExpression>
    </sequenceFlow>
    <sequenceFlow id="flow5" sourceRef="gateway_dept" targetRef="task_tech_director">
      <conditionExpression>${dept == '技术部'}</conditionExpression>
    </sequenceFlow>
    <sequenceFlow id="flow6" sourceRef="gateway_dept" targetRef="task_boss">
      <conditionExpression>${dept != '技术部'}</conditionExpression>
    </sequenceFlow>
    <sequenceFlow id="flow7" sourceRef="task_manager" targetRef="end" />
    <sequenceFlow id="flow8" sourceRef="task_tech_director" targetRef="end" />
    <sequenceFlow id="flow9" sourceRef="task_boss" targetRef="end" />
  </process>
</definitions>`

	model, err := Parse(xml)
	if err != nil {
		t.Fatalf("复杂审批流程解析失败: %v", err)
	}

	assertEqual(t, len(model.FlowElements), 8, "节点数量")
	assertEqual(t, len(model.SequenceFlows), 9, "连线数量")

	// 场景 a: 小额 → 部门经理
	vars := map[string]interface{}{"amount": 3000, "dept": "技术部"}
	next := model.FindNextNodesByCondition("gateway_amount", vars)
	if len(next) != 1 || next[0].ID != "task_manager" {
		t.Errorf("金额3000 → %v, want [task_manager]（部门经理）", nodeIDs(next))
	}

	// 场景 b: 大额 + 技术部 → 技术总监
	vars["amount"] = 8000
	vars["dept"] = "技术部"
	next = model.FindNextNodesByCondition("gateway_amount", vars)
	if len(next) != 1 || next[0].ID != "gateway_dept" {
		t.Fatalf("金额8000 → %v, want [gateway_dept]", nodeIDs(next))
	}
	nextDept := model.FindNextNodesByCondition("gateway_dept", vars)
	if len(nextDept) != 1 || nextDept[0].ID != "task_tech_director" {
		t.Errorf("技术部 → %v, want [task_tech_director]", nodeIDs(nextDept))
	}

	// 场景 c: 大额 + 非技术部 → 总经理
	vars["dept"] = "销售部"
	next = model.FindNextNodesByCondition("gateway_amount", vars)
	nextDept = model.FindNextNodesByCondition("gateway_dept", vars)
	if len(nextDept) != 1 || nextDept[0].ID != "task_boss" {
		t.Errorf("销售部 → %v, want [task_boss]（总经理）", nodeIDs(nextDept))
	}

	fmt.Println("=== 场景五：复杂条件表达式 OK ===")
	fmt.Printf("  amount=3000: gateway → 部门经理\n")
	fmt.Printf("  amount=8000, dept=技术部: gateway → 技术总监\n")
	fmt.Printf("  amount=8000, dept=销售部: gateway → 总经理\n")
}

// assertEqual 辅助断言函数
func assertEqual(t *testing.T, got, want interface{}, label string) {
	t.Helper()
	switch want.(type) {
	case int:
		if got.(int) != want.(int) {
			t.Errorf("%s = %d, want %d", label, got, want)
		}
	case string:
		if got.(string) != want.(string) {
			t.Errorf("%s = %q, want %q", label, got, want)
		}
	}
}
