<script setup lang="ts">
import { Menu as MenuIcon, Setting, User, UserFilled } from '@element-plus/icons-vue'
import type { MenuItem } from '../types/api'
import { translateSystemLabel } from '../utils/locale'

const props = defineProps<{
  menus: MenuItem[]
  parentPath?: string
}>()

const icons = {
  system: Setting,
  user: User,
  people: UserFilled,
}

function getPath(menu: MenuItem): string {
  if (menu.path.startsWith('/')) {
    return menu.path
  }
  return `/${[props.parentPath, menu.path].filter(Boolean).join('/').replace(/^\/+|\/+$/g, '')}`
}

function getIcon(icon: string) {
  return icons[icon as keyof typeof icons] || MenuIcon
}
</script>

<template>
  <template v-for="menu in menus" :key="menu.menuId">
    <el-sub-menu v-if="menu.children?.length && menu.visible === '0'" :index="getPath(menu)">
      <template #title>
        <el-icon><component :is="getIcon(menu.icon)" /></el-icon>
        <span>{{ translateSystemLabel(menu.menuName) }}</span>
      </template>
      <SidebarMenu :menus="menu.children" :parent-path="getPath(menu)" />
    </el-sub-menu>
    <el-menu-item v-else-if="menu.menuType === 'C' && menu.visible === '0'" :index="getPath(menu)">
      <el-icon><component :is="getIcon(menu.icon)" /></el-icon>
      <span>{{ translateSystemLabel(menu.menuName) }}</span>
    </el-menu-item>
  </template>
</template>
