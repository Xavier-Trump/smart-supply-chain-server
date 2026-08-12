import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import type { Component } from 'vue'
import type { MenuItem } from '../types/api'
import Layout from '../layout/index.vue'
import DashboardView from '../views/dashboard/index.vue'
import LoginView from '../views/login/index.vue'

const componentMap: Record<string, () => Promise<{ default: Component }>> = {
  'system/user/index': () => import('../views/system/user/index.vue'),
  'system/role/index': () => import('../views/system/role/index.vue'),
  'system/menu/index': () => import('../views/system/menu/index.vue'),
  'flowable/form/index': () => import('../views/flowable/form/index.vue'),
  'flowable/form/design': () => import('../views/flowable/form/design.vue'),
  'flowable/form/deploy': () => import('../views/flowable/form/deploy.vue'),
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
  ],
}

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', name: 'login', component: LoginView, meta: { public: true } },
    rootRoute,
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
    const name = menu.routeName || `menu-${menu.menuId}`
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
}

export function resetMenuRoutes() {
  for (const name of addedRouteNames) {
    router.removeRoute(name)
  }
  addedRouteNames.clear()
}
