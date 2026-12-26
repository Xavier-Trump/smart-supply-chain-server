import { apiRequest } from '../utils/request'
import type { ApiResponse, PageResponse } from '../types/api'
import type { ConfigForm, SystemConfig } from '../types/config'

export function listConfigs(params: Record<string, unknown>) {
  return apiRequest<PageResponse<SystemConfig>>({ method: 'get', url: '/system/config/list', params })
}

export function getConfig(configId: number) {
  return apiRequest<ApiResponse<SystemConfig>>({ method: 'get', url: `/system/config/${configId}` })
}

export function createConfig(data: ConfigForm) {
  return apiRequest<ApiResponse<null>>({ method: 'post', url: '/system/config', data })
}

export function updateConfig(data: ConfigForm) {
  return apiRequest<ApiResponse<null>>({ method: 'put', url: '/system/config', data })
}

export function deleteConfig(configIds: string) {
  return apiRequest<ApiResponse<null>>({ method: 'delete', url: `/system/config/${configIds}` })
}

export function refreshConfigCache() {
  return apiRequest<ApiResponse<null>>({ method: 'delete', url: '/system/config/refreshCache' })
}

export function exportConfigs(params: Record<string, unknown>) {
  return apiRequest<Blob>({ method: 'post', url: '/system/config/export', params, responseType: 'blob' })
}
