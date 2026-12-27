import { apiRequest } from '../utils/request'
import type { ApiResponse, MenuItem, PageResponse, SystemDept, SystemPost, SystemRole, SystemUser, TreeOption } from '../types/api'

export function listUsers(params: Record<string, unknown>) {
  return apiRequest<PageResponse<SystemUser>>({ method: 'get', url: '/system/user/list', params })
}

export function getUser(userId: number) {
  return apiRequest<ApiResponse<{ user: SystemUser | null }>>({ method: 'get', url: `/system/user/${userId}` })
}

export function createUser(data: Record<string, unknown>) {
  return apiRequest<ApiResponse<null>>({ method: 'post', url: '/system/user', data })
}

export function updateUser(data: Record<string, unknown>) {
  return apiRequest<ApiResponse<null>>({ method: 'put', url: '/system/user', data })
}

export function resetUserPwd(userId: number, password: string) {
  return apiRequest<ApiResponse<null>>({ method: 'put', url: '/system/user/resetPwd', data: { userId, password } })
}

export function deleteUser(userId: number) {
  return apiRequest<ApiResponse<null>>({ method: 'delete', url: `/system/user/${userId}` })
}

export function exportUsers(params: Record<string, unknown>) {
  return apiRequest<Blob>({ method: 'post', url: '/system/user/export', params, responseType: 'blob' })
}

export function downloadUserTemplate() {
  return apiRequest<Blob>({ method: 'post', url: '/system/user/importTemplate', responseType: 'blob' })
}

export function importUsers(file: File, updateSupport: boolean) {
  const data = new FormData()
  data.append('file', file, file.name)
  data.append('updateSupport', String(updateSupport))
  return apiRequest<ApiResponse<null>>({ method: 'post', url: '/system/user/importData', data })
}

export function changeUserStatus(userId: number, status: string) {
  return apiRequest<ApiResponse<null>>({ method: 'put', url: '/system/user/changeStatus', data: { userId, status } })
}

export function getDepartmentOptions() {
  return apiRequest<ApiResponse<TreeOption[]>>({ method: 'get', url: '/system/dept/treeselect' })
}

export function listDepts(params: Record<string, unknown> = {}) {
  return apiRequest<ApiResponse<SystemDept[]>>({ method: 'get', url: '/system/dept/list', params })
}

export function getDept(deptId: number) {
  return apiRequest<ApiResponse<SystemDept>>({ method: 'get', url: `/system/dept/${deptId}` })
}

export function createDept(data: Record<string, unknown>) {
  return apiRequest<ApiResponse<null>>({ method: 'post', url: '/system/dept', data })
}

export function updateDept(data: Record<string, unknown>) {
  return apiRequest<ApiResponse<null>>({ method: 'put', url: '/system/dept', data })
}

export function deleteDept(deptId: number) {
  return apiRequest<ApiResponse<null>>({ method: 'delete', url: `/system/dept/${deptId}` })
}

export function listDeptExcludeChild(deptId: number) {
  return apiRequest<ApiResponse<SystemDept[]>>({ method: 'get', url: `/system/dept/list/exclude/${deptId}` })
}

export function listRoles(params: Record<string, unknown>) {
  return apiRequest<PageResponse<SystemRole>>({ method: 'get', url: '/system/role/list', params })
}

export function getRole(roleId: number) {
  return apiRequest<ApiResponse<SystemRole>>({ method: 'get', url: `/system/role/${roleId}` })
}

export function createRole(data: Record<string, unknown>) {
  return apiRequest<ApiResponse<null>>({ method: 'post', url: '/system/role', data })
}

export function updateRole(data: Record<string, unknown>) {
  return apiRequest<ApiResponse<null>>({ method: 'put', url: '/system/role', data })
}

export function deleteRole(roleId: number) {
  return apiRequest<ApiResponse<null>>({ method: 'delete', url: `/system/role/${roleId}` })
}

export function exportRoles(params: Record<string, unknown>) {
  return apiRequest<Blob>({ method: 'post', url: '/system/role/export', params, responseType: 'blob' })
}

export function changeRoleStatus(roleId: number, status: string) {
  return apiRequest<ApiResponse<null>>({ method: 'put', url: '/system/role/changeStatus', data: { roleId, status } })
}

export function updateDataScope(data: Record<string, unknown>) {
  return apiRequest<ApiResponse<null>>({ method: 'put', url: '/system/role/dataScope', data })
}

export function getRoleMenus(roleId: number) {
  return apiRequest<ApiResponse<{ checkedKeys: number[]; menus: TreeOption[] }>>({ method: 'get', url: `/system/menu/roleMenuTreeselect/${roleId}` })
}

export function getMenuTreeOptions() {
  return apiRequest<ApiResponse<TreeOption[]>>({ method: 'get', url: '/system/menu/treeselect' })
}

export function getRoleDepartments(roleId: number) {
  return apiRequest<ApiResponse<{ checkedKeys: number[]; depts: TreeOption[] }>>({ method: 'get', url: `/system/role/deptTree/${roleId}` })
}

export function listMenus(params: Record<string, unknown> = {}) {
  return apiRequest<ApiResponse<MenuItem[]>>({ method: 'get', url: '/system/menu/list', params })
}

export function getMenu(menuId: number) {
  return apiRequest<ApiResponse<MenuItem>>({ method: 'get', url: `/system/menu/${menuId}` })
}

export function createMenu(data: Record<string, unknown>) {
  return apiRequest<ApiResponse<null>>({ method: 'post', url: '/system/menu', data })
}

export function updateMenu(data: Record<string, unknown>) {
  return apiRequest<ApiResponse<null>>({ method: 'put', url: '/system/menu', data })
}

export function deleteMenu(menuId: number) {
  return apiRequest<ApiResponse<null>>({ method: 'delete', url: `/system/menu/${menuId}` })
}

export function listPosts(params: Record<string, unknown>) {
  return apiRequest<PageResponse<SystemPost>>({ method: 'get', url: '/system/post/list', params })
}

export function listPostOptions() {
  return apiRequest<ApiResponse<SystemPost[]>>({ method: 'get', url: '/system/post/optionselect' })
}

export function getPost(postId: number) {
  return apiRequest<ApiResponse<SystemPost>>({ method: 'get', url: `/system/post/${postId}` })
}

export function createPost(data: Record<string, unknown>) {
  return apiRequest<ApiResponse<null>>({ method: 'post', url: '/system/post', data })
}

export function updatePost(data: Record<string, unknown>) {
  return apiRequest<ApiResponse<null>>({ method: 'put', url: '/system/post', data })
}

export function deletePost(postIds: string) {
  return apiRequest<ApiResponse<null>>({ method: 'delete', url: `/system/post/${postIds}` })
}

export function exportPosts(params: Record<string, unknown>) {
  return apiRequest<Blob>({ method: 'post', url: '/system/post/export', params, responseType: 'blob' })
}
