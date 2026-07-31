import { defineStore } from 'pinia'
import { getProfile, getRouters, login } from '../api/auth'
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
      this.profile = profileResponse.data
      this.menus = menuResponse.data
      addMenuRoutes(this.menus)
      this.initialized = true
    },
    logout() {
      localStorage.removeItem('token')
      resetMenuRoutes()
      this.profile = null
      this.menus = []
      this.initialized = false
      router.replace('/login')
    },
  },
})
