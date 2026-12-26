import type { ApiResponse } from '../types/api'
import type { AvatarResponse, ProfileForm, ProfileResponse } from '../types/profile'
import { apiRequest } from '../utils/request'

export function getUserProfile() {
  return apiRequest<ProfileResponse>({ method: 'get', url: '/system/user/profile' })
}

export function updateUserProfile(data: ProfileForm) {
  return apiRequest<ApiResponse<null>>({ method: 'put', url: '/system/user/profile', data })
}

export function updateUserPwd(oldPassword: string, newPassword: string) {
  return apiRequest<ApiResponse<null>>({
    method: 'put',
    url: '/system/user/profile/updatePwd',
    data: { oldPassword, newPassword },
  })
}

export function uploadAvatar(file: Blob) {
  const data = new FormData()
  data.append('avatarfile', file, 'avatar.png')
  return apiRequest<AvatarResponse>({ method: 'post', url: '/system/user/profile/avatar', data })
}

/** 头像路径通过同源代理访问 */
export function avatarUrl(path?: string) {
  return path?.startsWith('/profile/') ? '/dev-api' + path : ''
}
