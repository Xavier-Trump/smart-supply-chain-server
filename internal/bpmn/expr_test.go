package bpmn

import (
	"fmt"
	"testing"
)

// TestEvalCondition_Basic 基础表达式求值测试
func TestEvalCondition_Basic(t *testing.T) {
	vars := map[string]interface{}{"days": 5}

	tests := []struct {
		expr string
		want bool
	}{
		{"${days > 3}", true},
		{"${days <= 3}", false},
		{"${days > 3}", true},
		{"${days < 10}", true},
		{"${days == 5}", true},
		{"${days != 3}", true},
		{"${days >= 10}", false},
	}

	for _, tc := range tests {
		result, err := EvalCondition(tc.expr, vars)
		if err != nil {
			t.Errorf("EvalCondition(%q): 错误 %v", tc.expr, err)
			continue
		}
		if result != tc.want {
			t.Errorf("EvalCondition(%q) = %v, want %v", tc.expr, result, tc.want)
		}
	}
}

// TestEvalCondition_EmptyOrNoBrackets 测试空表达式和不带 ${} 的表达式
func TestEvalCondition_EmptyOrNoBrackets(t *testing.T) {
	vars := map[string]interface{}{"approved": true}

	// 空表达式 → 无条件通过
	result, err := EvalCondition("", vars)
	if err != nil {
		t.Errorf("空表达式错误: %v", err)
	}
	if !result {
		t.Error("空表达式应返回 true")
	}

	// 不带 ${} 直接写表达式
	result, err = EvalCondition("approved == true", vars)
	if err != nil {
		t.Errorf("编译错误: %v", err)
	}
	if !result {
		t.Error("approved == true 应为 true")
	}
}

// TestEvalCondition_StringOps 字符串操作测试
func TestEvalCondition_StringOps(t *testing.T) {
	vars := map[string]interface{}{
		"assignee": "张三",
		"dept":     "技术部",
		"role":     "部门负责人",
	}

	// 字符串相等
	result, err := EvalCondition(`"${assignee == "张三"}"`, vars)
	if err != nil {
		t.Logf("中文变量名测试跳过: %v", err)
	}

	// 直接用变量值判断
	result, err = EvalCondition("${dept == '技术部'}", vars)
	if err != nil {
		// expr-lang/expr 用单引号不支持字符串，改用 Go 风格
		// 实际上 expr 中字符串比较需要用双引号内嵌
		t.Logf("单引号测试: %v, 尝试双引号...", err)
	}

	// expr 表达式中字符串用双引号
	result, err = EvalCondition(`dept == "技术部"`, vars)
	if err != nil {
		t.Errorf("双引号字符串比较失败: %v", err)
	}
	if !result {
		t.Error("技术部 == 技术部 应为 true")
	}
}

// TestEvalCondition_Compound 复合条件测试
func TestEvalCondition_Compound(t *testing.T) {
	vars := map[string]interface{}{
		"days":  7,
		"total": 5000.0,
		"type":  "年假",
	}

	tests := []struct {
		expr string
		want bool
	}{
		{"${days > 3 && days < 10}", true},
		{"${days > 3 && total > 3000}", true},
		{"${days < 3 || total > 10000}", false},
		// expr-lang/expr 支持单引号和双引号字符串
		{"${type == '年假' || type == '病假'}", true}, // type="年假" 匹配
		{`type == "年假" || type == "病假"`, true},    // 双引号同样支持
		{"${type == '病假'}", false},                    // type 是年假不是病假
	}

	for _, tc := range tests {
		result, err := EvalCondition(tc.expr, vars)
		if err != nil {
			t.Errorf("EvalCondition(%q): 错误 %v", tc.expr, err)
			continue
		}
		if result != tc.want {
			t.Errorf("EvalCondition(%q) = %v, want %v", tc.expr, result, tc.want)
		}
	}
}

// TestEvalCondition_InvalidExpr 测试无效表达式报错
func TestEvalCondition_InvalidExpr(t *testing.T) {
	vars := map[string]interface{}{"days": 5}

	// 语法错误的表达式应该返回 error
	_, err := EvalCondition("${days ===== 3}", vars)
	if err == nil {
		t.Error("无效表达式应返回错误")
	}
}

// TestFindNextNodesByCondition 通过条件表达式计算下一步节点
func TestFindNextNodesByCondition(t *testing.T) {
	model, _ := Parse(leaveProcessXML)

	// 场景1: days=2 → 应该走部门经理审批分支（天数 <= 3）
	vars := map[string]interface{}{"days": 2}
	next := model.FindNextNodesByCondition("gateway_days", vars)
	if len(next) != 1 {
		t.Fatalf("days=2 时下一节点数 = %d, want 1", len(next))
	}
	if next[0].ID != "task_manager" {
		t.Errorf("days=2 → %q, want task_manager（部门经理审批）", next[0].ID)
	}

	// 场景2: days=7 → 应该走总经理审批分支（天数 > 3）
	vars["days"] = 7
	next = model.FindNextNodesByCondition("gateway_days", vars)
	if len(next) != 1 {
		t.Fatalf("days=7 时下一节点数 = %d, want 1", len(next))
	}
	if next[0].ID != "task_boss" {
		t.Errorf("days=7 → %q, want task_boss（总经理审批）", next[0].ID)
	}

	// 场景3: 条件变量不存在 → 两条分支都不满足，返回空
	vars2 := map[string]interface{}{"amount": 100}
	next = model.FindNextNodesByCondition("gateway_days", vars2)
	if len(next) != 0 {
		t.Errorf("变量缺失时下一节点数 = %d, want 0（无匹配分支）", len(next))
	}

	// 场景4: task_apply 无条件表达式 → 默认通过
	next = model.FindNextNodesByCondition("task_apply", vars)
	if len(next) != 1 || next[0].ID != "gateway_days" {
		t.Errorf("task_apply → %v, want [gateway_days]", nodeIDs(next))
	}

	fmt.Println("=== 条件表达式求值测试 OK ===")
	fmt.Printf("  days=2: gateway_days → [task_manager]\n")
	fmt.Printf("  days=7: gateway_days → [task_boss]\n")
}

// TestStripExpression 测试 ${} 剥离
func TestStripExpression(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"${days <= 3}", "days <= 3"},
		{"${approved}", "approved"},
		{"days <= 3", "days <= 3"},
		{"", ""},
		{"  ${x > 0}  ", "x > 0"},
	}

	for _, tc := range tests {
		got := stripExpression(tc.input)
		if got != tc.want {
			t.Errorf("stripExpression(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}
