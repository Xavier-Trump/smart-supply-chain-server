// bpmn 包的审批人分配解析：三种模式 × 两种时机
// 对标原项目 ProcessConstants + Flowable 的 assignee/candidateUsers/candidateGroups 解析
//
// 设计要点（分层约定）：
//  1. 本文件保持纯函数，不依赖 repository/DB
//  2. 候选组（candidateGroups）按角色展开用户需要查库，通过 groupToUsers 回调注入
//  3. service 层组装流程变量 + 自定义函数（9.6 BuildEnv）后调用本文件解析
package bpmn

import (
	"fmt"
	"strconv"
	"strings"
)

// 审批人分配模式与时机常量，对标原项目 ProcessConstants.java
// 三种模式：assignee 指定单人 / candidateUsers 候选人 / candidateGroups 候选组
// 两种时机：fixed 设计时固定 / dynamic 运行时从流程变量读取
const (
	UserTypeAssignee        = "assignee"        // 单个审批人（flowable:assignee）
	UserTypeCandidateUsers  = "candidateUsers"  // 候选人（flowable:candidateUsers，多人抢单）
	UserTypeCandidateGroups = "candidateGroups" // 候选组（flowable:candidateGroups，按角色展开）
	DataTypeFixed           = "fixed"           // 固定：设计时确定审批人
	DataTypeDynamic         = "dynamic"         // 动态：运行时由前端通过流程变量指定
	VarNameApproval         = "approval"        // 审批人流程变量名（对标 ProcessConstants.PROCESS_APPROVAL）
)

// ResolveApprovers 解析 UserTask 节点的审批人分配，返回 assignee（单人模式）与候选人列表（候选模式）
// 入参：
//   target       — BPMN 节点（读取 UserType/DataType/Assignee/CandidateUsers/CandidateGroups）
//   env          — 表达式求值环境（BuildEnv 合并流程变量 + flowEl 自定义函数）
//   groupToUsers — 候选组展开回调：角色标识 → 用户ID列表（service 层注入查库实现，可为 nil）
//
// 分派规则（三种模式 × 两种时机）：
//
//	assignee + fixed    → 属性值求值（表达式或字面量）→ assignee
//	assignee + dynamic  → 从流程变量 approval 读取单个审批人 → assignee
//	candidateUsers + fixed   → 属性值求值出用户ID列表 → candidates
//	candidateUsers + dynamic → 从流程变量 approval 读取用户ID列表 → candidates
//	candidateGroups + fixed  → 属性值为角色标识，经 groupToUsers 展开 → candidates
//	candidateGroups + dynamic → 从流程变量 approval 读取角色标识，经 groupToUsers 展开 → candidates
//
// 兼容老流程定义：userType 为空时按已有属性推断（candidateGroups > candidateUsers > assignee）
// 返回值语义：assignee 模式返回 (ID, nil)；候选模式返回 ("", 候选人列表)；均无则返回空
func ResolveApprovers(target *FlowElement, env map[string]interface{}, groupToUsers func(string) []string) (string, []string, error) {
	userType := target.UserType
	if userType == "" {
		// 兼容未配置 userType 的老流程定义，按已有属性推断分配模式
		switch {
		case len(target.CandidateGroups) > 0:
			userType = UserTypeCandidateGroups
		case len(target.CandidateUsers) > 0:
			userType = UserTypeCandidateUsers
		case target.Assignee != "":
			userType = UserTypeAssignee
		default:
			return "", nil, nil
		}
	}

	dataType := target.DataType
	if dataType == "" {
		dataType = DataTypeFixed
	}

	switch userType {
	case UserTypeAssignee:
		if dataType == DataTypeDynamic {
			// 动态单人：从流程变量 approval 读取，取第一个值
			ids := ValueToIDList(env[VarNameApproval])
			if len(ids) > 0 {
				return ids[0], nil, nil
			}
			return "", nil, nil
		}
		// 固定单人：表达式求值或字面量原样返回（9.6 ResolveAssignee）
		a, err := ResolveAssignee(target.Assignee, env)
		if err != nil {
			return "", nil, fmt.Errorf("节点 %s 审批人表达式 %s 求值失败: %w", target.ID, target.Assignee, err)
		}
		return a, nil, nil

	case UserTypeCandidateUsers:
		ids, err := resolveCandidateIDs(target, dataType, env, target.CandidateUsers)
		if err != nil {
			return "", nil, err
		}
		return "", dedupStrings(ids), nil

	case UserTypeCandidateGroups:
		groups, err := resolveCandidateIDs(target, dataType, env, target.CandidateGroups)
		if err != nil {
			return "", nil, err
		}
		if groupToUsers == nil {
			// 未注入角色展开回调（bpmn 纯函数场景），无法展开，返回空候选
			return "", nil, nil
		}
		// 角色标识 → 用户ID，跨角色去重
		var users []string
		seen := make(map[string]bool)
		for _, g := range groups {
			for _, uid := range groupToUsers(g) {
				if !seen[uid] {
					seen[uid] = true
					users = append(users, uid)
				}
			}
		}
		return "", users, nil
	}
	return "", nil, nil
}

// resolveCandidateIDs 解析候选模式的取值来源
// dynamic → 从流程变量 approval 读取标识列表；fixed → 属性值求值（表达式或逗号字面量）
func resolveCandidateIDs(target *FlowElement, dataType string, env map[string]interface{}, attrIDs []string) ([]string, error) {
	if dataType == DataTypeDynamic {
		return ValueToIDList(env[VarNameApproval]), nil
	}
	attr := strings.Join(attrIDs, ",")
	if !IsExpression(attr) {
		// 字面量逗号分隔（如 "2,3" 或 "102,103"）
		return splitCommaSeparated(attr), nil
	}
	// 表达式求值（如 ${flowEl.getUsers(...)}），结果为单个标识或逗号分隔
	v, err := EvalValue(attr, env)
	if err != nil {
		return nil, fmt.Errorf("节点 %s 候选人表达式 %s 求值失败: %w", target.ID, attr, err)
	}
	return ValueToIDList(v), nil
}

// ValueToIDList 将流程变量值统一转为字符串标识列表
// 兼容各种来源的格式：
//   - float64/int64/int：单个数字ID（GetProcessVariables 的 parseVariableValue 会把数字转 float64）
//   - string："102"、"102,103"、"[102 103]"（Go 对 []interface{} 的 fmt.Sprintf 结果）
//   - []interface{} / []string：前端传数组
//   - nil/空/占位："<nil>"、"nil" 被忽略
func ValueToIDList(v interface{}) []string {
	if v == nil {
		return nil
	}
	switch n := v.(type) {
	case string:
		s := strings.TrimSpace(n)
		// 忽略 nil 占位
		if s == "" || s == "<nil>" || s == "nil" {
			return nil
		}
		// 兼容 Go 对切片 fmt.Sprintf 产生的 "[102 103]" 格式
		s = strings.TrimPrefix(s, "[")
		s = strings.TrimSuffix(s, "]")
		if strings.Contains(s, ",") {
			return splitCommaSeparated(s)
		}
		// 空格分隔（Go 切片打印格式）或单个标识
		var out []string
		for _, p := range strings.Fields(s) {
			p = strings.TrimSpace(p)
			if p != "" && p != "<nil>" {
				out = append(out, p)
			}
		}
		return out
	case float64:
		return []string{strconv.FormatInt(int64(n), 10)}
	case int64:
		return []string{strconv.FormatInt(n, 10)}
	case int:
		return []string{strconv.Itoa(n)}
	case []interface{}:
		var out []string
		for _, item := range n {
			out = append(out, ValueToIDList(item)...)
		}
		return out
	case []string:
		return n
	default:
		return nil
	}
}

// dedupStrings 字符串去重并去空白，保持首次出现顺序
func dedupStrings(in []string) []string {
	seen := make(map[string]bool, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}
