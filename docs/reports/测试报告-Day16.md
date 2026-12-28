# 测试报告 — Day 16

> 对应提交 [1a20ca1](https://github.com/Xavier-Trump/smart-supply-chain-server/commit/1a20ca1)（2026-12-27）
> 测试范围：BPMN XML 双向转换、流程校验、版本保存与回读、小地图和工具栏
> 当日结果按对应提交和验收记录补录。以下复测使用该版本的前端源码。

## 测试概览

| 验证层 | 通过 | 失败 | 覆盖内容 |
|--------|------|------|----------|
| 前端单元与组件测试 | 88 | 0 | BPMN 转换、流程校验、设计器状态、画布交互及既有页面回归 |
| 生产构建 | 通过 | 0 | 设计器、流程定义页面及相关类型打包 |
| Chromium 联调 | 50 | 0 | 新建保存、已有流程编辑保存、XML 导出再导入及版本记录核对 |

## 覆盖的关键场景

| 场景 | 验证内容 | 依据 |
|------|----------|------|
| XML 解析与序列化 | 保留五类节点和顺序流顺序、命名空间前缀、DI 坐标、负坐标、审批模式、旧 `formKey`、会签与扩展示例配置。名称、条件和特殊字符正确转义 | [bpmn.ts](../../smart-supply-chain-ui/src/views/flowable/definition/bpmn.ts)、[bpmn.test.ts](../../smart-supply-chain-ui/src/views/flowable/definition/bpmn.test.ts) |
| 旧流程兼容与稳定性 | 无 DI 的旧 XML 自动生成布局并补全 DI。加载旧流程后新增节点不复用旧编号。重复序列化结果稳定 | [bpmn.ts](../../smart-supply-chain-ui/src/views/flowable/definition/bpmn.ts)、[bpmn.test.ts](../../smart-supply-chain-ui/src/views/flowable/definition/bpmn.test.ts) |
| 保存前校验 | 校验流程名称与标识、元素编号唯一性、悬空连线、开始/结束事件数量、孤立节点与可达性、审批人配置、并行网关条件和回退环 | [validation.ts](../../smart-supply-chain-ui/src/views/flowable/definition/validation.ts)、[bpmn.test.ts](../../smart-supply-chain-ui/src/views/flowable/definition/bpmn.test.ts) |
| 版本保存与回读 | 首次保存后锁定流程标识，按同一标识提交新版本。已有版本可读取 XML、编辑并再次保存。重复提交相同 XML 时复用最新版本 | [FlowDesigner.vue](../../smart-supply-chain-ui/src/views/flowable/definition/FlowDesigner.vue)、[index.vue](../../smart-supply-chain-ui/src/views/flowable/definition/index.vue)、[designer.ts](../../smart-supply-chain-ui/src/views/flowable/definition/designer.ts) |
| 画布辅助功能 | 工具栏、快捷键、问题列表定位、小地图导航及导入导出入口可用 | [DesignerMinimap.vue](../../smart-supply-chain-ui/src/views/flowable/definition/DesignerMinimap.vue)、[FlowDesigner.vue](../../smart-supply-chain-ui/src/views/flowable/definition/FlowDesigner.vue) |

联调记录还覆盖使用 Go 引擎检查运行时选人、表达式指派及无 DI 旧流程，并核对新建版本、编辑版本、导出再导入和数据库中的旧版记录。

## 限制与边界

- 编辑器支持五类流程节点、顺序流及其已建模配置。导入时遇到未知流程子元素会报错，避免静默丢失。
- 表单、会签、监听器等已有扩展配置可以保留，但不在流程设计器内完整编辑。
- 50 项 Chromium 检查覆盖版本闭环及主要交互，不替代后续流程实例与审批链路验收。

## 2026-12-27 复测

从 Git 单独导出该版本的 `smart-supply-chain-ui`，使用本机依赖副本执行 `npm test` 和 `npm run build`。共 11 个测试文件，88 项全部通过。类型检查和生产构建通过，Vite 提示有分包超过 500 kB。

## 结论

Day 16 打通了 BPMN XML 导入、校验、保存、回读和导出闭环，并补充小地图与工具栏。88 项前端测试、生产构建、50 项 Chromium 联调及 Go 引擎核对均有通过记录。
