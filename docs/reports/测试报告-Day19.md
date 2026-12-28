# 测试报告 — Day 19

> 测试日期：2026-12-27
> 测试版本：基于 [bed2759](https://github.com/Xavier-Trump/smart-supply-chain-server/commit/bed2759) 的本地工作区代码
> 测试范围：服务器监控、缓存管理、定时任务、任务日志和金毛墨镜 Logo

## 测试概览

| 验证层 | 通过 | 失败/跳过 | 覆盖内容 |
|--------|------|-----------|----------|
| Go 测试 | 638 | 1 项跳过 | 456 项顶层测试和 182 项子测试。原有 `TestBuildFlowTaskDTO` 跳过 |
| 前端单元与组件测试 | 129 | 0 | 16 个测试文件，含监控数据和请求顺序、任务及日志分页回归 |
| 隔离环境 HTTP 联调 | 293 | 0 | 服务器监控 43 项，缓存、任务、日志、权限和导出等 250 项 |
| Chromium 真实接口 | 76 | 0 | 监控和访问控制 57 项，任务、执行日志、导出与缓存操作 19 项 |
| Chromium 模拟接口 | 286 | 0 | 登录、导航栏、Favicon、主题、语言和监控图表 137 项，缓存、任务、日志及窄屏交互 149 项 |
| 静态检查与构建 | 通过 | 0 | Go 模块、vet、任务服务竞态检测、Vue 类型检查和 Vite 构建 |

## 覆盖的关键场景

| 区域 | 验证内容 | 依据 |
|------|----------|------|
| 服务器监控 | 登录态与权限、CPU 使用率、物理内存、磁盘、Go 进程信息与运行时长。刷新、请求乱序、失败重试、空磁盘和 3 张图表的实际渲染 | [采集服务](../../internal/service/server_service.go)、[监控页测试](../../smart-supply-chain-ui/src/views/monitor/server/index.test.ts) |
| 缓存管理 | 仅管理 `sys_dict:` 和 `sys_config:`。检验键名前缀、键值读取、单键、分类和全量清理。核对会话、验证码和其他非受管数据。只读角色可查值，清理单独鉴权 | [缓存服务](../../internal/service/cache_service.go)、[缓存测试](../../internal/service/cache_service_test.go)、[页面](../../smart-supply-chain-ui/src/views/monitor/cache/index.vue) |
| 定时任务 | 新建默认暂停、修改保留状态、启停权限、手动触发、自动执行、禁止重叠、删除、失败记录及重启恢复。只允许刷新字典或参数缓存 | [调度器](../../internal/service/job_service.go)、[调度测试](../../internal/service/job_service_test.go)、[任务页面](../../smart-supply-chain-ui/src/views/monitor/job/index.vue) |
| 日志与导出 | 核对手动和自动执行记录、耗时、筛选、详情、删除、清空及导出。任务和日志列表从第 2 页查询或重置，只请求一次第 1 页 | [日志接口](../../internal/handler/job_log_handler.go)、[日志页面](../../smart-supply-chain-ui/src/views/monitor/jobLog/index.vue)、[分页回归](../../smart-supply-chain-ui/src/views/monitor/job/pagination.test.ts) |
| 菜单与权限 | 启动后自动建表。连续执行菜单脚本两次，核对 11 项菜单及按钮和管理员授权。检查无权限、只读和可操作账号 | [菜单脚本](../../sql/011_day19_monitor_menu.sql)、[路由与鉴权](../../cmd/server/main.go) |

## 品牌图形与显示复验

- [博客原图](https://raw.githubusercontent.com/Xavier-Trump/xavier-trump.github.io/main/dog.svg)、[静态资源](../../smart-supply-chain-ui/public/dog.svg)、开发服务器响应和生产构建产物均为 595 字节，SHA-256 均为 `323b06418b0d3e830031498dd7b0d1111c6d7f1f426986e0656fe3a000c8f005`。图形版权归 Trump X.，保留所有权利。
- [登录页](../../smart-supply-chain-ui/src/views/login/index.vue)、[导航栏](../../smart-supply-chain-ui/src/layout/index.vue)和 [Favicon](../../smart-supply-chain-ui/index.html) 直接使用本地 SVG。Chromium 核对浅色和深色偏好、中英文、侧栏折叠、1440、390 和 320 像素视口。另用本地 Markdown 渲染检查 [README](../../README.md) 标题图标。
- 实测发现窄屏的日期输入框超出日志筛选区，已在 360 像素及以下将标签置于输入框上方。复测任务、日志和缓存页，核对页面宽度、移动端日期查询和新建任务弹窗。
- 任务表在窄屏内横向滚动到底时，原操作列宽于表格可视区。已将移动端的四个按钮分两行排列，在 320、390 和 1440 像素下逐个检查按钮可见性和点击区域。模拟接口脚本按实际组件分别检查缓存键列表、分页和表格内部滚动。

## 验证方式与边界

- 在隔离环境运行 `go test -mod=readonly -count=1 -json ./...` 和 `go vet -mod=readonly ./...`。对 `TestJob_` 系列单独运行 `go test -race`。另执行 `go mod verify`。
- 在前端目录运行 `npm test` 和 `npm run build`。Vite 提示主入口 767.03 kB，超过默认 500 kB 分包阈值。组件测试使用图表替身，实际图表由 Chromium 检查。
- 使用独立 Go 进程、MariaDB 和 Redis 执行真实请求。联调脚本在恢复隔离库日志快照时曾因入参类型错误中断，修正后完整重跑并确认恢复。表中仅统计各套件通过的最终轮次。
- 调度器运行在单个 Go 进程内。重启后启用的任务继续触发，暂停的任务保持暂停，停机期间错过的触发点跳过。多个实例连接同一库时会各自调度。
