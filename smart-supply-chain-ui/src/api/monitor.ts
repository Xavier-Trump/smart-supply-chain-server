import type { ApiResponse, PageResponse } from '../types/api'
import type { LoginLog, OnlineUser, OperationLog, ServerInfo } from '../types/monitor'
import { apiRequest } from '../utils/request'

/** 登录日志和操作日志使用相同的分页、删除和导出接口约定 */
function logApi<T>(path: string) {
  return {
    list(params: Record<string, unknown>) {
      return apiRequest<PageResponse<T>>({ method: 'get', url: `${path}/list`, params })
    },
    remove(ids: number[]) {
      return apiRequest<ApiResponse<null>>({ method: 'delete', url: `${path}/${ids.join(',')}` })
    },
    clean() {
      return apiRequest<ApiResponse<null>>({ method: 'delete', url: `${path}/clean` })
    },
    export(params: Record<string, unknown>) {
      return apiRequest<Blob>({ method: 'post', url: `${path}/export`, params, responseType: 'blob' })
    },
  }
}

export type LogApi<T> = ReturnType<typeof logApi<T>>
export const loginLogs = logApi<LoginLog>('/monitor/logininfor')
export const operationLogs = logApi<OperationLog>('/monitor/operlog')

export function unlockLogin(userName: string) {
  return apiRequest<ApiResponse<null>>({ method: 'get', url: `/monitor/logininfor/unlock/${encodeURIComponent(userName)}` })
}

export function listOnlineUsers(params: Record<string, unknown>) {
  return apiRequest<PageResponse<OnlineUser>>({ method: 'get', url: '/monitor/online/list', params })
}

export function forceLogout(tokenId: string) {
  return apiRequest<ApiResponse<null>>({ method: 'delete', url: `/monitor/online/${encodeURIComponent(tokenId)}` })
}

/** 获取当前服务器 CPU、内存、磁盘与 Go 运行时快照 */
export function getServerInfo() {
  return apiRequest<ApiResponse<ServerInfo>>({ method: 'get', url: '/monitor/server' })
}
