import axios, { type AxiosRequestConfig } from 'axios'
import { ElMessage } from 'element-plus'

interface RequestOptions extends AxiosRequestConfig {
  skipAuth?: boolean
}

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
  (response) => {
    const result = response.data as { code?: number; msg?: string }
    if (result.code === undefined || result.code === 200) {
      return response.data
    }
    if (result.code === 401) {
      localStorage.removeItem('token')
      if (location.pathname !== '/login') {
        location.assign('/login')
      }
    }
    ElMessage.error(result.msg || '请求失败')
    return Promise.reject(new Error(result.msg || '请求失败'))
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
