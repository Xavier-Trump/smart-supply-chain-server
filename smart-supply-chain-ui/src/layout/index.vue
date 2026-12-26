<script setup lang="ts">
import { computed, onBeforeUnmount, onErrorCaptured, ref } from 'vue'
import { Fold, Expand, HomeFilled, SwitchButton, User } from '@element-plus/icons-vue'
import { useRoute, useRouter } from 'vue-router'
import { avatarUrl } from '../api/profile'
import SidebarMenu from '../components/SidebarMenu.vue'
import { useUserStore } from '../stores/user'
import { BusinessError } from '../utils/request'

// 窄屏使用菜单自身的折叠模式，保留子菜单弹出导航
const narrowScreen = window.matchMedia('(max-width: 720px)')
const compact = ref(narrowScreen.matches)
const collapsed = ref(false)
const isCollapsed = computed(() => compact.value || collapsed.value)
function updateScreen(event: MediaQueryListEvent) {
  compact.value = event.matches
}
narrowScreen.addEventListener('change', updateScreen)
onBeforeUnmount(() => narrowScreen.removeEventListener('change', updateScreen))

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const avatar = computed(() => avatarUrl(userStore.profile?.user.avatar))
const activePath = computed(() => route.name === 'DictData' ? '/system/dict' : route.path)
const pageTitle = computed(() => String(route.meta.title || '工作台'))

// 请求拦截器已显示业务错误，保留页面状态供用户修正后重试
onErrorCaptured((error) => {
  if (error instanceof BusinessError) return false
})

function navigate(path: string) {
  router.push(path)
}
</script>

<template>
  <el-container class="application-shell">
    <el-aside class="sidebar" :width="isCollapsed ? '64px' : '224px'">
      <div class="brand">
        <span class="brand-mark">SC</span>
        <span v-show="!isCollapsed" class="brand-name">智慧供应链</span>
      </div>
      <el-menu class="menu" :default-active="activePath" :collapse="isCollapsed" :collapse-transition="false" @select="navigate">
        <el-menu-item index="/">
          <el-icon><HomeFilled /></el-icon>
          <span>工作台</span>
        </el-menu-item>
        <SidebarMenu :menus="userStore.menus" />
      </el-menu>
    </el-aside>
    <el-container>
      <el-header class="header">
        <el-button v-if="!compact" class="collapse-button" text :icon="collapsed ? Expand : Fold" @click="collapsed = !collapsed" />
        <div class="page-heading">{{ pageTitle }}</div>
        <el-dropdown trigger="click">
          <button class="profile-trigger" :aria-label="userStore.displayName">
            <el-avatar class="avatar" :size="30" :src="avatar">{{ userStore.displayName.slice(0, 1) }}</el-avatar>
            <span v-if="!compact">{{ userStore.displayName }}</span>
          </button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item :icon="User" @click="navigate('/user/profile')">个人中心</el-dropdown-item>
              <el-dropdown-item :icon="SwitchButton" @click="userStore.logout">退出登录</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </el-header>
      <el-main class="content">
        <router-view />
      </el-main>
    </el-container>
  </el-container>
</template>

<style scoped>
.application-shell { min-height: 100vh; background: #f4f7f8; }
.sidebar { background: #163536; overflow: hidden; transition: width .2s; }
.brand { height: 60px; display: flex; align-items: center; gap: 10px; padding: 0 18px; color: #fff; white-space: nowrap; }
.brand-mark { width: 28px; height: 28px; display: grid; place-items: center; background: #e47f32; color: #182d2d; font-size: 12px; font-weight: 800; border-radius: 4px; }
.brand-name { font-weight: 700; font-size: 17px; }
.menu { border-right: 0; background: transparent; --el-menu-bg-color: transparent; --el-menu-text-color: #bdd1ce; --el-menu-hover-bg-color: #245052; --el-menu-active-color: #ffffff; }
.header { height: 60px; display: flex; align-items: center; gap: 16px; padding: 0 24px; background: #fff; border-bottom: 1px solid #dce5e2; }
.collapse-button { font-size: 20px; color: #284a49; }
.page-heading { flex: 1; color: #1f3534; font-size: 16px; font-weight: 650; }
.profile-trigger { display: flex; align-items: center; gap: 8px; border: 0; background: transparent; color: #415756; cursor: pointer; font: inherit; }
.avatar { background: #f3c78b; color: #563510; font-weight: 700; }
.content { padding: 20px 24px 32px; }
@media (max-width: 720px) {
  .header { padding: 0 14px; }
  .page-heading { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .content { padding: 14px; }
}
</style>
