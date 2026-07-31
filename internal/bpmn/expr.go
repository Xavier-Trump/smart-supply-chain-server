package bpmn

import (
	"fmt"
	"strings"

	"github.com/expr-lang/expr"
)

// EvalCondition 计算 BPMN 条件表达式，返回布尔结果
// expression 是 BPMN XML 中的条件字符串（如 "${days <= 3}"）
// variables 是流程运行时变量（如 {"days": 5}）
//
// 对标原项目 AviatorEvaluator.execute() + FindNextNodeUtil 中的条件判断
// 内部实现：剥离 ${} → expr.Compile → expr.Run
func EvalCondition(expression string, variables map[string]interface{}) (bool, error) {
	if expression == "" {
		// 无条件表达式 → 默认通过（无条件分支）
		return true, nil
	}

	exprStr := stripExpression(expression)
	if exprStr == "" {
		return true, nil
	}

	// 使用 expr-lang/expr 编译并求值，自带安全沙箱
	program, err := expr.Compile(exprStr, expr.Env(variables))
	if err != nil {
		return false, fmt.Errorf("表达式编译失败 %q: %w", exprStr, err)
	}

	output, err := expr.Run(program, variables)
	if err != nil {
		return false, fmt.Errorf("表达式求值失败 %q: %w", exprStr, err)
	}

	result, ok := output.(bool)
	if !ok {
		return false, fmt.Errorf("表达式 %q 的求值结果不是布尔值: %T", exprStr, output)
	}

	return result, nil
}

// stripExpression 剥离 BPMN 表达式的 ${} 包装，提取纯表达式内容
// "${days <= 3}"    → "days <= 3"
// "${approved}"     → "approved"
// "days <= 3"       → "days <= 3"   // 兼容不带 ${} 的写法
// ""                → ""
func stripExpression(expr string) string {
	expr = strings.TrimSpace(expr)
	if strings.HasPrefix(expr, "${") && strings.HasSuffix(expr, "}") {
		return expr[2 : len(expr)-1]
	}
	return expr
}

// FindNextNodesByCondition 从当前节点出发，计算出口条件，返回满足条件的下游 UserTask 节点
// 排他网关：只返回条件为 true 的那条分支
// 并行网关：返回所有下游 UserTask
// 普通节点：返回下一个节点（无条件）
//
// 对标原项目 FindNextNodeUtil.next() 的条件分支逻辑
func (m *BPMNModel) FindNextNodesByCondition(currentID string, variables map[string]interface{}) []*FlowElement {
	outFlows := m.GetOutgoingSequenceFlows(currentID)
	if len(outFlows) == 0 {
		return nil
	}

	var result []*FlowElement
	for _, sf := range outFlows {
		// 计算条件表达式——如果表达式为空或计算结果为 true，走这条分支
		pass, err := EvalCondition(sf.ConditionExpression, variables)
		if err != nil || !pass {
			continue
		}

		tgt := m.FlowElements[sf.TargetRef]
		if tgt == nil {
			continue
		}

		// 如果是 UserTask 直接加入结果；网关类型需要在引擎层递归
		result = append(result, tgt)
	}

	return result
}
