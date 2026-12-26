import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { ElMessage } from 'element-plus'
import { useUserStore } from '../../../../stores/user'
import { apiRequest } from '../../../../utils/request'
import Profile from './index.vue'

vi.mock('../../../../utils/request', () => ({ apiRequest: vi.fn() }))
enableAutoUnmount(afterEach)

// Node 直接加载 async-validator 时默认导出多一层，使用已打包的 Element Plus 执行真实表单校验
const { default: ElementPlus } = await vi.importActual<typeof import('element-plus')>('element-plus/dist/index.full.mjs')

/** 仅模拟请求结果，使用真实表单校验和 Pinia 登录状态 */
async function mountProfile() {
  const pinia = createPinia()
  const store = useUserStore(pinia)
  const user = { userId: 7, userName: 'fixture', nickName: '原昵称' }
  store.profile = { user, roles: [], permissions: [] }
  vi.mocked(apiRequest).mockResolvedValueOnce({
    code: 200, roleGroup: '测试角色', postGroup: '测试岗位',
    data: { ...user, email: 'profile@example.test', phonenumber: '13900000000', sex: '1', dept: { deptName: '测试部门' } },
  })
  const wrapper = mount(Profile, { attachTo: document.body, global: { plugins: [pinia, ElementPlus] } })
  await flushPromises()
  expect(apiRequest).toHaveBeenCalledExactlyOnceWith({ method: 'get', url: '/system/user/profile' })
  vi.mocked(apiRequest).mockClear()
  return { wrapper, store }
}

describe('个人中心', () => {
  beforeEach(() => {
    vi.stubGlobal('ResizeObserver', class { observe() {} unobserve() {} disconnect() {} })
    vi.spyOn(ElMessage, 'success').mockImplementation(() => ({ close: vi.fn() }))
  })

  afterEach(() => {
    vi.unstubAllGlobals()
    vi.restoreAllMocks()
    vi.mocked(apiRequest).mockReset()
  })

  it('只提交可编辑字段，保存成功后同步昵称并以新资料为重置基准', async () => {
    const { wrapper, store } = await mountProfile()
    const nickname = wrapper.get<HTMLInputElement>('input[placeholder="请输入用户昵称"]')
    const email = wrapper.get('input[placeholder="请输入邮箱地址"]')
    await nickname.setValue('新昵称')
    await email.setValue('updated@example.test')
    expect(store.displayName).toBe('原昵称')
    expect(wrapper.get('dl').text()).toContain('profile@example.test')

    vi.mocked(apiRequest).mockResolvedValueOnce({ code: 200 })
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(apiRequest).toHaveBeenCalledExactlyOnceWith({
      method: 'put', url: '/system/user/profile',
      data: { nickName: '新昵称', email: 'updated@example.test', phonenumber: '13900000000', sex: '1' },
    })
    expect(store.displayName).toBe('新昵称')
    expect(wrapper.get('dl').text()).toContain('updated@example.test')
    await nickname.setValue('未保存的昵称')
    await wrapper.get('form button[type="button"]').trigger('click')
    expect(nickname.element.value).toBe('新昵称')
  })

  it('两次新密码不同则阻止提交，校验通过后仅发送新旧密码并清空输入框', async () => {
    const { wrapper } = await mountProfile()
    await wrapper.get('#tab-password').trigger('click')
    await flushPromises()
    const form = wrapper.get('#pane-password form')
    const oldPassword = form.get('input[autocomplete="current-password"]')
    const newPassword = form.get('input[autocomplete="new-password"]')
    const confirmation = form.get('input[placeholder="请再次输入新密码"]')
    await oldPassword.setValue('FixtureOld1')
    await newPassword.setValue('FixtureNew2')
    await confirmation.setValue('FixtureTypo3')
    await form.trigger('submit')
    await flushPromises()
    expect(apiRequest).not.toHaveBeenCalled()
    await vi.waitFor(() => expect(form.text()).toContain('两次输入的密码不一致'))

    vi.mocked(apiRequest).mockResolvedValueOnce({ code: 200 })
    await confirmation.setValue('FixtureNew2')
    await form.trigger('submit')
    await flushPromises()
    expect(apiRequest).toHaveBeenCalledExactlyOnceWith({
      method: 'put', url: '/system/user/profile/updatePwd',
      data: { oldPassword: 'FixtureOld1', newPassword: 'FixtureNew2' },
    })
    expect(form.findAll('input').map((item) => item.element.value)).toEqual(['', '', ''])
  })
})
