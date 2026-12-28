# 测试报告 — Day 15

> 对应提交 [21e24cf](https://github.com/Xavier-Trump/smart-supply-chain-server/commit/21e24cf)（2026-12-26）
> 测试范围：Vue Flow 流程设计器、五类自定义节点、属性配置、连线与撤销重做
> 当日结果按对应提交和验收记录补录。以下复测使用该版本的前端源码。

## 测试概览

| 验证层 | 通过 | 失败 | 覆盖内容 |
|--------|------|------|----------|
| 前端单元与组件测试 | 71 | 0 | 设计器状态、属性面板和 Vue Flow 挂载画布，较 Day 14 增加 10 项 |
| 生产构建 | 通过 | 0 | Vue 页面、TypeScript 代码与样式打包 |
| Chromium 验收 | 60 | 0 | 缩放拖入、五类节点、连线、长标签、审批配置、撤销重做和只读权限 |

## 覆盖的关键场景

| 场景 | 验证内容 | 依据 |
|------|----------|------|
| 节点与审批配置 | 五种节点均可添加，审批任务初始化默认配置，复制时不共享审批配置对象 | [designer.test.ts](../../smart-supply-chain-ui/src/views/flowable/definition/designer.test.ts)、[DesignerProperties.vue](../../smart-supply-chain-ui/src/views/flowable/definition/DesignerProperties.vue) |
| 连线与条件 | 拦截自连、反向、缺失端点及重复连线。合并连续条件输入，禁止给并行网关出线设置条件 | [designer.ts](../../smart-supply-chain-ui/src/views/flowable/definition/designer.ts)、[designer.test.ts](../../smart-supply-chain-ui/src/views/flowable/definition/designer.test.ts) |
| 编辑历史 | 节点移动、名称、表达式和复制均进入快照历史。删除节点同步删除关联连线并可撤销恢复 | [designer.ts](../../smart-supply-chain-ui/src/views/flowable/definition/designer.ts)、[designer.test.ts](../../smart-supply-chain-ui/src/views/flowable/definition/designer.test.ts) |
| 真实画布交互 | 在挂载的 Vue Flow 画布中新建连线、重复连接拦截、撤销删除与重做恢复 | [FlowDesigner.vue](../../smart-supply-chain-ui/src/views/flowable/definition/FlowDesigner.vue)、[vueFlowTest.ts](../../smart-supply-chain-ui/src/views/flowable/vueFlowTest.ts) |
| 页面入口 | 流程定义列表打开全屏设计器，工具栏、属性区和画布状态联动 | [index.vue](../../smart-supply-chain-ui/src/views/flowable/definition/index.vue)、[DesignerNode.vue](../../smart-supply-chain-ui/src/views/flowable/definition/DesignerNode.vue) |

## 限制与边界

- 本日草稿仅保存在当前页面内存中，退出时进行未保存确认。BPMN XML 转换、流程校验、服务端保存和已有流程回读属于 Day 16 范围。
- 并行网关出线全部执行，因此界面只允许编辑其连线名称，不写入互斥流转条件。
- 60 项 Chromium 验收覆盖设计器主要交互及只读账号权限，不包含服务端持久化链路。

## 2026-12-27 复测

从 Git 单独导出该版本的 `smart-supply-chain-ui`，使用本机依赖副本执行 `npm test` 和 `npm run build`。共 10 个测试文件，71 项全部通过。类型检查和生产构建通过，Vite 提示有分包超过 500 kB。

## 结论

Day 15 完成 Vue Flow 画布、五类节点、审批人与条件配置、连线、复制、删除及撤销重做。71 项前端测试、生产构建和 60 项 Chromium 验收均有通过记录，为 Day 16 的 XML 序列化与保存回读提供交互基础。
