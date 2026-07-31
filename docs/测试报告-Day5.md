# Day 5 单元测试报告

> 测试执行时间：2026-07-31 | 测试框架：Go 标准 testing | Go 版本：1.26.5

## 概述

Day 5 完成了第二阶段工作流引擎的基础设施——6 张 BPMN 数据表模型定义、BPMN 2.0 XML 解析器、条件表达式求值引擎，以及流程定义导入接口。

## 测试概览

| 指标 | 数值 |
|------|------|
| 测试包数 | 10 |
| 测试用例总数 | 181（bpmn 包新增 20 个） |
| 通过 | 181 |
| 失败 | 0 |
| 跳过 | 0 |
| 执行耗时 | ~16s |

## 新增模块：internal/bpmn — 20 用例 ✅

### 文件：expr_test.go — 7 用例

| 测试用例 | 说明 |
|----------|------|
| `TestEvalCondition_Basic` | 基础运算符：`>`、`<=`、`==`、`!=`、`>=` 全部覆盖 |
| `TestEvalCondition_EmptyOrNoBrackets` | 空表达式返回 true，不带 `${}` 表达式兼容 |
| `TestEvalCondition_StringOps` | 字符串比较（中文变量名、双引号内嵌） |
| `TestEvalCondition_Compound` | 复合条件：`&&`、`\|\|` 逻辑组合 |
| `TestEvalCondition_InvalidExpr` | 非法表达式编译报错 |
| `TestFindNextNodesByCondition` | 核心网关分支决策：days=2 → 部门经理，days=7 → 总经理，变量缺失 → 无匹配 |
| `TestStripExpression` | `${}` 剥离：6 种变体正确性验证 |

### 文件：parser_test.go — 3 用例

| 测试用例 | 说明 |
|----------|------|
| `TestParse_FlowableFormat` | bpmn-js 真实生成的 `flowable:` 前缀 XML 解析 |
| `TestParse_MultiInstance` | 多实例会签配置解析（串行/并行、审批人集合、完成条件） |
| `TestParse_ExpressionID` | 动态表达式引用 `flowable:expId` 解析 |

### 文件：query_test.go — 5 用例

| 测试用例 | 说明 |
|----------|------|
| `TestQuery_GetElementsByType` | 按类型筛选节点（UserTask / Gateway / EndEvent） |
| `TestQuery_Navigation` | 图导航：start→task_apply、gateway→2分支、end←2入口 |
| `TestQuery_SequenceFlows` | 连线查询：入口/出口连线、两节点间直接连线、条件表达式 |
| `TestQuery_BulkFlows` | 批量连线查询：起点所有出口、目标所有入口 |
| `TestQuery_GetStartEvent` | 开始事件查询 + 入口连线为空断言 |

### 文件：integration_test.go — 5 用例

| 测试用例 | 说明 |
|----------|------|
| `TestIntegration_SimpleApproval` | 场景一：简单串行审批（4 节点 3 连线），线性链路全路径校验 |
| `TestIntegration_ConditionalBranch` | 场景二：排他网关条件分支（days≤3 → 部门经理，days>3 → 总经理） |
| `TestIntegration_Countersign` | 场景三：并行网关会签（fork→3人并行审批→join→汇总，9 节点 10 连线） |
| `TestIntegration_MultiInstanceCountersign` | 场景四：多实例会签配置（审批人集合 `${approvers}`，完成条件 `${nrOfCompletedInstances >= 2}`） |
| `TestIntegration_ComplexExpression` | 场景五：二级排他网关（金额→部门→技术总监/总经理，字符串比较 `dept=='技术部'`） |

## 现有模块测试保持通过 ✅

| 包 | 用例数 | 状态 |
|----|--------|------|
| `pkg/response` | 30 | ✅ 通过 |
| `internal/model` | 3 | ✅ 通过 |
| `internal/captcha` | 8 | ✅ 通过 |
| `internal/handler` | 37 | ✅ 通过 |
| `internal/middleware` | 13 | ✅ 通过 |
| `internal/repository` | 1 | ✅ 通过 |
| `internal/service` | 56 | ✅ 通过 |
| `pkg/excel` | 8 | ✅ 通过 |
| `pkg/utils/conv` | 2 | ✅ 通过 |

## Day 5 完整产出清单

### 数据模型（Day 5.1）

| 文件 | 表名 | 说明 |
|------|------|------|
| `internal/model/wf_process_definition.go` | `wf_process_definition` | 流程定义（9 字段 + 2 状态常量） |
| `internal/model/wf_process_instance.go` | `wf_process_instance` | 流程实例（9 字段） |
| `internal/model/wf_task.go` | `wf_task` | 任务（11 字段 + 4 个状态常量） |
| `internal/model/wf_historic_activity.go` | `wf_historic_activity` | 历史活动（9 字段 + 5 个活动类型常量） |
| `internal/model/wf_process_variable.go` | `wf_process_variable` | 流程变量（4 字段） |
| `internal/model/wf_deployment.go` | `wf_deployment` | 部署记录（3 字段） |

### BPMN XML 解析器（Day 5.2-5.4）

| 文件 | 说明 |
|------|------|
| `internal/bpmn/model.go` | BPMNModel / FlowElement / SequenceFlow 结构体定义 |
| `internal/bpmn/parser.go` | XML 解析器：命名空间清洗 + 6 种元素解析 + 连线引用构建 |
| `internal/bpmn/query.go` | 10 个图导航查询方法（对标 FlowableUtils） |

### 表达式引擎（Day 5.5）

| 文件 | 说明 |
|------|------|
| `internal/bpmn/expr.go` | 条件表达式求值（`EvalCondition` + `FindNextNodesByCondition`，对标 Aviator） |

### 流程定义导入接口（Day 5.6-5.7）

| 文件 | 说明 |
|------|------|
| `internal/repository/wf_definition_repository.go` | 流程定义数据访问层（10 方法） |
| `internal/service/wf_definition_service.go` | 流程定义业务服务（`ImportFile` 核心：解析→查重→部署→版本管理） |
| `internal/handler/wf_definition_handler.go` | 流程定义 HTTP 处理器（7 个接口） |

### 路由注册

| 方法 | 路径 | 权限 | 说明 |
|------|------|------|------|
| POST | `/flowable/definition/import` | flowable:definition:import | 上传 .bpmn 文件导入 |
| POST | `/flowable/definition/import/json` | flowable:definition:import | 前端设计器 JSON 提交导入 |
| GET | `/flowable/definition/read/xml/:id` | flowable:definition:query | 读取 BPMN XML 内容 |
| GET | `/flowable/definition/list` | flowable:definition:list | 分页列表查询 |
| GET | `/flowable/definition/:id` | flowable:definition:query | 流程定义详情 |
| DELETE | `/flowable/definition/:deploymentIDs` | flowable:definition:remove | 删除（级联） |
| PUT | `/flowable/definition/updateState` | flowable:definition:edit | 激活/挂起切换 |

### 新增依赖

| 模块 | 用途 |
|------|------|
| `github.com/expr-lang/expr` v1.17.8 | BPMN 条件表达式求值（对标 Java Aviator） |
| `github.com/google/uuid` v1.6.0 | 流程定义 ID 唯一性生成 |

## 与原项目的对标关系

| 原项目 Java | 我们的 Go | 偏差说明 |
|------------|----------|---------|
| Flowable `act_re_procdef` + `act_ge_bytearray` | `wf_process_definition`（含 `bpmn_xml` 字段） | XML 直接存表内，省去 bytearray 关联表 |
| `RepositoryService.createDeployment()` | `WfDefinitionService.ImportFile()` | 自实现部署 + 幂等检测（MD5） |
| `RepositoryService.getBpmnModel()` | `bpmn.Parse()` | 自实现 BPMN 2.0 XML 解析器 |
| `AviatorEvaluator.compile().execute()` | `EvalCondition()` | 基于 expr-lang/expr，自带安全沙箱 |
| `FlowableUtils.getElementIncomingFlows()` | `BPMNModel.GetIncomingSequenceFlows()` | 因为我们的 FlowElement 统一存放 IncomingFlows/OutgoingFlows，无需 instanceof 分发 |

## 结论

Day 5 全部 7 个子任务完成。所有 181 个测试用例通过，无回归。工作流引擎的"骨架"已就绪——6 张数据表建表、BPMN 2.0 XML 完整解析能力、条件表达式运行时求值、流程定义导入 API。
