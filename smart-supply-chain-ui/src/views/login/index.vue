<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { Lock, User } from '@element-plus/icons-vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { getCaptcha } from '../../api/auth'
import { useUserStore } from '../../stores/user'

const router = useRouter()
const route = useRoute()
const userStore = useUserStore()
const formRef = ref<FormInstance>()
const submitting = ref(false)
const captchaEnabled = ref(true)
const captchaImage = ref('')
const form = reactive({ username: 'admin', password: 'admin123', code: '', uuid: '' })
const rules: FormRules<typeof form> = {
  username: [{ required: true, message: '请输入账号', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }],
  code: [{ required: true, message: '请输入验证码', trigger: 'blur' }],
}

async function loadCaptcha() {
  const response = await getCaptcha()
  captchaEnabled.value = response.captchaEnabled
  form.uuid = response.uuid || ''
  form.code = ''
  captchaImage.value = response.img || ''
}

async function submit() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return
  submitting.value = true
  try {
    await userStore.login(form)
    await userStore.initialize()
    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : '/'
    await router.replace(redirect)
  } catch {
    if (captchaEnabled.value) await loadCaptcha()
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  try {
    await loadCaptcha()
  } catch {
    ElMessage.error('验证码加载失败')
  }
})
</script>

<template>
  <main class="login-page">
    <section class="login-panel">
      <div class="login-intro">
        <span class="brand-mark">SC</span>
        <p class="eyebrow">SUPPLY CHAIN PLATFORM</p>
        <h1>智慧供应链管理系统</h1>
        <p>统一管理供应链业务与系统权限</p>
      </div>
      <el-form ref="formRef" class="login-form" :model="form" :rules="rules" @keyup.enter="submit">
        <h2>登录</h2>
        <el-form-item prop="username">
          <el-input v-model="form.username" :prefix-icon="User" placeholder="账号" size="large" />
        </el-form-item>
        <el-form-item prop="password">
          <el-input v-model="form.password" :prefix-icon="Lock" type="password" show-password placeholder="密码" size="large" />
        </el-form-item>
        <el-form-item v-if="captchaEnabled" prop="code">
          <div class="captcha-row">
            <el-input v-model="form.code" placeholder="验证码" size="large" />
            <button class="captcha" type="button" aria-label="刷新验证码" @click="loadCaptcha"><img :src="captchaImage" alt="验证码" /></button>
          </div>
        </el-form-item>
        <el-button class="login-button" type="primary" size="large" :loading="submitting" @click="submit">登录系统</el-button>
      </el-form>
    </section>
  </main>
</template>

<style scoped>
.login-page { min-height: 100vh; display: grid; place-items: center; padding: 24px; background: #eaf0ee; }
.login-panel { width: min(900px, 100%); min-height: 470px; display: grid; grid-template-columns: 1.1fr .9fr; overflow: hidden; background: #fff; border: 1px solid #cfdcd8; border-radius: 6px; box-shadow: 0 18px 45px rgba(31, 64, 62, .16); }
.login-intro { padding: 62px 56px; color: #fff; background: #1d4a49; }
.brand-mark { width: 36px; height: 36px; display: grid; place-items: center; background: #e47f32; color: #1d3635; border-radius: 4px; font-weight: 800; }
.eyebrow { margin: 54px 0 14px; font-size: 12px; color: #a8cac4; }
h1 { margin: 0 0 14px; font-size: 32px; line-height: 1.3; }
.login-intro > p:last-child { color: #c7dbd7; }
.login-form { align-self: center; padding: 48px; }
h2 { margin: 0 0 32px; color: #213d3b; font-size: 24px; }
.captcha-row { display: grid; grid-template-columns: 1fr 120px; gap: 10px; width: 100%; }
.captcha { height: 40px; padding: 0; overflow: hidden; background: #f4f7f6; border: 1px solid #d2dfdc; border-radius: 4px; cursor: pointer; }
.captcha img { width: 100%; height: 100%; object-fit: contain; }
.login-button { width: 100%; }
@media (max-width: 720px) { .login-panel { grid-template-columns: 1fr; } .login-intro { min-height: 200px; padding: 32px; } .eyebrow { margin-top: 28px; } .login-form { padding: 32px; } }
</style>
