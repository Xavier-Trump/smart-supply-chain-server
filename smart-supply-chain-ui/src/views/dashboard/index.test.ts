import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import ElementPlus from 'element-plus'
import { createPinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { useUserStore } from '../../stores/user'
import { apiRequest } from '../../utils/request'
import { countByDay, recentDays } from './activity'
import Dashboard from './index.vue'

vi.mock('../../utils/request', () => ({ apiRequest: vi.fn() }))
vi.mock('./ActivityChart.vue', async () => {
  const { h } = await import('vue')
  const chart = {
    name: 'ActivityChart',
    props: ['days', 'series'],
    render: () => h('div', { class: 'chart-stub' }),
  }
  return {
    default: chart,
    __esModule: true,
  }
})

enableAutoUnmount(afterEach)
const request = vi.mocked(apiRequest)

const routePaths: Record<string, string> = {
  FlowTodo: '/flowable/task/todo',
  FlowFinished: '/flowable/task/finished',
  FlowMyProcess: '/flowable/instance/myProcess',
  FlowDefinition: '/flowable/definition',
}

async function mountDashboard(routes: string[], permissions: string[]) {
  const pinia = createPinia()
  useUserStore(pinia).profile = {
    user: { userId: 7, userName: 'fixture', nickName: '测试用户' },
    roles: [],
    permissions,
  }
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', name: 'home', component: { render: () => null } },
      ...routes.map(name => ({
        path: routePaths[name]!,
        name,
        component: { render: () => null },
      })),
    ],
  })
  const wrapper = mount(Dashboard, {
    global: { plugins: [pinia, router, ElementPlus] },
  })
  await flushPromises()
  return wrapper
}

function metricText(wrapper: VueWrapper, label: string) {
  const card = wrapper.findAll('a.metric').find(item => item.text().includes(label))
  if (!card) throw new Error(`找不到指标：${label}`)
  return card.text()
}

function localDateTime(dayOffset = 0) {
  const now = new Date()
  const date = new Date(now.getFullYear(), now.getMonth(), now.getDate() + dayOffset, 12)
  const pad = (value: number) => String(value).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T12:00:00`
}

describe('流程工作台', () => {
  beforeEach(() => {
    request.mockReset()
  })

  it('退出清理动态路由后，不再渲染上一会话的待办链接', async () => {
    request.mockResolvedValue({ code: 200, rows: [{ taskId: '1', taskName: '待审批' }], total: 1 })
    const wrapper = await mountDashboard(['FlowTodo'], ['flowable:task:list'])
    expect(wrapper.find('.queue').text()).toContain('待审批')

    wrapper.vm.$router.removeRoute('FlowTodo')
    useUserStore().profile = null
    await wrapper.vm.$nextTick()
    expect(wrapper.find('.queue').exists()).toBe(false)
    expect(wrapper.find('a.metric').exists()).toBe(false)
  })

  it('按本地自然日跨月累计，并忽略空值、非法及范围外时间', () => {
    const days = recentDays(3, new Date(2026, 2, 2, 12))
    expect(days.map(day => [day.getFullYear(), day.getMonth() + 1, day.getDate()])).toEqual([
      [2026, 2, 28],
      [2026, 3, 1],
      [2026, 3, 2],
    ])

    expect(countByDay(days, [
      '2026-02-28T23:59:00',
      '2026-03-01T08:00:00',
      '2026-03-02T00:00:00',
      '2026-03-02T18:00:00',
      '2026-03-03T00:01:00',
      'not-a-date',
      null,
    ])).toEqual([1, 1, 2])
  })

  it('按路由和权限生成指标，只请求当前可用的接口', async () => {
    request.mockImplementation(async ({ url }) => {
      if (url === '/flowable/task/finishedList') return { code: 200, rows: [], total: 12 }
      if (url === '/flowable/definition/list') return { code: 200, rows: [], total: 5 }
      throw new Error('调用了不可见指标的接口：' + url)
    })

    const wrapper = await mountDashboard(
      ['FlowFinished', 'FlowMyProcess', 'FlowDefinition'],
      ['flowable:task:list', 'flowable:definition:list'],
    )

    expect(wrapper.findAll('a.metric')).toHaveLength(2)
    expect(wrapper.text()).toContain('我的已办')
    expect(wrapper.text()).toContain('流程定义')
    expect(wrapper.text()).not.toContain('我的待办')
    expect(wrapper.text()).not.toContain('我发起的')
    expect(request).toHaveBeenCalledTimes(2)
    expect(request).toHaveBeenCalledWith({
      method: 'get', url: '/flowable/task/finishedList', params: { pageNum: 1, pageSize: 50 },
    })
    expect(request).toHaveBeenCalledWith({
      method: 'get', url: '/flowable/definition/list', params: { pageNum: 1, pageSize: 1 },
    })
  })

  it('单个接口失败时保留其余指标和趋势，并提示刷新重试', async () => {
    request.mockImplementation(async ({ url }) => {
      if (url === '/flowable/task/todoList') return { code: 200, rows: [], total: 4 }
      if (url === '/flowable/task/finishedList') throw new Error('模拟已办接口失败')
      if (url === '/flowable/instance/myProcess') {
        return { code: 200, rows: [{ startTime: localDateTime() }], total: 1 }
      }
      if (url === '/flowable/definition/list') return { code: 200, rows: [], total: 7 }
      throw new Error('意外接口：' + url)
    })

    const wrapper = await mountDashboard(
      ['FlowTodo', 'FlowFinished', 'FlowMyProcess', 'FlowDefinition'],
      ['*:*:*'],
    )

    expect(wrapper.text()).toContain('部分统计加载失败，请刷新重试。')
    expect(metricText(wrapper, '我的待办')).toContain('4')
    expect(metricText(wrapper, '我的已办')).toContain('—')
    expect(metricText(wrapper, '我发起的')).toContain('1')
    expect(metricText(wrapper, '流程定义')).toContain('7')
    expect(request).toHaveBeenCalledTimes(4)

    const chart = wrapper.findComponent({ name: 'ActivityChart' })
    expect(chart.exists()).toBe(true)
    const series = chart.props('series') as Array<{ name: string; data: number[] }>
    expect(series.map(item => item.name)).toEqual(['发起流程'])
    expect(series[0]!.data.reduce((total, count) => total + count, 0)).toBe(1)
  })

  it('指标使用分页总数，趋势仅统计最近 50 条，刷新后同步更新', async () => {
    const responses = {
      finished: [
        { rows: [{ finishTime: localDateTime() }, { finishTime: localDateTime(-1) }], total: 120 },
        {
          rows: [
            { finishTime: localDateTime() },
            { finishTime: localDateTime(-1) },
            { finishTime: localDateTime(-1) },
          ],
          total: 130,
        },
      ],
      started: [
        { rows: [{ startTime: localDateTime() }], total: 75 },
        { rows: [{ startTime: localDateTime(-1) }], total: 80 },
      ],
    }
    let finishedCall = 0
    let startedCall = 0
    request.mockImplementation(async ({ url }) => {
      if (url === '/flowable/task/finishedList') return responses.finished[finishedCall++]!
      if (url === '/flowable/instance/myProcess') return responses.started[startedCall++]!
      throw new Error('意外接口：' + url)
    })

    const wrapper = await mountDashboard(
      ['FlowFinished', 'FlowMyProcess'],
      ['*:*:*'],
    )

    expect(metricText(wrapper, '我的已办')).toContain('120')
    expect(metricText(wrapper, '我发起的')).toContain('75')
    expect(wrapper.text()).toContain('各类别取最近 50 条记录')
    expect(request).toHaveBeenCalledWith({
      method: 'get', url: '/flowable/task/finishedList', params: { pageNum: 1, pageSize: 50 },
    })
    expect(request).toHaveBeenCalledWith({
      method: 'get', url: '/flowable/instance/myProcess', params: { pageNum: 1, pageSize: 50 },
    })
    const initialChart = wrapper.findComponent({ name: 'ActivityChart' })
    expect((initialChart.props('days') as Date[])).toHaveLength(7)
    const initialSeries = initialChart.props('series') as Array<{ data: number[] }>
    expect(initialSeries.map(item => item.data.reduce((total, count) => total + count, 0))).toEqual([2, 1])

    const refresh = wrapper.findAll('button').find(item => item.text().includes('刷新'))
    if (!refresh) throw new Error('找不到刷新按钮')
    await refresh.trigger('click')
    await flushPromises()

    expect(metricText(wrapper, '我的已办')).toContain('130')
    expect(metricText(wrapper, '我发起的')).toContain('80')
    expect(request).toHaveBeenCalledTimes(4)
    const refreshedSeries = wrapper.findComponent({ name: 'ActivityChart' }).props('series') as Array<{ data: number[] }>
    expect(refreshedSeries.map(item => item.data.reduce((total, count) => total + count, 0))).toEqual([3, 1])
  })
})
