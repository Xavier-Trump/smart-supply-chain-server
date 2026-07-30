package model

import "time"

// SysPost 对标原项目 sys_post 表，存储岗位信息
type SysPost struct {
	PostID     int64      `gorm:"column:post_id;primaryKey;autoIncrement" json:"postId"`
	PostCode   string     `gorm:"column:post_code;type:varchar(64);not null" json:"postCode"`
	PostName   string     `gorm:"column:post_name;type:varchar(50);not null" json:"postName"`
	PostSort   int        `gorm:"column:post_sort;not null" json:"postSort"`
	Status     string     `gorm:"column:status;type:char(1);not null;default:'0'" json:"status"`
	CreateBy   string     `gorm:"column:create_by;type:varchar(64);default:''" json:"createBy"`
	CreateTime *time.Time `gorm:"column:create_time;autoCreateTime" json:"createTime"`
	UpdateBy   string     `gorm:"column:update_by;type:varchar(64);default:''" json:"updateBy"`
	UpdateTime *time.Time `gorm:"column:update_time;autoUpdateTime" json:"updateTime"`
	Remark     *string    `gorm:"column:remark;type:varchar(500)" json:"remark"`

	// 以下字段不在数据库中
	Flag bool `gorm:"-" json:"flag"` // 用户是否拥有此岗位
}

// TableName 指定表名
func (SysPost) TableName() string {
	return "sys_post"
}
