# 测试报告 — Day 14

> 对应提交 [5ee080b](https://github.com/Xavier-Trump/smart-supply-chain-server/commit/5ee080b)（2026-12-26）
> 测试范围：流程定义/发起/任务页面、Vue Flow 只读流程图、审批弹窗、流转记录、表达式与监听器管理，以及相关后端流转、仓储和导出能力
> 当日结果按对应提交和验收记录补录。以下复测使用该版本的前端源码。

## 测试概览

| 验证项 | 历史结果 | 可跟踪依据 |
|--------|----------|------------|
| 前端 Vitest | 61 项通过 | 流程详情、审批人、表单变量及既有页面测试 |
| Go 测试 | 557 项（含子测试）通过，保留 1 个既有跳过 | [progress 测试](../../internal/service/wf_progress_test.go)、[catalog 测试](../../internal/handler/flow_catalog_handler_test.go) |
| 隔离环境 HTTP 验证 | 37 个场景、1,558 项断言通过 | 后端流程接口与 [菜单脚本](../../sql/008_day14_flow_menu.sql) |
| 浏览器终验 | 61 项检查通过 | 该日任务记录 |
| Excel 导出核验 | 工作表范围、表头和数据行通过 | [excel_test.go](../../pkg/excel/excel_test.go) |

前端 61 项构成为：FormRender 20 项、[NextApprovers.test.ts](../../smart-supply-chain-ui/src/views/flowable/NextApprovers.test.ts) 13 项、[formVariables.test.ts](../../smart-supply-chain-ui/src/views/flowable/formVariables.test.ts) 3 项、[diagram.test.ts](../../smart-supply-chain-ui/src/views/flowable/task/detail/diagram.test.ts) 9 项，以及 Day 13 的路由、会话、请求、监控和个人中心测试 16 项。

## 关键覆盖场景

### 1. 流程页面与只读详情图

- BPMN 解析覆盖带命名空间前缀的节点、布局和 DI 折点，局部缺少布局时整体重排，并处理并列分支、回退环路和最长分支汇合
- 节点状态覆盖退回后再次办理优先高亮、流程结束后清除高亮。非法画布禁用拖拽、连线和改线，保留平移与缩放
- 详情图覆盖 DI 折点、分支标注和节点初始化后的 `fitView`，并拒绝 DOCTYPE、无效 XML 与悬空连线
- 实现见 [diagram.ts](../../smart-supply-chain-ui/src/views/flowable/task/detail/diagram.ts)、[FlowDiagram.vue](../../smart-supply-chain-ui/src/views/flowable/task/detail/FlowDiagram.vue)

### 2. 表单与动态审批人

- FormRender 补充说明文本白名单清理、事件/样式/链接/脚本移除、隐藏及嵌套只读字段不触发必填校验
- 动态审批人覆盖单选清洗、多选去重保序、保留变量冲突、并行节点变量类型冲突、同变量共享选择器和节点切换后重选
- 表单变量覆盖只提交可编辑字段、保护历史与保留变量、复选框序列化和默认值回填
- 实现见 [NextApprovers.vue](../../smart-supply-chain-ui/src/views/flowable/NextApprovers.vue)、[formVariables.ts](../../smart-supply-chain-ui/src/views/flowable/formVariables.ts)

### 3. 后端流转、目录与导出

- FlowCatalog 覆盖表达式和监听器的列表、详情、保存、批量删除全有或全无、导出及非法输入
- 流程流转覆盖互斥网关、候选人与候选组、合流与环路、上一轮已访问节点识别、仅动态选人、任务完成回滚和下一节点随表单变化
- 仓储覆盖存在实例时删除部署回滚、无用定义清理、待办精确用户匹配、任务认领/取消认领冲突及办理人保留
- 页面与接口见 [definition/index.vue](../../smart-supply-chain-ui/src/views/flowable/definition/index.vue)、[start/index.vue](../../smart-supply-chain-ui/src/views/flowable/start/index.vue)、[api/workflow.ts](../../smart-supply-chain-ui/src/api/workflow.ts)

## 回归保障

- 当日记录：前端 61 项通过，Go 测试及子测试 557 项通过、1 项既有跳过
- 隔离 MariaDB 与 Redis 环境下完成 37 个场景共 1,558 项 HTTP 断言。Excel 文件实际核对工作表范围、表头和数据行
- 方案 A 浏览器终验完成 61 项检查，覆盖 Vue Flow 自适应、缩放、重置和高亮，表达式/监听器增删改查、权限隔离与导出文件回验
- 菜单种子见 [008_day14_flow_menu.sql](../../sql/008_day14_flow_menu.sql)、[009_day14_catalog_menu.sql](../../sql/009_day14_catalog_menu.sql)

## 已知限制

- 历史记录中保留的 1 个既有跳过为 `TestBuildFlowTaskDTO`，见 [wf_task_service_test.go](../../internal/service/wf_task_service_test.go)
- [wf_progress_test.go](../../internal/service/wf_progress_test.go) 明确拒绝不支持的多人实例模式。串行会签和带完成条件的会签在预览、推进时提示暂不支持，见 [README](../../README.md)
- 1,558 项 HTTP 断言、浏览器终验和 Excel 文件人工核对属于当日任务记录，仓库内未包含对应原始日志或一体化端到端脚本
- 前端详情图与审批人测试运行在 jsdom 和 Vue Test Utils 环境，不能替代真实浏览器中的 Vue Flow 渲染与网络联调

## 2026-12-27 复测

从 Git 单独导出该版本的 `smart-supply-chain-ui`，使用本机依赖副本执行 `npm test` 和 `npm run build`。共 9 个测试文件，61 项全部通过。类型检查和生产构建通过，Vite 提示有分包超过 500 kB。

## 结论

Day 14 完成工作流页面、Vue Flow 只读流程图、动态审批人、流转记录、表达式与监听器管理及配套后端能力。历史记录中的 61 项前端测试、557 项 Go 测试、37 场景 1,558 项 HTTP 断言、浏览器终验和导出核验均通过，既有 1 项跳过与不支持的多实例模式保持明确边界。
