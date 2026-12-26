<h1 align="center">
  <img src="smart-supply-chain-ui/public/dog.svg" width="64" height="64" alt="Trump X. 金毛墨镜 Logo"><br>
  智慧供应链管理系统
</h1>

<p align="center"><b>用流程图和动态表单，跟踪每一笔采购申请</b></p>

<p align="center">
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.26-00ADD8?style=flat-square&amp;logo=go&amp;logoColor=white" alt="Go 1.26"></a>
  <a href="smart-supply-chain-ui/package.json"><img src="https://img.shields.io/badge/Vue-3.5-42B883?style=flat-square&amp;logo=vuedotjs&amp;logoColor=white" alt="Vue 3.5"></a>
  <a href="smart-supply-chain-ui/package.json"><img src="https://img.shields.io/badge/TypeScript-6.0-3178C6?style=flat-square&amp;logo=typescript&amp;logoColor=white" alt="TypeScript 6.0"></a>
  <a href="compose.full.yml"><img src="https://img.shields.io/badge/MariaDB-10.11-003545?style=flat-square&amp;logo=mariadb&amp;logoColor=white" alt="MariaDB 10.11"></a>
  <a href="compose.full.yml"><img src="https://img.shields.io/badge/Redis-7-DC382D?style=flat-square&amp;logo=redis&amp;logoColor=white" alt="Redis 7"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-Apache_2.0-7863CA?style=flat-square&amp;logo=apache&amp;logoColor=white" alt="License Apache 2.0"></a>
</p>

<p align="center">
  <a href="#快速开始">快速开始</a> ·
  <a href="#系统架构">系统架构</a> ·
  <a href="docs/流程设计器使用说明.md">流程设计器</a> ·
  <a href="docs/代码生成器使用说明.md">代码生成器</a> ·
  <a href="docs/swagger.yaml">API 文档</a>
</p>

以采购申请为例，业务人员可以在画布上设置部门审批和金额分支，给不同节点挂载表单。申请人提交后，审批人从待办进入处理，双方都能在流程图上查看当前节点和历次意见。项目用 Go 实现 BPMN 工作流引擎，以角色、部门和菜单管理访问权限，也能复用到其他审批场景。

## 核心特性

### 认证与权限

- **登录与会话**：支持可开关的数学验证码、JWT 鉴权与 Redis 会话托管（支持强制下线）。
- **防爆破策略**：连续登录失败 5 次自动锁定 10 分钟。
- **细粒度鉴权**：接口声明权限标识（如 `system:user:list`），由中间件结合角色菜单实时校验。

### 系统管理

- **用户管理**：分页查询、检索、增删改、启停、密码重置及 Excel 导入导出。
- **部门管理**：树形组织架构，支持上下级关系排除校验。
- **角色管理**：菜单授权、部门数据范围控制、已分配/未分配用户维护。
- **菜单管理**：目录 / 菜单 / 按钮三级权限，登录后按角色动态生成前端路由。
- **岗位管理**：字典式岗位维护。
- **数据字典与参数设置**：维护字典类型、键值和系统参数，支持导出与刷新缓存。
- **通知公告**：按标题、类型和创建者筛选，支持编辑、预览与批量删除。
- **个人中心**：修改个人资料和密码，裁剪并上传头像。服务端将头像保存在运行目录下的 `uploads/avatar/`。

### 系统监控

- **登录与操作日志**：查询、筛选、导出和清理记录，支持解锁账号。操作审计记录路由模板和业务结果摘要。
- **在线用户**：按用户名或登录地址筛选，按会话强制下线。
- **服务器监控**：查看 CPU、物理内存、可读磁盘分区和 Go 进程的运行信息。打开页面或手动刷新时采集一次。
- **缓存管理**：按类型查找键、查看值和清理缓存。清理范围仅含字典（`sys_dict:`）和参数（`sys_config:`），保留登录会话、验证码及密码重试计数。
- **定时任务**：支持创建、修改、启停、立即执行和删除，可查询及导出任务和执行日志。

### 自研 BPMN 工作流引擎（`internal/bpmn`）

零外部工作流引擎依赖，覆盖完整生命周期：

- **流程定义**：BPMN XML / JSON 导入、版本管理、流程图读取、挂起与激活。已有实例的定义保留供历史查询。
- **流程设计**：在「流程定义」中点击「流程设计」，设置流程标识和名称，拖放开始事件、审批任务、排他网关、并行网关和结束事件。设计器支持配置审批人与流转条件、通过小地图定位、导入和导出 BPMN XML。保存前自动校验流程结构与审批配置。
- **版本管理**：点击「编辑流程」可读取已有版本。流程标识在首次保存后锁定，修改后按同一标识生成新版本。导入本地 XML 后可先编辑，点击「保存流程」或按 `Ctrl+S` 提交。新建需要流程导入权限，编辑还需要流程定义查询权限。
- **流程实例**：发起、我发起的、撤回、取消。详情页高亮办理中和已流转的节点，点击审批节点可查看历次意见和当前流程表单，支持平移、缩放和整图 PNG 导出。[流程设计器使用说明](docs/流程设计器使用说明.md)
- **表达式与监听器管理**：支持筛选、增删改查、启停状态和 Excel 导出。管理页按文本保存表达式及监听器配置。
- **任务流转**：待办 / 已办、通过、驳回、退回、转办、委派、签收 / 反签收、加签 / 减签、流转轨迹查询、下一节点预判。
- **审批人解析**：支持 BPMN 扩展属性、表达式解析、自定义函数及运行时动态指定。启动时可自动跳过发起人节点。多人共享一条待办，任一办理人可完成。串行会签及带完成条件的会签会在预览和推进时提示暂不支持。

### 动态表单

- **JSON 表单设计**：支持 `input`、`textarea`、`number`、`select`、`date`、`radio`、`checkbox` 等组件描述。
- **节点级挂载**：支持幂等绑定与多节点差异化表单配置。
- **历史回显与变量贯通**：前端 `FormRender` 动态渲染；任务办理时历史字段置灰只读、新节点字段追加，并与流程变量全链路打通。

### 代码生成

在「系统工具 → 代码生成」选择数据表，配置模块名、类名和字段的展示及编辑规则，预览 Go 模型、接口、路由、TypeScript 请求和 Vue 页面，下载 ZIP。生成器使用当前库的表结构，配置变更后可重新生成。[代码生成器使用说明](docs/代码生成器使用说明.md)

## 系统架构

- **浏览器与网关**　Vue 3 负责流程设计、表单渲染和任务办理。开发环境由 Vite 代理请求，容器部署由 Nginx 提供静态资源并转发 `/dev-api/`。
- **接口与业务**　Gin 中间件校验会话和权限。Handler 解析参数，Service 处理业务规则和事务，Repository 通过 GORM 访问 MariaDB。
- **流程与存储**　流程引擎解析 BPMN，结合表单变量计算下一个节点。MariaDB 保存定义、实例、待办、历史和业务配置。Redis 保存会话、验证码和业务缓存。

## 技术栈

| 层级 | 技术选型 |
|---|---|
| 后端 | Go 1.26、Gin、GORM、`golang-jwt`、Viper、Redis、MariaDB / MySQL |
| 工作流引擎 | 自研 BPMN 解析与执行引擎，`expr-lang/expr` 表达式求值 |
| 接口文档 | Swagger（`swag` 注解生成） |
| 辅助组件 | `base64Captcha`（验证码）、`excelize`（Excel 读写）、`gopsutil`（主机资源采集）、`robfig/cron`（定时任务） |
| 前端 | Vue 3、TypeScript、Element Plus、Pinia、Vue Router、Vue Flow、ECharts、Vite |
| 测试 | Go 标准库测试（`miniredis`、`go-sqlmock`）、Vitest、`@vue/test-utils` |
| 容器环境 | Docker Compose、MariaDB 10.11、Redis 7、Nginx |

## 目录结构

```text
.
├── cmd/server/main.go          服务入口与路由注册
├── config/
│   └── config.example.yaml     配置模板（config.yaml 已忽略，不入库）
├── internal/
│   ├── bpmn/                   BPMN 引擎：解析、查询、审批人分配、表达式
│   ├── generator/              Go 与 Vue 代码生成模板
│   ├── handler/                HTTP 接口层
│   ├── service/                业务编排层
│   ├── repository/             数据访问层
│   ├── model/                  数据模型（Sys* RBAC / Wf* 工作流）
│   ├── middleware/             JWT 鉴权、权限校验、异常恢复
│   └── captcha/ redis/ config/ database/
├── pkg/
│   ├── excel/                  Excel 导入导出
│   ├── response/               统一响应封装
│   └── utils/                  工具函数与类型转换
├── docs/                       Swagger 产物与分阶段测试报告
├── sql/                        初始化脚本（RBAC、表单和系统菜单、字典数据）
├── smart-supply-chain-ui/      Vue 3 前端工程
├── docker-compose.yml          MariaDB + Redis 开发环境
└── compose.full.yml            包含后端与 Nginx 的完整运行环境
```

## 快速开始

### Docker 整套启动

在项目根目录将 [.env.example](.env.example) 复制为 `.env`，已有文件可直接补齐变量。为完整环境中的每个密码和密钥设置独立的随机值。

| 变量 | 用途 |
| --- | --- |
| `SSC_DB_ROOT_PASSWORD` | MariaDB 管理员密码 |
| `SSC_DB_PASSWORD` | 后端连接 MariaDB 的应用账号密码 |
| `SSC_REDIS_PASSWORD` | Redis 密码 |
| `SSC_TOKEN_SECRET` | JWT 签名密钥，至少 32 字节 |
| `SSC_ADMIN_PASSWORD` | 首次初始化时设置的系统管理员密码，12 至 20 字节 |
| `WEB_PORT` | 可选，本机 Web 端口，默认 8088 |

```bash
docker compose -f compose.full.yml up -d --build
docker compose -f compose.full.yml ps
```

四个服务健康后打开 [管理后台](http://127.0.0.1:8088)，用 `admin` 和首次设置的管理员密码登录。可在 [健康检查](http://127.0.0.1:8088/dev-api/health) 确认反向代理能访问后端。

首次启动时，后端自动建表。用户表为空时，在同一事务中创建管理员、角色、菜单和字典。重启时沿用数据库中的密码和授权。MariaDB、Redis 及用户头像使用独立数据卷。Web 端口默认绑定本机回环地址。停止整套服务可运行 `docker compose -f compose.full.yml down`。

### 本地开发环境

- Go 1.26.5+
- Node.js 20.19+ / 22.12+
- Docker（或本地已部署的 MariaDB / MySQL 与 Redis 7）

### 1. 启动依赖服务

在项目根目录的 `.env` 中设置 `SSC_DEV_DB_PASSWORD` 和 `SSC_DEV_REDIS_PASSWORD`。前者是开发数据库的 root 密码，后者是开发 Redis 密码。已有 MariaDB 数据卷应填写初始化时的密码。[变量模板](.env.example)

```bash
docker compose up -d
```

MariaDB 使用本地端口 `3307`，库名为 `smart_supply_chain`。Redis 使用 `6379`。

### 2. 生成本地配置

```bash
cp config/config.example.yaml config/config.yaml
```

`config/config.yaml` 已加入 `.gitignore`。结合上述容器环境，请重点检查以下配置项：

- `database.port`：设为 `3307`
- `database.password` 填入 `SSC_DEV_DB_PASSWORD` 对应的值，`redis.password` 填入 `SSC_DEV_REDIS_PASSWORD` 对应的值。
- `token.secret`：替换为高强度随机串（切勿沿用模板默认值）

### 3. 初始化表结构

```bash
go run ./cmd/server
```

启动后会通过 GORM `AutoMigrate` 自动建表；观察到端口 `8080` 监听后即可先按 `Ctrl+C` 退出。

### 4. 导入种子数据

```bash
mysql -h 127.0.0.1 -P 3307 -u root -p smart_supply_chain < sql/day4_dev_seed.sql
mysql -h 127.0.0.1 -P 3307 -u root -p smart_supply_chain < sql/day12_form_menu.sql
```

`day4_dev_seed.sql` 初始化开发管理员、角色与菜单树，`day12_form_menu.sql` 补充动态表单菜单。已有 Day 12 环境先启动一次新版后端建表，然后执行以下 Day 13 脚本。

```bash
mysql -h 127.0.0.1 -P 3307 -u root -p smart_supply_chain < sql/day13_dept_menu.sql
mysql -h 127.0.0.1 -P 3307 -u root -p smart_supply_chain < sql/day13_post_menu.sql
mysql -h 127.0.0.1 -P 3307 -u root -p smart_supply_chain < sql/day13_dict_menu.sql
mysql -h 127.0.0.1 -P 3307 -u root -p smart_supply_chain < sql/day13_dict_seed.sql
mysql -h 127.0.0.1 -P 3307 -u root -p smart_supply_chain < sql/day13_system_menu.sql
```

Day 14 依赖 Day 12 的流程管理目录和 Day 13 的状态字典。已有环境先启动一次新版后端创建 `sys_expression` 和 `sys_listener` 表，再依次导入流程菜单、表达式与监听器菜单及字典。

```bash
mysql -h 127.0.0.1 -P 3307 -u root -p smart_supply_chain < sql/day14_flow_menu.sql
mysql -h 127.0.0.1 -P 3307 -u root -p smart_supply_chain < sql/day14_catalog_menu.sql
```

Day 18 在系统管理菜单下补充用户导入、用户导出和角色导出权限。字典类型、字典数据和流程表单导出沿用已有权限。

```bash
mysql -h 127.0.0.1 -P 3307 -u root -p smart_supply_chain < sql/day18_excel_menu.sql
```

Day 19 在 Day 13 的「系统监控」下增加服务器监控、缓存管理、定时任务和任务日志。启动新版后端会创建 `sys_job` 和 `sys_job_log` 表。已有环境按以下命令补充菜单和按钮权限。

```bash
mysql -h 127.0.0.1 -P 3307 -u root -p smart_supply_chain < sql/day19_monitor_menu.sql
```

Day 20 添加「系统工具 → 代码生成」及预览、下载权限。

```bash
mysql -h 127.0.0.1 -P 3307 -u root -p smart_supply_chain < sql/day20_gen_menu.sql
```

脚本默认把新增菜单授权给超级管理员角色。已登录的用户需退出后重新登录以加载菜单和权限。普通角色发起时还需要流程定义列表、表单查询和任务查询权限，办理时需要表单查询、任务查询及任务办理权限。详情页读取实例、流程图和流转记录分别需要实例查询、流程定义查询和任务列表权限。

### 5. 启动后端服务

```bash
go run ./cmd/server
```

- 服务地址：`http://localhost:8080`
- 健康检查：`GET /health`
- Swagger 文档：`http://localhost:8080/swagger/index.html`

### 6. 启动前端工程

```bash
cd smart-supply-chain-ui
npm ci
npm run dev
```

Vite 已配置将 `/dev-api` 代理至 `http://localhost:8080`，本地开发无需额外处理跨域。

生产部署时，在前端目录执行 `npm run build`，将 `dist/` 内的文件部署至 `/usr/share/nginx/html/`。使用 [nginx.conf](smart-supply-chain-ui/nginx.conf) 替换 Nginx 的 `conf.d/default.conf`。示例将 `/dev-api/` 转发至 `http://127.0.0.1:8080/`，后端位于其他主机或容器时需调整 `proxy_pass`。执行 `nginx -t` 检查通过后再重载配置。

### 7. 登录验证

- 默认账号：`admin` / `admin123`（建议仅限本地联调使用，上线前及时修改）
- 如需跳过算术验证码，可设置 `config.captcha.enabled=false`（关闭后登录不再校验 `code`）。

### 8. 配置定时任务

在「系统监控 → 定时任务」选择刷新字典缓存或刷新参数缓存。任务创建后处于暂停状态，可先用“立即执行”验证，在「任务日志」确认结果后再启用。停用并发时，前一次执行未结束会跳过本次定时触发。

使用服务所在时区和六段 Cron 表达式（秒、分、时、日、月、周）。周日为 0，周六为 6。例如 `0 0 2 * * ?` 表示每天凌晨两点执行。调度器随单个 Go 服务进程运行，启动时恢复启用的任务，停机期间错过的触发点跳过。多实例同时连接同一库时各实例都会调度相同的任务。

## 接口约定

本地运行后端后可打开 [Swagger UI](http://localhost:8080/swagger/index.html)，仓库同时提供 [OpenAPI 描述文件](docs/swagger.yaml)。

- 除 `/health`、`/captchaImage`、`/login`、`/profile/avatar/:filename`、`/swagger/*` 外，其余接口均需携带 `Authorization: Bearer {token}`。
- Token 有效期 30 分钟，服务端同步维护 Redis 会话以支持强制下线。
- **统一 HTTP 200 响应**：业务状态以响应体 `code` 为准（`200` 表示成功）。
- **错误收敛**：内部异常对外返回「系统繁忙，请稍后再试」，完整堆栈仅记录在服务端日志。

主要路由分组：

| 路由前缀 | 用途 |
| --- | --- |
| `/login`、`/logout`、`/getInfo`、`/getRouters` | 登录、退出、用户信息和动态路由 |
| `/system/user/profile` | 个人资料、密码和头像 |
| `/system/dict`、`/system/config`、`/system/notice` | 字典、参数和通知公告 |
| `/system/expression`、`/system/listener` | 流程表达式和监听器管理 |
| `/monitor/logininfor`、`/monitor/operlog`、`/monitor/online` | 登录日志、操作日志和在线用户 |
| `/system/user`、`dept`、`role`、`menu`、`post` | 系统管理（完整前缀为 `/system/*`） |
| `/monitor/server`、`/monitor/cache`、`/monitor/job`、`/monitor/jobLog` | 服务器资源、业务缓存、定时任务与执行日志 |
| `/tool/gen` | 表结构、代码预览与 ZIP 下载 |
| `/flowable/definition/*` | 流程定义 |
| `/flowable/instance/*` | 流程实例 |
| `/flowable/task/*` | 流程任务 |
| `/flowable/form/*` | 动态表单 |

## 测试

```bash
# 后端单元测试
go test ./...

# 前端单元测试
cd smart-supply-chain-ui && npm test
```

后端测试覆盖 BPMN 解析、审批流转、系统管理、日志、会话和鉴权。`internal/repository` 的集成测试需要按上述步骤准备好本地数据库和配置。

## 开发约定

- 注释使用中文，代码标识符统一使用英文。
- 业务错误使用导出哨兵值（`var ErrXxx = errors.New(...)`），Handler 层通过 `errors.Is` 判定；系统异常统一兜底。
- 类型转换统一复用 `pkg/utils/conv`。
- 登录态由中间件注入 `Context`，Service 层通过 `getLoginUser(c)` 获取。
- 变更接口注解后执行 `swag init -g cmd/server/main.go` 重新生成文档。

## License

[Apache License 2.0](LICENSE)

金毛墨镜 Logo © Trump X. 保留所有权利。该个人品牌图形单独授权本项目使用，项目的 Apache 2.0 许可证不适用于该图形。

The golden retriever in sunglasses logo © Trump X. All Rights Reserved. The logo is licensed separately for use in this project and is excluded from the Apache 2.0 license.
