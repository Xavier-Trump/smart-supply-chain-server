package model

// CreateDeptBody 新增部门请求体，对标原项目 SysDept.add()
type CreateDeptBody struct {
	ParentID int64  `json:"parentId"`                    // 父部门ID，顶级为0
	DeptName string `json:"deptName" binding:"required"` // 部门名称
	OrderNum int    `json:"orderNum"`                    // 显示顺序
	Leader   string `json:"leader"`                      // 负责人
	Phone    string `json:"phone"`                       // 联系电话
	Email    string `json:"email"`                       // 邮箱
	Status   string `json:"status"`                      // 状态 0正常 1停用
}

// UpdateDeptBody 编辑部门请求体，对标原项目 SysDept.edit()
type UpdateDeptBody struct {
	DeptID   int64  `json:"deptId" binding:"required"`   // 部门ID
	ParentID int64  `json:"parentId"`                    // 父部门ID
	DeptName string `json:"deptName" binding:"required"` // 部门名称
	OrderNum int    `json:"orderNum"`                    // 显示顺序
	Leader   string `json:"leader"`                      // 负责人
	Phone    string `json:"phone"`                       // 联系电话
	Email    string `json:"email"`                       // 邮箱
	Status   string `json:"status"`                      // 状态 0正常 1停用
}
