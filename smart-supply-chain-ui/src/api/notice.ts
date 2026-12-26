import { apiRequest } from '../utils/request'
import type { ApiResponse, PageResponse } from '../types/api'
import type { NoticeForm, SystemNotice } from '../types/notice'

export function listNotices(params: Record<string, unknown>) {
  return apiRequest<PageResponse<SystemNotice>>({ method: 'get', url: '/system/notice/list', params })
}

export function getNotice(noticeId: number) {
  return apiRequest<ApiResponse<SystemNotice>>({ method: 'get', url: `/system/notice/${noticeId}` })
}

export function createNotice(data: NoticeForm) {
  return apiRequest<ApiResponse<null>>({ method: 'post', url: '/system/notice', data })
}

export function updateNotice(data: NoticeForm) {
  return apiRequest<ApiResponse<null>>({ method: 'put', url: '/system/notice', data })
}

export function deleteNotice(noticeIds: string) {
  return apiRequest<ApiResponse<null>>({ method: 'delete', url: `/system/notice/${noticeIds}` })
}
