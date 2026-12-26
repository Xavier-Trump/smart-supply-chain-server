# 智慧供应链管理系统前端

前端采用 Vue 3、TypeScript、Element Plus 和 Pinia。工作台展示待办和发起记录，流程设计器使用 Vue Flow 绘制 BPMN 节点与连线，监控页使用 ECharts 展示服务器资源。

## 本地运行

先按[项目启动说明](../README.md#快速开始)初始化数据库并启动 Go 服务，再在本目录运行以下命令。

```bash
npm ci
npm run dev
```

打开 Vite 输出的本地地址。开发服务器将 `/dev-api/` 请求代理至 `http://localhost:8080`，代理目标可在 [vite.config.ts](vite.config.ts) 中查看。

## 页面和权限

登录后，前端根据账号可见的菜单加载页面。新页面需在 [componentMap](src/router/index.ts) 注册组件路径，菜单和按钮权限由后台配置。角色授权变更后，退出并重新登录即可加载新菜单。

- [流程设计器使用说明](../docs/流程设计器使用说明.md)介绍如何绘制采购申请流程、挂载表单和查看审批进度。
- [代码生成器使用说明](../docs/代码生成器使用说明.md)介绍如何从数据库表生成前后端代码并接入菜单。

## 构建和部署

运行 `npm run build` 完成类型检查并生成 `dist/`。静态站点使用 [Nginx 配置](nginx.conf) 转发 API 请求，刷新子路由时回退到入口页面。完整容器环境由 [Compose](../compose.full.yml) 构建并启动。
