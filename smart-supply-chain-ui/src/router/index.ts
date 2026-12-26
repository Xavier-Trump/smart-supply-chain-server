import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import type { Component } from 'vue'
import type { MenuItem } from '../types/api'
import Layout from '../layout/index.vue'
import DashboardView from '../views/dashboard/index.vue'
import LoginView from '../views/login/index.vue'

// 字典类型和数据页相互跳转，路由名称不受菜单自定义名称影响
const dictRouteNames: Record<string, string> = {
  'system/dict/index': 'SystemDict',
  'system/dict/data': 'DictData',
}

const componentMap: Record<string, () => Promise<{ default: Component }>> = {
  'system/user/index': () => import('../views/system/user/index.vue'),
  'system/role/index': () => import('../views/system/role/index.vue'),
  'system/menu/index': () => import('../views/system/menu/index.vue'),
  'system/dept/index': () => import('../views/system/dept/index.vue'),
  'system/post/index': () => import('../views/system/post/index.vue'),
  'system/dict/index': () => import('../views/system/dict/index.vue'),
  'system/dict/data': () => import('../views/system/dict/data.vue'),
  'system/config/index': () => import('../views/system/config/index.vue'),
  'system/notice/index': () => import('../views/system/notice/index.vue'),
  'monitor/logininfor/index': () => import('../views/monitor/logininfor/index.vue'),
  'monitor/operlog/index': () => import('../views/monitor/operlog/index.vue'),
  'monitor/online/index': () => import('../views/monitor/online/index.vue'),
  'flowable/form/index': () => import('../views/flowable/form/index.vue'),
  'flowable/form/design': () => import('../views/flowable/form/design.vue'),
  'flowable/form/deploy': () => import('../views/flowable/form/deploy.vue'),
  'flowable/definition/index': () => import('../views/flowable/definition/index.vue'),
  'flowable/start/index': () => import('../views/flowable/start/index.vue'),
  'flowable/task/todo/index': () => import('../views/flowable/task/todo/index.vue'),
  'flowable/task/finished/index': () => import('../views/flowable/task/finished/index.vue'),
  'flowable/task/myProcess/index': () => import('../views/flowable/task/myProcess/index.vue'),
  'flowable/task/detail/index': () => import('../views/flowable/task/detail/index.vue'),
  'system/expression/index': () => import('../views/system/expression/index.vue'),
  'system/listener/index': () => import('../views/system/listener/index.vue'),
}

const rootRoute: RouteRecordRaw = {
  path: '/',
  name: 'root',
  component: Layout,
  children: [
    {
      path: '',
      name: 'dashboard',
      component: DashboardView,
      meta: { title: '工作台' },
    },
    {
      path: 'user/profile',
      name: 'UserProfile',
      component: () => import('../views/system/user/profile/index.vue'),
      meta: { title: '个人中心' },
    },
  ],
}

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', name: 'login', component: LoginView, meta: { public: true } },
    rootRoute,
    // 首次刷新时动态菜单尚未注册，导航守卫获取菜单后再匹配目标地址
    { path: '/:pathMatch(.*)*', name: 'pendingMenu', component: DashboardView },
  ],
})

const addedRouteNames = new Set<string>()

function joinPath(parentPath: string, path: string): string {
  if (path.startsWith('/')) {
    return path
  }
  return `/${[parentPath, path].filter(Boolean).join('/').replace(/^\/+|\/+$/g, '')}`
}

function collectPageMenus(menus: MenuItem[], parentPath = ''): Array<{ menu: MenuItem; path: string }> {
  return menus.flatMap((menu) => {
    const path = joinPath(parentPath, menu.path)
    const current = menu.menuType === 'C' && menu.component ? [{ menu, path }] : []
    return current.concat(collectPageMenus(menu.children || [], path))
  })
}

export function addMenuRoutes(menus: MenuItem[]) {
  for (const { menu, path } of collectPageMenus(menus)) {
    const component = componentMap[menu.component]
    if (!component) {
      continue
    }
    const name = dictRouteNames[menu.component] || menu.routeName || `menu-${menu.menuId}`
    if (addedRouteNames.has(name)) {
      continue
    }
    router.addRoute('root', {
      path: path.replace(/^\//, ''),
      name,
      component,
      meta: { title: menu.menuName },
    })
    addedRouteNames.add(name)
  }
  // 字典类型和数据共用列表权限，角色可能只分配了可见的字典管理菜单
  if (router.hasRoute('SystemDict') && !router.hasRoute('DictData')) {
    router.addRoute('root', {
      path: 'system/dict-data/:dictId',
      name: 'DictData',
      component: () => import('../views/system/dict/data.vue'),
      meta: { title: '字典数据' },
    })
    addedRouteNames.add('DictData')
  }
}

export function resetMenuRoutes() {
  for (const name of addedRouteNames) {
    router.removeRoute(name)
  }
  addedRouteNames.clear()
}
