import { afterEach, describe, expect, it } from 'vitest'
import type { MenuItem } from '../types/api'
import { addMenuRoutes, resetMenuRoutes, router } from './index'

const dictMenu: MenuItem = {
  menuId: 105, menuName: '字典管理', parentId: 1, orderNum: 6,
  path: '/system/dict', component: 'system/dict/index', query: '', routeName: '',
  isFrame: '1', isCache: '0', menuType: 'C', visible: '0', status: '0',
  perms: 'system:dict:list', icon: 'dict', remark: null,
}

describe('字典菜单路由', () => {
  afterEach(resetMenuRoutes)

  it('仅分配字典管理时仍能打开数据页，退出后移除两个路由', () => {
    expect(router.resolve('/system/dict-data/5').name).toBe('pendingMenu')
    addMenuRoutes([dictMenu])
    expect(router.resolve({ name: 'SystemDict' }).path).toBe('/system/dict')
    expect(router.resolve('/system/dict-data/5').params.dictId).toBe('5')
    resetMenuRoutes()
    expect(router.hasRoute('SystemDict')).toBe(false)
    expect(router.hasRoute('DictData')).toBe(false)
  })

  it('已分配隐藏菜单时使用配置的路径，重复初始化不会重复注册', () => {
    const dataMenu = {
      ...dictMenu, menuId: 106, menuName: '字典数据', visible: '1',
      component: 'system/dict/data', path: '/system/custom/:dictId',
    }
    addMenuRoutes([dictMenu, dataMenu])
    addMenuRoutes([dictMenu, dataMenu])
    expect(router.resolve({ name: 'DictData', params: { dictId: 9 } }).path).toBe('/system/custom/9')
    expect(router.getRoutes().filter((item) => item.name === 'DictData')).toHaveLength(1)
  })
})
