package bpmn

// ═══════════════════════════════════════════════════════════
// BPMNModel 的图导航查询方法
// 对标原项目 Flowable 的 BpmnModel / FlowableUtils 查询模式
// 这些方法是后续图遍历（驳回/退回/下一节点预测）的基础 API
// ═══════════════════════════════════════════════════════════

// GetElementsByType 按元素类型筛选节点，对标 Flowable process.findFlowElementsOfType()
func (m *BPMNModel) GetElementsByType(typ string) []*FlowElement {
	var result []*FlowElement
	for _, el := range m.FlowElements {
		if el.Type == typ {
			result = append(result, el)
		}
	}
	return result
}

// GetEndEvents 获取流程中所有结束事件节点
func (m *BPMNModel) GetEndEvents() []*FlowElement {
	return m.GetElementsByType(ElementTypeEndEvent)
}

// GetGateways 获取流程中所有网关节点（排他 + 并行）
func (m *BPMNModel) GetGateways() []*FlowElement {
	var result []*FlowElement
	for _, el := range m.FlowElements {
		if el.Type == ElementTypeExclusiveGateway || el.Type == ElementTypeParallelGateway {
			result = append(result, el)
		}
	}
	return result
}

// GetIncomingSequenceFlows 获取节点的所有入口连线（返回 SequenceFlow 指针切片）
// 对标原项目 FlowableUtils.getElementIncomingFlows()
func (m *BPMNModel) GetIncomingSequenceFlows(elementID string) []*SequenceFlow {
	el, ok := m.FlowElements[elementID]
	if !ok {
		return nil
	}
	result := make([]*SequenceFlow, 0, len(el.IncomingFlows))
	for _, sfID := range el.IncomingFlows {
		if sf := m.GetSequenceFlow(sfID); sf != nil {
			result = append(result, sf)
		}
	}
	return result
}

// GetOutgoingSequenceFlows 获取节点的所有出口连线（返回 SequenceFlow 指针切片）
// 对标原项目 FlowableUtils.getElementOutgoingFlows()
func (m *BPMNModel) GetOutgoingSequenceFlows(elementID string) []*SequenceFlow {
	el, ok := m.FlowElements[elementID]
	if !ok {
		return nil
	}
	result := make([]*SequenceFlow, 0, len(el.OutgoingFlows))
	for _, sfID := range el.OutgoingFlows {
		if sf := m.GetSequenceFlow(sfID); sf != nil {
			result = append(result, sf)
		}
	}
	return result
}

// GetNextNodes 沿出口连线查找节点的所有直接下游节点
// 这是图遍历的基本步——从当前节点向前走一步
func (m *BPMNModel) GetNextNodes(elementID string) []*FlowElement {
	outFlows := m.GetOutgoingSequenceFlows(elementID)
	result := make([]*FlowElement, 0, len(outFlows))
	for _, sf := range outFlows {
		if tgt := m.FlowElements[sf.TargetRef]; tgt != nil {
			result = append(result, tgt)
		}
	}
	return result
}

// GetPrevNodes 沿入口连线查找节点的所有直接上游节点
// 驳回算法的基础——从当前节点向后退
func (m *BPMNModel) GetPrevNodes(elementID string) []*FlowElement {
	inFlows := m.GetIncomingSequenceFlows(elementID)
	result := make([]*FlowElement, 0, len(inFlows))
	for _, sf := range inFlows {
		if src := m.FlowElements[sf.SourceRef]; src != nil {
			result = append(result, src)
		}
	}
	return result
}

// GetOutgoingSequenceFlowTo 查找从 srcID 通向 tgtID 的连线（若存在）
// 用于判断两个节点是否直接相连
func (m *BPMNModel) GetOutgoingSequenceFlowTo(srcID, tgtID string) *SequenceFlow {
	for _, sf := range m.SequenceFlows {
		if sf.SourceRef == srcID && sf.TargetRef == tgtID {
			return &sf
		}
	}
	return nil
}

// GetSequenceFlowsBetween 查找两个节点之间的所有连线（支持多条连线，如网关的不同条件分支）
func (m *BPMNModel) GetSequenceFlowsBetween(srcID, tgtID string) []*SequenceFlow {
	var result []*SequenceFlow
	for i := range m.SequenceFlows {
		if m.SequenceFlows[i].SourceRef == srcID && m.SequenceFlows[i].TargetRef == tgtID {
			result = append(result, &m.SequenceFlows[i])
		}
	}
	return result
}

// GetAllSequenceFlowsFrom 获取以该节点为源的所有连线
func (m *BPMNModel) GetAllSequenceFlowsFrom(srcID string) []*SequenceFlow {
	var result []*SequenceFlow
	for i := range m.SequenceFlows {
		if m.SequenceFlows[i].SourceRef == srcID {
			result = append(result, &m.SequenceFlows[i])
		}
	}
	return result
}

// GetAllSequenceFlowsTo 获取以该节点为目标的所有连线
func (m *BPMNModel) GetAllSequenceFlowsTo(tgtID string) []*SequenceFlow {
	var result []*SequenceFlow
	for i := range m.SequenceFlows {
		if m.SequenceFlows[i].TargetRef == tgtID {
			result = append(result, &m.SequenceFlows[i])
		}
	}
	return result
}

// FindParentUserTasks 从当前节点向上（沿入口连线反向）查找所有父级 UserTask
// 对标原项目 FlowableUtils.iteratorFindParentUserTasks()
//
// 算法：
//  1. 获取当前节点的所有入口连线（incoming flows）
//  2. 沿每条入口连线的 sourceRef 向上递归
//  3. 如果上游节点是 UserTask → 收集
//  4. 如果上游节点是网关 → 继续递归穿透
//  5. 用 visited 防止循环（BPMN 图中可能存在循环连线）
func (m *BPMNModel) FindParentUserTasks(currentID string) []*FlowElement {
	visited := make(map[string]bool)
	var result []*FlowElement
	m.findParentUserTasksDFS(currentID, visited, &result)
	return result
}

// findParentUserTasksDFS 向上 DFS 收集父级 UserTask 的递归实现
// 沿每条入口连线的 SourceRef 向上递归
func (m *BPMNModel) findParentUserTasksDFS(currentID string, visited map[string]bool, result *[]*FlowElement) {
	if visited[currentID] {
		return
	}
	visited[currentID] = true

	inFlows := m.GetIncomingSequenceFlows(currentID)
	for _, sf := range inFlows {
		source := m.FlowElements[sf.SourceRef]
		if source == nil {
			continue
		}

		switch source.Type {
		case ElementTypeUserTask:
			// 找到父级审批节点 → 收集
			*result = append(*result, source)

		case ElementTypeExclusiveGateway, ElementTypeParallelGateway:
			// 穿透网关，继续向上找
			m.findParentUserTasksDFS(source.ID, visited, result)

		case ElementTypeStartEvent:
			// 到达开始事件 → 停止（没有更早的审批节点了）
			// 不收集 startEvent
		}
	}
}

// FindReturnableUserTasks 查找可退回的 UserTask 节点（所有路径的交集）
// 对标原项目 FlowableUtils.findRoad() + List.retainAll()
//
// 与 FindParentUserTasks 的区别：
//   FindParentUserTasks — 返回所有父级节点的并集（驳回用）
//   FindReturnableUserTasks — 返回所有路径的交集（退回用，更严格）
//
// 算法：
//  1. 从当前节点沿入口连线反向 DFS，找到所有从起始到当前的完整路径
//  2. 每条路径包含沿途经过的 UserTask 节点
//  3. 取所有路径的交集 —— 只有在所有路径上都出现的节点才能安全退回
//
// 举例（并行网关场景）：
//
//	                ┌──→ task_A
//	task_start ──→ gateway
//	                └──→ task_B → task_C ← 当前
//
//	路径1: [task_start, task_A]
//	路径2: [task_start, task_B]
//	交集:  [task_start]  ← 只有发起人可在所有路径上被退回
func (m *BPMNModel) FindReturnableUserTasks(currentID string) []*FlowElement {
	roads := m.findRoad(currentID, nil, make(map[string]bool), nil)
	if len(roads) == 0 {
		return nil
	}

	// 取所有路径的交集
	result := roads[0]
	for i := 1; i < len(roads); i++ {
		result = intersectUserTaskSlices(result, roads[i])
	}
	return result
}

// findRoad 从当前节点沿入口连线向上 DFS，收集从起始到当前的所有完整路径
// 对标原项目 FlowableUtils.findRoad()
//
// 每条入口连线独立递归，各自维护 passRoads 的副本
// 到达开始事件（没有入口连线）时保存一条完整路径
//
// 参数：
//
//	passRoads — 当前路径上已收集的 UserTask 节点
//	visited   — 已访问的连线 ID，防止循环
//	roads     — 累积的所有路径
func (m *BPMNModel) findRoad(currentID string, passRoads []*FlowElement, visited map[string]bool, roads [][]*FlowElement) [][]*FlowElement {
	if roads == nil {
		roads = make([][]*FlowElement, 0)
	}

	inFlows := m.GetIncomingSequenceFlows(currentID)
	if len(inFlows) == 0 {
		// 到达顶部（开始事件），保存当前路径的副本
		road := make([]*FlowElement, len(passRoads))
		copy(road, passRoads)
		roads = append(roads, road)
		return roads
	}

	for _, sf := range inFlows {
		if visited[sf.ID] {
			continue
		}
		visited[sf.ID] = true

		source := m.FlowElements[sf.SourceRef]
		if source == nil {
			continue
		}

		// 为每条分支创建 passRoads 的独立副本
		newPassRoads := make([]*FlowElement, len(passRoads))
		copy(newPassRoads, passRoads)

		if source.Type == ElementTypeUserTask {
			newPassRoads = append(newPassRoads, source)
		}

		roads = m.findRoad(source.ID, newPassRoads, visited, roads)
	}
	return roads
}

// intersectUserTaskSlices 取两个 UserTask 切片的交集（按 ID 匹配）
func intersectUserTaskSlices(a, b []*FlowElement) []*FlowElement {
	set := make(map[string]*FlowElement, len(b))
	for _, el := range b {
		set[el.ID] = el
	}
	var result []*FlowElement
	for _, el := range a {
		if _, ok := set[el.ID]; ok {
			result = append(result, el)
		}
	}
	return result
}

// IsSequentialReferTarget 判断目标节点相对于当前节点是否为串行关系
// 对标原项目 FlowableUtils.iteratorCheckSequentialReferTarget()
//
// 退回操作的前置校验：用户手动指定的目标节点必须在当前节点的"必经之路"上
// 从当前节点沿入口连线向上扫描，每条分支都必须能到达目标节点
// 如果某条分支走到开始事件还没遇到目标节点 → 非串行，拒绝退回
//
// 串行 ✓：
//
//	task_C → task_B → gateway → task_manager(=target) → task_apply → start
//
// 并行 ✗：
//
//	task_C → task_B → gateway(并行) → task_A → start   ← task_A 分支到顶没遇到 target
func (m *BPMNModel) IsSequentialReferTarget(currentID, targetID string) bool {
	return m.checkSequentialReferTargetDFS(currentID, targetID, make(map[string]bool))
}

// checkSequentialReferTargetDFS 串行校验的递归实现
// 沿入口连线向上 DFS，遇到目标节点则完成该分支，到达开始事件则判定非串行
func (m *BPMNModel) checkSequentialReferTargetDFS(currentID, targetID string, visited map[string]bool) bool {
	inFlows := m.GetIncomingSequenceFlows(currentID)
	for _, sf := range inFlows {
		if visited[sf.ID] {
			continue
		}
		visited[sf.ID] = true

		source := m.FlowElements[sf.SourceRef]
		if source == nil {
			continue
		}

		// 这条分支遇到了目标节点 → 该分支满足串行，检查下一条分支
		if source.ID == targetID {
			continue
		}
		// 到达开始事件还没遇到目标 → 非串行
		if source.Type == ElementTypeStartEvent {
			return false
		}
		// 递归向上检查
		if !m.checkSequentialReferTargetDFS(source.ID, targetID, visited) {
			return false
		}
	}
	return true
}
