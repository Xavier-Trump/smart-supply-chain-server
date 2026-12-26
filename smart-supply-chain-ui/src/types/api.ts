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
  avatar?: string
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

/** 部门 */
export interface SystemDept {
  deptId: number
  parentId: number
  ancestors: string
  deptName: string
  orderNum: number
  leader: string
  phone: string
  email: string
  status: string
  createTime?: string | null
  parentName?: string
  children?: SystemDept[] | null
}

/** 岗位 */
export interface SystemPost {
  postId: number
  postCode: string
  postName: string
  postSort: number
  status: string
  createTime?: string | null
  remark?: string | null
  flag?: boolean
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
  id: string
  processKey: string
  name: string
  version: number
  deploymentId: string
  bpmnXml: string
  status: number
  createTime: string | null
  updateTime: string | null
}
