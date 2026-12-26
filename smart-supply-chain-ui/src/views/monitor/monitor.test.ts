import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createPinia } from 'pinia'
import ElementPlus, {
  ElButton, ElDatePicker, ElMessage, ElMessageBox, ElPagination, ElSelect, type MessageBoxData,
} from 'element-plus'
import { useUserStore } from '../../stores/user'
import { downloadFile } from '../../utils/download'
import { apiRequest } from '../../utils/request'
import LoginLog from './logininfor/index.vue'
import OperationLog from './operlog/index.vue'
import Online from './online/index.vue'

vi.mock('../../utils/request', () => ({ apiRequest: vi.fn() }))
vi.mock('../../utils/download', () => ({ downloadFile: vi.fn() }))
enableAutoUnmount(afterEach)

const request = vi.mocked(apiRequest)
const success = { code: 200, data: null }

/** 用固定响应模拟监控接口，保留页面、权限判断和 API 请求组装逻辑 */
async function mountMonitor(component: typeof LoginLog | typeof OperationLog | typeof Online, rows: object[], permissions = ['*:*:*']) {
  const pinia = createPinia()
  useUserStore(pinia).profile = {
    user: { userId: 7, userName: 'fixture', nickName: '测试用户' }, permissions, roles: [],
  }
  request.mockImplementation(async ({ url }) => {
    if (url?.startsWith('/system/dict/data/type/')) return { code: 200, data: [] }
    if (url?.endsWith('/list')) return { code: 200, rows, total: rows.length }
    throw new Error('意外的请求')
  })
  const wrapper = mount(component, { global: { plugins: [pinia, ElementPlus] } })
  await flushPromises()
  request.mockClear()
  return wrapper
}

function button(wrapper: VueWrapper, text: string) {
  const target = wrapper.findAllComponents(ElButton).find((item) => item.text() === text)
  if (!target) throw new Error('找不到按钮：' + text)
  return target
}

describe('系统监控', () => {
  beforeEach(() => {
    vi.stubGlobal('ResizeObserver', class { observe() {} unobserve() {} disconnect() {} })
    vi.spyOn(ElMessage, 'success').mockImplementation(() => ({ close: vi.fn() }))
    vi.spyOn(ElMessageBox, 'confirm').mockResolvedValue('confirm' as MessageBoxData)
  })

  afterEach(() => {
    vi.unstubAllGlobals()
    vi.restoreAllMocks()
    request.mockReset()
    vi.mocked(downloadFile).mockReset()
  })

  it('操作日志查询与导出使用相同的条件和排序，导出不携带分页参数', async () => {
    const wrapper = await mountMonitor(OperationLog, [])
    await wrapper.get('input[placeholder="操作人员"]').setValue('fixture')
    wrapper.getComponent(ElSelect).vm.$emit('update:modelValue', '0')
    wrapper.getComponent(ElDatePicker).vm.$emit('update:modelValue', ['2026-07-01', '2026-07-03'])
    wrapper.getComponent({ name: 'ElTable' }).vm.$emit('sort-change', { prop: 'costTime', order: 'descending' })
    await flushPromises()
    const filters = {
      operIp: '', title: '', operName: 'fixture', businessType: '0', status: '',
      orderByColumn: 'costTime', isAsc: 'descending',
      'params[beginTime]': '2026-07-01 00:00:00', 'params[endTime]': '2026-07-03 23:59:59',
    }
    expect(request).toHaveBeenCalledExactlyOnceWith({
      method: 'get', url: '/monitor/operlog/list', params: { ...filters, pageNum: 1, pageSize: 10 },
    })
    const file = new Blob(['fixture'])
    request.mockResolvedValueOnce(file)
    await button(wrapper, '导出').trigger('click')
    await flushPromises()
    expect(request).toHaveBeenLastCalledWith({ method: 'post', url: '/monitor/operlog/export', params: filters, responseType: 'blob' })
    expect(downloadFile).toHaveBeenCalledExactlyOnceWith(file, '操作日志.xlsx')
    await button(wrapper, '重置').trigger('click')
    await flushPromises()
    expect(request).toHaveBeenLastCalledWith({
      method: 'get', url: '/monitor/operlog/list',
      params: {
        operIp: '', title: '', operName: '', businessType: '', status: '',
        orderByColumn: '', isAsc: '', pageNum: 1, pageSize: 10,
      },
    })
  })

  it('登录日志仅单选时可解锁，批量删除使用日志编号', async () => {
    const rows = [{ infoId: 8, userName: 'user+1' }, { infoId: 12, userName: 'user+2' }]
    const wrapper = await mountMonitor(LoginLog, rows)
    const table = wrapper.getComponent({ name: 'ElTable' })
    expect(button(wrapper, '解锁').props('disabled')).toBe(true)
    table.vm.$emit('selection-change', [rows[0]])
    await flushPromises()
    request.mockResolvedValueOnce(success)
    await button(wrapper, '解锁').trigger('click')
    await flushPromises()
    expect(request).toHaveBeenCalledExactlyOnceWith({ method: 'get', url: '/monitor/logininfor/unlock/user%2B1' })

    table.vm.$emit('selection-change', rows)
    await flushPromises()
    expect(button(wrapper, '解锁').props('disabled')).toBe(true)
    request.mockResolvedValueOnce(success)
    await button(wrapper, '批量删除').trigger('click')
    await flushPromises()
    expect(request).toHaveBeenCalledWith({ method: 'delete', url: '/monitor/logininfor/8,12' })
    expect(request).toHaveBeenLastCalledWith(expect.objectContaining({ url: '/monitor/logininfor/list' }))
    expect(button(wrapper, '批量删除').props('disabled')).toBe(true)
  })

  it('取消清空后不发送请求，确认清空时调用全量清理接口', async () => {
    const wrapper = await mountMonitor(OperationLog, [], ['monitor:operlog:remove'])
    expect(wrapper.text()).not.toContain('导出')
    vi.mocked(ElMessageBox.confirm).mockRejectedValueOnce('cancel')
    await button(wrapper, '清空').trigger('click')
    await flushPromises()
    expect(request).not.toHaveBeenCalled()
    request.mockResolvedValueOnce(success)
    await button(wrapper, '清空').trigger('click')
    await flushPromises()
    expect(request).toHaveBeenCalledWith({ method: 'delete', url: '/monitor/operlog/clean' })
    expect(request).toHaveBeenLastCalledWith(expect.objectContaining({ url: '/monitor/operlog/list' }))
  })

  it('同名会话仅下线选中终端，末页清空后回到上一页', async () => {
    const sessions = Array.from({ length: 11 }, (_, index) => ({
      userName: 'fixture', tokenId: 'session-' + index, ipaddr: '192.0.2.' + (index + 1), loginTime: 1700000000000,
    }))
    const wrapper = await mountMonitor(Online, sessions)
    const pagination = wrapper.getComponent(ElPagination)
    pagination.vm.$emit('update:current-page', 2)
    await flushPromises()
    expect(wrapper.text()).toContain('192.0.2.11')
    expect(wrapper.getComponent({ name: 'ElTable' }).props('data')).toHaveLength(1)
    expect(request).not.toHaveBeenCalled()
    request.mockResolvedValueOnce(success).mockResolvedValueOnce({ code: 200, rows: sessions.slice(0, 10), total: 10 })
    await button(wrapper, '强制下线').trigger('click')
    await flushPromises()
    expect(request).toHaveBeenCalledTimes(2)
    expect(request).toHaveBeenNthCalledWith(1, { method: 'delete', url: '/monitor/online/session-10' })
    expect(request).toHaveBeenLastCalledWith({ method: 'get', url: '/monitor/online/list', params: { ipaddr: '', userName: '' } })
    expect(pagination.props('currentPage')).toBe(1)
    expect(wrapper.getComponent({ name: 'ElTable' }).props('data')).toHaveLength(10)
    expect(wrapper.text()).not.toContain('192.0.2.11')
  })
})
