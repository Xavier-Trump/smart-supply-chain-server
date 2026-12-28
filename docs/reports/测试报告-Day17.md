# 测试报告 — Day 17

> 对应提交 [67f43ea](https://github.com/Xavier-Trump/smart-supply-chain-server/commit/67f43ea)（2026-12-27）
> 测试范围：流程进度与节点详情、PNG 导出、设计器交互修复、窄屏导航及回归联调
> 当日结果按对应提交和验收记录补录。以下复测使用该版本的前端源码。

## 测试概览

| 验证层 | 通过 | 失败/跳过 | 覆盖内容 |
|--------|------|-----------|----------|
| 前端单元与组件测试 | 113 | 0 | 流程进度、节点详情、PNG 导出、设计器历史与复制、XML 校验及既有页面回归 |
| Go 测试 | 569 | 1 项跳过 | 统计包含子测试。`TestBuildFlowTaskDTO` 为既有跳过项 |
| HTTP 检查 | 122 | 0 | 真实接口参数、权限及流程业务路径 |
| Chromium 联调 | 106 | 0 | 详情与 PNG 29 项、窄屏菜单 7 项、设计器保存与复制 14 项、流程页闭环 56 项 |
| 独立组件视觉复验 | 8 | 0 | 独立 Chromium 挂载设计器，无后端连接，覆盖首次导入、重复导入与适应画布 |
| 生产构建 | 通过 | 0 | 前端生产资源构建 |

## 覆盖的关键场景

| 区域 | 验证内容 | 依据 |
|------|----------|------|
| 流程进度 | 当前待办优先于历史完成记录。沿唯一前驱回溯网关。多入口网关、多结束节点和已取消实例不推测未确定状态 | [diagram.ts](../../smart-supply-chain-ui/src/views/flowable/task/detail/diagram.ts)、[diagram.test.ts](../../smart-supply-chain-ui/src/views/flowable/task/detail/diagram.test.ts) |
| 节点详情与表单 | 点击、回车或空格选择节点。查看该节点历次审批。优先查询运行中待办编号，已办回退到最近完成记录。只读回显已提交表单并忽略隐藏字段和控制变量 | [FlowDiagram.vue](../../smart-supply-chain-ui/src/views/flowable/task/detail/FlowDiagram.vue)、[NodeDetails.vue](../../smart-supply-chain-ui/src/views/flowable/task/detail/NodeDetails.vue)、[NodeDetails.test.ts](../../smart-supply-chain-ui/src/views/flowable/task/detail/NodeDetails.test.ts) |
| 历史表单后端 | 待办按任务编号查询，已办通过历史活动反查实例。仅返回可见表单字段，递归处理卡片，保留只读保护并拒绝非用户或未结束活动 | [wf_instance_repository.go](../../internal/repository/wf_instance_repository.go)、[form_service.go](../../internal/service/form_service.go)、[form_service_test.go](../../internal/service/form_service_test.go) |
| PNG 导出 | 按负坐标、外部标签和连线计算整图边界，生成当前状态配色的 PNG。空图、无效尺寸、悬空连线、超限或浏览器无法生成位图时拒绝下载 | [diagramPng.ts](../../smart-supply-chain-ui/src/views/flowable/task/detail/diagramPng.ts)、[diagram.test.ts](../../smart-supply-chain-ui/src/views/flowable/task/detail/diagram.test.ts) |
| 设计器修复 | 保存只确认提交快照，慢响应期间的新修改保持未保存。首次保存保留选择和历史并锁定流程标识。折叠纯标识步骤。复制节点越出视区时才平移且保留缩放 | [designer.ts](../../smart-supply-chain-ui/src/views/flowable/definition/designer.ts)、[FlowDesigner.vue](../../smart-supply-chain-ui/src/views/flowable/definition/FlowDesigner.vue)、[designer.test.ts](../../smart-supply-chain-ui/src/views/flowable/definition/designer.test.ts) |
| 导入与窄屏 | 导入负坐标 DI 后按节点设计边界完整适配画布，小地图覆盖完整范围。窄屏收起侧栏与头像文字并保留菜单导航 | [DesignerMinimap.vue](../../smart-supply-chain-ui/src/views/flowable/definition/DesignerMinimap.vue)、[layout/index.vue](../../smart-supply-chain-ui/src/layout/index.vue) |

106 项真实浏览器联调覆盖流程表单挂载、发起、审批、已办、我发起的、表达式与监听器列表等业务路径。8 项视觉复验使用独立 Chromium 单独挂载设计器组件，不连接后端，用于补充导入裁切、重复导入和适应画布的界面核对。

## 限制与边界

- 流程图只沿唯一前驱回溯网关。存在多个入口或结束出口时保留“其他节点”状态，不推断未实际经过的分支。
- PNG 导出依赖浏览器 Canvas 2D 与 Blob 能力，并设置整图像素上限。环境不支持或图像过大时提示错误且不触发下载。
- 独立 Chromium 的 8 项复验不连接后端，只验证组件挂载后的视觉与边界行为，不能替代 HTTP 和完整浏览器联调。
- Go 测试中的 `TestBuildFlowTaskDTO` 为既有跳过项，本日未改变其跳过状态。

## 2026-12-27 复测

推送前在 `smart-supply-chain-ui` 执行 `npm test` 和 `npm run build`。共 12 个测试文件，113 项全部通过。类型检查和生产构建通过，Vite 提示有分包超过 500 kB。

使用与提交一致的 Go 源码和隔离 MariaDB 执行 `go test -mod=readonly -count=1 -json ./...` 及 `go vet -mod=readonly ./...`。429 项顶层测试和 140 项子测试通过，1 项既有跳过。静态检查及 122 项接口复测通过。

## 结论

Day 17 完成流程实例进度与节点详情、PNG 导出、设计器保存历史与越界复制修复、负坐标画布适配和窄屏导航优化。569 项 Go 测试通过，另有 1 项既有跳过。113 项前端测试、122 项 HTTP 检查、106 项 Chromium 联调和 8 项独立组件视觉复验全部通过。
