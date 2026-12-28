# Day 1 单元测试报告

> 测试执行时间：2026-07-29 | 测试框架：Go 标准 testing | Go 版本：1.26.5
>
> **注意：此报告为历史快照。Day 2 新增的测试详见 `测试报告-Day2.md`。**

## 测试概览

| 指标 | 数值 |
|------|------|
| 测试包数 | 8 |
| 测试用例总数 | 76 |
| 通过 | 76 |
| 失败 | 0 |
| 跳过 | 0 |
| 总耗时 | ~10s |

## 分模块详情

### 1. pkg/response — 30 用例 ✅

**测试文件**：`pkg/response/response_test.go`

统一响应格式的单元测试，核心验证点：

- `Success` / `SuccessWithMsg` JSON 序列化正确性
- `Error` / `ErrorWithCode` 错误码传递
- `Warn` code=601 常量
- `Page` 分页结构体字段完整性
- `ToAjax` rowsAffected>0 → 成功、rowsAffected≤0 → 失败
- `omitempty` 行为：nil Data 不出现在 JSON 中
- 常量值校验：CodeSuccess=200, CodeError=500, CodeWarn=601

### 2. internal/model — 2 用例 ✅

**测试文件**：`internal/model/sys_user_test.go`、`internal/model/login_user_test.go`

| 测试用例 | 说明 |
|----------|------|
| `TestSysUser_TableName` | TableName() 返回 "sys_user" |
| `TestSysUser_IsAdmin` | UserID==1 → admin，其他 → 非 admin |
| `TestLoginUser_IsAdmin` | 同上，Redis 会话模型 |

### 3. internal/captcha — 9 用例 ✅

**测试文件**：`internal/captcha/captcha_test.go`

| 测试用例 | 说明 |
|----------|------|
| `TestNewService_DriverSelection` | 验证码驱动选择：math/char/未知默认char/空白默认char |
| `TestGenerate_StoresAnswer` | 生成后答案存入 Store |
| `TestMockStore_SetAndGet` | 存入后能正确取出 |
| `TestMockStore_Get_MissingKey` | 不存在的 key 返回空 |
| `TestMockStore_Verify` | 正确/错误答案、清除行为、大小写敏感 |
| `TestMockStore_Verify_EmptyAnswer` | 空答案不匹配 |
| `TestMockStore_Concurrency` | 并发安全（goroutine 竞态检测） |
| `TestNewRedisStore` | RedisStore 创建时 TTL 为 2 分钟 |

### 4. internal/handler — 4 用例 ✅

**测试文件**：`internal/handler/captcha_handler_test.go`、`internal/handler/login_handler_test.go`

| 测试用例 | 说明 |
|----------|------|
| `TestCaptchaImage_Disabled` | 验证码关闭 → `captchaEnabled: false` |
| `TestCaptchaImage_Enabled_Success` | 正常生成 → 返回 uuid + img |
| `TestCaptchaImage_Enabled_GenerateError` | 生成失败 → 返回错误 |
| `TestLogin_Success` | 正确凭据 → 返回 token |
| `TestLogin_BindError` | 非法 JSON → 返回错误 |
| `TestLogin_ServiceError` | 业务失败（用户不存在）→ 返回错误 |
| `TestLogin_MissingRequiredFields` | 缺少必填字段 → 返回错误 |

### 5. internal/middleware — 5 用例 ✅

**测试文件**：`internal/middleware/auth_test.go`

采用 Gin `httptest` 验证认证中间件的完整流程：

| 测试用例 | 场景 | 预期 |
|----------|------|------|
| `TestRequireAuth_NoAuthHeader` | 无 Authorization 头 | HTTP 200, code=401 |
| `TestRequireAuth_InvalidBearerPrefix` | 无 Bearer 前缀 | HTTP 200, code=401 |
| `TestRequireAuth_InvalidJWT` | JWT 签名无效 | HTTP 200, code=401 |
| `TestRequireAuth_ValidJWT_RedisMiss` | JWT 有效但 Redis 无会话 | HTTP 200, code=401 |
| `TestRequireAuth_ValidJWT_RedisHit` | JWT 有效 + Redis 有会话 | HTTP 200, ctx 注入 userId/userName/loginUser |

### 6. internal/service — 25 用例 ✅

**测试文件**：`internal/service/login_service_test.go`、`internal/service/token_service_test.go`

最密集的测试模块，通过 mock Redis（miniredis）和 mock UserRepo 实现 100% 无外部依赖。

**登录流程测试**（login_service_test.go）：

| 测试用例 | 说明 |
|----------|------|
| `TestCaptchaValidation_MissingParams` | 验证码缺失 → 报错 |
| `TestCaptchaValidation_Expired` | 验证码过期 → 报错 |
| `TestCaptchaValidation_WrongCode` | 验证码不匹配 → 报错 |
| `TestCaptchaValidation_CaseInsensitiveMatch` | 大小写不敏感校验 |
| `TestLogin_UserNotFound` | 用户不存在 → 报错 |
| `TestLogin_UserDisabled` | 用户已停用(status='1') → 报错 |
| `TestLogin_WrongPassword` | 密码错误 → 报错 + 计数+1 |
| `TestLogin_WrongPassword_IncrementsRetryCount` | 密码错误计数器递增 |
| `TestLogin_PasswordRetryLimitExceeded` | ≥5 次 → "请N分钟后再试" |
| `TestLogin_UsernameTooShort` | 用户名<2 字符 → 报错 |
| `TestLogin_UsernameTooLong` | 用户名>20 字符 → 报错 |
| `TestLogin_PasswordTooShort` | 密码<5 字符 → 报错 |
| `TestLogin_PasswordTooLong` | 密码>20 字符 → 报错 |
| `TestLogin_NormalUser_Success` | 普通用户登录成功（role/permission 空） |
| `TestLogin_AdminUser_Success` | admin 登录 → roles=["admin"] perms=["*:*:*"] |

**Token 服务测试**（token_service_test.go）：

| 测试用例 | 说明 |
|----------|------|
| `TestCreateToken_StoresSessionInRedis` | Token 生成后 Redis 中有 LoginUser 数据 |
| `TestCreateToken_JWTIsParseable` | 生成的 JWT 能被解析回 LoginClaims |
| `TestGetLoginUser_ReturnsSession` | 从 Redis 正确取回 LoginUser |
| `TestGetLoginUser_ExpiredSession` | 过期会话返回错误 |
| `TestGetLoginUser_UnknownKey` | 不存在的 key 返回错误 |
| `TestRefreshToken_WhenTtlBelowThreshold` | TTL<20min → 刷新回 30min |
| `TestRefreshToken_WhenTtlAboveThreshold` | TTL>20min → 不刷新 |
| `TestRefreshToken_UnknownKey` | 不存在的 key 静默返回 |
| `TestParseToken_InvalidSignature` | 错误密钥解析 JWT → 报错 |
| `TestParseToken_EmptyString` | 空字符串解析 → 报错 |

### 7. internal/repository — 1 用例 ✅

**测试文件**：`internal/repository/user_repository_test.go`

集成测试，依赖真实 MariaDB + Redis 连接：

| 测试用例 | 说明 |
|----------|------|
| `TestList` | 分页查询：无筛选/模糊搜索/状态筛选，验证 total 和返回行数 |

## 测试策略说明

```mermaid
flowchart LR
    subgraph 单元测试
        A[pkg/response] --- B[internal/model]
        B --- C[internal/captcha]
    end
    subgraph Mock 测试
        D[handler<br>mock Service 接口] --- E[middleware<br>mock TokenService]
        E --- F[service<br>mock Redis + UserRepo]
    end
    subgraph 集成测试
        G[repository<br>真实 DB + Redis]
    end
```

| 层级 | 方式 | 依赖 |
|------|------|------|
| model / response / captcha | 纯单元测试 | 无外部依赖 |
| handler / middleware / service | Mock 测试 | httptest + miniredis + 自定义 mock |
| repository | 集成测试 | 需 Docker（MariaDB + Redis） |

## 运行方式

```bash
# 运行全部测试（跳过需要数据库的集成测试）
go test ./... -count=1 -short

# 运行全部测试（含集成测试，需先 docker-compose up -d）
go test ./... -count=1

# 运行单个包的测试
go test ./internal/service/ -v
```

## 待补充

以下模块已在新一阶段完成覆盖，详见 `测试报告-Day2.md`：

| 模块 | 状态 | 覆盖情况 |
|------|------|----------|
| `pkg/excel/` | ✅ 已覆盖 | 8 用例，见 Day 2 报告 |
| `pkg/utils/conv/` | ✅ 已覆盖 | 11 用例，见 Day 2 报告 |
| `internal/middleware/permission.go` | ✅ 已覆盖 | 8 用例，见 Day 2 报告 |
| `internal/service/user_service.go` | ✅ 已覆盖 | 25 用例，见 Day 2 报告 |
| `internal/service/dept_service.go` | ✅ 已覆盖 | 13 用例，见 Day 2 报告 |
| `internal/handler/user_handler.go` | ✅ 已覆盖 | 16 用例，见 Day 2 报告 |
| `internal/handler/dept_handler.go` | ✅ 已覆盖 | 13 用例，见 Day 2 报告 |

> **全部 Day 2 待补充模块均已完成。** `go test ./... -count=1 -short` 总计 200+ 用例，全部通过。
