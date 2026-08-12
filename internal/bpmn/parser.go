package bpmn

import (
	"encoding/xml"
	"fmt"
	"strings"
)

// Parse 解析 BPMN 2.0 XML 字符串，返回 BPMN 内存模型
// xmlContent 是完整的 BPMN XML 文本（由前端设计器生成）
// 对标原项目 repositoryService.getBpmnModel() 的返回结果
func Parse(xmlContent string) (*BPMNModel, error) {
	// 从 XML 中剥离命名空间前缀，便于 Go 的 encoding/xml 处理
	// BPMN XML 使用 xmlns="http://www.omg.org/spec/BPMN/20100524/MODEL" 作为默认命名空间
	// Go 需要显式在 tag 中指定命名空间，这里直接替换为空字符串简化处理
	cleaned := prepareXML(xmlContent)

	var defs bpmnDefinitions
	if err := xml.Unmarshal([]byte(cleaned), &defs); err != nil {
		return nil, fmt.Errorf("解析 BPMN XML 失败: %w", err)
	}

	if len(defs.Processes) == 0 {
		return nil, fmt.Errorf("BPMN XML 中没有找到 <process> 元素")
	}

	// 取第一个 <process> 作为主流程
	proc := defs.Processes[0]

	model := &BPMNModel{
		ProcessID:    proc.ID,
		ProcessName:  proc.Name,
		FlowElements: make(map[string]*FlowElement),
	}

	// 解析各种类型的节点
	parseStartEvents(model, proc)
	parseEndEvents(model, proc)
	parseUserTasks(model, proc)
	parseExclusiveGateways(model, proc)
	parseParallelGateways(model, proc)
	parseSequenceFlows(model, proc)

	// 构建节点之间的引用关系（IncomingFlows / OutgoingFlows）
	buildFlowReferences(model)

	return model, nil
}

// prepareXML 清洗 BPMN XML，移除命名空间声明和前缀以便 Go encoding/xml 解析
// BPMN XML 命名空间情况：
//   - 默认命名空间 xmlns="http://www.omg.org/spec/BPMN/20100524/MODEL" —— BPMN 标准元素
//   - flowable: 前缀 xmlns:flowable="http://flowable.org/bpmn" —— 自定义扩展属性
//
// Go 的 encoding/xml 对命名空间支持有限，这里将两者都剥离
func prepareXML(xmlContent string) string {
	// 1. 去除默认命名空间声明 —— 让 <process>、<userTask> 等无需前缀
	xmlContent = strings.Replace(xmlContent,
		`xmlns="http://www.omg.org/spec/BPMN/20100524/MODEL"`,
		`xmlns=""`, 1)

	// 2. 去除 flowable: 前缀 —— 让 flowable:assignee 变成 assignee 直接属性
	xmlContent = strings.ReplaceAll(xmlContent, `flowable:`, ``)

	// 3. 移除 xmlns:flowable 的声明行（前缀已删，声明无用）
	xmlContent = strings.Replace(xmlContent,
		`xmlns:flowable="http://flowable.org/bpmn"`,
		``, 1)

	return xmlContent
}

// parseStartEvents 解析所有开始事件节点
func parseStartEvents(model *BPMNModel, proc bpmnProcess) {
	for _, se := range proc.StartEvents {
		model.FlowElements[se.ID] = &FlowElement{
			ID:   se.ID,
			Name: se.Name,
			Type: ElementTypeStartEvent,
		}
	}
}

// parseEndEvents 解析所有结束事件节点
func parseEndEvents(model *BPMNModel, proc bpmnProcess) {
	for _, ee := range proc.EndEvents {
		model.FlowElements[ee.ID] = &FlowElement{
			ID:   ee.ID,
			Name: ee.Name,
			Type: ElementTypeEndEvent,
		}
	}
}

// parseUserTasks 解析所有用户任务节点（审批节点）
func parseUserTasks(model *BPMNModel, proc bpmnProcess) {
	for _, ut := range proc.UserTasks {
		element := &FlowElement{
			ID:   ut.ID,
			Name: ut.Name,
			Type: ElementTypeUserTask,
		}

		// 审批人分配 —— 三种模式互斥
		// userType 决定采用哪个字段：assignee / candidateUsers / candidateGroups
		// dataType 决定值是设计时固定(fixed)还是运行时动态指定(dynamic)
		element.Assignee = ut.Assignee
		if ut.CandidateUsers != "" {
			element.CandidateUsers = splitCommaSeparated(ut.CandidateUsers)
		}
		if ut.CandidateGroups != "" {
			element.CandidateGroups = splitCommaSeparated(ut.CandidateGroups)
		}
		element.UserType = ut.UserType
		element.DataType = ut.DataType
		element.ExpressionID = ut.ExpID
		element.FormKey = ut.FormKey

		// 多实例配置（会签）
		if ut.MultiInstance != nil {
			element.MultiInstance = &MultiInstanceLoopCharacteristics{
				IsSequential: ut.MultiInstance.IsSequential,
				Collection:   ut.MultiInstance.Collection,
				ElementVariable: ut.MultiInstance.ElementVariable,
			}
			if ut.MultiInstance.CompletionCondition != nil {
				element.MultiInstance.CompletionCondition = ut.MultiInstance.CompletionCondition.Text
			}
		}

		model.FlowElements[ut.ID] = element
	}
}

// parseExclusiveGateways 解析所有排他网关节点
func parseExclusiveGateways(model *BPMNModel, proc bpmnProcess) {
	for _, eg := range proc.ExclusiveGateways {
		model.FlowElements[eg.ID] = &FlowElement{
			ID:   eg.ID,
			Name: eg.Name,
			Type: ElementTypeExclusiveGateway,
		}
	}
}

// parseParallelGateways 解析所有并行网关节点
func parseParallelGateways(model *BPMNModel, proc bpmnProcess) {
	for _, pg := range proc.ParallelGateways {
		model.FlowElements[pg.ID] = &FlowElement{
			ID:   pg.ID,
			Name: pg.Name,
			Type: ElementTypeParallelGateway,
		}
	}
}

// parseSequenceFlows 解析所有连线，同时将条件表达式挂到连线上
func parseSequenceFlows(model *BPMNModel, proc bpmnProcess) {
	for _, sf := range proc.SequenceFlows {
		flow := SequenceFlow{
			ID:        sf.ID,
			Name:      sf.Name,
			SourceRef: sf.SourceRef,
			TargetRef: sf.TargetRef,
		}
		if sf.ConditionExpression != nil {
			flow.ConditionExpression = sf.ConditionExpression.Text
		}
		model.SequenceFlows = append(model.SequenceFlows, flow)
	}
}

// buildFlowReferences 构建节点之间的引用关系
// 遍历所有连线，将连线 ID 分别填充到源节点的 OutgoingFlows 和目标节点的 IncomingFlows
func buildFlowReferences(model *BPMNModel) {
	for _, sf := range model.SequenceFlows {
		if src, ok := model.FlowElements[sf.SourceRef]; ok {
			src.OutgoingFlows = append(src.OutgoingFlows, sf.ID)
		}
		if tgt, ok := model.FlowElements[sf.TargetRef]; ok {
			tgt.IncomingFlows = append(tgt.IncomingFlows, sf.ID)
		}
	}
}

// splitCommaSeparated 将逗号分隔的字符串切分为字符串切片
// BPMN XML 中 candidateUsers="user1,user2,user3" 以逗号分隔
func splitCommaSeparated(s string) []string {
	parts := strings.Split(s, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}

// GetFlowElement 按 ID 查找流程元素，对标 Flowable 的 bpmnModel.getFlowElement(id)
func (m *BPMNModel) GetFlowElement(id string) *FlowElement {
	return m.FlowElements[id]
}

// GetSequenceFlow 按 ID 查找连线
func (m *BPMNModel) GetSequenceFlow(id string) *SequenceFlow {
	for i := range m.SequenceFlows {
		if m.SequenceFlows[i].ID == id {
			return &m.SequenceFlows[i]
		}
	}
	return nil
}

// GetStartEvent 获取流程的开始事件节点
// 一个流程只有一个开始事件，若 XML 中存在多个则返回第一个
func (m *BPMNModel) GetStartEvent() *FlowElement {
	for _, el := range m.FlowElements {
		if el.Type == ElementTypeStartEvent {
			return el
		}
	}
	return nil
}

// GetUserTasks 获取流程中所有用户任务节点（审批节点）
func (m *BPMNModel) GetUserTasks() []*FlowElement {
	var tasks []*FlowElement
	for _, el := range m.FlowElements {
		if el.Type == ElementTypeUserTask {
			tasks = append(tasks, el)
		}
	}
	return tasks
}
