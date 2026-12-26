import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { addMenuRoutes, router, resetMenuRoutes } from '../router'
import type { MenuItem } from '../types/api'
import { apiRequest } from '../utils/request'
import { useUserStore } from './user'

vi.mock('../utils/request', () => ({ apiRequest: vi.fn() }))
vi.mock('../router', () => ({ addMenuRoutes: vi.fn(), resetMenuRoutes: vi.fn(), router: { replace: vi.fn() } }))

const baseMenu: MenuItem = {
  menuId: 1, menuName: '菜单', parentId: 0, orderNum: 1,
  path: '/system', component: '', query: '', routeName: '',
  isFrame: '1', isCache: '0', menuType: 'M', visible: '0', status: '0',
  perms: null, icon: 'menu', remark: null,
}

function menu(overrides: Partial<MenuItem>): MenuItem {
  return { ...baseMenu, ...overrides }
}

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

  it('初始化时仅注册已授权的可用页面，并将已授权隐藏页排除出侧栏', async () => {
    const store = useUserStore()
    const user = { userId: 8, userName: 'operator', nickName: '流程管理员' }
    const permissions = ['system:user:list', 'system:config:query']
    const menus: MenuItem[] = [
      menu({
        menuId: 10, menuName: '系统管理', path: '/system',
        children: [
          menu({
            menuId: 11, menuName: '用户管理', parentId: 10, path: 'user',
            component: 'system/user/index', menuType: 'C', perms: 'system:user:list',
          }),
          menu({
            menuId: 12, menuName: '参数配置', parentId: 10, path: 'config',
            component: 'system/config/index', menuType: 'C', visible: '1', perms: 'system:config:query',
          }),
          menu({
            menuId: 13, menuName: '角色管理', parentId: 10, path: 'role',
            component: 'system/role/index', menuType: 'C', perms: 'system:role:list',
          }),
          menu({
            menuId: 14, menuName: '已停用页面', parentId: 10, path: 'post',
            component: 'system/post/index', menuType: 'C', status: '1', perms: 'system:user:list',
          }),
          menu({
            menuId: 15, menuName: '用户新增按钮', parentId: 10, path: '',
            menuType: 'F', perms: 'system:user:add',
          }),
        ],
      }),
    ]
    vi.mocked(apiRequest).mockImplementation(async ({ url }) => {
      if (url === '/getInfo') return { code: 200, data: { user, permissions, roles: null } }
      if (url === '/getRouters') return { code: 200, data: menus }
      throw new Error('意外的请求')
    })

    await store.initialize()

    const authorized = vi.mocked(addMenuRoutes).mock.calls[0]?.[0] as MenuItem[]
    expect(authorized.map(item => item.menuId)).toEqual([10])
    expect(authorized[0]?.children?.map(item => item.menuId)).toEqual([11, 12])
    expect(authorized[0]?.children?.every(item => item.children === undefined)).toBe(true)
    expect(store.menus.map(item => item.menuId)).toEqual([10])
    expect(store.menus[0]?.children?.map(item => item.menuId)).toEqual([11])
    expect(store.profile).toMatchObject({ user, permissions, roles: [] })
    expect(store.hasPermission('system:user:list')).toBe(true)
    expect(store.hasPermission('system:role:list')).toBe(false)
    expect(resetMenuRoutes).toHaveBeenCalledOnce()
    expect(addMenuRoutes).toHaveBeenCalledOnce()
  })

  it('初始化等待期间完成新登录时会丢弃旧请求', async () => {
    const store = useUserStore()
    let finishProfile!: () => void
    let finishMenus!: () => void
    vi.mocked(apiRequest).mockImplementation(async ({ url }) => {
      if (url === '/login') return { token: 'fixture-next-session' }
      if (url === '/getInfo') {
        return new Promise<unknown>((resolve) => {
          finishProfile = () => resolve({
            code: 200,
            data: {
              user: { userId: 1, userName: 'old', nickName: '旧会话' },
              permissions: ['old:permission'],
              roles: ['old-role'],
            },
          })
        })
      }
      if (url === '/getRouters') {
        return new Promise<unknown>((resolve) => {
          finishMenus = () => resolve({
            code: 200,
            data: [menu({
              menuId: 99, menuType: 'C', component: 'system/user/index', perms: 'old:permission',
            })],
          })
        })
      }
      throw new Error('意外的请求')
    })

    const initializing = store.initialize()
    await vi.waitFor(() => {
      expect(finishProfile).toBeTypeOf('function')
      expect(finishMenus).toBeTypeOf('function')
    })
    await store.login({ username: 'next', password: 'secret', code: '1', uuid: 'captcha' })
    expect(localStorage.getItem('token')).toBe('fixture-next-session')
    expect(resetMenuRoutes).toHaveBeenCalledOnce()

    finishProfile()
    finishMenus()
    await initializing

    expect(store.profile).toBeNull()
    expect(store.menus).toEqual([])
    expect(store.initialized).toBe(false)
    expect(addMenuRoutes).not.toHaveBeenCalled()
    expect(resetMenuRoutes).toHaveBeenCalledOnce()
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
