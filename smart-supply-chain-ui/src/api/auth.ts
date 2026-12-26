import { apiRequest } from '../utils/request'
import type { ApiResponse, CaptchaResponse, LoginForm, LoginResponse, MenuItem, ProfileData } from '../types/api'

export function getCaptcha() {
  return apiRequest<CaptchaResponse>({ method: 'get', url: '/captchaImage', skipAuth: true })
}

export function login(data: LoginForm) {
  return apiRequest<LoginResponse>({ method: 'post', url: '/login', data, skipAuth: true })
}

/** 注销当前终端的登录会话 */
export function logout() {
  return apiRequest<ApiResponse<null>>({ method: 'post', url: '/logout' })
}

export function getProfile() {
  return apiRequest<ApiResponse<ProfileData>>({ method: 'get', url: '/getInfo' })
}

export function getRouters() {
  return apiRequest<ApiResponse<MenuItem[]>>({ method: 'get', url: '/getRouters' })
}
