# 智慧供应链管理系统前端

前端工程基于 Vue 3、TypeScript、Element Plus 和 Pinia 构建。工作台展示待办任务与发起记录，流程设计器使用 Vue Flow 绘制 BPMN 节点与连线，服务器监控页使用 ECharts 可视化展示主机资源。

## 本地运行

请先按照[项目启动说明](../README.md#快速开始)完成数据库初始化并启动 Go 后端服务。仓库不保留 `node_modules` 与 `dist`，首次运行、拉取更新或执行清理后，先在本目录执行：

```bash
npm ci
npm run dev
```

打开 Vite 输出的本地访问地址即可。开发服务器默认将 `/dev-api/` 请求代理至 `http://localhost:8080`，代理目标可在 [vite.config.ts](vite.config.ts) 中调整。

## 页面与权限

登录后，前端会根据账号可见的菜单动态加载页面。新增页面需在 [componentMap](src/router/index.ts) 中注册组件路径，菜单与按钮权限由后台统一配置。角色授权变更后，退出并重新登录即可加载最新菜单。

- [流程设计器使用说明](../docs/流程设计器使用说明.md)介绍如何绘制采购申请流程、挂载表单与查看审批进度。
- [代码生成器使用说明](../docs/代码生成器使用说明.md)介绍如何从数据库表生成前后端代码并接入系统菜单。

## 构建与部署

执行 `npm run build` 完成类型检查并生成 `dist/` 构建产物。静态站点使用 [Nginx 配置](nginx.conf) 转发 API 请求，并在刷新子路由时回退到入口页面。完整容器环境由 [Docker Compose](../compose.full.yml) 统一构建并启动。
