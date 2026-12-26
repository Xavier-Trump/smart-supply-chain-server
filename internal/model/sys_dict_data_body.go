package model

// CreateDictDataBody 新增字典数据请求体，对标原项目 SysDictDataController.add()
type CreateDictDataBody struct {
	DictSort  int     `json:"dictSort"`                     // 字典排序
	DictLabel string  `json:"dictLabel" binding:"required"` // 字典标签
	DictValue string  `json:"dictValue" binding:"required"` // 字典键值
	DictType  string  `json:"dictType" binding:"required"`  // 字典类型
	CssClass  *string `json:"cssClass"`                     // 样式属性
	ListClass *string `json:"listClass"`                    // 表格回显样式
	IsDefault string  `json:"isDefault"`                    // 是否默认 Y是 N否
	Status    string  `json:"status"`                       // 状态 0正常 1停用
	Remark    *string `json:"remark"`                       // 备注
}

// UpdateDictDataBody 编辑字典数据请求体，对标原项目 SysDictDataController.edit()
type UpdateDictDataBody struct {
	DictCode  int64   `json:"dictCode" binding:"required"`  // 字典编码
	DictSort  int     `json:"dictSort"`                     // 字典排序
	DictLabel string  `json:"dictLabel" binding:"required"` // 字典标签
	DictValue string  `json:"dictValue" binding:"required"` // 字典键值
	DictType  string  `json:"dictType" binding:"required"`  // 字典类型
	CssClass  *string `json:"cssClass"`                     // 样式属性
	ListClass *string `json:"listClass"`                    // 表格回显样式
	IsDefault string  `json:"isDefault"`                    // 是否默认 Y是 N否
	Status    string  `json:"status"`                       // 状态
	Remark    *string `json:"remark"`                       // 备注
}
