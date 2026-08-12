// bpmn 包实现 BPMN 2.0 XML 的解析和内存模型
// 对标原项目 Flowable 的 BpmnModel / FlowElement / SequenceFlow 体系
// 只解析审批流需要的六种核心元素：
//
//	StartEvent, EndEvent, UserTask, ExclusiveGateway, ParallelGateway, SequenceFlow
package bpmn

// BPMNModel 解析后的 BPMN 流程内存模型，对标 Flowable 的 BpmnModel
// 一个 BPMN XML 文件可能包含多个 <process>，运行时取主流程即可
type BPMNModel struct {
	ProcessID     string                  // 流程定义ID（来自 <process id="...">）
	ProcessName   string                  // 流程名称（来自 <process name="...">）
	FlowElements  map[string]*FlowElement // id → 流程元素（节点），key 为 BPMN 元素 ID
	SequenceFlows []SequenceFlow          // 所有连线
}

// FlowElement BPMN 流程元素（节点），对标 Flowable 的 FlowElement 体系
// 六种元素类型通过 Type 字段区分
type FlowElement struct {
	ID                  string                            // 元素唯一ID（如 "task_apply"、"gateway_days"）
	Name                string                            // 显示名称（如 "填写请假单"）
	Type                string                            // 元素类型: userTask, exclusiveGateway, parallelGateway, startEvent, endEvent
	Assignee            string                            // 指定审批人（UserTask 专属，如 "admin" 或 "${INITIATOR}"）
	CandidateUsers      []string                          // 候选人列表（UserTask 专属，多人抢单）
	CandidateGroups     []string                          // 候选组列表（UserTask 专属，按角色分配）
	UserType            string                            // 审批人分配模式: assignee/candidateUsers/candidateGroups
	DataType            string                            // 分配时机: fixed=设计时固定, dynamic=运行时指定
	ExpressionID        string                            // 动态表达式ID（关联 sys_expression 表）
	FormKey             string                            // 表单ID（UserTask 专属，BPMN flowable:formKey 属性，关联 sys_form.form_id）
	ConditionExpression string                            // 网关出线条件表达式（SequenceFlow 专属，如 "${days>3}"）
	MultiInstance       *MultiInstanceLoopCharacteristics // 多实例配置（会签场景，可为 nil）
	IncomingFlows       []string                          // 入口连线 ID 列表（运行时填充，不在 XML 中）
	OutgoingFlows       []string                          // 出口连线 ID 列表（运行时填充，不在 XML 中）
}

// SequenceFlow BPMN 连线，连接两个节点
// 对标 Flowable 的 SequenceFlow
type SequenceFlow struct {
	ID                  string // 连线唯一ID
	SourceRef           string // 来源节点 ID
	TargetRef           string // 目标节点 ID
	ConditionExpression string // 条件表达式（网关分支使用，如 "${approved == true}"）
	Name                string // 连线名称
}

// MultiInstanceLoopCharacteristics 多实例循环特性，用于会签场景
// 对标 Flowable 的 MultiInstanceLoopCharacteristics
type MultiInstanceLoopCharacteristics struct {
	IsSequential bool   // true=串行会签（依次审批），false=并行会签（同时审批）
	Collection   string // 审批人集合变量名（如 "${approvers}"）
	ElementVariable string // 迭代变量名（如 "approver"）
	CompletionCondition string // 完成条件表达式（如 "${nrOfCompletedInstances >= 2}"）
}

// 元素类型常量，对应 BPMN 2.0 规范的六种核心元素
const (
	ElementTypeStartEvent       = "startEvent"
	ElementTypeEndEvent         = "endEvent"
	ElementTypeUserTask         = "userTask"
	ElementTypeExclusiveGateway = "exclusiveGateway"
	ElementTypeParallelGateway  = "parallelGateway"
)

// BPMN 2.0 XML 命名空间 URI
const bpmnNamespace = "http://www.omg.org/spec/BPMN/20100524/MODEL"

// 以下为 encoding/xml 解析用的内部结构体，不对外暴露
// 对标 BPMN 2.0 XML 的最外层 <definitions> 元素
type bpmnDefinitions struct {
	XMLName   struct{}      `xml:"definitions"`
	Processes []bpmnProcess `xml:"process"`
}

// <process> 元素——流程定义
type bpmnProcess struct {
	ID                string                `xml:"id,attr"`
	Name              string                `xml:"name,attr"`
	StartEvents       []bpmnStartEvent      `xml:"startEvent"`
	EndEvents         []bpmnEndEvent        `xml:"endEvent"`
	UserTasks         []bpmnUserTask        `xml:"userTask"`
	ExclusiveGateways []bpmnExclusiveGateway `xml:"exclusiveGateway"`
	ParallelGateways  []bpmnParallelGateway  `xml:"parallelGateway"`
	SequenceFlows     []bpmnSequenceFlow    `xml:"sequenceFlow"`
}

// <startEvent> — 开始事件
type bpmnStartEvent struct {
	ID   string `xml:"id,attr"`
	Name string `xml:"name,attr"`
}

// <endEvent> — 结束事件
type bpmnEndEvent struct {
	ID   string `xml:"id,attr"`
	Name string `xml:"name,attr"`
}

// <userTask> — 用户审批节点
// 审批人分配属性使用 flowable: 命名空间前缀，prepXML 已预先剥离
type bpmnUserTask struct {
	ID              string                                  `xml:"id,attr"`
	Name            string                                  `xml:"name,attr"`
	Assignee        string                                  `xml:"assignee,attr"`
	CandidateUsers  string                                  `xml:"candidateUsers,attr"`
	CandidateGroups string                                  `xml:"candidateGroups,attr"`
	UserType        string                                  `xml:"userType,attr"`      // 审批人分配模式 assignee/candidateUsers/candidateGroups
	DataType        string                                  `xml:"dataType,attr"`      // 分配时机 fixed/dynamic
	ExpID           string                                  `xml:"expId,attr"`         // 动态表达式ID（关联 sys_expression）
	FormKey         string                                  `xml:"formKey,attr"`       // 表单ID（关联 sys_form.form_id）
	MultiInstance   *bpmnMultiInstanceLoopCharacteristics   `xml:"multiInstanceLoopCharacteristics"`
}

// <exclusiveGateway> — 排他网关
type bpmnExclusiveGateway struct {
	ID   string `xml:"id,attr"`
	Name string `xml:"name,attr"`
}

// <parallelGateway> — 并行网关
type bpmnParallelGateway struct {
	ID   string `xml:"id,attr"`
	Name string `xml:"name,attr"`
}

// <sequenceFlow> — 连线
type bpmnSequenceFlow struct {
	ID                  string                 `xml:"id,attr"`
	Name                string                 `xml:"name,attr"`
	SourceRef           string                 `xml:"sourceRef,attr"`
	TargetRef           string                 `xml:"targetRef,attr"`
	ConditionExpression *bpmnConditionExpression `xml:"conditionExpression"`
}

// <conditionExpression> — 条件表达式（sequenceFlow 的子元素）
type bpmnConditionExpression struct {
	Text string `xml:",chardata"` // 表达式内容，如 "${days > 3}"
}

// <multiInstanceLoopCharacteristics> — 多实例循环特性
type bpmnMultiInstanceLoopCharacteristics struct {
	IsSequential        bool   `xml:"isSequential,attr"`
	Collection          string `xml:"collection,attr"`
	ElementVariable     string `xml:"elementVariable,attr"`
	CompletionCondition *bpmnConditionExpression `xml:"completionCondition"`
}
