import { createApp } from 'vue'
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import './style.css'
import App from './App.vue'
import { router } from './router'
import { pinia } from './stores'
import { useUserStore } from './stores/user'

router.beforeEach(async (to) => {
  if (to.meta.public) {
    return true
  }
  if (!localStorage.getItem('token')) {
    return { path: '/login', query: { redirect: to.fullPath } }
  }
  const userStore = useUserStore(pinia)
  const needsRouteInitialization = !userStore.initialized
  try {
    await userStore.initialize()
    if (needsRouteInitialization && to.matched.length === 0) {
      return to.fullPath
    }
    if (to.matched.length === 0) {
      return '/'
    }
    return true
  } catch {
    localStorage.removeItem('token')
    return { path: '/login', query: { redirect: to.fullPath } }
  }
})

createApp(App).use(pinia).use(router).use(ElementPlus).mount('#app')
