<h1 align="center">
  <img src="smart-supply-chain-ui/public/dog.svg" width="64" height="64" alt="Trump X. 金毛墨镜 Logo"><br>
  智慧供应链管理系统
</h1>

<p align="center"><b>用流程图与动态表单，追踪每一笔采购申请</b></p>

<p align="center">
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.26-00ADD8?style=flat-square&amp;logo=go&amp;logoColor=white" alt="Go 1.26"></a>
  <a href="smart-supply-chain-ui/package.json"><img src="https://img.shields.io/badge/Vue-3.5-42B883?style=flat-square&amp;logo=vuedotjs&amp;logoColor=white" alt="Vue 3.5"></a>
  <a href="smart-supply-chain-ui/package.json"><img src="https://img.shields.io/badge/TypeScript-6.0-3178C6?style=flat-square&amp;logo=typescript&amp;logoColor=white" alt="TypeScript 6.0"></a>
  <a href="compose.full.yml"><img src="https://img.shields.io/badge/MariaDB-10.11-003545?style=flat-square&amp;logo=mariadb&amp;logoColor=white" alt="MariaDB 10.11"></a>
  <a href="compose.full.yml"><img src="https://img.shields.io/badge/Redis-7-DC382D?style=flat-square&amp;logo=redis&amp;logoColor=white" alt="Redis 7"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-Apache_2.0-7863CA?style=flat-square&amp;logo=apache&amp;logoColor=white" alt="License Apache 2.0"></a>
</p>

<p align="center">
  <a href="#产品预览">产品预览</a> ·
  <a href="#产品宣传片">产品宣传片</a> ·
  <a href="#快速开始">快速开始</a> ·
  <a href="#系统架构">系统架构</a> ·
  <a href="docs/流程设计器使用说明.md">流程设计器</a> ·
  <a href="docs/代码生成器使用说明.md">代码生成器</a> ·
  <a href="docs/swagger.yaml">API 文档</a>
</p>

以采购申请为例，业务人员可在画布上配置部门审批与金额分支，并为不同节点挂载专属表单。申请提交后，审批人从待办列表进入处理，双方均可直接在流程图上查看当前节点与历次审批意见。系统基于 Go 自研 BPMN 工作流引擎，结合角色、部门与菜单实现细粒度权限管控，并可灵活复用到各类审批场景。

## 产品预览

![桌面工作台展示近七天的流程趋势和最新待办，右侧为手机宽度下的登录页](docs/images/workbench.png)

<details>
<summary>查看采购审批示例 · 流程设计与审批进度</summary>

采购初审后，金额超过 5,000 元的申请进入「财务审批」，其余进入「经理审批」。两个分支通过后都进入「采购下单」。

![流程设计器中按采购金额分支，右侧配置财务审批人](docs/images/workflow-designer.png)

这笔 12,800 元的示例申请已通过财务审批。流程图用橙色标出当前节点，图下方可查看每次审批的耗时和意见。

![采购申请进入下单环节，流转记录展示初审和财务审批意见](docs/images/approval-progress.png)

</details>

### 产品宣传片

当前推荐 **V2 静默配乐版**：42 秒、无旁白、House 配乐驱动，成片与质检证据归档在 [GitHub Release · promo-v2-2026.12.29](https://github.com/Xavier-Trump/smart-supply-chain-server/releases/tag/promo-v2-2026.12.29)。

- V2 成片：[带 BGM 版](https://github.com/Xavier-Trump/smart-supply-chain-server/releases/download/promo-v2-2026.12.29/promo.mp4) · [无 BGM 版](https://github.com/Xavier-Trump/smart-supply-chain-server/releases/download/promo-v2-2026.12.29/promo-nobgm.mp4)
- V2 文档与证据：[设计规范](media/promo-v2/docs/DESIGN_SPEC.md) · [QA 报告](media/promo-v2/docs/QA_REPORT.md) · [修复后独立复核](media/promo-v2/docs/final-review.md) · [QA 证据包](https://github.com/Xavier-Trump/smart-supply-chain-server/releases/download/promo-v2-2026.12.29/promo-v2-qa-evidence.zip)
- V2 源码与脚本：[media/promo-v2](media/promo-v2) · [本地说明](media/promo-v2/README.md)

原 V1 配音版保留在 [GitHub Release · promo-2026.12.29](https://github.com/Xavier-Trump/smart-supply-chain-server/releases/tag/promo-2026.12.29) 与 [media/promo](media/promo)。仓库只保留轻量源码与制作资产，不提交 `node_modules/`、`build/`、`out/` 成片及渲染缓存。

## 核心特性

### 认证与权限

- **登录与会话**：支持可配置的算术验证码、JWT 鉴权与 Redis 会话托管（支持强制下线）。
- **防爆破策略**：连续登录失败 5 次自动锁定账号 10 分钟。
- **细粒度鉴权**：登录时根据角色和菜单计算权限，写入 Redis 会话。每次请求按会话中的权限校验接口声明的标识（如 `system:user:list`）。调整授权后，用户重新登录即可加载新权限。需要立即收回权限时，可在「在线用户」中强制下线该用户的相关会话。

### 系统管理

- **用户管理**：支持分页查询、条件检索、增删改、启停、密码重置及 Excel 导入导出。新增用户和重置密码时，密码长度均为 5 至 20 字节。
- **部门管理**：树形组织架构，内置上下级关系防循环校验。
- **角色管理**：支持菜单授权、部门数据范围控制及已分配/未分配用户维护。
- **菜单管理**：目录、菜单、按钮三级权限体系，登录后按角色动态生成前端路由。
- **岗位管理**：字典式岗位维护。
- **数据字典与参数设置**：维护字典类型、键值及系统参数，支持数据导出与缓存刷新。
- **通知公告**：支持按标题、类型和创建者筛选，提供编辑、预览与批量删除功能。
- **个人中心**：支持修改个人资料与密码、裁剪并上传头像（服务端保存至运行目录 `uploads/avatar/`）。

### 系统监控

- **登录与操作日志**：支持查询、筛选、导出和清理记录，以及解锁被锁定账号。操作审计记录路由模板与业务结果摘要。
- **在线用户**：支持按用户名或登录地址筛选，并按会话强制下线。
- **服务器监控**：展示 CPU、物理内存、可读磁盘分区及 Go 进程运行状态，进入页面或手动刷新时采集一次快照。
- **缓存管理**：支持按键类型检索、查看键值与清理缓存。清理范围仅限字典（`sys_dict:`）和参数（`sys_config:`），不影响登录会话、验证码及密码重试计数。
- **定时任务**：支持创建、修改、启停、立即执行和删除，可查询及导出任务与执行日志。

### 自研 BPMN 工作流引擎（`internal/bpmn`）

工作流引擎由 Go 实现，覆盖从流程定义到任务办理的完整生命周期。

- **流程定义**：支持 BPMN XML / JSON 导入、多版本管理、流程图读取、挂起与激活。已有实例的历史定义保留供查询。
- **流程设计**：在「流程定义」中点击「流程设计」，设置流程标识与名称后，即可拖放开始事件、审批任务、排他网关、并行网关和结束事件。支持配置审批人与流转条件、小地图定位及 BPMN XML 导入导出。保存前自动校验流程结构与审批配置。
- **版本管理**：点击「编辑流程」可读取指定版本。流程标识在首次保存后锁定，后续修改沿用同一标识生成新版本。导入本地 XML 后可先编辑，再点击「保存流程」或按 `Ctrl+S` 提交。新建需具备流程导入权限，编辑还需具备流程定义查询权限。
- **流程实例**：支持发起、查看「我发起的」、撤回与取消。详情页高亮显示办理中及已流转节点，点击审批节点可查看历次意见和当前流程表单，并支持画布平移、缩放及整图 PNG 导出。[流程设计器使用说明](docs/流程设计器使用说明.md)
- **表达式与监听器管理**：支持筛选、增删改查、启停状态及 Excel 导出，按文本形式保存表达式与监听器配置。
- **任务流转**：覆盖待办/已办、通过、驳回、退回、转办、委派、签收/反签收、加签/减签、流转轨迹查询与下一节点预判。
- **审批人解析**：支持 BPMN 扩展属性、表达式解析、自定义函数及运行时动态指定。启动时可自动跳过发起人节点。多人会签共享一条待办，任一办理人可完成。串行会签及带完成条件的会签会在预览和推进时提示暂不支持。

### 动态表单

- **JSON 表单设计**：支持 `input`、`textarea`、`number`、`select`、`date`、`radio`、`checkbox` 等组件描述。
- **节点级挂载**：支持幂等绑定与多节点差异化表单配置。
- **历史回显与变量贯通**：前端由 `FormRender` 动态渲染。任务办理时历史字段置灰只读、新节点字段按需追加，并与流程变量全链路打通。

### 代码生成

在「系统工具 → 代码生成」中选择数据表，配置模块名、类名及字段的展示与编辑规则后，即可在线预览 Go 模型、接口、路由、TypeScript 请求与 Vue 页面，并打包下载 ZIP。生成器读取当前数据库表结构，配置变更后可随时重新生成。[代码生成器使用说明](docs/代码生成器使用说明.md)

## 系统架构

浏览器向 `/dev-api/` 发出请求。本地开发时由 Vite 代理，完整容器环境由 Nginx 提供静态文件并代理请求。两种入口都会去掉这个前缀，再将请求转发给同一个 Go 服务。

```mermaid
flowchart TB
    UI["Vue 3 管理后台<br/>流程设计 · 填单 · 审批"]
    UI --> Dev["本地开发 · Vite"]
    UI --> Web["容器部署 · Nginx"]
    Dev --> Gin
    Web --> Gin

    subgraph Backend[Go 后端]
        Gin["Gin 路由与中间件<br/>认证 · 授权 · 操作日志"]
        Gin --> Handler["Handler · 参数与响应"]
        Handler --> Service["Service · 业务与事务<br/>用户权限 · 工作流 · 表单"]
        Service --> BPMN["自研 BPMN 引擎<br/>分支判断 · 审批人解析"]
        Service --> Repo["Repository<br/>GORM 数据访问"]
    end

    Repo --> DB[("MariaDB<br/>用户 · 表单 · 流程<br/>任务与审批历史")]
    Gin -->|读取会话| Redis[("Redis<br/>会话 · 验证码<br/>字典与参数缓存")]
    Service --> Redis

    classDef web fill:#eaf3ff,stroke:#4879ac,color:#173b60
    classDef core fill:#e5f5f0,stroke:#268574,color:#114c42
    classDef data fill:#fff3df,stroke:#bb7b28,color:#66420d
    class UI,Dev,Web web
    class Gin,Handler,Service,BPMN,Repo core
    class DB,Redis data
    style Backend fill:transparent,stroke:#6f918f
```

以上面 12,800 元的采购申请为例，初审人点击「审批通过」后，Gin 中间件验证 JWT、从 Redis 读取会话并检查接口权限。任务服务确认当前用户是办理人后，锁定流程实例，调用 BPMN 引擎按金额选中「大额采购」分支并解析财务审批人。系统在同一个 MariaDB 事务中完成初审任务、记录审批意见并创建财务待办。[路由注册](cmd/server/main.go) · [任务办理](internal/service/wf_task_service.go) · [流程推进](internal/service/wf_progress.go)

## 技术栈

| 层级 | 技术选型 |
| --- | --- |
| 后端 | Go 1.26、Gin、GORM、`golang-jwt`、Viper、Redis、MariaDB / MySQL |
| 工作流引擎 | 自研 BPMN 解析与执行引擎，`expr-lang/expr` 表达式求值 |
| 接口文档 | Swagger（由 `swag` 注解生成） |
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
├── docs/                       接口文档、使用说明与 reports/ 历史测试报告
├── media/
│   ├── promo/                  V1 配音版宣传片源码与文档
│   └── promo-v2/               V2 静默配乐版宣传片源码、脚本与质检记录
├── sql/                        按数字前缀排序的初始化脚本
├── smart-supply-chain-ui/      Vue 3 前端工程
├── docker-compose.yml          MariaDB + Redis 开发环境
└── compose.full.yml            包含后端与 Nginx 的完整运行环境
```

## 快速开始

### Docker 整套启动

在项目根目录将 [.env.example](.env.example) 复制为 `.env`。若已有文件，可直接补齐变量。请为完整环境中的每个密码和密钥设置独立的随机值。

| 变量 | 用途 |
| --- | --- |
| `SSC_DB_ROOT_PASSWORD` | MariaDB 管理员密码 |
| `SSC_DB_PASSWORD` | 后端连接 MariaDB 的应用账号密码 |
| `SSC_REDIS_PASSWORD` | Redis 密码 |
| `SSC_TOKEN_SECRET` | JWT 签名密钥，至少 32 字节 |
| `SSC_ADMIN_PASSWORD` | 首次初始化时设置的管理员密码，12 至 20 字节 |
| `WEB_PORT` | 可选，本机 Web 端口，默认 `8088` |

```bash
docker compose -f compose.full.yml up -d --build
docker compose -f compose.full.yml ps
```

四个服务全部健康后，打开 [管理后台](http://127.0.0.1:8088)，使用 `admin` 和首次设置的管理员密码登录。可访问 [健康检查](http://127.0.0.1:8088/dev-api/health) 确认反向代理已连通后端。若修改了 `WEB_PORT`，请将上述地址中的 `8088` 换成对应端口。

首次启动时，后端将自动建表。若用户表为空，后端会在同一事务中初始化管理员、角色、菜单和字典。后续重启将沿用数据库中的密码与授权配置。MariaDB、Redis 及用户头像分别使用独立数据卷，Web 端口默认绑定本机回环地址。

停止整套服务可执行 `docker compose -f compose.full.yml down`。

### 本地开发环境

- Go 1.26.5+
- Node.js 20.19+ / 22.12+
- Docker（或本地已部署的 MariaDB / MySQL 与 Redis 7）

#### 1. 启动依赖服务

在项目根目录的 `.env` 中设置 `SSC_DEV_DB_PASSWORD`（开发数据库 root 密码）和 `SSC_DEV_REDIS_PASSWORD`（开发 Redis 密码）。若使用已有 MariaDB 数据卷，请填写初始化时的密码。[变量模板](.env.example)

```bash
docker compose up -d
```

MariaDB 默认映射到本地端口 `3307`，库名为 `smart_supply_chain`。Redis 使用端口 `6379`。

#### 2. 生成本地配置

```bash
cp config/config.example.yaml config/config.yaml
```

`config/config.yaml` 已加入 `.gitignore`。使用上述容器环境时，请核对以下配置项。

| 配置项 | 设置 |
| --- | --- |
| `database.port` | 设为 `3307` |
| `database.password` | 填入 `SSC_DEV_DB_PASSWORD` 对应的值 |
| `redis.password` | 填入 `SSC_DEV_REDIS_PASSWORD` 对应的值 |
| `token.secret` | 将模板默认值替换为高强度随机字符串 |

#### 3. 初始化表结构

```bash
go run ./cmd/server
```

服务启动时会通过 GORM `AutoMigrate` 自动建表。待日志显示服务已监听端口 `8080` 后，可先按 `Ctrl+C` 退出。

#### 4. 导入种子数据

新环境按文件名顺序执行 `sql/[0-9][0-9][0-9]_*.sql`，三位数字前缀即依赖顺序；已有环境先启动一次新版后端完成建表，再只补执行缺少编号的脚本。编号分组覆盖基础数据与系统菜单（001–007）、流程菜单（008–009）、导出权限（010）、监控（011）、代码生成（012）和重置密码（013）。

```bash
for f in sql/[0-9][0-9][0-9]_*.sql; do
  mysql -h 127.0.0.1 -P 3307 -u root -p smart_supply_chain < "$f"
done
```

首次使用完整 Docker 环境时，空库会自动初始化「重置密码」按钮。手动初始化和已有数据库升级时，在用户管理菜单就绪后按环境选择一条命令执行[重置密码权限脚本](sql/013_user_reset_pwd_menu.sql)，可重复执行。

```bash
# 本地开发库
mysql -h 127.0.0.1 -P 3307 -u root -p smart_supply_chain < sql/013_user_reset_pwd_menu.sql

# 已有完整 Docker 环境
docker compose -f compose.full.yml exec -T mariadb sh -c 'MYSQL_PWD="$MARIADB_PASSWORD" mariadb -u"$MARIADB_USER" "$MARIADB_DATABASE"' < sql/013_user_reset_pwd_menu.sql
```

在「角色管理」中按需授予「用户管理 → 重置密码」（`system:user:resetPwd`）。用户列表提供独立的重置入口。旧版编辑请求和 Excel 覆盖导入若填写了新密码，也需具备此权限。缺少权限时，编辑请求被拒绝，导入中对应整行计为失败。密码留空时保留原密码。

上述脚本默认将新增菜单授权给超级管理员角色。已登录用户需退出并重新登录，以加载最新菜单和权限。普通角色还需按操作获得相应权限。

| 操作 | 所需权限 |
| --- | --- |
| 发起流程 | 流程定义列表、表单查询和任务查询 |
| 办理任务 | 表单查询、任务查询和任务办理 |
| 查看详情页中的实例、流程图和流转记录 | 分别需要实例查询、流程定义查询和任务列表权限 |

#### 5. 启动后端服务

```bash
go run ./cmd/server
```

- 服务地址为 `http://localhost:8080`。
- 健康检查接口为 `GET /health`。
- 接口文档可在 [Swagger UI](http://localhost:8080/swagger/index.html) 查看。

#### 6. 启动前端工程

```bash
cd smart-supply-chain-ui
npm ci
npm run dev
```

Vite 已配置将 `/dev-api` 代理至 `http://localhost:8080`，本地开发无需额外处理跨域。

生产部署时，在前端目录执行 `npm run build`，将 `dist/` 目录内容部署至 `/usr/share/nginx/html/`，并使用 [nginx.conf](smart-supply-chain-ui/nginx.conf) 替换 Nginx 的 `conf.d/default.conf`。默认示例将 `/dev-api/` 转发至 `http://127.0.0.1:8080/`。若后端部署在其他主机或容器，请相应调整 `proxy_pass`。执行 `nginx -t` 校验通过后再重载配置。

#### 7. 登录验证

本地开发环境使用种子脚本创建的管理员账号登录。完整容器环境使用首次初始化时配置的管理员密码。

如需在本地跳过算术验证码，可将 `config/config.yaml` 中的 `captcha.enabled` 设为 `false`。关闭后，登录接口会跳过 `code` 校验。

#### 8. 配置定时任务

在「系统监控 → 定时任务」中选择刷新字典缓存或刷新参数缓存。新建任务默认处于暂停状态，建议先通过「立即执行」验证，在「任务日志」确认结果后再启用。关闭并发选项时，若前一次执行尚未结束，本次定时触发将被跳过。

任务调度使用服务所在时区与六段 Cron 表达式（秒、分、时、日、月、周）。周日为 `0`，周六为 `6`。例如，`0 0 2 * * ?` 表示每天凌晨两点执行。

调度器随单个 Go 服务进程运行，启动时自动恢复启用状态的任务，停机期间错过的触发点不补跑。多实例连接同一数据库时，各实例都会调度相同的任务。

## 接口约定

本地启动后端后可访问 [Swagger UI](http://localhost:8080/swagger/index.html)，仓库亦提供 [OpenAPI 描述文件](docs/swagger.yaml)。

- 除 `/health`、`/captchaImage`、`/login`、`/profile/avatar/:filename` 及 `/swagger/*` 外，其余接口均须携带 `Authorization: Bearer {token}`。
- Token 默认有效期为 30 分钟，服务端同步维护 Redis 会话以支持强制下线。
- JSON 业务接口统一返回 HTTP 200，业务状态以响应体中的 `code` 字段为准（`200` 表示成功）。
- 内部异常对外统一返回「系统繁忙，请稍后再试」，完整堆栈仅记录在服务端日志中。

### 主要路由分组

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
# 后端测试（默认不依赖本地数据库）
go test ./...

# 真实数据库集成测试（需先准备本地 MariaDB 与 config/config.yaml）
go test -tags=integration ./internal/repository -run TestList

# 前端单元测试
cd smart-supply-chain-ui && npm test
```

后端测试覆盖 BPMN 解析、审批流转、系统管理、日志、会话和鉴权。`internal/repository` 的真实数据库集成测试使用 `integration` 构建标签，按上述步骤准备好本地数据库和配置后单独运行。

## 开发约定

- 注释使用中文，代码标识符统一使用英文。
- 可识别的业务错误优先使用导出的哨兵变量（`var ErrXxx = errors.New(...)`），Handler 层通过 `errors.Is` 映射；流程操作等需直接返回业务文本的场景可保留 `errors.New`，系统异常统一兜底。
- 允许空值输入的数值字符串解析优先使用 `pkg/utils/conv`；展示格式化和简单类型转换可直接使用 `strconv`。
- 登录态由中间件注入 `Context`，Service 层通过 `getLoginUser(c)` 获取。
- 路由或接口注解变更后，执行 `go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g cmd/server/main.go` 重新生成接口文档。运行 `go test ./cmd/server` 核对 Gin 路由与 Swagger 的方法和路径。
- `node_modules/`、`dist/`、`tmp/` 与本地环境配置不入库；前端依赖使用 `npm ci` 重建，前端构建产物使用 `npm run build` 生成。

## License

[Apache License 2.0](LICENSE)

金毛墨镜 Logo © Trump X. 保留所有权利。该个人品牌图形单独授权本项目使用，项目的 Apache 2.0 许可证不适用于该图形。

The golden retriever in sunglasses logo © Trump X. All Rights Reserved. The logo is licensed separately for use in this project and is excluded from the Apache 2.0 license.
