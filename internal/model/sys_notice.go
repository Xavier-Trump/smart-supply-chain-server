package model

import "time"

// SysNotice 通知公告，正文按纯文本读写，兼容原项目的长二进制字段
type SysNotice struct {
	NoticeID      int64      `gorm:"column:notice_id;primaryKey;autoIncrement" json:"noticeId"`
	NoticeTitle   string     `gorm:"column:notice_title;type:varchar(50);not null" json:"noticeTitle"`
	NoticeType    string     `gorm:"column:notice_type;type:char(1);not null" json:"noticeType"`
	NoticeContent string     `gorm:"column:notice_content;type:longblob" json:"noticeContent"`
	Status        string     `gorm:"column:status;type:char(1);default:'0'" json:"status"`
	CreateBy      string     `gorm:"column:create_by;type:varchar(64);default:''" json:"createBy"`
	CreateTime    *time.Time `gorm:"column:create_time;autoCreateTime" json:"createTime"`
	UpdateBy      string     `gorm:"column:update_by;type:varchar(64);default:''" json:"updateBy"`
	UpdateTime    *time.Time `gorm:"column:update_time;autoUpdateTime" json:"updateTime"`
	Remark        *string    `gorm:"column:remark;type:varchar(255)" json:"remark"`
}

// TableName 指定表名
func (SysNotice) TableName() string {
	return "sys_notice"
}
