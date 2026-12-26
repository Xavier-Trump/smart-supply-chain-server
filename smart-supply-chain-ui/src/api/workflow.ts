import { apiRequest } from '../utils/request'
import type { ApiResponse, PageResponse, ProcessDefinition } from '../types/api'
import type { FormModel, FormSchema } from '../components/formRender/types'
import type {
  FlowRecord,
  FlowTask,
  NextNode,
  ProcessInstance,
  TaskDetail,
} from '../types/workflow'

type WorkflowVariables = Record<string, unknown>

export function listTodoTasks(params: WorkflowVariables) {
  return apiRequest<PageResponse<FlowTask>>({
    method: 'get',
    url: '/flowable/task/todoList',
    params,
  })
}

export function listFinishedTasks(params: WorkflowVariables) {
  return apiRequest<PageResponse<FlowTask>>({
    method: 'get',
    url: '/flowable/task/finishedList',
    params,
  })
}

export function listMyProcesses(params: WorkflowVariables) {
  return apiRequest<PageResponse<ProcessInstance>>({
    method: 'get',
    url: '/flowable/instance/myProcess',
    params,
  })
}

export function cancelProcess(instanceId: string) {
  return apiRequest<ApiResponse<null>>({
    method: 'post',
    url: '/flowable/instance/cancel',
    data: { instanceId },
  })
}

export function revokeProcess(instanceId: string) {
  return apiRequest<ApiResponse<null>>({
    method: 'post',
    url: '/flowable/instance/revoke',
    data: { instanceId },
  })
}

export function claimTask(taskId: string) {
  return apiRequest<ApiResponse<null>>({
    method: 'post',
    url: '/flowable/task/claim',
    data: { taskId },
  })
}

export function unclaimTask(taskId: string) {
  return apiRequest<ApiResponse<null>>({
    method: 'post',
    url: '/flowable/task/unClaim',
    data: { taskId },
  })
}

export function getInstance(instanceId: string) {
  return apiRequest<ApiResponse<ProcessInstance>>({
    method: 'get',
    url: `/flowable/instance/${encodeURIComponent(instanceId)}`,
  })
}

export function getFlowRecord(instanceId: string) {
  return apiRequest<ApiResponse<{ flowList: FlowRecord[] }>>({
    method: 'get',
    url: '/flowable/task/flowRecord',
    params: { procInsId: instanceId },
  })
}

export function getTask(taskId: string) {
  return apiRequest<ApiResponse<TaskDetail>>({
    method: 'get',
    url: `/flowable/task/${encodeURIComponent(taskId)}`,
  })
}

export function listActiveDefinitions() {
  return apiRequest<ApiResponse<ProcessDefinition[]>>({
    method: 'get',
    url: '/flowable/definition/activeList',
  })
}

export async function getDefinitionXml(definitionId: string): Promise<ApiResponse<string>> {
  const response = await apiRequest<ApiResponse<unknown>>({
    method: 'get',
    url: `/flowable/definition/read/xml/${encodeURIComponent(definitionId)}`,
  })
  const xml = typeof response.data === 'string' ? response.data : ''
  return { ...response, data: xml }
}

export function getStartForm(deployId: string) {
  return apiRequest<ApiResponse<FormSchema>>({
    method: 'get',
    url: '/flowable/form/startFormData',
    params: { deployId },
  })
}

export function getTaskForm(taskId: string) {
  return apiRequest<ApiResponse<FormModel & { formJson: FormSchema }>>({
    method: 'get',
    url: '/flowable/form/taskFormData',
    params: { taskId },
  })
}

export function previewStart(defId: string, variables: WorkflowVariables = {}) {
  return apiRequest<ApiResponse<NextNode[] | null>>({
    method: 'post',
    url: '/flowable/task/nextFlowNodeByStart',
    data: { defId, variables },
  })
}

export function previewNext(taskId: string, variables: WorkflowVariables = {}) {
  return apiRequest<ApiResponse<NextNode[] | null>>({
    method: 'post',
    url: '/flowable/task/nextFlowNode',
    data: { taskId, variables },
  })
}

export function startProcess(defId: string, variables: WorkflowVariables = {}) {
  return apiRequest<ApiResponse<ProcessInstance>>({
    method: 'post',
    url: `/flowable/instance/startBy/${encodeURIComponent(defId)}`,
    data: variables,
  })
}

export function completeTask(taskId: string, comment: string, variables: WorkflowVariables = {}) {
  return apiRequest<ApiResponse<null>>({
    method: 'post',
    url: '/flowable/task/complete',
    data: { taskId, comment, variables },
  })
}

export function rejectTask(taskId: string, comment: string) {
  return apiRequest<ApiResponse<null>>({
    method: 'post',
    url: '/flowable/task/reject',
    data: { taskId, comment },
  })
}

export function returnTask(taskId: string, targetKey: string, comment: string) {
  return apiRequest<ApiResponse<null>>({
    method: 'post',
    url: '/flowable/task/return',
    data: { taskId, targetKey, comment },
  })
}

export function listReturnNodes(taskId: string) {
  return apiRequest<ApiResponse<NextNode[]>>({
    method: 'post',
    url: '/flowable/task/returnList',
    data: { taskId },
  })
}

export function delegateTask(taskId: string, assignee: string) {
  return apiRequest<ApiResponse<null>>({
    method: 'post',
    url: '/flowable/task/delegateTask',
    data: { taskId, assignee },
  })
}

export function transferTask(taskId: string, assignee: string) {
  return apiRequest<ApiResponse<null>>({
    method: 'post',
    url: '/flowable/task/assignTask',
    data: { taskId, assignee },
  })
}

export function resolveTask(taskId: string) {
  return apiRequest<ApiResponse<null>>({
    method: 'post',
    url: '/flowable/task/resolveTask',
    data: { taskId },
  })
}
