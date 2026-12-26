import { ref, watch, computed } from 'vue'

export type LocaleCode = 'zh-CN' | 'en'

const STORAGE_KEY = 'smart-supply-chain:locale'

const messages = {
  'brand.name': { 'zh-CN': '智慧供应链', en: 'Smart Supply Chain' },
  'nav.workbench': { 'zh-CN': '工作台', en: 'Workbench' },
  'nav.profile': { 'zh-CN': '个人中心', en: 'Profile' },
  'nav.logout': { 'zh-CN': '退出登录', en: 'Sign out' },
  'locale.switchToEnglish': { 'zh-CN': '切换为英文', en: 'Switch to English' },
  'locale.switchToChinese': { 'zh-CN': '切换为中文', en: 'Switch to Chinese' },
  'login.eyebrow': { 'zh-CN': 'SUPPLY CHAIN PLATFORM', en: 'SUPPLY CHAIN PLATFORM' },
  'login.title': { 'zh-CN': '智慧供应链管理系统', en: 'Smart Supply Chain Management System' },
  'login.description': {
    'zh-CN': '统一管理供应链业务与系统权限',
    en: 'Manage supply chain operations and access permissions in one place.',
  },
  'login.heading': { 'zh-CN': '登录', en: 'Sign in' },
  'login.username': { 'zh-CN': '账号', en: 'Username' },
  'login.password': { 'zh-CN': '密码', en: 'Password' },
  'login.captcha': { 'zh-CN': '验证码', en: 'Verification code' },
  'login.refreshCaptcha': { 'zh-CN': '刷新验证码', en: 'Refresh verification code' },
  'login.submit': { 'zh-CN': '登录系统', en: 'Sign in to system' },
  'login.usernameRequired': { 'zh-CN': '请输入账号', en: 'Please enter your username' },
  'login.passwordRequired': { 'zh-CN': '请输入密码', en: 'Please enter your password' },
  'login.captchaRequired': { 'zh-CN': '请输入验证码', en: 'Please enter the verification code' },
  'login.captchaLoadFailed': { 'zh-CN': '验证码加载失败', en: 'Failed to load verification code' },
} as const

type MessageKey = keyof typeof messages

const systemLabelTranslations: Record<string, string> = {
  工作台: 'Workbench',
  个人中心: 'Profile',
  系统管理: 'System Management',
  系统监控: 'System Monitoring',
  服务器监控: 'Server Monitoring',
  缓存管理: 'Cache Management',
  定时任务: 'Scheduled Jobs',
  任务日志: 'Job Logs',
  系统工具: 'System Tools',
  代码生成: 'Code Generator',
  用户管理: 'User Management',
  角色管理: 'Role Management',
  菜单管理: 'Menu Management',
  部门管理: 'Department Management',
  岗位管理: 'Position Management',
  字典管理: 'Dictionary Management',
  字典数据: 'Dictionary Data',
  参数设置: 'Parameter Settings',
  通知公告: 'Announcements',
  在线用户: 'Online Users',
  操作日志: 'Operation Logs',
  登录日志: 'Login Logs',
  流程管理: 'Process Management',
  表单管理: 'Form Management',
  表单设计: 'Form Designer',
  表单挂载: 'Form Binding',
  流程定义: 'Process Definitions',
  发起流程: 'Start Process',
  我的待办: 'My Tasks',
  我的已办: 'Completed Tasks',
  我发起的: 'My Processes',
  流程详情: 'Process Details',
  流程表达式: 'Process Expressions',
  流程监听器: 'Process Listeners',
}

function readStoredLocale(): LocaleCode {
  if (typeof window === 'undefined') return 'zh-CN'
  try {
    const stored = window.localStorage.getItem(STORAGE_KEY)
    return stored === 'en' || stored === 'zh-CN' ? stored : 'zh-CN'
  } catch {
    return 'zh-CN'
  }
}

export const locale = ref<LocaleCode>(readStoredLocale())

watch(locale, (value) => {
  if (typeof window !== 'undefined') {
    try {
      window.localStorage.setItem(STORAGE_KEY, value)
    } catch {
      // 浏览器限制本地存储时，当前页面仍能切换语言。
    }
  }
  if (typeof document !== 'undefined') {
    document.documentElement.lang = value
    document.title = messages['login.title'][value]
  }
}, { immediate: true })

export function toggleLocale() {
  locale.value = locale.value === 'zh-CN' ? 'en' : 'zh-CN'
}

export function t(key: MessageKey) {
  return messages[key][locale.value]
}

export function translateSystemLabel(label: string) {
  if (locale.value !== 'en') return label
  return Object.hasOwn(systemLabelTranslations, label) ? systemLabelTranslations[label]! : label
}

export const localeToggleLabel = computed(() => locale.value === 'zh-CN' ? 'EN' : '中文')
export const localeToggleTitle = computed(() => locale.value === 'zh-CN'
  ? t('locale.switchToEnglish')
  : t('locale.switchToChinese'))
