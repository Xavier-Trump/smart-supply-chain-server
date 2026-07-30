package model

// SysUserPost 对标原项目 sys_user_post 表，用户-岗位关联
type SysUserPost struct {
	UserID int64 `gorm:"column:user_id;primaryKey" json:"userId"`
	PostID int64 `gorm:"column:post_id;primaryKey" json:"postId"`
}

// TableName 指定表名
func (SysUserPost) TableName() string {
	return "sys_user_post"
}
