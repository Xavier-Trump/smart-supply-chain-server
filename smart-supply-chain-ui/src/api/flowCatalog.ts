import { apiRequest } from '../utils/request'
import type { ApiResponse, PageResponse } from '../types/api'
import type {
  FlowExpression,
  FlowExpressionForm,
  FlowExpressionQuery,
  FlowListener,
  FlowListenerForm,
  FlowListenerQuery,
} from '../types/flowCatalog'

/** 查询流程表达式分页列表 */
export function listExpressions(params: FlowExpressionQuery) {
  return apiRequest<PageResponse<FlowExpression>>({ method: 'get', url: '/system/expression/list', params })
}

/** 查询流程表达式详情 */
export function getExpression(id: number) {
  return apiRequest<ApiResponse<FlowExpression>>({ method: 'get', url: `/system/expression/${id}` })
}

/** 新增流程表达式 */
export function createExpression(data: FlowExpressionForm) {
  return apiRequest<ApiResponse<null>>({ method: 'post', url: '/system/expression', data })
}

/** 修改流程表达式 */
export function updateExpression(data: FlowExpressionForm) {
  return apiRequest<ApiResponse<null>>({ method: 'put', url: '/system/expression', data })
}

/** 删除流程表达式 */
export function deleteExpressions(ids: string) {
  return apiRequest<ApiResponse<null>>({ method: 'delete', url: `/system/expression/${ids}` })
}

/** 导出流程表达式 */
export function exportExpressions(params: Omit<FlowExpressionQuery, 'pageNum' | 'pageSize'>) {
  return apiRequest<Blob>({ method: 'post', url: '/system/expression/export', params, responseType: 'blob' })
}

/** 查询流程监听分页列表 */
export function listListeners(params: FlowListenerQuery) {
  return apiRequest<PageResponse<FlowListener>>({ method: 'get', url: '/system/listener/list', params })
}

/** 查询流程监听详情 */
export function getListener(id: number) {
  return apiRequest<ApiResponse<FlowListener>>({ method: 'get', url: `/system/listener/${id}` })
}

/** 新增流程监听 */
export function createListener(data: FlowListenerForm) {
  return apiRequest<ApiResponse<null>>({ method: 'post', url: '/system/listener', data })
}

/** 修改流程监听 */
export function updateListener(data: FlowListenerForm) {
  return apiRequest<ApiResponse<null>>({ method: 'put', url: '/system/listener', data })
}

/** 删除流程监听 */
export function deleteListeners(ids: string) {
  return apiRequest<ApiResponse<null>>({ method: 'delete', url: `/system/listener/${ids}` })
}

/** 导出流程监听 */
export function exportListeners(params: Omit<FlowListenerQuery, 'pageNum' | 'pageSize'>) {
  return apiRequest<Blob>({ method: 'post', url: '/system/listener/export', params, responseType: 'blob' })
}
