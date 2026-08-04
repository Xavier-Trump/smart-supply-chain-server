package bpmn

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/expr-lang/expr"
)

// BuildEnv 构造表达式求值环境：合并流程变量与自定义函数对象
// variables: 流程运行时变量（如 {"days": 5, "INITIATOR": 100}）
// customFuncs: 自定义函数对象集合，key 为对象名 value 为函数表
//
// 对标原项目 Aviator 的自定义函数机制（BaseEl 接口 + FlowEl 实现）：
// 原项目在流程图中写 ${flowEl.findDeptLeader(INITIATOR)}，Aviator 会把它解析成
// 调用 flowEl 对象上的 findDeptLeader 方法
// Go 侧采用同样的语义：把 "flowEl" 作为一个 map 注入 env，map 里放函数
// 表达式求值时 expr 引擎会自动完成 flowEl 成员查找与函数调用
func BuildEnv(variables, customFuncs map[string]interface{}) map[string]interface{} {
	env := make(map[string]interface{}, len(variables)+len(customFuncs))
	for k, v := range variables {
		env[k] = v
	}
	for k, v := range customFuncs {
		env[k] = v
	}
	return env
}

// EvalValue 求值 BPMN 表达式，返回任意类型结果（区别于 EvalCondition 的布尔结果）
// expression 是 BPMN XML 中的表达式字符串（如 "${flowEl.findDeptLeader(INITIATOR)}"）
// env 由 BuildEnv 构造，包含流程变量和自定义函数
//
// 用于审批人表达式的运行时求值：求值结果为部门负责人 userId
// 对标原项目 Flowable 对 flowable:assignee 表达式的求值（AviatorEvaluator.execute）
func EvalValue(expression string, env map[string]interface{}) (interface{}, error) {
	exprStr := stripExpression(expression)
	if exprStr == "" {
		return nil, fmt.Errorf("表达式为空")
	}

	program, err := expr.Compile(exprStr, expr.Env(env))
	if err != nil {
		return nil, fmt.Errorf("表达式编译失败 %q: %w", exprStr, err)
	}

	output, err := expr.Run(program, env)
	if err != nil {
		return nil, fmt.Errorf("表达式求值失败 %q: %w", exprStr, err)
	}
	return output, nil
}

// IsExpression 判断字符串是否为 BPMN 表达式（以 ${ 开头以 } 结尾）
// "${INITIATOR}" → true，"${flowEl.findDeptLeader(INITIATOR)}" → true，"admin" → false
func IsExpression(s string) bool {
	s = strings.TrimSpace(s)
	return strings.HasPrefix(s, "${") && strings.HasSuffix(s, "}")
}

// ResolveAssignee 解析 UserTask 审批人表达式，返回最终 assignee 字符串
// assignee 是 BPMN 节点的 flowable:assignee 属性值，支持三种写法：
//
//	1. 普通字符串（如 "admin"）→ 原样返回（固定审批人ID）
//	2. ${INITIATOR} → 取 env 中的发起人变量值
//	3. ${flowEl.findDeptLeader(INITIATOR)} → 自定义函数表达式求值，返回部门负责人 userId
//
// 求值结果为 null（找不到审批人）时返回空字符串，表达式非法时返回错误
// 对标原项目 Flowable 运行时对 assignee 表达式求值后 setAssignee 的过程
func ResolveAssignee(assignee string, env map[string]interface{}) (string, error) {
	if assignee == "" {
		return "", nil
	}
	if !IsExpression(assignee) {
		return assignee, nil
	}

	v, err := EvalValue(assignee, env)
	if err != nil {
		return "", err
	}
	if v == nil {
		// 求值结果为 null（如未找到部门负责人），assignee 置空
		return "", nil
	}
	return assigneeToStr(v), nil
}

// assigneeToStr 将表达式求值结果转为 assignee 字符串
// 兼容 expr 引擎返回的 float64（流程变量数字统一被 parseVariableValue 转成 float64）
// 以及 findDeptLeader 返回的 int64
func assigneeToStr(v interface{}) string {
	switch n := v.(type) {
	case float64:
		return strconv.FormatInt(int64(n), 10)
	case int64:
		return strconv.FormatInt(n, 10)
	case int:
		return strconv.Itoa(n)
	case string:
		return n
	default:
		return fmt.Sprintf("%v", v)
	}
}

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
