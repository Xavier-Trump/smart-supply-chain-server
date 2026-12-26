import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import type { Component } from 'vue'
import type { MenuItem } from '../types/api'

// 布局和登录页使用用户状态，延迟加载避免热更新时循环引用路由
const Layout = () => import('../layout/index.vue')
const LoginView = () => import('../views/login/index.vue')
const DashboardView = () => import('../views/dashboard/index.vue')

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
  'monitor/server/index': () => import('../views/monitor/server/index.vue'),
  'monitor/cache/index': () => import('../views/monitor/cache/index.vue'),
  'monitor/job/index': () => import('../views/monitor/job/index.vue'),
  'monitor/jobLog/index': () => import('../views/monitor/jobLog/index.vue'),
  'tool/gen/index': () => import('../views/tool/gen/index.vue'),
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

// 记录动态路由的移除句柄，账号切换时只清理本次菜单注册的页面
const menuRoutes = new Map<string, () => void>()
const staticPaths = new Set(router.getRoutes().map(route => normalizePath(route.path).toLowerCase()))

function normalizePath(path: string): string {
  const normalized = ('/' + path).replace(/\/{2,}/g, '/')
  return normalized.length > 1 ? normalized.replace(/\/+$/, '') : normalized
}

function joinPath(parentPath: string, path: string): string {
  if (path.startsWith('/')) {
    return path
  }
  return `/${[parentPath, path].filter(Boolean).join('/').replace(/^\/+|\/+$/g, '')}`
}

function collectPageMenus(
  menus: MenuItem[],
  parentPath = '',
): Array<{ menu: MenuItem; path: string }> {
  return menus.flatMap((menu) => {
    const path = joinPath(parentPath, menu.path)
    if (menu.status !== '0') {
      return []
    }
    if (menu.menuType === 'C') {
      return menu.component ? [{ menu, path }] : []
    }
    if (menu.menuType !== 'M') {
      return []
    }
    return collectPageMenus(menu.children || [], path)
  })
}

function registerMenuRoute(
  name: string,
  path: string,
  component: () => Promise<{ default: Component }>,
  title: string,
) {
  const normalizedPath = normalizePath(path)
  const key = normalizedPath.toLowerCase()
  if (router.hasRoute(name) || staticPaths.has(key) || menuRoutes.has(key)) return
  const removeRoute = router.addRoute('root', {
    path: normalizedPath.replace(/^\//, ''),
    name,
    component,
    meta: { title },
  })
  menuRoutes.set(key, removeRoute)
}

export function addMenuRoutes(menus: MenuItem[]) {
  for (const { menu, path } of collectPageMenus(menus)) {
    const component = componentMap[menu.component]
    if (!component) {
      continue
    }
    const name = dictRouteNames[menu.component] || menu.routeName || `menu-${menu.menuId}`
    registerMenuRoute(name, path, component, menu.menuName)
  }
  // 字典类型和数据共用列表权限，角色可能只分配了可见的字典管理菜单
  if (router.hasRoute('SystemDict') && !router.hasRoute('DictData')) {
    registerMenuRoute(
      'DictData',
      '/system/dict-data/:dictId',
      componentMap['system/dict/data']!,
      '字典数据',
    )
  }
}

export function resetMenuRoutes() {
  for (const removeRoute of menuRoutes.values()) removeRoute()
  menuRoutes.clear()
}
