import axios, { type AxiosRequestConfig } from 'axios'
import { ElMessage } from 'element-plus'

interface RequestOptions extends AxiosRequestConfig {
  skipAuth?: boolean
}

/** 后端返回且已向用户提示的业务错误 */
export class BusinessError extends Error {}

const request = axios.create({
  baseURL: '/dev-api',
  timeout: 10000,
})

request.interceptors.request.use((config) => {
  const requestConfig = config as RequestOptions
  const token = localStorage.getItem('token')
  if (token && !requestConfig.skipAuth) {
    config.headers.Authorization = `Bearer ${token}`
  }
  delete requestConfig.skipAuth
  return config
})

request.interceptors.response.use(
  async (response) => {
    // 导出失败时后端仍以 HTTP 200 返回 JSON，交给下方统一处理业务错误
    if (response.data instanceof Blob && response.data.type.includes('application/json')) {
      response.data = JSON.parse(await response.data.text())
    }
    const result = response.data as { code?: number; msg?: string }
    if (result.code === undefined || result.code === 200) {
      return response.data
    }
    // 其他标签页可能已重新登录，旧会话的延迟响应不能清除新令牌
    const token = localStorage.getItem('token')
    if (result.code === 401 && token && response.config.headers.Authorization === `Bearer ${token}`) {
      localStorage.removeItem('token')
      if (location.pathname !== '/login') {
        location.assign('/login')
      }
    }
    ElMessage.error(result.msg || '请求失败')
    throw new BusinessError(result.msg || '请求失败')
  },
  (error: unknown) => {
    const message = axios.isAxiosError(error)
      ? error.code === 'ECONNABORTED'
        ? '请求超时，请稍后重试'
        : '后端服务连接失败'
      : '请求失败'
    ElMessage.error(message)
    return Promise.reject(error)
  },
)

export function apiRequest<T>(config: RequestOptions): Promise<T> {
  return request.request(config) as Promise<T>
}
