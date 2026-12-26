package model

// CreateDictTypeBody 新增字典类型请求体，对标原项目 SysDictTypeController.add()
type CreateDictTypeBody struct {
	DictName string  `json:"dictName" binding:"required"` // 字典名称
	DictType string  `json:"dictType" binding:"required"` // 字典类型
	Status   string  `json:"status"`                      // 状态 0正常 1停用
	Remark   *string `json:"remark"`                      // 备注
}

// UpdateDictTypeBody 编辑字典类型请求体，对标原项目 SysDictTypeController.edit()
type UpdateDictTypeBody struct {
	DictID   int64   `json:"dictId" binding:"required"`   // 字典主键
	DictName string  `json:"dictName" binding:"required"` // 字典名称
	DictType string  `json:"dictType" binding:"required"` // 字典类型
	Status   string  `json:"status"`                      // 状态
	Remark   *string `json:"remark"`                      // 备注
}
