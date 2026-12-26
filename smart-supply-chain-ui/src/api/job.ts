import type { ApiResponse, PageResponse } from '../types/api'
import { apiRequest } from '../utils/request'

/** 定时任务表单 */
export interface JobForm {
  jobId?: number
  jobName: string
  jobGroup: string
  invokeTarget: string
  cronExpression: string
  concurrent: string
  remark: string
}

/** 定时任务列表与详情 */
export interface JobItem extends JobForm {
  jobId: number
  status: string
  createTime?: string | null
  nextValidTime?: string | null
}

/** 定时任务执行日志 */
export interface JobLogItem {
  jobLogId: number
  jobId: number
  jobName: string
  jobGroup: string
  invokeTarget: string
  jobMessage: string
  status: number | string
  exceptionInfo: string | null
  createTime?: string | null
  duration: number
}

export function listJobs(params: Record<string, unknown>) {
  return apiRequest<PageResponse<JobItem>>({ method: 'get', url: '/monitor/job/list', params })
}

export function getJob(jobId: number) {
  return apiRequest<ApiResponse<JobItem>>({ method: 'get', url: `/monitor/job/${jobId}` })
}

export function createJob(data: JobForm) {
  return apiRequest<ApiResponse<null>>({ method: 'post', url: '/monitor/job', data })
}

export function updateJob(data: JobForm) {
  return apiRequest<ApiResponse<null>>({ method: 'put', url: '/monitor/job', data })
}

export function changeJobStatus(jobId: number, status: string) {
  return apiRequest<ApiResponse<null>>({
    method: 'put',
    url: '/monitor/job/changeStatus',
    data: { jobId, status },
  })
}

export function runJob(jobId: number) {
  return apiRequest<ApiResponse<null>>({
    method: 'put',
    url: '/monitor/job/run',
    data: { jobId },
  })
}

export function deleteJobs(jobIds: number[]) {
  return apiRequest<ApiResponse<null>>({ method: 'delete', url: `/monitor/job/${jobIds.join(',')}` })
}

export function exportJobs(params: Record<string, unknown>) {
  return apiRequest<Blob>({ method: 'post', url: '/monitor/job/export', params, responseType: 'blob' })
}

export function listJobLogs(params: Record<string, unknown>) {
  return apiRequest<PageResponse<JobLogItem>>({ method: 'get', url: '/monitor/jobLog/list', params })
}

export function getJobLog(jobLogId: number) {
  return apiRequest<ApiResponse<JobLogItem>>({ method: 'get', url: `/monitor/jobLog/${jobLogId}` })
}

export function deleteJobLogs(jobLogIds: number[]) {
  return apiRequest<ApiResponse<null>>({ method: 'delete', url: `/monitor/jobLog/${jobLogIds.join(',')}` })
}

export function cleanJobLogs() {
  return apiRequest<ApiResponse<null>>({ method: 'delete', url: '/monitor/jobLog/clean' })
}

export function exportJobLogs(params: Record<string, unknown>) {
  return apiRequest<Blob>({ method: 'post', url: '/monitor/jobLog/export', params, responseType: 'blob' })
}
