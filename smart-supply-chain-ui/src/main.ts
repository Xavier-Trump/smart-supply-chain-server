import { createApp } from 'vue'
import { provideGlobalConfig } from 'element-plus'
import zhCn from 'element-plus/es/locale/lang/zh-cn'
import 'element-plus/dist/index.css'
import './style.css'
import App from './App.vue'
import { router } from './router'
import { pinia } from './stores'
import { useUserStore } from './stores/user'

// 其他标签页更换账号或退出时，重新按当前会话加载资料和菜单
window.addEventListener('storage', (event) => {
  if (event.storageArea === localStorage && (event.key === 'token' || event.key === null)) {
    location.reload()
  }
})

router.beforeEach(async (to) => {
  if (to.meta.public) {
    return true
  }
  const token = localStorage.getItem('token')
  if (!token) {
    return { path: '/login', query: { redirect: to.fullPath } }
  }
  const userStore = useUserStore(pinia)
  const needsRouteInitialization = !userStore.initialized
  try {
    await userStore.initialize()
    const currentToken = localStorage.getItem('token')
    if (currentToken !== token) {
      return currentToken ? false : { path: '/login', query: { redirect: to.fullPath } }
    }
    if (to.name === 'pendingMenu') {
      return needsRouteInitialization ? to.fullPath : '/'
    }
    return true
  } catch {
    const currentToken = localStorage.getItem('token')
    if (currentToken !== token && currentToken) {
      return false
    }
    if (currentToken === token) {
      localStorage.removeItem('token')
    }
    return { path: '/login', query: { redirect: to.fullPath } }
  }
})

const app = createApp(App)
provideGlobalConfig({ locale: zhCn }, app, true)
app.use(pinia).use(router).mount('#app')
