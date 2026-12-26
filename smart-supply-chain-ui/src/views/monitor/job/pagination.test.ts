import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createPinia } from 'pinia'
import ElementPlus, { ElButton, ElPagination } from 'element-plus'
import type { PageResponse } from '../../../types/api'
import type { JobItem, JobLogItem } from '../../../api/job'
import { useUserStore } from '../../../stores/user'
import { apiRequest } from '../../../utils/request'
import Job from './index.vue'
import JobLog from '../jobLog/index.vue'

vi.mock('../../../utils/request', () => ({ apiRequest: vi.fn() }))
enableAutoUnmount(afterEach)

const request = vi.mocked(apiRequest)
const page = <T,>(rows: T[] = []): PageResponse<T> => ({ code: 200, msg: '', rows, total: 25 })
const job: JobItem = {
  jobId: 1, jobName: '缓存刷新', jobGroup: 'SYSTEM', invokeTarget: 'refreshDictCache',
  cronExpression: '0 0 2 * * ?', concurrent: '1', remark: '', status: '0',
}
const jobLog: JobLogItem = {
  jobLogId: 1, jobId: 1, jobName: job.jobName, jobGroup: job.jobGroup,
  invokeTarget: job.invokeTarget, jobMessage: '成功', status: 0, exceptionInfo: null, duration: 8,
}

function mountPage(component: typeof Job | typeof JobLog) {
  const pinia = createPinia()
  useUserStore(pinia).profile = {
    user: { userId: 1, userName: 'tester', nickName: '测试' },
    roles: [], permissions: ['*:*:*'],
  }
  return mount(component, {
    global: { plugins: [pinia, ElementPlus] },
  })
}

function button(wrapper: VueWrapper, label: string) {
  const target = wrapper.findAllComponents(ElButton).find(item => item.text().trim() === label)
  if (!target) throw new Error(`找不到按钮：${label}`)
  return target
}

async function goToSecondPage(wrapper: VueWrapper) {
  const second = wrapper.getComponent(ElPagination).findAll('li.number')
    .find(item => item.text().trim() === '2')
  if (!second) throw new Error('找不到第二页')
  await second.trigger('click')
  await flushPromises()
}

describe('定时任务分页查询', () => {
  beforeEach(() => {
    vi.stubGlobal('ResizeObserver', class { observe() {} unobserve() {} disconnect() {} })
    vi.stubGlobal('matchMedia', () => ({
      matches: false, media: '', addEventListener() {}, removeEventListener() {},
    }))
    request.mockReset()
  })

  afterEach(() => {
    vi.unstubAllGlobals()
    vi.restoreAllMocks()
  })

  it.each([
    ['定时任务', Job, '/monitor/job/list', job],
    ['任务日志', JobLog, '/monitor/jobLog/list', jobLog],
  ] as const)('%s在第二页查询和重置时仅请求一次第一页', async (_name, component, url, row) => {
    request.mockResolvedValue(page([row]))
    const wrapper = mountPage(component)
    await flushPromises()

    await goToSecondPage(wrapper)
    expect(request).toHaveBeenLastCalledWith({
      method: 'get', url, params: expect.objectContaining({ pageNum: 2 }),
    })

    request.mockClear()
    await button(wrapper, '查询').trigger('click')
    await flushPromises()
    expect(request).toHaveBeenCalledTimes(1)
    expect(request).toHaveBeenCalledWith({
      method: 'get', url, params: expect.objectContaining({ pageNum: 1 }),
    })

    await goToSecondPage(wrapper)
    request.mockClear()
    await button(wrapper, '重置').trigger('click')
    await flushPromises()
    expect(request).toHaveBeenCalledTimes(1)
    expect(request).toHaveBeenCalledWith({
      method: 'get', url, params: expect.objectContaining({ pageNum: 1 }),
    })
  })
})
