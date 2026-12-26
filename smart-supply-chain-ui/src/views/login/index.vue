<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { Lock, User } from '@element-plus/icons-vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { getCaptcha } from '../../api/auth'
import { useUserStore } from '../../stores/user'
import { localeToggleLabel, localeToggleTitle, t, toggleLocale } from '../../utils/locale'

const router = useRouter()
const route = useRoute()
const userStore = useUserStore()
const formRef = ref<FormInstance>()
const submitting = ref(false)
const captchaEnabled = ref(true)
const captchaImage = ref('')
const form = reactive({ username: 'admin', password: 'admin123', code: '', uuid: '' })
const rules = computed<FormRules<typeof form>>(() => ({
  username: [{ required: true, message: t('login.usernameRequired'), trigger: 'blur' }],
  password: [{ required: true, message: t('login.passwordRequired'), trigger: 'blur' }],
  code: [{ required: true, message: t('login.captchaRequired'), trigger: 'blur' }],
}))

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
    ElMessage.error(t('login.captchaLoadFailed'))
  }
})
</script>

<template>
  <main class="login-page">
    <section class="login-panel">
      <div class="login-intro">
        <button
          class="locale-toggle"
          type="button"
          :aria-label="localeToggleTitle"
          :title="localeToggleTitle"
          @click="toggleLocale"
        >
          {{ localeToggleLabel }}
        </button>
        <div class="brand-lockup">
          <img class="brand-logo" src="/dog.svg" alt="" draggable="false" />
          <p class="eyebrow">{{ t('login.eyebrow') }}</p>
        </div>
        <h1>{{ t('login.title') }}</h1>
        <p class="login-description">{{ t('login.description') }}</p>
      </div>
      <el-form ref="formRef" class="login-form" :model="form" :rules="rules" @keyup.enter="submit">
        <h2>{{ t('login.heading') }}</h2>
        <el-form-item prop="username">
          <el-input v-model="form.username" :prefix-icon="User" :placeholder="t('login.username')" size="large" />
        </el-form-item>
        <el-form-item prop="password">
          <el-input v-model="form.password" :prefix-icon="Lock" type="password" show-password :placeholder="t('login.password')" size="large" />
        </el-form-item>
        <el-form-item v-if="captchaEnabled" prop="code">
          <div class="captcha-row">
            <el-input v-model="form.code" :placeholder="t('login.captcha')" size="large" />
            <button class="captcha" type="button" :aria-label="t('login.refreshCaptcha')" @click="loadCaptcha">
              <img :src="captchaImage" :alt="t('login.captcha')" />
            </button>
          </div>
        </el-form-item>
        <el-button class="login-button" type="primary" size="large" :loading="submitting" @click="submit">{{ t('login.submit') }}</el-button>
      </el-form>
    </section>
  </main>
</template>

<style scoped>
.login-page { min-height: 100vh; display: grid; place-items: center; padding: 24px; background: #eaf0ee; }
.login-panel { width: min(900px, 100%); min-height: 470px; display: grid; grid-template-columns: 1.1fr .9fr; overflow: hidden; background: #fff; border: 1px solid #cfdcd8; border-radius: 6px; box-shadow: 0 18px 45px rgba(31, 64, 62, .16); }
.login-intro { position: relative; padding: 56px; color: #fff; background: #1d4a49; }
.locale-toggle { position: absolute; top: 24px; right: 24px; min-width: 42px; height: 30px; padding: 0 10px; border: 1px solid rgba(255, 255, 255, .42); border-radius: 4px; background: rgba(255, 255, 255, .08); color: #fff; cursor: pointer; font: inherit; font-size: 13px; font-weight: 600; }
.locale-toggle:hover { border-color: rgba(255, 255, 255, .8); background: rgba(255, 255, 255, .16); }
.locale-toggle:focus-visible { outline: 2px solid #f3b36e; outline-offset: 2px; }
.brand-lockup { display: flex; align-items: center; gap: 18px; margin-bottom: 32px; }
.brand-logo { flex: 0 0 80px; width: 80px; height: 80px; display: block; object-fit: contain; }
.eyebrow { margin: 0; font-size: 12px; font-weight: 600; line-height: 1.45; letter-spacing: .08em; color: #b9d8d3; }
h1 { margin: 0 0 16px; font-size: clamp(30px, 3.1vw, 36px); line-height: 1.3; }
.login-description { margin: 0; color: #c7dbd7; line-height: 1.7; }
.login-form { align-self: center; padding: 48px; }
h2 { margin: 0 0 32px; color: #213d3b; font-size: 24px; }
.captcha-row { display: grid; grid-template-columns: 1fr 120px; gap: 10px; width: 100%; }
.captcha { height: 40px; padding: 0; overflow: hidden; background: #f4f7f6; border: 1px solid #d2dfdc; border-radius: 4px; cursor: pointer; }
.captcha img { width: 100%; height: 100%; object-fit: contain; }
.login-button { width: 100%; }
@media (max-width: 720px) {
  .login-page { padding: 16px; }
  .login-panel { grid-template-columns: 1fr; min-height: 0; }
  .login-intro { min-height: 220px; padding: 64px 24px 28px; }
  .locale-toggle { top: 16px; right: 16px; min-width: 38px; padding: 0 8px; }
  .brand-lockup { gap: 14px; margin-bottom: 24px; }
  .brand-logo { flex-basis: 64px; width: 64px; height: 64px; }
  .eyebrow { font-size: 10px; letter-spacing: .06em; }
  h1 { font-size: 26px; }
  .login-form { padding: 28px 24px 32px; }
}
@media (prefers-color-scheme: dark) {
  .login-page { background: #0e2526; }
  .login-intro { background: #163536; }
  .login-panel { border-color: #345253; }
}
</style>
