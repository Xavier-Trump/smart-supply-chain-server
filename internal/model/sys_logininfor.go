package model

import "time"

// SysLogininfor 对标原项目 sys_logininfor 表，记录用户登录结果
type SysLogininfor struct {
	InfoID        int64     `gorm:"column:info_id;primaryKey;autoIncrement" json:"infoId"`
	UserName      string    `gorm:"column:user_name;type:varchar(50)" json:"userName"`
	IPAddr        string    `gorm:"column:ipaddr;type:varchar(128)" json:"ipaddr"`
	LoginLocation string    `gorm:"column:login_location;type:varchar(255)" json:"loginLocation"`
	Browser       string    `gorm:"column:browser;type:varchar(50)" json:"browser"`
	OS            string    `gorm:"column:os;type:varchar(50)" json:"os"`
	Status        string    `gorm:"column:status;type:char(1);index:idx_sys_logininfor_s" json:"status"` // 0成功 1失败
	Msg           string    `gorm:"column:msg;type:varchar(255)" json:"msg"`
	LoginTime     time.Time `gorm:"column:login_time;autoCreateTime;index:idx_sys_logininfor_lt" json:"loginTime"`
}

// TableName 指定表名
func (SysLogininfor) TableName() string {
	return "sys_logininfor"
}
