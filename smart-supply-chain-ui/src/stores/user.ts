import { defineStore } from 'pinia'
import { getProfile, getRouters, login, logout } from '../api/auth'
import { addMenuRoutes, resetMenuRoutes, router } from '../router'
import type { LoginForm, MenuItem, ProfileData } from '../types/api'

interface UserState {
  profile: ProfileData | null
  menus: MenuItem[]
  initialized: boolean
}

let sessionRevision = 0

// 路由保留授权的隐藏页，侧栏只显示可见项和有内容的目录
function filterMenus(menus: MenuItem[], include: (menu: MenuItem) => boolean): MenuItem[] {
  return menus.flatMap(menu => {
    if (!include(menu)) return []
    if (menu.menuType === 'C') {
      const page = { ...menu }
      delete page.children
      return [page]
    }
    if (menu.menuType !== 'M') return []
    const children = filterMenus(menu.children ?? [], include)
    return children.length ? [{ ...menu, children }] : []
  })
}

export const useUserStore = defineStore('user', {
  state: (): UserState => ({
    profile: null,
    menus: [],
    initialized: false,
  }),
  getters: {
    displayName: (state) => state.profile?.user.nickName || state.profile?.user.userName || '',
    hasPermission: (state) => (permission: string) =>
      state.profile?.permissions.includes('*:*:*') || state.profile?.permissions.includes(permission) || false,
  },
  actions: {
    async login(form: LoginForm) {
      const response = await login(form)
      sessionRevision += 1
      localStorage.setItem('token', response.token)
      resetMenuRoutes()
      this.profile = null
      this.menus = []
      this.initialized = false
    },
    async initialize() {
      if (this.initialized) {
        return
      }
      const revision = sessionRevision
      const token = localStorage.getItem('token')
      const [profileResponse, menuResponse] = await Promise.all([getProfile(), getRouters()])
      if (revision !== sessionRevision || localStorage.getItem('token') !== token) {
        return
      }
      // 未分配角色或菜单的账号也可以访问工作台和个人中心
      const profile = profileResponse.data
      const permissions = profile.permissions ?? []
      const authorizedMenus = filterMenus(menuResponse.data ?? [], menu => {
        const required = menu.perms?.trim()
        return menu.status === '0' && (!required || permissions.includes('*:*:*') || permissions.includes(required))
      })
      resetMenuRoutes()
      addMenuRoutes(authorizedMenus)
      this.profile = { ...profile, roles: profile.roles ?? [], permissions }
      this.menus = filterMenus(authorizedMenus, menu => menu.visible === '0')
      this.initialized = true
    },
    async logout() {
      // 请求失败由拦截器提示，服务不可用时仍要清理本地登录状态
      const token = localStorage.getItem('token')
      const revision = sessionRevision
      if (token) await logout().catch(() => undefined)
      // 退出期间其他标签页可能重新登录，避免误删新会话
      const currentToken = localStorage.getItem('token')
      if (revision !== sessionRevision || (currentToken && currentToken !== token)) return
      sessionRevision += 1
      localStorage.removeItem('token')
      resetMenuRoutes()
      this.profile = null
      this.menus = []
      this.initialized = false
      await router.replace('/login')
    },
  },
})
