package bpmn

import (
	"fmt"
	"testing"
)

// leaveProcessXML 请假审批流程（标准测试数据，供多个测试复用）
const leaveProcessXML = `<?xml version="1.0" encoding="UTF-8"?>
<definitions xmlns="http://www.omg.org/spec/BPMN/20100524/MODEL"
             xmlns:flowable="http://flowable.org/bpmn">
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

// TestQuery_GetElementsByType 验证按类型筛选节点
func TestQuery_GetElementsByType(t *testing.T) {
	model, _ := Parse(leaveProcessXML)

	// 按类型筛选
	tasks := model.GetElementsByType(ElementTypeUserTask)
	if len(tasks) != 3 {
		t.Errorf("UserTask 数量 = %d, want 3", len(tasks))
	}

	gateways := model.GetElementsByType(ElementTypeExclusiveGateway)
	if len(gateways) != 1 {
		t.Errorf("ExclusiveGateway 数量 = %d, want 1", len(gateways))
	}

	// GetEndEvents / GetGateways 便捷方法
	endEvents := model.GetEndEvents()
	if len(endEvents) != 1 {
		t.Errorf("EndEvent 数量 = %d, want 1", len(endEvents))
	}

	allGateways := model.GetGateways()
	if len(allGateways) != 1 {
		t.Errorf("Gateway 总数 = %d, want 1", len(allGateways))
	}
}

// TestQuery_Navigation 验证图导航查询——GetNextNodes / GetPrevNodes
func TestQuery_Navigation(t *testing.T) {
	model, _ := Parse(leaveProcessXML)

	// start → task_apply: 开始事件的下一步是"填写请假单"
	nextFromStart := model.GetNextNodes("start")
	if len(nextFromStart) != 1 {
		t.Fatalf("start 下一个节点数 = %d, want 1", len(nextFromStart))
	}
	if nextFromStart[0].ID != "task_apply" {
		t.Errorf("start → %q, want task_apply", nextFromStart[0].ID)
	}

	// task_apply ← start: "填写请假单"的上一步是开始事件
	prevToApply := model.GetPrevNodes("task_apply")
	if len(prevToApply) != 1 || prevToApply[0].ID != "start" {
		t.Errorf("task_apply 前一个 = %q, want start", prevToApply[0].ID)
	}

	// gateway_days → task_manager OR task_boss: 网关有两条分支
	nextFromGateway := model.GetNextNodes("gateway_days")
	if len(nextFromGateway) != 2 {
		t.Fatalf("gateway_days 下一个节点数 = %d, want 2", len(nextFromGateway))
	}
	ids := map[string]bool{}
	for _, n := range nextFromGateway {
		ids[n.ID] = true
	}
	if !ids["task_manager"] || !ids["task_boss"] {
		t.Errorf("gateway_days 下一节点含 %v, want [task_manager, task_boss]", ids)
	}

	// end ← task_manager / task_boss: 结束事件有两个入口
	prevToEnd := model.GetPrevNodes("end")
	if len(prevToEnd) != 2 {
		t.Errorf("end 前驱节点数 = %d, want 2", len(prevToEnd))
	}

	fmt.Println("=== 图导航测试 OK ===")
	fmt.Printf("  start → %v\n", nodeIDs(nextFromStart))
	fmt.Printf("  gateway_days → %v\n", nodeIDs(nextFromGateway))
	fmt.Printf("  end ← %v\n", nodeIDs(prevToEnd))
}

// TestQuery_SequenceFlows 验证连线查询
func TestQuery_SequenceFlows(t *testing.T) {
	model, _ := Parse(leaveProcessXML)

	// GetIncomingSequenceFlows: task_apply 有一条入口连线 flow1
	inFlows := model.GetIncomingSequenceFlows("task_apply")
	if len(inFlows) != 1 || inFlows[0].ID != "flow1" {
		t.Errorf("task_apply 入口连线 = %v, want [flow1]", flowIDs(inFlows))
	}

	// GetOutgoingSequenceFlows: gateway_days 有两条出口连线 flow3, flow4
	outFlows := model.GetOutgoingSequenceFlows("gateway_days")
	if len(outFlows) != 2 {
		t.Errorf("gateway_days 出口连线数 = %d, want 2", len(outFlows))
	}

	// 验证条件表达式在连线对象上
	flow3 := model.GetSequenceFlow("flow3")
	if flow3 == nil || flow3.ConditionExpression != "${days <= 3}" {
		t.Errorf("flow3 条件 = %q, want ${days <= 3}", flow3.ConditionExpression)
	}

	// GetOutgoingSequenceFlowTo: 查找特定连线
	flowToManager := model.GetOutgoingSequenceFlowTo("gateway_days", "task_manager")
	if flowToManager == nil || flowToManager.ConditionExpression != "${days <= 3}" {
		t.Error("gateway_days → task_manager 的连线未找到")
	}
	flowToBoss := model.GetOutgoingSequenceFlowTo("gateway_days", "task_boss")
	if flowToBoss == nil || flowToBoss.ConditionExpression != "${days > 3}" {
		t.Error("gateway_days → task_boss 的连线未找到")
	}

	// 不存在的连线返回 nil
	if flow := model.GetOutgoingSequenceFlowTo("start", "end"); flow != nil {
		t.Error("start → end 不应该存在连线")
	}

	fmt.Println("=== 连线查询测试 OK ===")
	fmt.Printf("  task_apply 入口: %v\n", flowIDs(inFlows))
	fmt.Printf("  gateway_days → task_manager: 条件=%s\n", flowToManager.ConditionExpression)
	fmt.Printf("  gateway_days → task_boss: 条件=%s\n", flowToBoss.ConditionExpression)
}

// TestQuery_BulkFlows 验证批量连线查询
func TestQuery_BulkFlows(t *testing.T) {
	model, _ := Parse(leaveProcessXML)

	// GetAllSequenceFlowsFrom: start 有 1 条出口连线
	fromStart := model.GetAllSequenceFlowsFrom("start")
	if len(fromStart) != 1 || fromStart[0].ID != "flow1" {
		t.Errorf("start 出口连线数 = %d, want 1", len(fromStart))
	}

	// GetAllSequenceFlowsTo: end 有 2 条入口连线
	toEnd := model.GetAllSequenceFlowsTo("end")
	if len(toEnd) != 2 {
		t.Errorf("end 入口连线数 = %d, want 2", len(toEnd))
	}

	// GetSequenceFlowsBetween: 网关到 task_manager 应有 1 条（带条件）
	between := model.GetSequenceFlowsBetween("gateway_days", "task_manager")
	if len(between) != 1 {
		t.Errorf("gateway_days → task_manager 连线数 = %d, want 1", len(between))
	}

	fmt.Println("=== 批量连线查询测试 OK ===")
	fmt.Printf("  start 出口: %v\n", flowIDs(fromStart))
	fmt.Printf("  end 入口: %v\n", flowIDs(toEnd))
}

// TestQuery_GetStartEvent 验证开始事件查询
func TestQuery_GetStartEvent(t *testing.T) {
	model, _ := Parse(leaveProcessXML)

	start := model.GetStartEvent()
	if start == nil {
		t.Fatal("找不到开始事件")
	}
	if start.ID != "start" || start.Type != ElementTypeStartEvent {
		t.Errorf("开始事件: id=%q type=%q", start.ID, start.Type)
	}

	// 开始事件不应该有入口连线
	if len(start.IncomingFlows) != 0 {
		t.Errorf("开始事件入口连线数 = %d, want 0", len(start.IncomingFlows))
	}
}

// nodeIDs 辅助函数：提取节点 ID 列表（用于调试输出）
func nodeIDs(nodes []*FlowElement) []string {
	ids := make([]string, len(nodes))
	for i, n := range nodes {
		ids[i] = n.ID
	}
	return ids
}

// flowIDs 辅助函数：提取连线 ID 列表（用于调试输出）
func flowIDs(flows []*SequenceFlow) []string {
	ids := make([]string, len(flows))
	for i, f := range flows {
		ids[i] = f.ID
	}
	return ids
}

// projectApplyXML 并行会签流程（场景四测试数据）
// 拓扑：start → task_apply → gateway_fork → [task_a, task_b] → gateway_join → task_summary → end
const projectApplyXML = `<?xml version="1.0" encoding="UTF-8"?>
<definitions xmlns="http://www.omg.org/spec/BPMN/20100524/MODEL"
             xmlns:flowable="http://flowable.org/bpmn">
  <process id="projectProcess" name="项目审批">
    <startEvent id="start" name="开始" />
    <userTask id="task_apply" name="发起人填写"
              flowable:assignee="${INITIATOR}"
              flowable:userType="assignee"
              flowable:dataType="fixed" />
    <parallelGateway id="gateway_fork" name="并行分支" />
    <userTask id="task_a" name="审批人A"
              flowable:assignee="${userA}"
              flowable:userType="assignee"
              flowable:dataType="dynamic" />
    <userTask id="task_b" name="审批人B"
              flowable:assignee="${userB}"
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
    <sequenceFlow id="flow3" sourceRef="gateway_fork" targetRef="task_a" />
    <sequenceFlow id="flow4" sourceRef="gateway_fork" targetRef="task_b" />
    <sequenceFlow id="flow5" sourceRef="task_a" targetRef="gateway_join" />
    <sequenceFlow id="flow6" sourceRef="task_b" targetRef="gateway_join" />
    <sequenceFlow id="flow7" sourceRef="gateway_join" targetRef="task_summary" />
    <sequenceFlow id="flow8" sourceRef="task_summary" targetRef="end" />
  </process>
</definitions>`

// TestQuery_FindParentUserTasks 验证向上反向 DFS 查找父级 UserTask
func TestQuery_FindParentUserTasks(t *testing.T) {

	// ---- 场景 1：串行流程，从 task_boss 向上找 ----
	t.Run("serial_from_boss", func(t *testing.T) {
		model, err := Parse(leaveProcessXML)
		if err != nil {
			t.Fatalf("解析 leaveProcessXML 失败: %v", err)
		}

		parents := model.FindParentUserTasks("task_boss")
		if len(parents) != 1 {
			t.Fatalf("父级 UserTask 数 = %d, want 1", len(parents))
		}
		if parents[0].ID != "task_apply" {
			t.Errorf("父级节点 = %q, want task_apply（穿透 gateway_days）", parents[0].ID)
		}
	})

	// ---- 场景 2：串行流程，从 task_manager 向上找 ----
	t.Run("serial_from_manager", func(t *testing.T) {
		model, err := Parse(leaveProcessXML)
		if err != nil {
			t.Fatalf("解析 leaveProcessXML 失败: %v", err)
		}

		parents := model.FindParentUserTasks("task_manager")
		if len(parents) != 1 {
			t.Fatalf("父级 UserTask 数 = %d, want 1", len(parents))
		}
		if parents[0].ID != "task_apply" {
			t.Errorf("父级节点 = %q, want task_apply", parents[0].ID)
		}
	})

	// ---- 场景 3：首节点本身，从 task_apply 向上找 ----
	t.Run("first_node_returns_empty", func(t *testing.T) {
		model, err := Parse(leaveProcessXML)
		if err != nil {
			t.Fatalf("解析 leaveProcessXML 失败: %v", err)
		}

		parents := model.FindParentUserTasks("task_apply")
		if len(parents) != 0 {
			t.Errorf("首节点不应有父级审批节点, got %d = %v", len(parents), nodeIDs(parents))
		}
	})

	// ---- 场景 4：并行会签流程，从 task_summary 向上找 ----
	t.Run("parallel_countersign", func(t *testing.T) {
		model, err := Parse(projectApplyXML)
		if err != nil {
			t.Fatalf("解析 projectApplyXML 失败: %v", err)
		}

		parents := model.FindParentUserTasks("task_summary")
		// 预期：找到 task_a 和 task_b（穿透 gateway_join 和 gateway_fork）
		if len(parents) != 2 {
			t.Fatalf("父级 UserTask 数 = %d, want 2", len(parents))
		}

		idSet := make(map[string]bool)
		for _, p := range parents {
			idSet[p.ID] = true
		}
		if !idSet["task_a"] || !idSet["task_b"] {
			t.Errorf("父级节点集合 = %v, want {task_a, task_b}", nodeIDs(parents))
		}
	})
}
