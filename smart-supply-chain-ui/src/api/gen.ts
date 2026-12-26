import type { ApiResponse } from '../types/api'
import { apiRequest } from '../utils/request'

/** 可生成代码的数据表摘要 */
export interface GenTable {
  tableName: string
  tableComment: string
}

/** 代码生成列配置与字段元数据 */
export interface GenColumn {
  columnName: string
  goName: string
  jsonName: string
  goType: string
  label: string
  primaryKey: boolean
  nullable: boolean
  editable: boolean
  inList: boolean
}

/** 代码生成配置 */
export interface GenSpec {
  tableName: string
  moduleName: string
  className: string
  title: string
  columns: GenColumn[]
}

/** 单个预览文件 */
export interface GenPreviewFile {
  path: string
  content: string
}

/** 查询数据表，tableName 为空时返回全部 */
export function listGenTables(tableName = '') {
  return apiRequest<ApiResponse<GenTable[]>>({
    method: 'get',
    url: '/tool/gen/tables',
    params: tableName ? { tableName } : undefined,
  })
}

/** 读取指定表的生成配置 */
export function getGenTable(tableName: string) {
  return apiRequest<ApiResponse<GenSpec>>({
    method: 'get',
    url: `/tool/gen/table/${encodeURIComponent(tableName)}`,
  })
}

/** 按当前配置生成文件内容预览 */
export function previewGenCode(data: GenSpec) {
  return apiRequest<ApiResponse<GenPreviewFile[]>>({
    method: 'post',
    url: '/tool/gen/preview',
    data,
  })
}

/** 按当前配置下载 ZIP 代码包 */
export function downloadGenCode(data: GenSpec) {
  return apiRequest<Blob>({
    method: 'post',
    url: '/tool/gen/download',
    data,
    responseType: 'blob',
  })
}
