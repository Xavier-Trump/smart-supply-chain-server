import { apiRequest } from '../utils/request'
import type { ApiResponse, MenuItem, PageResponse, SystemRole, SystemUser, TreeOption } from '../types/api'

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

export function deleteUser(userId: number) {
  return apiRequest<ApiResponse<null>>({ method: 'delete', url: `/system/user/${userId}` })
}

export function changeUserStatus(userId: number, status: string) {
  return apiRequest<ApiResponse<null>>({ method: 'put', url: '/system/user/changeStatus', data: { userId, status } })
}

export function getDepartmentOptions() {
  return apiRequest<ApiResponse<TreeOption[]>>({ method: 'get', url: '/system/dept/treeselect' })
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
