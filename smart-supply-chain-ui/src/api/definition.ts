// 流程定义管理相关接口
import { apiRequest } from '../utils/request'
import type { ApiResponse, ProcessDefinition } from '../types/api'

/** 上传 BPMN XML 文件导入流程定义 */
export function importDefinitionFile(file: File) {
  const data = new FormData()
  data.append('file', file, file.name)
  return apiRequest<ApiResponse<ProcessDefinition>>({
    method: 'post',
    url: '/flowable/definition/import',
    data,
  })
}

/** 以 JSON 请求体提交流程名称和 BPMN XML 导入流程定义 */
export function importDefinitionJson(data: { name: string; xml: string }) {
  return apiRequest<ApiResponse<ProcessDefinition>>({
    method: 'post',
    url: '/flowable/definition/import/json',
    data,
  })
}

/** 激活或挂起流程定义 */
export function updateDefinitionState(data: { id: string; suspensionState: 1 | 2 }) {
  return apiRequest<ApiResponse<null>>({
    method: 'put',
    url: '/flowable/definition/updateState',
    data,
  })
}

/** 按部署编号删除未被流程实例使用的流程定义 */
export function deleteDefinition(deploymentId: string) {
  return apiRequest<ApiResponse<null>>({
    method: 'delete',
    url: `/flowable/definition/${encodeURIComponent(deploymentId)}`,
  })
}
