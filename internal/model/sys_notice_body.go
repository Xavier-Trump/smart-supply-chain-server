package model

// CreateNoticeBody 公告表单，正文允许留空
type CreateNoticeBody struct {
	NoticeTitle   string  `json:"noticeTitle" binding:"required"`
	NoticeType    string  `json:"noticeType" binding:"required"` // 1通知 2公告
	NoticeContent *string `json:"noticeContent"`                 // 编辑时省略表示保留，空串表示清空
	Status        string  `json:"status"`                        // 0正常 1关闭
}

// UpdateNoticeBody 编辑公告请求体
type UpdateNoticeBody struct {
	NoticeID int64 `json:"noticeId" binding:"required,gt=0"`
	CreateNoticeBody
}
