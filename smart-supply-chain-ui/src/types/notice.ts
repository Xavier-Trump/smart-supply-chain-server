/** 通知公告表单 */
export interface NoticeForm {
  noticeId?: number
  noticeTitle: string
  noticeType: string
  noticeContent: string
  status: string
}

/** 通知公告列表行 */
export interface SystemNotice extends NoticeForm {
  noticeId: number
  createBy: string
  createTime?: string | null
}
