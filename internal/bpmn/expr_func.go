// bpmn 包的自定义表达式函数注册机制
// 对标原项目 FlowEl.java + BaseEl 接口——在 BPMN 流程图中可调用自定义函数
//
// 设计要点（与 Java 侧的差异与对齐）：
//  1. 原项目用 Spring 注入 ISysUserService 到 FlowEl，表达式引擎直接调 Java 方法查库
//  2. Go 侧 bpmn 包是纯函数引擎，不依赖 repository/DB，查库能力通过函数注入传入
//  3. 函数签名用 interface{} 作入参：流程变量数字在 GetProcessVariables 中被统一解析成
//     float64，expr 引擎调用 int64 形参函数会报类型错误，interface{} 形参自适应
//  4. 返回 (interface{}, error)：错误会被 expr 引擎包装，nil 表示"未找到"（对应 Java 返回 null）
package bpmn

// FindDeptLeaderFunc 部门负责人查询函数签名
// 入参 userId 是发起人用户ID（来自流程变量 INITIATOR）
// 返回值为部门负责人 userId；未找到时返回 nil, nil（对应原项目 Java 返回 null）
type FindDeptLeaderFunc func(userID interface{}) (interface{}, error)

// FlowEl 自定义表达式函数对象，对标原项目 FlowEl.java
// bpmn 包只负责定义容器结构，函数实现由 service 层注入（见 service/flow_el.go）
// 注入后调用 EnvMap 转成 expr 可求值的 map 形态（flowEl.findDeptLeader）
type FlowEl struct {
	// FindDeptLeader 查询发起人所在部门的部门负责人，签名对应原项目 findDeptLeader(Long userId)
	FindDeptLeader FindDeptLeaderFunc
}

// EnvMap 把 FlowEl 容器转成表达式引擎可调用的 map 形态
// 说明：expr-lang 的成员访问对标识符区分大小写，表达式里写的是小写 findDeptLeader，
// 而 Go 导出字段是 FindDeptLeader，直接放 struct 无法被小写方法名匹配
// 转成 map[string]interface{} 后 key 用小写函数名，表达式 flowEl.findDeptLeader(...) 即可求值
func (f *FlowEl) EnvMap() map[string]interface{} {
	m := make(map[string]interface{})
	if f.FindDeptLeader != nil {
		m["findDeptLeader"] = f.FindDeptLeader
	}
	return map[string]interface{}{"flowEl": m}
}
