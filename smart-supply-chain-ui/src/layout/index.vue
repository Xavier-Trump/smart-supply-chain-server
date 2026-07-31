<script setup lang="ts">
import { computed, ref } from 'vue'
import { Fold, Expand, HomeFilled, SwitchButton } from '@element-plus/icons-vue'
import { useRoute, useRouter } from 'vue-router'
import SidebarMenu from '../components/SidebarMenu.vue'
import { useUserStore } from '../stores/user'

const isCollapsed = ref(false)
const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const activePath = computed(() => route.path)
const pageTitle = computed(() => String(route.meta.title || '工作台'))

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
        <el-button class="collapse-button" text :icon="isCollapsed ? Expand : Fold" @click="isCollapsed = !isCollapsed" />
        <div class="page-heading">{{ pageTitle }}</div>
        <el-dropdown trigger="click">
          <button class="profile-trigger">
            <span class="avatar">{{ userStore.displayName.slice(0, 1) }}</span>
            <span>{{ userStore.displayName }}</span>
          </button>
          <template #dropdown>
            <el-dropdown-menu>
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
.avatar { width: 30px; height: 30px; display: grid; place-items: center; border-radius: 50%; background: #f3c78b; color: #563510; font-weight: 700; }
.content { padding: 20px 24px 32px; }
@media (max-width: 720px) { .sidebar { width: 64px !important; } .brand-name { display: none; } .content { padding: 14px; } }
</style>
