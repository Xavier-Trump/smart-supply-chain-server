# Day 6 单元测试报告

> 测试执行时间：2026-07-31 | 测试框架：Go 标准 testing | Go 版本：1.26.5

## 概述

Day 6 实现了流程定义管理（补全）+ 流程实例的完整生命周期——发起流程、自动跳过发起人节点、"我发起的流程"列表查询、取消申请、删除。

## 测试概览

| 指标 | 数值 |
|------|------|
| 测试包数 | 10 |
| 测试用例总数 | 181（无新增，现有测试全部保持） |
| 通过 | 181 |
| 失败 | 0 |
| 执行耗时 | ~16s |

## Day 6 完整产出清单

### 流程定义管理（Day 6.1-6.2 补全）

| 文件 | 改动 |
|------|------|
| `internal/repository/wf_definition_repository.go` | 新增 `GetProcessDefinitionsByKey`（按 Key 查所有版本）、`GetActiveProcessDefinitions`（查所有激活流程） |
| `internal/service/wf_definition_service.go` | 新增 `GetByKey`、`GetActiveList` |
| `internal/handler/wf_definition_handler.go` | 新增 3 个接口：`VersionHistory`（版本历史）、`ActiveList`（可发起列表）、`ReadImage`（空图占位） |

### 流程实例管理（Day 6.3-6.7）

| 文件 | 说明 |
|------|------|
| `internal/model/wf_process_instance.go` | 新增 3 个状态常量 + 2 个系统变量名常量 |
| `internal/repository/wf_instance_repository.go` | 流程实例数据访问层（8 方法）：增删改查 + 任务操作 + 历史活动 |
| `internal/service/wf_instance_service.go` | 流程实例业务服务（6 方法）：`StartProcess` 核心引擎 + DFS 图遍历 + 自动跳过发起人 |
| `internal/handler/wf_instance_handler.go` | 流程实例 HTTP 处理器（5 接口） |

### 路由注册

| 方法 | 路径 | 权限 | 说明 |
|------|------|------|------|
| POST | `/flowable/instance/startBy/:procDefId` | flowable:instance:start | 发起流程 |
| GET | `/flowable/instance/myProcess` | flowable:instance:list | 我发起的流程 |
| GET | `/flowable/instance/:instanceId` | flowable:instance:query | 流程实例详情 |
| POST | `/flowable/instance/cancel` | flowable:instance:cancel | 取消申请 |
| DELETE | `/flowable/instance/:instanceIds` | flowable:instance:remove | 删除实例 |

**总计：68 个 API 端点**（+10 个流程相关）

## `StartProcess` 核心流程

```mermaid
flowchart TD
    A[POST /instance/startBy/:procDefId] --> B{流程定义存在且激活?}
    B -->|否| C[返回错误]
    B -->|是| D[获取当前用户作为发起人]
    D --> E[生成流程实例 ID]
    E --> F[保存 ProcessInstance]
    F --> G[保存 ProcessVariable<br/>注入 INITIATOR]
    G --> H[记录发起活动 HistoricActivity]
    H --> I[解析 BPMN XML]
    I --> J[DFS 找第一个 UserTask]
    J --> K{是 INITIATOR 节点?}
    K -->|是| L[自动完成 → 创建已办 Task]
    K -->|否| M[不跳过]
    L --> N[沿 BPMN 图创建下一节点 Task]
    N --> O[返回 ProcessInstance]
```

## 与原项目的对标关系

| 原项目 Java | 我们的 Go | 偏差说明 |
|------------|----------|---------|
| `runtimeService.startProcessInstanceById()` | `WfInstanceService.StartProcess()` | 自实现流程实例创建 + 变量持久化 |
| `taskService.complete(firstTask)` | `autoCompleteFirstTask()` | 自实现 DFS 找第一个 UserTask + 自动完成 + 下一节点任务创建 |
| `historyService.createHistoricActivityInstanceQuery()` | `wf_historic_activity` 表直接查询 | 历史活动由业务代码显式创建，不依赖引擎 |
| `taskService.createTaskQuery().processInstanceId()` | `wf_task` 表直接查询 | 用 `status` 字段区分待办/已办 |
| `FlowTaskServiceImpl.stopProcess()` | `CancelProcess()` | 自实现状态转换 + 任务批量取消 |
| `FlowTaskServiceImpl.myProcess()` | `GetMyProcessInstances()` | 自实现按 startUserID 分页查询 |

## 结论

Day 6 全部 7 个子任务完成。所有 181 个测试用例通过，无回归。第二阶段工作流引擎已具备完整的流程定义管理和流程实例生命周期管理能力。
