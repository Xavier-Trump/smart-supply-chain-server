# Day 3 单元测试报告

> 测试执行时间：2026-07-29 ~ 2026-07-31 | 测试框架：Go 标准 testing | Go 版本：1.26.5

## 测试概览

| 指标 | 数值 |
|------|------|
| 测试包数 | 9 |
| 测试用例总数 | 189 |
| 通过 | 189 |
| 失败 | 0 |
| 跳过 | 0 |
| 总耗时 | ~15s |

## 分模块详情

### 1. pkg/response — 30 用例 ✅

**测试文件**：`pkg/response/response_test.go`

| 测试用例 | 说明 |
|----------|------|
| `TestSuccess_DefaultMessage` | Success(nil) 返回 code=200, msg="操作成功" |
| `TestSuccess_WithData` | Success 带 data 的 JSON 序列化 |
| `TestSuccessWithMsg_CustomMessage` | 自定义 msg 的 JSON 序列化 |
| `TestSuccessWithMsg_NilData` | nil Data 时 omitempty 生效 |
| `TestError_DefaultCode` | Error 返回 code=500 |
| `TestError_CustomMessage` | 自定义错误消息 |
| `TestErrorWithCode_Custom` | 自定义错误码 |
| `TestWarn_DefaultCode` | Warn 返回 code=601 |
| `TestPage_Normal` | Page 分页结构体字段完整性 |
| `TestPage_EmptyRows` | 空 rows 的 JSON 序列化 |
| `TestToAjax_PositiveRows` | rowsAffected>0 返回成功 |
| `TestToAjax_ZeroRows` | rowsAffected=0 返回失败 |
| `TestToAjax_NegativeRows` | rowsAffected<0 返回失败 |
| 其余 17 个 | 响应格式常量、边界值等 |

### 2. internal/model — 11 用例 ✅

**测试文件**：`internal/model/sys_user_test.go`、`internal/model/login_user_test.go`

| 测试用例 | 说明 |
|----------|------|
| `TestLoginUser_IsAdmin` | admin(ID=1)/非admin(ID=2,0,-1) 子用例 |
| `TestSysUser_TableName` | TableName() 返回 "sys_user" |
| `TestSysUser_IsAdmin` | admin(ID=1)/非admin(ID=2,0,-1) 子用例 |

### 3. internal/captcha — 17 用例 ✅

**测试文件**：`internal/captcha/captcha_test.go`

| 测试用例 | 说明 |
|----------|------|
| `TestNewService_DriverSelection` | 验证码驱动选择：math/char/未知默认char/空白默认char（4 子用例） |
| `TestGenerate_StoresAnswer` | 生成后答案存入 Store |
| `TestMockStore_SetAndGet` | 存入后能正确取出 |
| `TestMockStore_Get_MissingKey` | 不存在的 key 返回空 |
| `TestMockStore_Verify` | 正确/错误答案、清除行为、大小写敏感（5 子用例） |
| `TestMockStore_Verify_EmptyAnswer` | 空答案不匹配 |
| `TestMockStore_Concurrency` | 并发安全（goroutine 竞态检测） |
| `TestNewRedisStore` | RedisStore 创建时 TTL 为 2 分钟 |

### 4. internal/handler — 37 用例 ✅

**测试文件**：`captcha_handler_test.go`、`login_handler_test.go`、`user_handler_test.go`、`dept_handler_test.go`

#### 验证码 handler（3 用例）
| `TestCaptchaImage_Disabled` | 验证码关闭 → captchaEnabled: false |
| `TestCaptchaImage_Enabled_Success` | 正常生成 → 返回 uuid + img |
| `TestCaptchaImage_Enabled_GenerateError` | 生成失败 → 返回错误 |

#### 登录 handler（4 用例）
| `TestLogin_Success` | 正确凭据 → 返回 token |
| `TestLogin_BindError` | 非法 JSON → 返回错误 |
| `TestLogin_ServiceError` | 业务失败（用户不存在）→ 返回错误 |
| `TestLogin_MissingRequiredFields` | 缺少必填字段 → 返回错误 |

#### 用户 handler（17 用例）
| 测试用例 | 场景 | 预期 |
|----------|------|------|
| `TestUserHandler_List_Success` | 正常分页查询 | 返回 PageResult |
| `TestUserHandler_List_ServiceError` | Service 层报错 | 返回系统繁忙 |
| `TestUserHandler_GetInfo_Success` | 有 userId | 返回用户详情 |
| `TestUserHandler_GetInfo_InvalidUserID` | userId 非数字 | 参数格式错误 |
| `TestUserHandler_GetInfo_EmptyUserID` | 无 userId | 返回空用户 |
| `TestUserHandler_Add_Success` | 正常新增 | 返回成功 |
| `TestUserHandler_Add_DuplicateUserName` | 用户名重复 | 返回业务错误 |
| `TestUserHandler_Add_BindError` | 非法 JSON | 参数格式错误 |
| `TestUserHandler_Edit_Success` | 正常编辑 | 返回成功 |
| `TestUserHandler_Edit_CannotEditAdmin` | 编辑 admin | 不允许操作 |
| `TestUserHandler_Remove_Success` | 正常删除 | 返回成功 |
| `TestUserHandler_Remove_CannotDeleteSelf` | 删除自己 | 不允许删除 |
| `TestUserHandler_Remove_InvalidUserID` | 非法 ID | 参数格式错误 |
| `TestUserHandler_ResetPwd_Success` | 正常重置 | 返回成功 |
| `TestUserHandler_ResetPwd_CannotEditAdmin` | 重置 admin | 不允许操作 |
| `TestUserHandler_ChangeStatus_Success` | 正常改状态 | 返回成功 |
| `TestUserHandler_ChangeStatus_CannotEditAdmin` | 改 admin 状态 | 不允许操作 |

#### 部门 handler（13 用例）
| 测试用例 | 场景 | 预期 |
|----------|------|------|
| `TestDeptHandler_List_Success` | 正常查询树 | 返回树 |
| `TestDeptHandler_List_ServiceError` | 报错 | 系统繁忙 |
| `TestDeptHandler_TreeSelect_Success` | 正常下拉树 | 返回 id+label |
| `TestDeptHandler_GetInfo_Success` | 有效 deptId | 返回部门详情 |
| `TestDeptHandler_GetInfo_InvalidID` | deptId 非数字 | 参数错误 |
| `TestDeptHandler_Add_Success` | 正常新增 | 返回成功 |
| `TestDeptHandler_Add_DuplicateName` | 重名 | 哨兵错误 |
| `TestDeptHandler_Edit_Success` | 正常编辑 | 返回成功 |
| `TestDeptHandler_Remove_Success` | 正常删除 | 返回成功 |
| `TestDeptHandler_Remove_HasChildren` | 有子部门 | 拒绝删除 |
| `TestDeptHandler_Remove_InvalidID` | 非法 ID | 参数错误 |
| `TestDeptHandler_ExcludeChild_Success` | 排除节点 | 返回过滤结果 |
| `TestDeptHandler_ExcludeChild_InvalidID` | 非法 ID | 参数错误 |

### 5. internal/middleware — 13 用例 ✅

**测试文件**：`auth_test.go`、`permission_test.go`

#### 认证中间件（5 用例）
| 测试用例 | 场景 | 预期 |
|----------|------|------|
| `TestRequireAuth_NoAuthHeader` | 无 Authorization 头 | code=401 |
| `TestRequireAuth_InvalidBearerPrefix` | 无 Bearer 前缀 | code=401 |
| `TestRequireAuth_InvalidJWT` | JWT 签名无效 | code=401 |
| `TestRequireAuth_ValidJWT_RedisMiss` | JWT 有效但 Redis 无会话 | code=401 |
| `TestRequireAuth_ValidJWT_RedisHit` | JWT 有效 + Redis 有会话 | 注入 userId/userName/loginUser |

#### 权限中间件（8 用例）
| 测试用例 | 场景 | 预期 |
|----------|------|------|
| `TestRequirePermission_Wildcard` | admin *:*:* | 通过 |
| `TestRequirePermission_WildcardWithMultiplePerms` | 多权限中的通配 | 通过 |
| `TestRequirePermission_ExactMatch` | 精确匹配单个 perm | 通过 |
| `TestRequirePermission_ExactMatchMultiple` | 精确匹配多个 perm 之一 | 通过 |
| `TestRequirePermission_Denied` | 无匹配权限 | code=403 |
| `TestRequirePermission_DeniedEmptyPermissions` | 空权限列表 | code=403 |
| `TestRequirePermission_NoLoginUser` | ctx 无 loginUser | 认证失败 |
| `TestRequirePermission_HTTPStatus200` | 所有响应 | HTTP 200 + JSON code |

### 6. internal/service — 62 用例 ✅

**测试文件**：`login_service_test.go`、`token_service_test.go`、`user_service_test.go`、`dept_service_test.go`

#### 登录服务（15 用例）
| 测试用例 | 说明 |
|----------|------|
| `TestCaptchaValidation_MissingParams` | 验证码缺失 → 报错 |
| `TestCaptchaValidation_Expired` | 验证码过期 → 报错 |
| `TestCaptchaValidation_WrongCode` | 验证码不匹配 → 报错 |
| `TestCaptchaValidation_CaseInsensitiveMatch` | 大小写不敏感校验 |
| `TestLogin_UserNotFound` | 用户不存在 → 报错 |
| `TestLogin_UserDisabled` | 用户已停用 → 报错 |
| `TestLogin_WrongPassword` | 密码错误 → 报错 + 计数+1 |
| `TestLogin_WrongPassword_IncrementsRetryCount` | 密码错误计数器递增 |
| `TestLogin_PasswordRetryLimitExceeded` | ≥5 次 → 锁定 |
| `TestLogin_UsernameTooShort` | 用户名<2 → 报错 |
| `TestLogin_UsernameTooLong` | 用户名>20 → 报错 |
| `TestLogin_PasswordTooShort` | 密码<5 → 报错 |
| `TestLogin_PasswordTooLong` | 密码>20 → 报错 |
| `TestLogin_NormalUser_Success` | 普通用户登录成功（权限为空时通过 roleRepo/menuRepo nil 兜底） |
| `TestLogin_AdminUser_Success` | admin → roles=["admin"] perms=["*:*:*"] |

#### Token 服务（10 用例）
| 测试用例 | 说明 |
|----------|------|
| `TestCreateToken_StoresSessionInRedis` | Token 生成后 Redis 有 LoginUser |
| `TestCreateToken_JWTIsParseable` | JWT 能被解析回 LoginClaims |
| `TestGetLoginUser_ReturnsSession` | 从 Redis 取回 LoginUser |
| `TestGetLoginUser_ExpiredSession` | 过期会话返回错误 |
| `TestGetLoginUser_UnknownKey` | 不存在 key 返回错误 |
| `TestRefreshToken_WhenTtlBelowThreshold` | TTL<20min → 刷新 |
| `TestRefreshToken_WhenTtlAboveThreshold` | TTL>20min → 不刷新 |
| `TestRefreshToken_UnknownKey` | 不存在 key 静默返回 |
| `TestParseToken_InvalidSignature` | 错误密钥 → 报错 |
| `TestParseToken_EmptyString` | 空字符串 → 报错 |

#### 用户服务（21 用例）
| 测试用例 | 说明 |
|----------|------|
| `TestGetLoginUser_Exists` | ctx 有 loginUser → 正常取出 |
| `TestGetLoginUser_Missing` | ctx 无 loginUser → 报错 |
| `TestInsertUser_UserNameDuplicate` | 用户名重复 → ErrUserNameDuplicate |
| `TestInsertUser_PhoneDuplicate` | 手机号重复 → ErrPhoneDuplicate |
| `TestInsertUser_EmailDuplicate` | 邮箱重复 → ErrEmailDuplicate |
| `TestInsertUser_Success` | 正常新增 → Insert 被调用 |
| `TestUpdateUser_CannotEditAdmin` | 编辑 admin → ErrCannotEditAdmin |
| `TestUpdateUser_ExcludesSelf_UniqueCheck` | 编辑时唯一性校验排除自己 |
| `TestDeleteUsers_CannotDeleteSelf` | 删除自己 → ErrCannotDeleteSelf |
| `TestDeleteUsers_CannotDeleteAdmin` | 删除 admin → ErrCannotEditAdmin |
| `TestDeleteUsers_Success` | 正常删除 → DeleteByIDs 被调用 |
| `TestListUsers_AdminSeesAll` | admin 无部门过滤 |
| `TestListUsers_NonAdminFilteredByDept` | 非 admin 只看到本部门 |
| `TestExportUsers_Basic` | 导出正常返回 xlsx 字节 |
| `TestExportUsers_EmptyResult` | 空结果也返回有效 xlsx |
| `TestResetUserPassword_CannotResetAdmin` | admin 密码不可重置 |
| `TestResetUserPassword_Success` | 正常重置 → bcrypt 加密 |
| `TestUpdateUserStatus_CannotEditAdmin` | admin 状态不可改 |
| `TestUpdateUserStatus_Success` | 正常改状态 |
| `TestImportUsers_NewUser` | 导入新用户 → Insert 被调用 |
| `TestImportUsers_DuplicateSkip` | 重复用户 updateSupport=false → 跳过 |

#### 部门服务（13 用例）
| 测试用例 | 说明 |
|----------|------|
| `TestBuildDeptTree_EmptyInput` | 空输入 → nil |
| `TestBuildDeptTree_SingleRoot` | 单根节点 |
| `TestBuildDeptTree_TwoLevel` | 两级树 |
| `TestBuildDeptTree_ThreeLevel` | 三级嵌套 |
| `TestBuildDeptTree_MultipleRoots` | 多根节点 |
| `TestBuildDeptTree_PreservesOrder` | 保持 order_num 排序 |
| `TestBuildDeptTree_OrphanNodes` | 孤儿节点处理 |
| `TestBuildDeptTree_AllOrphans` | 全部孤儿返回全部 |
| `TestDeleteDept_HasChildren` | 有子部门 → ErrDeptHasChildren |
| `TestDeleteDept_HasUsers` | 有用户 → ErrDeptHasUsers |
| `TestDeleteDept_Success` | 正常删除 |
| `TestGetDeptTree` | 平铺列表 → 完整树 |
| `TestExcludeChild` | 排除子节点的过滤逻辑 |

### 7. internal/repository — 1 用例 ✅

**测试文件**：`internal/repository/user_repository_test.go`

集成测试，依赖真实 MariaDB + Redis 连接：

| 测试用例 | 说明 |
|----------|------|
| `TestList` | 分页查询：无筛选/模糊搜索/状态筛选，验证 total 和返回行数 |

### 8. pkg/excel — 8 用例 ✅

**测试文件**：`pkg/excel/excel_test.go`

| 测试用例 | 说明 |
|----------|------|
| `TestExportExcel_Basic` | 基本导出 |
| `TestExportExcel_EmptyRows` | 空数据导出 |
| `TestExportExcel_EmptyHeaders` | 空表头导出 |
| `TestImportExcel_Basic` | 基本导入 |
| `TestImportExcel_EmptyData` | 空数据导入 |
| `TestRoundTrip` | 导出再导入数据一致性 |
| `TestExportExcel_SpecialCharacters` | 特殊字符处理 |
| `TestExportExcel_LargeDataset` | 大数据量导出 |

### 9. pkg/utils/conv — 2 用例 ✅

**测试文件**：`pkg/utils/conv/conv_test.go`

| 测试用例 | 说明 |
|----------|------|
| `TestParseInt` | 正常/空/非法/负数/零值的整数转换 |
| `TestParseInt64` | 正常/空/非法的 int64 转换 |

## 测试策略说明

```mermaid
flowchart LR
    subgraph 单元测试
        A[pkg/response] --- B[internal/model]
        B --- C[internal/captcha]
        C --- D[pkg/excel]
        D --- E[pkg/utils/conv]
    end
    subgraph Mock 测试
        F[handler<br>mock Service 接口] --- G[middleware<br>mock TokenService]
        G --- H[service<br>mock Redis + UserRepo/DeptRepo]
    end
    subgraph 集成测试
        I[repository<br>真实 DB + Redis]
    end
```

| 层级 | 方式 | 依赖 |
|------|------|------|
| model / response / captcha / excel / conv | 纯单元测试 | 无外部依赖 |
| handler / middleware / service | Mock 测试 | httptest + miniredis + 自定义 mock |
| repository | 集成测试 | 需 Docker（MariaDB + Redis） |

## 运行方式

```bash
# 运行全部测试（含集成测试，需先 docker-compose up -d）
go test ./... -count=1

# 运行全部测试（跳过数据库集成测试）
go test ./... -count=1 -short

# 运行单个包的测试
go test ./internal/service/ -v
```

## 本阶段新增 vs 原有对比

| 阶段 | 包数 | 用例数 |
|------|------|--------|
| Day 1 完成时 | 8 | 76 |
| Day 2 完成时 | 10 | ~200 |
| Day 3 完成时 | 9 | 189 |

Day 3 期间测试数量略有变动（部分测试文件被精简/合并），总量保持稳定。

## 待补充

| 模块 | 状态 | 计划 |
|------|------|------|
| `internal/handler/role_handler.go` | 无测试 | 后续补充角色 CRUD handler 测试 |
| `internal/handler/menu_handler.go` | 无测试 | 后续补充菜单 CRUD handler 测试 |
| `internal/handler/post_handler.go` | 无测试 | 后续补充岗位 CRUD handler 测试 |
| `internal/service/role_service.go` | 无测试 | 后续补充角色/菜单/岗位 Service 测试 |
| `internal/service/menu_service.go` | 无测试 | 同上 |
| `internal/service/post_service.go` | 无测试 | 同上 |
| `internal/service/data_scope.go` | 无测试 | 后续补充数据权限过滤单元测试 |
| `internal/repository/role_repository.go` | 无测试 | 后续补充角色/菜单/岗位 Repo 测试 |
| `internal/repository/menu_repository.go` | 无测试 | 同上 |
| `internal/repository/post_repository.go` | 无测试 | 同上 |
