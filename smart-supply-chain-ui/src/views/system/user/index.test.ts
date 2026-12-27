import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { ElMessage } from 'element-plus'
import type { ApiResponse, PageResponse, SystemUser } from '../../../types/api'
import { useUserStore } from '../../../stores/user'
import { apiRequest } from '../../../utils/request'
import UserPage from './index.vue'

vi.mock('../../../utils/request', () => ({ apiRequest: vi.fn() }))

// Node 直接加载 async-validator 时默认导出多一层，使用已打包的 Element Plus 执行真实表单校验
const { default: ElementPlus } = await vi.importActual<typeof import('element-plus')>('element-plus/dist/index.full.mjs')

enableAutoUnmount(afterEach)
const request = vi.mocked(apiRequest)

const admin: SystemUser = {
  userId: 1,
  userName: 'admin',
  nickName: '管理员',
  deptId: 1,
  email: 'admin@example.test',
  phonenumber: '13800000000',
  sex: '0',
  status: '0',
}

const operator: SystemUser = {
  userId: 2,
  userName: 'operator',
  nickName: '操作员',
  deptId: 3,
  email: 'operator@example.test',
  phonenumber: '13900000000',
  sex: '1',
  status: '0',
  remark: '仓库操作员',
}

function listResponse(rows: SystemUser[]): PageResponse<SystemUser> {
  return { code: 200, msg: '', rows, total: rows.length }
}

function detailResponse(user: SystemUser): ApiResponse<{ user: SystemUser | null }> {
  return { code: 200, msg: '', data: { user } }
}

function successResponse(): ApiResponse<null> {
  return { code: 200, msg: '', data: null }
}

function mountPage(permissions: string[]) {
  const pinia = createPinia()
  useUserStore(pinia).profile = {
    user: { userId: 7, userName: 'tester', nickName: '测试用户' },
    roles: [],
    permissions,
  }
  return mount(UserPage, {
    attachTo: document.body,
    global: { plugins: [pinia, ElementPlus] },
  })
}

function buttons(wrapper: VueWrapper, label: string) {
  return wrapper.findAll('button').filter((item) => item.text().trim() === label)
}

function button(wrapper: VueWrapper, label: string) {
  const target = buttons(wrapper, label)[0]
  if (!target) throw new Error(`找不到按钮：${label}`)
  return target
}

function dialog(wrapper: VueWrapper, title: string) {
  const target = wrapper.findAllComponents({ name: 'ElDialog' }).find((item) => item.props('title') === title)
  if (!target) throw new Error(`找不到对话框：${title}`)
  return target
}

function dialogButton(wrapper: VueWrapper, title: string, label: string) {
  const target = dialog(wrapper, title).findAll('button').find((item) => item.text().trim() === label)
  if (!target) throw new Error(`找不到对话框按钮：${label}`)
  return target
}

function formItemInput(wrapper: VueWrapper, title: string, label: string) {
  const form = dialog(wrapper, title).find('form')
  const item = form.findAll('.el-form-item').find((node) => node.find('.el-form-item__label').text().trim() === label)
  if (!item) throw new Error(`找不到表单项：${label}`)
  return item.get('input')
}

beforeEach(() => {
  vi.stubGlobal('ResizeObserver', class {
    observe() {}
    unobserve() {}
    disconnect() {}
  })
  request.mockReset()
  vi.spyOn(ElMessage, 'success').mockImplementation(() => ({ close: vi.fn() }))
})

afterEach(() => {
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
  request.mockReset()
  document.body.innerHTML = ''
})

describe('用户管理页面', () => {
  it('只有具备重置密码权限时才向非超管用户展示入口', async () => {
    request.mockImplementation(async ({ url }) => {
      if (url === '/system/user/list') return listResponse([admin, operator])
      throw new Error(`意外请求：${url}`)
    })

    const withoutPermission = mountPage(['system:user:edit', 'system:user:remove'])
    await flushPromises()
    expect(buttons(withoutPermission, '重置密码')).toHaveLength(0)
    withoutPermission.unmount()

    const wrapper = mountPage(['system:user:resetPwd'])
    await flushPromises()
    expect(buttons(wrapper, '重置密码')).toHaveLength(1)

    await button(wrapper, '重置密码').trigger('click')
    await flushPromises()
    const resetDialog = dialog(wrapper, '重置密码')
    expect(resetDialog.props('modelValue')).toBe(true)
    expect(resetDialog.text()).toContain('operator')
    expect(resetDialog.text()).not.toContain('admin')
  })

  it('编辑用户时隐藏密码字段，普通更新不提交 password', async () => {
    request.mockImplementation(async ({ url, method }) => {
      if (url === '/system/user/list') return listResponse([operator])
      if (url === '/system/user/2') return detailResponse(operator)
      if (url === '/system/user' && method === 'put') return successResponse()
      throw new Error(`意外请求：${method} ${url}`)
    })

    const wrapper = mountPage(['system:user:edit'])
    await flushPromises()
    await button(wrapper, '编辑').trigger('click')
    await flushPromises()

    const editDialog = dialog(wrapper, '编辑用户')
    expect(editDialog.findAll('input[type="password"]')).toHaveLength(0)

    await dialogButton(wrapper, '编辑用户', '确定').trigger('click')
    await flushPromises()
    const updateCall = request.mock.calls.find(([config]) => config.url === '/system/user' && config.method === 'put')
    expect(updateCall).toBeDefined()
    expect(updateCall?.[0].data).toEqual(operator)
    expect(updateCall?.[0].data).not.toHaveProperty('password')
    expect(ElMessage.success).toHaveBeenCalledWith('保存成功')
  })

  it('新增用户仍保留密码字段并校验 UTF-8 字节长度', async () => {
    request.mockImplementation(async ({ url, method }) => {
      if (url === '/system/user/list') return listResponse([operator])
      if (url === '/system/user' && method === 'post') return successResponse()
      throw new Error(`意外请求：${method} ${url}`)
    })

    const wrapper = mountPage(['system:user:add'])
    await flushPromises()
    await button(wrapper, '新增用户').trigger('click')
    await flushPromises()

    const addDialog = dialog(wrapper, '新增用户')
    expect(addDialog.find('input[placeholder="请输入 5–20 字节的密码"]').exists()).toBe(true)
    const passwordInput = addDialog.get('input[placeholder="请输入 5–20 字节的密码"]')
    await formItemInput(wrapper, '新增用户', '用户名称').setValue('newuser')
    await formItemInput(wrapper, '新增用户', '用户昵称').setValue('新用户')

    await dialogButton(wrapper, '新增用户', '确定').trigger('click')
    await vi.waitFor(() => expect(addDialog.text()).toContain('请输入密码'))
    await flushPromises()
    expect(request).toHaveBeenCalledTimes(1)

    await passwordInput.setValue('一二三四五六七')
    await dialogButton(wrapper, '新增用户', '确定').trigger('click')
    await vi.waitFor(() => expect(addDialog.text()).toContain('密码长度必须为 5–20 字节'))
    await flushPromises()
    expect(request).toHaveBeenCalledTimes(1)

    await passwordInput.setValue('Abc12')
    await dialogButton(wrapper, '新增用户', '确定').trigger('click')
    await flushPromises()
    expect(request).toHaveBeenCalledWith({
      method: 'post',
      url: '/system/user',
      data: expect.objectContaining({ userName: 'newuser', nickName: '新用户', password: 'Abc12' }),
    })
  })

  it('独立重置密码按 UTF-8 字节校验，成功后提示、关闭并清空密码', async () => {
    request.mockImplementation(async ({ url, method }) => {
      if (url === '/system/user/list') return listResponse([admin, operator])
      if (url === '/system/user/resetPwd' && method === 'put') return successResponse()
      throw new Error(`意外请求：${method} ${url}`)
    })

    const wrapper = mountPage(['system:user:resetPwd'])
    await flushPromises()
    await button(wrapper, '重置密码').trigger('click')
    await flushPromises()

    const resetDialog = dialog(wrapper, '重置密码')
    const passwordInput = resetDialog.get('input[placeholder="请输入 5–20 字节的新密码"]')
    expect((passwordInput.element as HTMLInputElement).value).toBe('')

    await dialogButton(wrapper, '重置密码', '确定').trigger('click')
    await vi.waitFor(() => expect(resetDialog.text()).toContain('请输入新密码'))
    await flushPromises()
    expect(request).toHaveBeenCalledTimes(1)

    await passwordInput.setValue('一二三四五六七')
    await dialogButton(wrapper, '重置密码', '确定').trigger('click')
    await vi.waitFor(() => expect(resetDialog.text()).toContain('密码长度必须为 5–20 字节'))
    await flushPromises()
    expect(request).toHaveBeenCalledTimes(1)

    await passwordInput.setValue('一二三四五六')
    await dialogButton(wrapper, '重置密码', '确定').trigger('click')
    await flushPromises()
    expect(request).toHaveBeenCalledTimes(2)
    expect(request).toHaveBeenLastCalledWith({
      method: 'put',
      url: '/system/user/resetPwd',
      data: { userId: 2, password: '一二三四五六' },
    })
    expect(ElMessage.success).toHaveBeenCalledWith('密码重置成功')
    expect(resetDialog.props('modelValue')).toBe(false)
    expect((passwordInput.element as HTMLInputElement).value).toBe('')
  })

  it('重置密码失败时保留弹窗和输入，并可重试成功', async () => {
    let resetAttempts = 0
    request.mockImplementation(async ({ url, method }) => {
      if (url === '/system/user/list') return listResponse([operator])
      if (url === '/system/user/resetPwd' && method === 'put') {
        resetAttempts += 1
        if (resetAttempts === 1) throw new Error('模拟网络异常')
        return successResponse()
      }
      throw new Error(`意外请求：${method} ${url}`)
    })

    const wrapper = mountPage(['system:user:resetPwd'])
    await flushPromises()
    await button(wrapper, '重置密码').trigger('click')
    await flushPromises()
    const resetDialog = dialog(wrapper, '重置密码')
    const passwordInput = resetDialog.get('input[placeholder="请输入 5–20 字节的新密码"]')
    await passwordInput.setValue('Retry123')

    await dialogButton(wrapper, '重置密码', '确定').trigger('click')
    await flushPromises()
    expect(resetAttempts).toBe(1)
    expect(resetDialog.props('modelValue')).toBe(true)
    expect((passwordInput.element as HTMLInputElement).value).toBe('Retry123')
    expect(ElMessage.success).not.toHaveBeenCalled()

    await dialogButton(wrapper, '重置密码', '确定').trigger('click')
    await flushPromises()
    expect(resetAttempts).toBe(2)
    expect(ElMessage.success).toHaveBeenCalledWith('密码重置成功')
    expect(resetDialog.props('modelValue')).toBe(false)
  })

  it('空状态按启用展示且加载时不改状态，点击开关后才调用 changeStatus', async () => {
    request.mockImplementation(async ({ url, method }) => {
      if (url === '/system/user/list') return listResponse([{ ...operator, status: '' }])
      if (url === '/system/user/changeStatus' && method === 'put') return successResponse()
      throw new Error(`意外请求：${method} ${url}`)
    })

    const wrapper = mountPage(['system:user:edit'])
    await flushPromises()
    expect(request).toHaveBeenCalledTimes(1)
    expect(request).toHaveBeenCalledWith({
      method: 'get',
      url: '/system/user/list',
      params: expect.any(Object),
    })

    const statusSwitch = wrapper.get('.el-switch')
    expect(statusSwitch.get('input[role="switch"]').attributes('aria-checked')).toBe('true')

    await statusSwitch.trigger('click')
    await flushPromises()
    expect(request).toHaveBeenCalledTimes(2)
    expect(request).toHaveBeenLastCalledWith({
      method: 'put',
      url: '/system/user/changeStatus',
      data: { userId: 2, status: '1' },
    })
    expect(ElMessage.success).toHaveBeenCalledWith('状态已更新')
  })
})
