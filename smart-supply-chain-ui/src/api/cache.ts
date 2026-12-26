import type { ApiResponse } from '../types/api'
import { apiRequest } from '../utils/request'

/** 缓存分类，cacheName 为缓存前缀，例如 sys_dict: 与 sys_config: */
export interface CacheName {
  cacheName: string
  remark: string
}

/** 单个缓存键及其原始字符串值 */
export interface CacheValue {
  cacheName: string
  cacheKey: string
  cacheValue: string
}

/** 获取字典与参数业务缓存分类 */
export function getCacheNames() {
  return apiRequest<ApiResponse<CacheName[]>>({ method: 'get', url: '/monitor/cache/getNames' })
}

/** 按缓存前缀获取完整键名列表 */
export function getCacheKeys(cacheName: string) {
  return apiRequest<ApiResponse<string[]>>({
    method: 'get',
    url: '/monitor/cache/getKeys',
    params: { cacheName },
  })
}

/** 获取指定缓存键的原始值 */
export function getCacheValue(cacheName: string, cacheKey: string) {
  return apiRequest<ApiResponse<CacheValue>>({
    method: 'get',
    url: '/monitor/cache/getValue',
    params: { cacheName, cacheKey },
  })
}

/** 清理单个完整缓存键 */
export function clearCacheKey(cacheKey: string) {
  return apiRequest<ApiResponse<null>>({
    method: 'delete',
    url: '/monitor/cache/clearCacheKey',
    params: { cacheKey },
  })
}

/** 清理指定前缀下的全部缓存键 */
export function clearCacheName(cacheName: string) {
  return apiRequest<ApiResponse<null>>({
    method: 'delete',
    url: '/monitor/cache/clearCacheName',
    params: { cacheName },
  })
}

/** 清理全部字典与参数业务缓存 */
export function clearCacheAll() {
  return apiRequest<ApiResponse<null>>({
    method: 'delete',
    url: '/monitor/cache/clearCacheAll',
  })
}
