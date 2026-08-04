package bpmn

import (
	"testing"
)

// mockGroupToUsers 模拟 service 层注入的角色展开回调
// 角色 "2" → 用户 102,103；角色 "3" → 用户 103；未知角色 → 空
func mockGroupToUsers(group string) []string {
	switch group {
	case "2":
		return []string{"102", "103"}
	case "3":
		return []string{"103"}
	}
	return nil
}

// TestResolveApprovers_Assignee 验证 assignee 模式：fixed 表达式求值 + dynamic 从 approval 读取
func TestResolveApprovers_Assignee(t *testing.T) {
	env := mockFlowElEnv(map[string]interface{}{"INITIATOR": float64(100)})

	// fixed + 表达式 → 部门负责人（复用 9.6 的 flowEl 函数）
	target := &FlowElement{ID: "task_dept", UserType: UserTypeAssignee, DataType: DataTypeFixed, Assignee: "${flowEl.findDeptLeader(INITIATOR)}"}
	assignee, candidates, err := ResolveApprovers(target, env, nil)
	if err != nil {
		t.Fatalf("assignee fixed 解析失败: %v", err)
	}
	if assignee != "200" || len(candidates) != 0 {
		t.Errorf("assignee fixed = (%q, %v), want (\"200\", [])", assignee, candidates)
	}

	// fixed + 字面量 → 原样返回
	target2 := &FlowElement{ID: "task_admin", UserType: UserTypeAssignee, DataType: DataTypeFixed, Assignee: "admin"}
	assignee, _, err = ResolveApprovers(target2, env, nil)
	if err != nil || assignee != "admin" {
		t.Errorf("assignee 字面量 = %q, err=%v, want \"admin\"", assignee, err)
	}

	// dynamic + 流程变量 approval 单值 → 读取
	dynEnv := map[string]interface{}{VarNameApproval: "105"}
	target3 := &FlowElement{ID: "task_dyn", UserType: UserTypeAssignee, DataType: DataTypeDynamic}
	assignee, _, err = ResolveApprovers(target3, dynEnv, nil)
	if err != nil || assignee != "105" {
		t.Errorf("assignee dynamic = %q, err=%v, want \"105\"", assignee, err)
	}

	// dynamic + approval 缺失 → 空（任务无人认领）
	assignee, _, err = ResolveApprovers(target3, map[string]interface{}{}, nil)
	if err != nil || assignee != "" {
		t.Errorf("assignee dynamic 缺失 = %q, err=%v, want \"\"", assignee, err)
	}
}

// TestResolveApprovers_CandidateUsers 验证 candidateUsers 模式
func TestResolveApprovers_CandidateUsers(t *testing.T) {
	env := mockFlowElEnv(map[string]interface{}{})

	// fixed + 逗号字面量 → 候选人列表
	target := &FlowElement{ID: "task_cu", UserType: UserTypeCandidateUsers, DataType: DataTypeFixed, CandidateUsers: []string{"102", "103"}}
	assignee, candidates, err := ResolveApprovers(target, env, nil)
	if err != nil || assignee != "" {
		t.Fatalf("candidateUsers fixed err=%v assignee=%q", err, assignee)
	}
	if len(candidates) != 2 || candidates[0] != "102" || candidates[1] != "103" {
		t.Errorf("candidateUsers fixed = %v, want [102 103]", candidates)
	}

	// dynamic + approval "102,103" → 候选人列表
	target2 := &FlowElement{ID: "task_cu2", UserType: UserTypeCandidateUsers, DataType: DataTypeDynamic}
	assignee, candidates, err = ResolveApprovers(target2, map[string]interface{}{VarNameApproval: "102,103"}, nil)
	if err != nil || assignee != "" {
		t.Fatalf("candidateUsers dynamic err=%v assignee=%q", err, assignee)
	}
	if len(candidates) != 2 {
		t.Errorf("candidateUsers dynamic = %v, want [102 103]", candidates)
	}

	// dynamic + approval 是 []interface{}（前端传数组）→ 同样解析
	target3 := &FlowElement{ID: "task_cu3", UserType: UserTypeCandidateUsers, DataType: DataTypeDynamic}
	_, candidates, err = ResolveApprovers(target3, map[string]interface{}{VarNameApproval: []interface{}{float64(102), float64(103)}}, nil)
	if err != nil {
		t.Fatalf("candidateUsers 数组解析失败: %v", err)
	}
	if len(candidates) != 2 {
		t.Errorf("candidateUsers 数组 = %v, want [102 103]", candidates)
	}

	// dynamic + approval 缺失 → 空候选
	_, candidates, err = ResolveApprovers(target3, map[string]interface{}{}, nil)
	if err != nil || len(candidates) != 0 {
		t.Errorf("candidateUsers 缺失 = %v, err=%v, want []", candidates, err)
	}
}

// TestResolveApprovers_CandidateGroups 验证 candidateGroups 模式（按角色展开）
func TestResolveApprovers_CandidateGroups(t *testing.T) {
	// fixed + 角色ID字面量 → 展开为用户（跨角色去重）
	target := &FlowElement{ID: "task_cg", UserType: UserTypeCandidateGroups, DataType: DataTypeFixed, CandidateGroups: []string{"2", "3"}}
	assignee, candidates, err := ResolveApprovers(target, nil, mockGroupToUsers)
	if err != nil || assignee != "" {
		t.Fatalf("candidateGroups fixed err=%v assignee=%q", err, assignee)
	}
	// 角色2→[102,103] + 角色3→[103]，去重后 [102,103]
	if len(candidates) != 2 || candidates[0] != "102" || candidates[1] != "103" {
		t.Errorf("candidateGroups fixed = %v, want [102 103]", candidates)
	}

	// dynamic + approval 存角色ID → 同样按角色展开
	target2 := &FlowElement{ID: "task_cg2", UserType: UserTypeCandidateGroups, DataType: DataTypeDynamic}
	_, candidates, err = ResolveApprovers(target2, map[string]interface{}{VarNameApproval: "3"}, mockGroupToUsers)
	if err != nil {
		t.Fatalf("candidateGroups dynamic err=%v", err)
	}
	if len(candidates) != 1 || candidates[0] != "103" {
		t.Errorf("candidateGroups dynamic = %v, want [103]", candidates)
	}

	// 角色无用户 → 空候选
	_, candidates, err = ResolveApprovers(target, nil, func(string) []string { return nil })
	if err != nil || len(candidates) != 0 {
		t.Errorf("candidateGroups 空角色 = %v, err=%v, want []", candidates, err)
	}

	// 未注入 groupToUsers 回调（纯 bpmn 场景）→ 空候选不报错
	_, candidates, err = ResolveApprovers(target, nil, nil)
	if err != nil || len(candidates) != 0 {
		t.Errorf("candidateGroups 无回调 = %v, err=%v, want []", candidates, err)
	}
}

// TestResolveApprovers_InferUserType 验证兼容老流程定义：userType 为空时按已有属性推断
func TestResolveApprovers_InferUserType(t *testing.T) {
	// 只有 candidateGroups → 推断为候选组模式
	target := &FlowElement{ID: "task_old", CandidateGroups: []string{"2"}}
	_, candidates, err := ResolveApprovers(target, nil, mockGroupToUsers)
	if err != nil {
		t.Fatalf("推断 candidateGroups 失败: %v", err)
	}
	if len(candidates) != 2 {
		t.Errorf("推断候选组 = %v, want [102 103]", candidates)
	}

	// 只有 assignee → 推断为 assignee 模式
	target2 := &FlowElement{ID: "task_old2", Assignee: "admin"}
	assignee, _, err := ResolveApprovers(target2, nil, nil)
	if err != nil || assignee != "admin" {
		t.Errorf("推断 assignee = %q, err=%v, want admin", assignee, err)
	}
}
