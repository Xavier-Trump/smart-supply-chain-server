# 测试报告 — Day 11

> 测试时间：2026-08-12
> 测试范围：Day 11 代码改动后的全量回归（动态表单后端：Form/DeployForm 模型 + CRUD + 幂等挂载 + flowTaskForm/flowFormData + 边界测试）
> 前置条件：启动 MariaDB(3307) + Redis(6379)（repository 集成测试需要真实数据库，未启动则跳过该包）
> 说明：Day 11 完成第三阶段后端，测试从 329 增至 353 用例

## 测试概览

| 包 | 通过 | 失败 | 说明 |
|----|------|------|------|
| `internal/bpmn` | 61 | 0 | 图遍历/表达式/审批人分派/引擎集成（FormKey 解析不破坏既有用例） |
| `internal/captcha` | 8 | 0 | 验证码（无改动） |
| `internal/handler` | 110 | 0 | 参数校验 + 响应格式（+12 例表单 handler） |
| `internal/middleware` | 13 | 0 | JWT + 权限（无改动） |
| `internal/model` | 5 | 0 | 模型字段（+2 例 wf_form/wf_deploy_form TableName） |
| `internal/repository` | 0* | 0* | 数据库集成测试（需真实 MariaDB，本地未启动跳过） |
| `internal/service` | 117 | 0 | 纯函数 + 哨兵错误 + sqlmock（+12 例表单 service） |
| `pkg/excel` | 8 | 0 | Excel 工具（无改动） |
| `pkg/response` | 30 | 0 | 统一响应（无改动） |
| `pkg/utils/conv` | 2 | 0 | 类型转换（无改动） |

*repository 包集成测试需连真实库，本地未启动 MariaDB 时 `TestList` 报连接失败（环境问题，非代码缺陷，与 Day 10 同）

**合计：353 用例全部通过**（除需连库的 repository 集成测试），Day 10 的 329 例全部保持 PASS，新增 24 例

## Day 11 新增测试（24 例）

### 1. service 层 — form_service_test.go（12 例，sqlmock 不连库）

| 用例 | 场景 |
|------|------|
| TestGetStartFormData_EmptyDeployID | 空 deployId → ErrDeployIDRequired |
| TestGetStartFormData_NotMounted | 流程未挂载表单 → ErrFormNotConfigured |
| TestGetStartFormData_FormNotFound | 挂载记录指向不存在的表单 → ErrFormNotFound |
| TestGetStartFormData_InvalidJSON | 表单内容非法 JSON → ErrFormJSONInvalid |
| TestGetStartFormData_OK | 挂载 + 合法 JSON → 返回 widgetList |
| TestGetTaskFormData_TaskNotFound | 任务不存在 → ErrTaskNotFound |
| TestGetTaskFormData_NoFormKey_NoHistory | 无 formKey + 无历史 → 空表单 |
| TestGetTaskFormData_HistoryDisabled | 历史字段 options.disabled=true（只读保护） |
| TestGetTaskFormData_FormKeyInvalid | formKey 非数字 → ErrTaskFormKeyEmpty |
| TestGetTaskFormData_NewFormNotFound | 新表单查不到 → ErrFormNotFound |
| TestGetTaskFormData_NewFormInvalidJSON | 新表单 JSON 非法 → ErrFormJSONInvalid |
| TestGetTaskFormData_MergeOK | 历史 1 字段 + 新表单 2 字段 → 合并 3 字段 + disabled + 变量预置 null |

### 2. handler 层 — form_handler_test.go（12 例，接口 + mock 替身）

| 用例 | 场景 |
|------|------|
| TestStartFormData_Success / _MissingDeployID / _NotConfigured / _FormNotFound / _SystemError | startFormData 5 路径 |
| TestTaskFormData_Success / _MissingTaskID / _TaskNotFound / _FormKeyEmpty / _FormNotFound / _FormJSONInvalid / _SystemError | taskFormData 7 路径 |

每条路径覆盖：缺参 → code 500；业务哨兵 → code 500 + 哨兵文案；任务不存在 → code 601（Warn）；其他错误 → 系统繁忙；成功 → code 200 + data

## 回归保障

- 编译：`go build ./...` 通过
- 静态检查：`go vet ./...` 通过，无警告
- 全量测试：`go test ./... -count=1` 353 用例全部通过（10 个测试包，repository 集成测试需连库）
- 已有测试无回归：Day 10 的 329 用例全部保持 PASS

## 结论

Day 11 全部 7 个子任务完成（模型建表、CRUD 三层、幂等挂载、导出、flowTaskForm、flowFormData、边界测试），测试从 329 增至 353 用例全量通过。**第三阶段后端（动态表单）完成**，为 Day 12（表单前端渲染器）做好准备。
