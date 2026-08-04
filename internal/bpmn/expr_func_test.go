package bpmn

import (
	"testing"
)

// 测试用自定义表达式函数对象，模拟 service 层注入的 flowEl
// 与 service/flow_el.go 的 FindDeptLeader 签名一致
func mockFlowEl() *FlowEl {
	return &FlowEl{
		FindDeptLeader: func(userID interface{}) (interface{}, error) {
			// 模拟查库：发起人 100 → 部门负责人 200；发起人 999 → 找不到（返回 nil）
			switch userID.(type) {
			case float64:
				if userID.(float64) == 100 {
					return int64(200), nil
				}
			case int64:
				if userID.(int64) == 100 {
					return int64(200), nil
				}
			}
			return nil, nil
		},
	}
}

// mockFlowElEnv 构造带自定义函数的求值环境（对标 service 层 buildExprEnv）
func mockFlowElEnv(variables map[string]interface{}) map[string]interface{} {
	fl := mockFlowEl()
	return BuildEnv(variables, fl.EnvMap())
}

// TestFindDeptLeader_Eval 验证自定义函数 flowEl.findDeptLeader 注册后可被表达式引擎调用
func TestFindDeptLeader_Eval(t *testing.T) {
	// 发起人 INITIATOR=100（float64，与流程变量解析结果一致）
	env := mockFlowElEnv(map[string]interface{}{"INITIATOR": float64(100)})

	// 表达式求值：返回部门负责人 userId
	v, err := EvalValue("${flowEl.findDeptLeader(INITIATOR)}", env)
	if err != nil {
		t.Fatalf("findDeptLeader 表达式求值失败: %v", err)
	}
	if v == nil {
		t.Fatal("findDeptLeader 应返回部门负责人ID，实际为 null")
	}
	if got, want := assigneeToStr(v), "200"; got != want {
		t.Errorf("findDeptLeader 结果 = %s, want %s", got, want)
	}
}

// TestFindDeptLeader_NotFound 验证部门无负责人时表达式返回 null，assignee 置空
func TestFindDeptLeader_NotFound(t *testing.T) {
	env := mockFlowElEnv(map[string]interface{}{"INITIATOR": float64(999)})

	// 表达式求值结果应为 nil
	v, err := EvalValue("${flowEl.findDeptLeader(INITIATOR)}", env)
	if err != nil {
		t.Fatalf("表达式求值失败: %v", err)
	}
	if v != nil {
		t.Errorf("未找到负责人时结果应为 null, 实际为 %v", v)
	}

	// ResolveAssignee 对 null 结果应返回空字符串
	assignee, err := ResolveAssignee("${flowEl.findDeptLeader(INITIATOR)}", env)
	if err != nil {
		t.Fatalf("ResolveAssignee 失败: %v", err)
	}
	if assignee != "" {
		t.Errorf("未找到负责人时 assignee 应为空, 实际为 %q", assignee)
	}
}

// TestResolveAssignee_Modes 验证审批人表达式的三种写法
func TestResolveAssignee_Modes(t *testing.T) {
	env := mockFlowElEnv(map[string]interface{}{"INITIATOR": float64(100)})

	tests := []struct {
		name     string
		assignee string
		want     string
		wantErr  bool
	}{
		{"普通字符串原样返回", "admin", "admin", false},
		{"空字符串", "", "", false},
		{"${INITIATOR}发起人", "${INITIATOR}", "100", false},
		{"自定义函数部门负责人", "${flowEl.findDeptLeader(INITIATOR)}", "200", false},
	}

	for _, tc := range tests {
		got, err := ResolveAssignee(tc.assignee, env)
		if tc.wantErr {
			if err == nil {
				t.Errorf("%s: 应返回错误, 实际 %q", tc.name, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: 求值失败 %v", tc.name, err)
			continue
		}
		if got != tc.want {
			t.Errorf("%s: ResolveAssignee(%q) = %q, want %q", tc.name, tc.assignee, got, tc.want)
		}
	}
}

// TestIsExpression 验证 BPMN 表达式的识别
func TestIsExpression(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"${flowEl.findDeptLeader(INITIATOR)}", true},
		{"${INITIATOR}", true},
		{"admin", false},
		{"", false},
	}
	for _, tc := range tests {
		if got := IsExpression(tc.input); got != tc.want {
			t.Errorf("IsExpression(%q) = %v, want %v", tc.input, got, tc.want)
		}
	}
}

// TestResolveAssignee_InvalidExpr 验证非法表达式返回错误
func TestResolveAssignee_InvalidExpr(t *testing.T) {
	env := mockFlowElEnv(map[string]interface{}{"INITIATOR": float64(100)})

	// 方法名不存在 → 运行期报错（cannot call nil）
	_, err := ResolveAssignee("${flowEl.nonexistent(INITIATOR)}", env)
	if err == nil {
		t.Error("未定义函数应返回错误")
	}

	// 语法错误（括号未闭合但 ${} 完整）→ 编译期报错
	_, err = ResolveAssignee("${flowEl.findDeptLeader(INITIATOR}", env)
	if err == nil {
		t.Error("语法错误表达式应返回错误")
	}
}

// TestResolveAssignee_MissingInitiator 验证 INITIATOR 变量缺失时的兜底行为
// 说明：
//   - ${INITIATOR} 单独引用缺失变量 → expr 编译期报"unknown name"（合理防御）
//   - flowEl.findDeptLeader(INITIATOR) → 形参是 interface{}，expr 把缺失变量解析为 nil 传入，
//     函数侧 toInt64(nil)==0 兜底返回 nil,nil，表达式结果为 null → assignee 置空（不报错）
//   - 真实 service 层发起流程时总会注入 INITIATOR，缺失场景只出现在流程定义有误时，
//     resolveAssigneeExpr 捕获编译错误/空结果后记录告警并返回空 assignee，任务留空等待认领
func TestResolveAssignee_MissingInitiator(t *testing.T) {
	env := mockFlowElEnv(map[string]interface{}{})

	// ${INITIATOR} 直接引用缺失变量 → 编译报错
	if _, err := ResolveAssignee("${INITIATOR}", env); err == nil {
		t.Error("INITIATOR 缺失时 ${INITIATOR} 应返回错误")
	}

	// flowEl.findDeptLeader 引用缺失变量 → nil 传入函数，函数兜底返回 null，assignee 置空
	assignee, err := ResolveAssignee("${flowEl.findDeptLeader(INITIATOR)}", env)
	if err != nil {
		t.Fatalf("findDeptLeader 在 INITIATOR 缺失时应兜底返回空而非错误: %v", err)
	}
	if assignee != "" {
		t.Errorf("INITIATOR 缺失时 assignee 应为空, 实际为 %q", assignee)
	}
}
