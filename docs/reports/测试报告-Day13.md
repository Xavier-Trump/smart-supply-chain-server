# 测试报告 — Day 13

> 对应提交 [0cd1db1](https://github.com/Xavier-Trump/smart-supply-chain-server/commit/0cd1db1)（2026-12-26）
> 测试范围：部门、岗位、字典、参数、公告、日志监控、在线会话和个人中心的后端接口、前端页面、权限路由及菜单种子
> 当日结果按对应提交和验收记录补录。以下复测使用该版本的前端源码。

## 测试概览

| 验证项 | 历史结果 | 可跟踪依据 |
|--------|----------|------------|
| Go 全量测试 | 397 个顶层用例通过，保留 1 个既有跳过 | [handler 测试](../../internal/handler/config_handler_test.go)、[service 测试](../../internal/service/dict_service_test.go) |
| 前端 Vitest | 33 项通过 | 路由、会话、请求、监控、个人中心测试文件 |
| 前端构建 | 通过 | 该日任务记录 |
| 隔离环境 HTTP 检查 | 234 次通过 | [README](../../README.md)、Day 13 菜单脚本 |
| 浏览器与种子复跑 | 全部模块通过，菜单种子复跑通过 | [菜单脚本](../../sql/007_day13_system_menu.sql) |

前端 33 项由既有 [FormRender.test.ts](../../smart-supply-chain-ui/src/components/formRender/FormRender.test.ts) 17 项和本提交扩展的 16 项组成：

- [router/index.test.ts](../../smart-supply-chain-ui/src/router/index.test.ts)：2 项
- [stores/user.test.ts](../../smart-supply-chain-ui/src/stores/user.test.ts)：4 项
- [utils/request.test.ts](../../smart-supply-chain-ui/src/utils/request.test.ts)：4 项
- [monitor.test.ts](../../smart-supply-chain-ui/src/views/monitor/monitor.test.ts)：4 项
- [profile/index.test.ts](../../smart-supply-chain-ui/src/views/system/user/profile/index.test.ts)：2 项

## 关键覆盖场景

### 1. 权限路由、会话与请求

- 仅授权字典管理时自动注册隐藏数据路由，退出后清理动态路由。重复初始化不重复注册
- 无角色、权限或菜单为空时完成用户初始化。注销成功或失败均清理本地会话。旧注销响应不清理重新登录后的新会话
- blob 导出收到 HTTP 200 的 JSON 业务错误时阻止下载。二进制响应原样返回。401 仅清理对应旧凭据

### 2. 系统管理与监控页面

- 操作日志查询与导出复用筛选和排序，导出不带分页参数
- 登录日志仅单选允许解锁，批量删除使用日志编号。操作日志清空需确认，取消时不发请求
- 在线用户按 `tokenId` 精确强制下线，末页清空后回到上一页
- 个人中心只提交可编辑资料，保存后同步昵称。两次新密码不一致时阻止提交，成功后仅发送新旧密码并清空输入

### 3. 后端与数据完整性

- 参数配置覆盖日期筛选、重复键、内置参数删除保护和缓存刷新
- 字典覆盖类型/数据迁移、含数据类型删除保护、重命名后缓存刷新失败场景
- 公告覆盖读写、删除全有或全无及非法输入。日志覆盖筛选、明细、清理和解锁。在线会话覆盖登录、扫描过期与强制下线
- 个人中心覆盖资料、手机号重复、密码和头像。部门覆盖父级移动、子孙排除、启用/禁用及事务回滚
- 页面和接口接入见 [system/config/index.vue](../../smart-supply-chain-ui/src/views/system/config/index.vue)、[api/config.ts](../../smart-supply-chain-ui/src/api/config.ts)、[api/monitor.ts](../../smart-supply-chain-ui/src/api/monitor.ts)

## 回归保障

- 当日记录：Go 全量测试 397 个顶层用例通过，前端 Vitest 33 项通过，前端构建通过
- 隔离 MariaDB 与 Redis 环境完成 234 次 HTTP 检查。浏览器实测覆盖全部新增模块
- 菜单与字典种子分别见 [003_day13_dept_menu.sql](../../sql/003_day13_dept_menu.sql)、[005_day13_dict_menu.sql](../../sql/005_day13_dict_menu.sql)、[004_day13_post_menu.sql](../../sql/004_day13_post_menu.sql)、[007_day13_system_menu.sql](../../sql/007_day13_system_menu.sql)

## 已知限制

- 保留的 1 个既有跳过为 `TestBuildFlowTaskDTO`，见 [wf_task_service_test.go](../../internal/service/wf_task_service_test.go)
- 234 次 HTTP 检查、浏览器实测和种子复跑属于当日任务记录，仓库内没有对应端到端自动化脚本或原始日志
- 前端监控、个人中心测试通过模拟请求验证交互与请求组装。真实数据库与 Redis 行为依赖隔离环境联调

## 2026-12-27 复测

从 Git 单独导出该版本的 `smart-supply-chain-ui`，使用本机依赖副本执行 `npm test` 和 `npm run build`。共 6 个测试文件，33 项全部通过。类型检查和生产构建通过，Vite 提示有分包超过 500 kB。

本机已安装的对应依赖版本与锁文件一致。依赖副本额外包含 Day 14 引入的 Vue Flow 及其依赖，该版本源码未引用这些包。

## 结论

Day 13 的七项页面补齐及配套菜单、权限和后端接口均完成，历史记录中的 397 项 Go 顶层用例、33 项前端测试、构建、234 次 HTTP 检查和浏览器验收全部通过。既有 1 项跳过保持不变。
