// 表单管理相关接口
import { apiRequest } from '../utils/request'
import type { ApiResponse, FormTemplate, PageResponse, ProcessDefinition } from '../types/api'

export function listForms(params: Record<string, unknown>) {
  return apiRequest<PageResponse<FormTemplate>>({ method: 'get', url: '/flowable/form/list', params })
}

export function listAllForms() {
  return apiRequest<ApiResponse<FormTemplate[]>>({ method: 'get', url: '/flowable/form/formList' })
}

export function getForm(formId: number) {
  return apiRequest<ApiResponse<FormTemplate>>({ method: 'get', url: `/flowable/form/${formId}` })
}

export function createForm(data: Record<string, unknown>) {
  return apiRequest<ApiResponse<null>>({ method: 'post', url: '/flowable/form', data })
}

export function updateForm(data: Record<string, unknown>) {
  return apiRequest<ApiResponse<null>>({ method: 'put', url: '/flowable/form', data })
}

export function deleteForms(formIds: string) {
  return apiRequest<ApiResponse<null>>({ method: 'delete', url: `/flowable/form/${formIds}` })
}

export function exportForm(params: Record<string, unknown>) {
  return apiRequest<Blob>({ method: 'post', url: '/flowable/form/export', params, responseType: 'blob' })
}

export function addDeployForm(data: { formId: number; deployId: string }) {
  return apiRequest<ApiResponse<null>>({ method: 'post', url: '/flowable/form/addDeployForm', data })
}

export function listDefinitions(params: Record<string, unknown>) {
  return apiRequest<PageResponse<ProcessDefinition>>({ method: 'get', url: '/flowable/definition/list', params })
}
