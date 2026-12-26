import type { ApiResponse, SystemUser } from './api'

/** 当前用户可修改的基本资料 */
export type ProfileForm = Pick<SystemUser, 'nickName' | 'phonenumber' | 'email' | 'sex'>

/** 个人中心的用户详情 */
export interface ProfileDetail extends ProfileForm {
  userId: number
  userName: string
  avatar?: string
  dept?: { deptName: string } | null
  createTime?: string | null
}

export interface ProfileResponse extends ApiResponse<ProfileDetail> {
  roleGroup: string
  postGroup: string
}

export interface AvatarResponse extends Pick<ApiResponse<null>, 'code' | 'msg'> {
  imgUrl: string
}
