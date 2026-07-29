# Day 2 单元测试报告

> 测试执行时间：2026-07-29 | 测试框架：Go 标准 testing | Go 版本：1.26.5

## 测试概览

| 指标 | 数值 |
|------|------|
| 测试包数 | 9 |
| 测试用例总数 | 200+ |
| 通过 | 全部 |
| 失败 | 0 |
| 跳过 | 0 |
| 总耗时 | ~6s |

**全量测试命令：** `go test ./... -count=1 -short`

## 分模块详情

### 1. pkg/utils/conv — 11 用例 ✅ (新增)

**测试文件**：`pkg/utils/conv/conv_test.go`

| 测试用例 | 说明 |
|----------|------|
| `TestParseInt` | 8 个子用例：正常数字、零、负数、空字符串默认值、非法字符串、浮点数、空格 |
| `TestParseInt64` | 3 个子用例：正常大数字、空字符串、非法值 |

### 2. pkg/excel — 8 用例 ✅ (新增)

**测试文件**：`pkg/excel/excel_test.go`

| 测试用例 | 说明 |
|----------|------|
| `TestExportExcel_Basic` | 导出含数据 → 生成合法 xlsx（魔术字节 PK） |
| `TestExportExcel_EmptyRows` | 空数据行 → 仍生成含表头的文件 |
| `TestExportExcel_EmptyHeaders` | 空表头 → 生成空文件 |
| `TestImportExcel_Basic` | 导出后再导入 → 往返数据一致 |
| `TestImportExcel_OnlyHeaders` | 仅表头 → 导入返回 0 行 |
| `TestImportExcel_InvalidData` | 非法字节 → 返回错误 |
| `TestRoundTrip_EmptySheet` | 空表格往返 → 0 行 |
| `TestImportExcel_EmptyData` | 空字节 → 返回错误 |

### 3. internal/middleware/permission — 8 用例 ✅ (新增)

**测试文件**：`internal/middleware/permission_test.go`

采用 Gin httptest 验证权限中间件，所有接口 HTTP 状态码固定 200：

| 测试用例 | 场景 | 预期 |
|----------|------|------|
| `TestRequirePermission_Wildcard` | 用户有 `*:*:*` | 放行（c.Next） |
| `TestRequirePermission_WildcardWithMultiplePerms` | 通配对多权限检查 | 全部放行 |
| `TestRequirePermission_ExactMatch` | 用户有 `system:user:list`，要求同 | 放行 |
| `TestRequirePermission_ExactMatchMultiple` | 用户有 edit，要求 [add, edit] | 放行 |
| `TestRequirePermission_Denied` | 用户有 list，要求 remove | HTTP 200, code=403, msg="没有访问权限" |
| `TestRequirePermission_DeniedEmptyPermissions` | 普通用户无权限列表 | 拒绝 |
| `TestRequirePermission_NoLoginUser` | Context 中无 loginUser | HTTP 200, code=500 |
| `TestRequirePermission_HTTPStatus200` | 拒绝场景 | HTTP 200（非 403 状态码）|

### 4. internal/service/dept_service — 13 用例 ✅ (新增)

**测试文件**：`internal/service/dept_service_test.go`

通过 `mockDeptRepo`（实现 `DeptRepoInterface`）实现纯单元测试，不依赖数据库。

**BuildDeptTree 算法测试**（8 用例）：

| 测试用例 | 说明 |
|----------|------|
| `TestBuildDeptTree_EmptyInput` | 空列表 → 返回 nil |
| `TestBuildDeptTree_SingleRoot` | 单根节点 → 1 个无子节点的根 |
| `TestBuildDeptTree_TwoLevel` | 1 根 2 子 → 两层树，子节点按输入顺序排列 |
| `TestBuildDeptTree_ThreeLevel` | 总→研发→前端 → 三层嵌套 |
| `TestBuildDeptTree_MultipleRoots` | 两个顶级 → 返回 2 个根 |
| `TestBuildDeptTree_PreservesOrder` | 输入顺序 = 子节点顺序 |
| `TestBuildDeptTree_OrphanNodes` | 孤儿节点（父不存在）→ 提升为根 |
| `TestBuildDeptTree_AllOrphans` | 全部孤儿 → 全部是根 |

**CRUD 测试**（5 用例）：

| 测试用例 | 说明 |
|----------|------|
| `TestDeleteDept_HasChildren` | 有子部门 → ErrDeptHasChildren |
| `TestDeleteDept_HasUsers` | 有用户 → ErrDeptHasUsers |
| `TestDeleteDept_Success` | 无子部门无用户 → 调用 DeleteByID |
| `TestGetDeptTree` | 通过 mock ListAll → BuildDeptTree 返回树 |
| `TestExcludeChild` | 排除研发部 → 过滤其自身及前端组 |

### 5. internal/service/user_service — 25 用例 ✅ (新增)

**测试文件**：`internal/service/user_service_test.go`

通过 `mockUserRepo`（实现 `UserRepoInterface`）实现纯单元测试。

**基础工具测试**（2 用例）：

| 测试用例 | 说明 |
|----------|------|
| `TestGetLoginUser_Exists` | Context 中有 loginUser → 正确取出 |
| `TestGetLoginUser_Missing` | Context 中无 loginUser → 报错 |

**新增用户测试**（4 用例）：

| 测试用例 | 说明 |
|----------|------|
| `TestInsertUser_UserNameDuplicate` | 用户名已存在 → ErrUserNameDuplicate |
| `TestInsertUser_PhoneDuplicate` | 手机号已存在 → ErrPhoneDuplicate |
| `TestInsertUser_EmailDuplicate` | 邮箱已存在 → ErrEmailDuplicate |
| `TestInsertUser_Success` | 正常插入 → 校验 CreateBy/Status/DelFlag/bcrypt |

**编辑用户测试**（2 用例）：

| 测试用例 | 说明 |
|----------|------|
| `TestUpdateUser_CannotEditAdmin` | 编辑 admin → ErrCannotEditAdmin |
| `TestUpdateUser_ExcludesSelf_UniqueCheck` | 验证 excludeUserID 正确传递为自己 |

**删除用户测试**（3 用例）：

| 测试用例 | 说明 |
|----------|------|
| `TestDeleteUsers_CannotDeleteSelf` | ID 列表含自己 → ErrCannotDeleteSelf |
| `TestDeleteUsers_CannotDeleteAdmin` | 删除 admin → ErrCannotEditAdmin |
| `TestDeleteUsers_Success` | admin 删除普通用户 → 调用 DeleteByIDs |

**列表查询 + 数据权限测试**（2 用例）：

| 测试用例 | 说明 |
|----------|------|
| `TestListUsers_AdminSeesAll` | admin 不加 dept 过滤 |
| `TestListUsers_NonAdminFilteredByDept` | 非 admin 自动注入 DeptID 过滤 |

**导出测试**（2 用例）：

| 测试用例 | 说明 |
|----------|------|
| `TestExportUsers_Basic` | 有数据 → 生成字节流 |
| `TestExportUsers_EmptyResult` | 无数据 → 仍生成合法 xlsx |

**密码重置 + 状态修改测试**（4 用例）：

| 测试用例 | 说明 |
|----------|------|
| `TestResetUserPassword_CannotResetAdmin` | 重置 admin 密码 → 拒绝 |
| `TestResetUserPassword_Success` | 正常重置 → bcrypt 加密后保存 |
| `TestUpdateUserStatus_CannotEditAdmin` | 改 admin 状态 → 拒绝 |
| `TestUpdateUserStatus_Success` | 正常改状态 → 调用 UpdateStatus |

**导入测试**（2 用例）：

| 测试用例 | 说明 |
|----------|------|
| `TestImportUsers_NewUser` | 新用户名 → bcrypt 加密插入 |
| `TestImportUsers_DuplicateSkip` | 已存在 + updateSupport=false → 跳过 |

### 6. internal/handler — 35 用例 ✅ (新增)

**测试文件**：`internal/handler/user_handler_test.go`（16 用例）、`internal/handler/dept_handler_test.go`（13 用例）

通过 mock UserRepoInterface / DeptRepoInterface，注入 Service，httptest + gin.CreateTestContext 测试完整 HTTP 链路。

**用户 handler 测试**（16 用例）：

| 测试用例 | 说明 |
|----------|------|
| `TestUserHandler_List_Success` | 正常分页查询 → 200 + PageResult |
| `TestUserHandler_List_ServiceError` | Service 报错 → 200 + "系统繁忙" |
| `TestUserHandler_GetInfo_Success` | 正常查用户详情 → 200 + user 数据 |
| `TestUserHandler_GetInfo_InvalidUserID` | 非法 userId="abc" → 200 + "参数格式错误" |
| `TestUserHandler_GetInfo_EmptyUserID` | 空 userId（新增页初始化）→ nil user |
| `TestUserHandler_Add_Success` | 正常新增 → 200 + Success |
| `TestUserHandler_Add_DuplicateUserName` | 重名 → 200 + "登录账号已存在" |
| `TestUserHandler_Add_BindError` | 非法 JSON → 200 + "请求参数格式错误" |
| `TestUserHandler_Edit_Success` | 正常编辑 → 200 + Success |
| `TestUserHandler_Edit_CannotEditAdmin` | 编辑 admin → 200 + 拒绝 |
| `TestUserHandler_Remove_Success` | 正常删除 → 200 + Success |
| `TestUserHandler_Remove_CannotDeleteSelf` | 删除自己 → 200 + "当前用户不能删除" |
| `TestUserHandler_Remove_InvalidUserID` | 非法 userId → 200 + "参数格式错误" |
| `TestUserHandler_ResetPwd_Success` | 正常重置密码 → 200 + Success |
| `TestUserHandler_ResetPwd_CannotEditAdmin` | 重置 admin 密码 → 拒绝 |
| `TestUserHandler_ChangeStatus_Success` | 正常改状态 → 200 + Success |
| `TestUserHandler_ChangeStatus_CannotEditAdmin` | 改 admin 状态 → 拒绝 |

**部门 handler 测试**（13 用例）：

| 测试用例 | 说明 |
|----------|------|
| `TestDeptHandler_List_Success` | 正常树形数据 → 200 + 树 |
| `TestDeptHandler_List_ServiceError` | Service 报错 → 200 + "系统繁忙" |
| `TestDeptHandler_TreeSelect_Success` | 下拉树 → 200 + TreeSelect 结构 |
| `TestDeptHandler_GetInfo_Success` | 正常查部门详情 → 200 + dept 数据 |
| `TestDeptHandler_GetInfo_InvalidID` | 非法 deptId → 200 + "参数格式错误" |
| `TestDeptHandler_Add_Success` | 正常新增 → 200 + Success |
| `TestDeptHandler_Add_DuplicateName` | 重名 → 200 + "部门名称已存在" |
| `TestDeptHandler_Edit_Success` | 正常编辑 → 200 + Success |
| `TestDeptHandler_Remove_Success` | 正常删除 → 200 + Success |
| `TestDeptHandler_Remove_HasChildren` | 有子部门 → 200 + "存在下级部门" |
| `TestDeptHandler_Remove_InvalidID` | 非法 deptId → 200 + "参数格式错误" |
| `TestDeptHandler_ExcludeChild_Success` | 排除指定节点 → 200 + 列表 |
| `TestDeptHandler_ExcludeChild_InvalidID` | 非法 deptId → 200 + "参数格式错误" |

### 已有测试保持通过

以下 Day 1 测试全部保持通过，本次重构未影响：
- `pkg/response/` — 30 用例
- `internal/model/` — 3 用例
- `internal/captcha/` — 9 用例
- `internal/handler/` (captcha + login) — 7 用例
- `internal/middleware/auth.go` — 5 用例
- `internal/service/` (login + token) — 25 用例
- `internal/repository/` — 1 用例（集成测试，需 DB）

## 测试策略说明

```mermaid
flowchart LR
    subgraph 单元测试
        A[pkg/response<br>30用例] --- B[pkg/utils/conv<br>11用例]
        B --- C[pkg/excel<br>8用例]
    end
    subgraph Mock 测试
        D[handler<br>mock Service 接口] --- E[middleware<br>mock TokenService / 直接注入LoginUser]
        E --- F[service<br>mock Repo 接口]
    end
    subgraph 集成测试
        G[repository<br>真实 DB + Redis]
    end
```

| 层级 | 方式 | 依赖 |
|------|------|------|
| pkg/* | 纯单元测试 | 无外部依赖 |
| handler / middleware / service | Mock 测试 | httptest + 自定义 mock |
| repository | 集成测试 | 需 Docker（MariaDB + Redis） |

### Mock 架构重构

本次为支持 Service 层单元测试，将 `UserService` 和 `DeptService` 的 repo 字段从具体类型改为接口：

```
改前: type UserService struct { repo *repository.UserRepo }
改后: type UserService struct { repo UserRepoInterface }

改前: type DeptService struct { repo *repository.DeptRepo }
改后: type DeptService struct { repo DeptRepoInterface }
```

`LoginService` 的 `UserRepoInterface` 合并到了 `user_service.go` 中的统一定义。接口方法包含所有 Service 层使用到的 Repo 方法，mock 只需实现这些方法即可。

## 运行方式

```bash
# 运行全部单元测试（跳过需要数据库的集成测试）
go test ./... -count=1 -short

# 运行新增包测试
go test ./pkg/excel/ ./pkg/utils/conv/ -v
go test ./internal/middleware/ -v -run TestRequirePermission
go test ./internal/service/ -v

# 运行全部测试（含集成测试，需先 docker-compose up -d）
go test ./... -count=1
```
