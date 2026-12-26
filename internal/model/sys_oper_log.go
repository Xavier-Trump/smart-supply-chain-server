package model

import "time"

// SysOperLog 对标原项目 sys_oper_log 表，记录后台操作结果
type SysOperLog struct {
	OperID        int64     `gorm:"column:oper_id;primaryKey;autoIncrement" json:"operId"`
	Title         string    `gorm:"column:title;type:varchar(50)" json:"title"`
	BusinessType  int       `gorm:"column:business_type;index:idx_sys_oper_log_bt" json:"businessType"` // 对应 sys_oper_type 字典
	Method        string    `gorm:"column:method;type:varchar(200)" json:"method"`
	RequestMethod string    `gorm:"column:request_method;type:varchar(10)" json:"requestMethod"`
	OperatorType  int       `gorm:"column:operator_type" json:"operatorType"`
	OperName      string    `gorm:"column:oper_name;type:varchar(50)" json:"operName"`
	DeptName      string    `gorm:"column:dept_name;type:varchar(50)" json:"deptName"`
	OperURL       string    `gorm:"column:oper_url;type:varchar(255)" json:"operUrl"`
	OperIP        string    `gorm:"column:oper_ip;type:varchar(128)" json:"operIp"`
	OperLocation  string    `gorm:"column:oper_location;type:varchar(255)" json:"operLocation"`
	OperParam     string    `gorm:"column:oper_param;type:varchar(2000)" json:"operParam"`
	JSONResult    string    `gorm:"column:json_result;type:varchar(2000)" json:"jsonResult"`
	Status        int       `gorm:"column:status;index:idx_sys_oper_log_s" json:"status"` // 0成功 1失败
	ErrorMsg      string    `gorm:"column:error_msg;type:varchar(2000)" json:"errorMsg"`
	OperTime      time.Time `gorm:"column:oper_time;autoCreateTime;index:idx_sys_oper_log_ot" json:"operTime"`
	CostTime      int64     `gorm:"column:cost_time" json:"costTime"` // 耗时，单位毫秒
}

// TableName 指定表名
func (SysOperLog) TableName() string {
	return "sys_oper_log"
}
