import { defineStore } from 'pinia'
import { getProfile, getRouters, login, logout } from '../api/auth'
import { addMenuRoutes, resetMenuRoutes, router } from '../router'
import type { LoginForm, MenuItem, ProfileData } from '../types/api'

interface UserState {
  profile: ProfileData | null
  menus: MenuItem[]
  initialized: boolean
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
      localStorage.setItem('token', response.token)
    },
    async initialize() {
      if (this.initialized) {
        return
      }
      const [profileResponse, menuResponse] = await Promise.all([getProfile(), getRouters()])
      // 未分配角色或菜单的账号也可以访问工作台和个人中心
      const profile = profileResponse.data
      this.profile = { ...profile, roles: profile.roles ?? [], permissions: profile.permissions ?? [] }
      this.menus = menuResponse.data ?? []
      addMenuRoutes(this.menus)
      this.initialized = true
    },
    async logout() {
      // 请求失败由拦截器提示，服务不可用时仍要清理本地登录状态
      const token = localStorage.getItem('token')
      if (token) await logout().catch(() => undefined)
      // 退出期间其他标签页可能重新登录，避免误删新会话
      const currentToken = localStorage.getItem('token')
      if (currentToken && currentToken !== token) return
      localStorage.removeItem('token')
      resetMenuRoutes()
      this.profile = null
      this.menus = []
      this.initialized = false
      await router.replace('/login')
    },
  },
})
