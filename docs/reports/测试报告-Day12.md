# 测试报告 — Day 12

> 对应提交 [3218b76](https://github.com/Xavier-Trump/smart-supply-chain-server/commit/3218b76)（2026-08-12）
> 测试范围：动态表单前端渲染器、表单列表/设计/挂载页面、前后端全链路联调，以及联调发现问题的回归保护
> 当日结果按对应提交和验收记录补录。以下复测使用该版本的前端源码。

## 测试概览

| 验证项 | 历史结果 | 可跟踪依据 |
|--------|----------|------------|
| 表单渲染器组件测试 | 17 项通过 | [FormRender.test.ts](../../smart-supply-chain-ui/src/components/formRender/FormRender.test.ts) |
| 长 ID 回归测试 | 通过 | [wf_regression_day12_test.go](../../internal/service/wf_regression_day12_test.go) |
| 同表单历史值保护回归 | 通过 | [form_service_test.go](../../internal/service/form_service_test.go) |
| Go 全量回归 | 全量通过，无回归 | 该日任务记录 |
| 前端类型检查 | `vue-tsc` 零错误 | 该日任务记录 |
| 12.7 全链路联调 | 真实浏览器与 Docker 环境通过 | [表单页面](../../smart-supply-chain-ui/src/views/flowable/form/index.vue)、[菜单脚本](../../sql/002_day12_form_menu.sql) |

## 关键覆盖场景

### 1. 动态表单渲染器（17 项）

- 覆盖 `input`、`textarea`、`number`、`select`、`date`、`radio`、`checkbox` 控件，以及 `html-text`、`card` 容器的递归渲染
- 覆盖必填规则生成、`select/checkbox/date/radio` 的 `change` 校验触发和非必填字段行为
- 覆盖整表禁用、单字段禁用及 `disabledAll` 优先级
- 覆盖输入更新后触发 `update:modelValue`，未知控件类型给出提示且不崩溃
- 实现见 [FormRender.vue](../../smart-supply-chain-ui/src/components/formRender/FormRender.vue)、[WidgetRenderer.vue](../../smart-supply-chain-ui/src/components/formRender/WidgetRenderer.vue)

### 2. 联调缺陷回归

- 长 ID 双防线：断言 `wf_task`、`wf_historic_activity`、`wf_process_variable` 的模型列宽为 `varchar(255)`，并在 `CompleteTask` 完整 mock 链路中断言审批历史、流程变量和结束历史 ID 均超过旧 64 字符上限且不超过 255
- 同表单历史值保护：审批节点绑定与发起节点相同的表单时，已填历史字段不再被预填 `null` 覆盖，新增字段仍按原逻辑初始化
- 挂载页使用流程定义 `definitionId`，状态字段改读 `status`，见 [deploy.vue](../../smart-supply-chain-ui/src/views/flowable/form/deploy.vue)

### 3. 页面与全链路

- 历史联调记录覆盖表单创建、列表、详情、挂载、发起、待办和只读回显，表单列表、设计页实时预览和挂载页均在浏览器中验证
- 菜单与权限种子见 [002_day12_form_menu.sql](../../sql/002_day12_form_menu.sql)，路由接入见 [router/index.ts](../../smart-supply-chain-ui/src/router/index.ts)

## 回归保障

- 当日记录：`go test` 全量通过且无回归，`vue-tsc` 零错误，[FormRender.test.ts](../../smart-supply-chain-ui/src/components/formRender/FormRender.test.ts) 17 项通过
- 长 ID、历史值保护和挂载字段语义三个问题均补有对应回归或联调依据

## 已知限制

- 组件测试运行在 jsdom 与 Vue Test Utils 环境，接口和浏览器能力使用测试替身。12.7 的真实浏览器、Docker 和数据库联调结论来自当日任务记录，提交内没有对应端到端自动化脚本
- [wf_task_service_test.go](../../internal/service/wf_task_service_test.go) 中既有 `TestBuildFlowTaskDTO` 用例仍为 `t.Skip`，不计入本次新增自动化覆盖
- 已有数据库的 `id` 列不会被 AutoMigrate 自动扩宽，存量环境需要按当日记录手动 `ALTER` 为 `varchar(255)`

## 2026-12-27 复测

从 Git 单独导出该版本的 `smart-supply-chain-ui`，使用本机依赖副本执行 `npm test` 和 `npm run build`。共 1 个测试文件，17 项全部通过。类型检查和生产构建通过，Vite 提示有分包超过 500 kB。

本机已安装的对应依赖版本与锁文件一致。依赖副本额外包含 Day 14 引入的 Vue Flow 及其依赖，该版本源码未引用这些包。

## 结论

Day 12 的动态表单渲染器、页面接入与三项联调缺陷修复均有对应测试或联调记录。前端新增 17 项组件测试通过，Go 全量回归和 `vue-tsc` 无异常。第三阶段动态表单链路在当日记录中完成前后端联通。
