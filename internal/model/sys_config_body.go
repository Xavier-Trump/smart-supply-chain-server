package model

// CreateConfigBody 新增参数配置请求体
type CreateConfigBody struct {
	ConfigName  string  `json:"configName" binding:"required,max=100"`    // 参数名称
	ConfigKey   string  `json:"configKey" binding:"required,max=100"`     // 参数键名
	ConfigValue string  `json:"configValue" binding:"required,max=500"`   // 参数键值
	ConfigType  string  `json:"configType" binding:"omitempty,oneof=Y N"` // 系统内置 Y是 N否
	Remark      *string `json:"remark" binding:"omitempty,max=500"`       // 备注
}

// UpdateConfigBody 编辑参数配置请求体
type UpdateConfigBody struct {
	ConfigID int64 `json:"configId" binding:"required,gt=0"` // 参数主键
	CreateConfigBody
}
