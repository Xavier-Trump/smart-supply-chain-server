import { apiRequest } from '../utils/request'
import type { ApiResponse, PageResponse } from '../types/api'
import type { DictData, DictDataForm, DictType, DictTypeForm } from '../types/dict'

export function listDictTypes(params: Record<string, unknown>) {
  return apiRequest<PageResponse<DictType>>({ method: 'get', url: '/system/dict/type/list', params })
}

export function listDictTypeOptions() {
  return apiRequest<ApiResponse<DictType[]>>({ method: 'get', url: '/system/dict/type/optionselect' })
}

export function getDictType(dictId: number) {
  return apiRequest<ApiResponse<DictType>>({ method: 'get', url: `/system/dict/type/${dictId}` })
}

export function createDictType(data: DictTypeForm) {
  return apiRequest<ApiResponse<null>>({ method: 'post', url: '/system/dict/type', data })
}

export function updateDictType(data: DictTypeForm) {
  return apiRequest<ApiResponse<null>>({ method: 'put', url: '/system/dict/type', data })
}

export function deleteDictTypes(dictIds: string) {
  return apiRequest<ApiResponse<null>>({ method: 'delete', url: `/system/dict/type/${dictIds}` })
}

export function refreshDictCache() {
  return apiRequest<ApiResponse<null>>({ method: 'delete', url: '/system/dict/type/refreshCache' })
}

export function exportDictTypes(params: Record<string, unknown>) {
  return apiRequest<Blob>({ method: 'post', url: '/system/dict/type/export', params, responseType: 'blob' })
}

export function listDictData(params: Record<string, unknown>) {
  return apiRequest<PageResponse<DictData>>({ method: 'get', url: '/system/dict/data/list', params })
}

/** 按类型查询启用的字典数据，供下拉选项和列表回显使用 */
export function getDictDataByType(dictType: string) {
  return apiRequest<ApiResponse<DictData[]>>({ method: 'get', url: `/system/dict/data/type/${encodeURIComponent(dictType)}` })
}

/** 状态字典本身也可编辑，缺少某个键值时仍要能将其重新启用 */
export async function getDictStatusLabels() {
  const { data } = await getDictDataByType('sys_normal_disable')
  return {
    '0': data.find((item) => item.dictValue === '0')?.dictLabel || '正常',
    '1': data.find((item) => item.dictValue === '1')?.dictLabel || '停用',
  }
}

export function getDictData(dictCode: number) {
  return apiRequest<ApiResponse<DictData>>({ method: 'get', url: `/system/dict/data/${dictCode}` })
}

export function createDictData(data: DictDataForm) {
  return apiRequest<ApiResponse<null>>({ method: 'post', url: '/system/dict/data', data })
}

export function updateDictData(data: DictDataForm) {
  return apiRequest<ApiResponse<null>>({ method: 'put', url: '/system/dict/data', data })
}

export function deleteDictData(dictCodes: string) {
  return apiRequest<ApiResponse<null>>({ method: 'delete', url: `/system/dict/data/${dictCodes}` })
}

export function exportDictData(params: Record<string, unknown>) {
  return apiRequest<Blob>({ method: 'post', url: '/system/dict/data/export', params, responseType: 'blob' })
}
