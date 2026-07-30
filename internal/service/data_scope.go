package service

import (
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
)

const (
	DataScopeAll          = "1" // 全部数据权限
	DataScopeCustom       = "2" // 自定义数据权限
	DataScopeDept         = "3" // 本部门数据权限
	DataScopeDeptAndChild = "4" // 本部门及以下数据权限
	DataScopeSelf         = "5" // 仅本人数据权限
)

// DataScopeFilter 数据权限过滤条件，对标原项目 DataScopeAspect.dataScopeFilter
// 由各 Service 层在调用 Repo 前构造，代替原项目 AOP + MyBatis ${params.dataScope} SQL 注入
type DataScopeFilter struct {
	userID        int64   // 当前用户ID
	deptID        *int64  // 当前用户部门ID
	deptTable     string  // 部门表在 SQL 中的别名（如 "u" 或 "d"）
	userTable     string  // 用户表的别名
	customDeptIDs []int64 // DATA_SCOPE_CUSTOM 时，从 sys_role_dept 查出的部门ID
}

// BuildDataScopeFilter 根据当前用户的角色 data_scope 构建过滤条件
// 对标原项目 DataScopeAspect.dataScopeFilter
// 返回 nil 表示 admin 或有全部数据权限，不附加任何过滤
func BuildDataScopeFilter(loginUser *model.LoginUser, deptTable string, userTable string) *DataScopeFilter {
	if loginUser.IsAdmin() {
		return nil
	}

	f := &DataScopeFilter{
		userID:    loginUser.UserID,
		deptID:    loginUser.DeptID,
		deptTable: deptTable,
		userTable: userTable,
	}

	if len(loginUser.RoleInfos) == 0 {
		return f
	}

	for _, ri := range loginUser.RoleInfos {
		switch ri.DataScope {
		case DataScopeAll:
			return nil // 全部权限，不做过滤
		case DataScopeCustom:
			f.customDeptIDs = append(f.customDeptIDs, ri.RoleID) // 暂存角色ID，需要查 sys_role_dept
		case DataScopeDeptAndChild:
			if f.deptID != nil {
				f.deptID = loginUser.DeptID
			}
		case DataScopeDept:
			if f.deptID != nil {
				f.deptID = loginUser.DeptID
			}
		case DataScopeSelf:
			// 仅查自己
		}
	}

	return f
}

// IsAdminFilter 快速判断是否有管理员权限
func (f *DataScopeFilter) IsAdminFilter() bool {
	return f == nil
}

// GetDeptID 获取部门过滤ID（nil 表示不按部门过滤）
func (f *DataScopeFilter) GetDeptID() *int64 {
	if f == nil {
		return nil
	}
	return f.deptID
}

// GetUserID 获取用户过滤ID（0 表示不按用户过滤）
func (f *DataScopeFilter) GetUserID() int64 {
	if f == nil {
		return 0
	}
	return f.userID
}

// HasCustomDepts 是否有自定义部门权限
func (f *DataScopeFilter) HasCustomDepts() bool {
	return f != nil && len(f.customDeptIDs) > 0
}
