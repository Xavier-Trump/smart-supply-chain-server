export interface ApiResponse<T> {
  code: number
  msg: string
  data: T
}

export interface PageResponse<T> {
  code: number
  msg: string
  total: number
  rows: T[]
}

export interface LoginResponse {
  code: number
  msg: string
  token: string
}

export interface LoginForm {
  username: string
  password: string
  code: string
  uuid: string
}

export interface CaptchaResponse {
  code: number
  msg: string
  captchaEnabled: boolean
  uuid?: string
  img?: string
}

export interface UserProfile {
  userId: number
  userName: string
  nickName: string
}

export interface ProfileData {
  user: UserProfile
  roles: string[]
  permissions: string[]
}

export interface MenuItem {
  menuId: number
  menuName: string
  parentId: number
  orderNum: number
  path: string
  component: string
  query: string
  routeName: string
  isFrame: string
  isCache: string
  menuType: 'M' | 'C' | 'F'
  visible: string
  status: string
  perms: string | null
  icon: string
  remark: string | null
  createTime?: string
  children?: MenuItem[]
}

export interface TreeOption {
  id: number
  label: string
  children?: TreeOption[]
}

export interface SystemUser {
  userId: number
  userName: string
  nickName: string
  deptId?: number
  email: string
  phonenumber: string
  sex: string
  status: string
  remark?: string
  createTime?: string
}

export interface SystemRole {
  roleId: number
  roleName: string
  roleKey: string
  roleSort: number
  dataScope: string
  status: string
  menuCheckStrictly: boolean
  deptCheckStrictly: boolean
  remark?: string
  createTime?: string
}

/** 表单模板 */
export interface FormTemplate {
  formId: number
  formName: string
  formContent: string
  createTime?: string
  updateTime?: string
}

/** 流程定义（列表行） */
export interface ProcessDefinition {
  definitionId: string
  deploymentId: string
  name: string
  key?: string
  version?: number
  suspensionState?: number
  deploymentTime?: string
}
