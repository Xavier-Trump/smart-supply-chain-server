# Day 4 联调与验证报告

> 执行日期：2026-07-31
>
> 范围：Vue 3 前端、登录资料、动态菜单路由、用户管理、角色管理、菜单管理和本地联调数据

## 验证概览

| 项目 | 结果 | 说明 |
|------|------|------|
| Go 全量测试 | 通过 | `go test ./...` 全部通过 |
| Go 测试函数 | 161 | 通过 `go test -list . ./...` 统计 |
| 前端类型检查与构建 | 通过 | `npm run build` 执行 `vue-tsc -b` 与 Vite 生产构建 |
| 浏览器联调 | 通过 | 验证登录、动态菜单、用户、角色和菜单页面 |
| HTTP 状态码约定 | 通过 | 未授权和业务错误仍使用 HTTP 200，通过 JSON `code` 返回 |

前端暂未配置独立测试脚本，因此本次前端验证采用 TypeScript 类型检查、生产构建和浏览器联调

## 已验证功能

### 登录与资料

- 数学验证码生成、刷新和提交
- `admin/admin123` 登录
- `GET /getInfo` 返回当前用户资料、角色和权限
- 右上角头像和名称正确显示“管理员”

### 动态菜单与路由

- `GET /getRouters` 根据当前用户权限返回菜单树
- 侧边栏显示系统管理、用户管理、角色管理和菜单管理
- 刷新后可恢复 `/system/user`、`/system/role` 和 `/system/menu` 动态路由
- 侧边栏子菜单路径规范为单个前导斜杠

### 系统管理页面

| 页面 | 验证结果 |
|------|------|
| 用户管理 | 列表加载 7 条记录，搜索、分页、状态开关和权限按钮可见 |
| 角色管理 | 管理员角色、数据权限和编辑入口可见 |
| 菜单管理 | M/C/F 菜单树、组件路径和权限标识正确展示 |

## 本地联调数据

Day 4 页面依赖用户、角色、菜单及关联权限。本项目提供 `sql/day4_dev_seed.sql`，可重复执行且不会覆盖已有用户

```powershell
docker cp sql/day4_dev_seed.sql ssc-mariadb:/tmp/day4_dev_seed.sql
docker compose exec -T mariadb sh -c 'MYSQL_PWD="$MARIADB_ROOT_PASSWORD" mariadb -uroot -D smart_supply_chain < /tmp/day4_dev_seed.sql'
```

初始化后使用 `admin` 和 `admin123` 登录

该脚本只包含用户管理、角色管理、菜单管理及其依赖的部门查询权限

## 联调中修复的问题

| 问题 | 原因 | 修复 |
|------|------|------|
| 动态菜单查询失败 | `sys_menu` 与 `sys_role` 联表后 `status` 字段歧义 | 为菜单表字段加 `sys_menu` 前缀 |
| 首次访问动态地址回到工作台 | 路由在菜单加载前完成匹配 | 初始化后重新解析未匹配地址 |
| 子菜单无法跳转 | 父子路径拼成 `//system/user` | 路径拼接时去除多余斜杠 |
| 侧边栏显示 `????` | PowerShell 管道损坏 SQL 中文编码 | 使用 `docker cp` 传入原始 UTF-8 SQL 文件并修复联调记录 |
| 用户页不加载列表 | 缺少 `system:dept:list` 依赖权限 | 补充最小联调权限 |
| 右上角资料显示旧昵称 | 登录会话缓存旧昵称 | `/getInfo` 查询当前用户记录 |

## 运行命令

```powershell
go test ./...
cd smart-supply-chain-ui
npm run build
```

## 结论

Day 4 前端搭建和前后端联调完成。第一阶段 RBAC 已具备可登录、按权限展示菜单、动态加载页面和维护用户、角色、菜单的完整闭环
