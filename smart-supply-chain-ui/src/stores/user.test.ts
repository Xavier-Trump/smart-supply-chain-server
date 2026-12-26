import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { addMenuRoutes, router, resetMenuRoutes } from '../router'
import { apiRequest } from '../utils/request'
import { useUserStore } from './user'

vi.mock('../utils/request', () => ({ apiRequest: vi.fn() }))
vi.mock('../router', () => ({ addMenuRoutes: vi.fn(), resetMenuRoutes: vi.fn(), router: { replace: vi.fn() } }))

describe('登录会话', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    localStorage.setItem('token', 'fixture-session')
  })

  afterEach(() => {
    localStorage.removeItem('token')
    vi.resetAllMocks()
  })

  it('无角色账号的权限和菜单返回 null 时仍可完成初始化', async () => {
    const store = useUserStore()
    const user = { userId: 7, userName: 'fixture', nickName: '测试用户' }
    vi.mocked(apiRequest).mockImplementation(async ({ url }) => {
      if (url === '/getInfo') return { code: 200, data: { user, permissions: null, roles: null } }
      if (url === '/getRouters') return { code: 200, data: null }
      throw new Error('意外的请求')
    })
    await store.initialize()
    expect(store.initialized).toBe(true)
    expect(store.displayName).toBe('测试用户')
    expect(store.hasPermission('monitor:online:list')).toBe(false)
    expect(store.menus).toEqual([])
    expect(addMenuRoutes).toHaveBeenCalledWith([])
  })

  it.each(['成功', '失败'])('服务端注销请求%s时均清理本地会话和动态路由', async (result) => {
    const store = useUserStore()
    store.initialized = true
    store.profile = {
      user: { userId: 7, userName: 'fixture', nickName: '测试用户' },
      permissions: ['monitor:online:list'], roles: ['operator'],
    }
    // 记录调用时的凭据，防止先清本地状态导致服务端会话仍然有效
    let tokenAtRequest: string | null = null
    vi.mocked(apiRequest).mockImplementationOnce(async () => {
      tokenAtRequest = localStorage.getItem('token')
      if (result === '失败') throw new Error('模拟请求失败')
      return { code: 200, data: null }
    })
    await store.logout()
    expect(apiRequest).toHaveBeenCalledExactlyOnceWith({ method: 'post', url: '/logout' })
    expect(tokenAtRequest).toBe('fixture-session')
    expect(localStorage.getItem('token')).toBeNull()
    expect(store.initialized).toBe(false)
    expect(store.profile).toBeNull()
    expect(store.hasPermission('monitor:online:list')).toBe(false)
    expect(resetMenuRoutes).toHaveBeenCalledOnce()
    expect(router.replace).toHaveBeenCalledWith('/login')
  })

  it('等待注销响应时发生重新登录，旧请求结束后保留新会话', async () => {
    vi.mocked(apiRequest).mockResolvedValueOnce({ code: 200, data: null })
    const pending = useUserStore().logout()
    localStorage.setItem('token', 'fixture-new-session')
    await pending
    expect(localStorage.getItem('token')).toBe('fixture-new-session')
    expect(resetMenuRoutes).not.toHaveBeenCalled()
    expect(router.replace).not.toHaveBeenCalled()
  })
})
