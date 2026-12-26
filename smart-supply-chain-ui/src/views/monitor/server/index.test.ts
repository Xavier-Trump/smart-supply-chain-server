import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import ElementPlus, { ElButton } from 'element-plus'
import type { ApiResponse } from '../../../types/api'
import type { ServerDiskInfo, ServerInfo } from '../../../types/monitor'
import { apiRequest } from '../../../utils/request'
import ServerMonitor from './index.vue'

vi.mock('../../../utils/request', () => ({ apiRequest: vi.fn() }))
vi.mock('./MonitorChart.vue', async () => {
  const { h } = await import('vue')
  const chart = {
    name: 'MonitorChart',
    props: ['option'],
    render: () => h('div', { class: 'chart-stub' }),
  }
  return { default: chart, __esModule: true }
})

enableAutoUnmount(afterEach)
const request = vi.mocked(apiRequest)
const GIB = 1024 ** 3

function deferred<T>() {
  let resolve!: (value: T) => void
  let reject!: (reason?: unknown) => void
  const promise = new Promise<T>((res, rej) => {
    resolve = res
    reject = rej
  })
  return { promise, resolve, reject }
}

function disk(path: string, usage: number): ServerDiskInfo {
  const total = 100 * GIB
  return { path, fsType: 'ext4', total, used: total * usage / 100, usage }
}

function snapshot(cpuUsage = 10, disks: ServerDiskInfo[] = []): ServerInfo {
  return {
    cpu: { cores: 8, usage: cpuUsage },
    memory: { total: 8 * GIB, used: 2 * GIB, usage: 25 },
    disks,
    runtime: {
      version: 'go1.24', os: 'linux', arch: 'amd64',
      goroutines: 42, heapAlloc: 64 * 1024 ** 2, uptime: 90061,
    },
  }
}

function response(info: ServerInfo): ApiResponse<ServerInfo> {
  return { code: 200, msg: 'ok', data: info }
}

function mountMonitor() {
  return mount(ServerMonitor, { global: { plugins: [ElementPlus] } })
}

function button(wrapper: VueWrapper, label: string) {
  const target = wrapper.findAllComponents(ElButton).find(item => item.text().trim() === label)
  if (!target) throw new Error(`找不到按钮：${label}`)
  return target
}

function charts(wrapper: VueWrapper) {
  return wrapper.findAllComponents({ name: 'MonitorChart' })
}

describe('服务器监控', () => {
  beforeEach(() => {
    request.mockReset()
  })

  it('首次加载失败后可重试成功，请求期间刷新按钮不会重复调用', async () => {
    const initial = deferred<ApiResponse<ServerInfo>>()
    const retry = deferred<ApiResponse<ServerInfo>>()
    request.mockImplementationOnce(() => initial.promise)
      .mockImplementationOnce(() => retry.promise)

    const wrapper = mountMonitor()
    await wrapper.vm.$nextTick()
    expect(request).toHaveBeenCalledExactlyOnceWith({ method: 'get', url: '/monitor/server' })
    expect(button(wrapper, '刷新').props('loading')).toBe(true)
    await button(wrapper, '刷新').trigger('click')
    expect(request).toHaveBeenCalledTimes(1)

    initial.reject(new Error('offline'))
    await flushPromises()
    expect(wrapper.text()).toContain('服务器监控加载失败')

    const retryButton = button(wrapper, '重试')
    await retryButton.trigger('click')
    expect(request).toHaveBeenCalledTimes(2)
    expect(button(wrapper, '刷新').props('loading')).toBe(true)
    await button(wrapper, '刷新').trigger('click')
    expect(request).toHaveBeenCalledTimes(2)

    retry.resolve(response(snapshot(72.34)))
    await flushPromises()

    expect(request).toHaveBeenNthCalledWith(1, { method: 'get', url: '/monitor/server' })
    expect(request).toHaveBeenNthCalledWith(2, { method: 'get', url: '/monitor/server' })
    expect(wrapper.text()).toContain('0 个挂载点')
    expect(wrapper.text()).toContain('暂无磁盘信息')
    expect(charts(wrapper)).toHaveLength(2)

    const cpuOption = charts(wrapper)[0]!.props('option') as {
      series: Array<{ data: Array<{ value: number }>; progress: { itemStyle: { color: string } } }>
    }
    expect(cpuOption.series[0]!.data[0]!.value).toBe(72.3)
    expect(cpuOption.series[0]!.progress.itemStyle.color).toBe('#d47a28')
    expect(charts(wrapper)[0]!.attributes('aria-label')).toBe('CPU 使用率 72.3%，8 个逻辑核心')
    expect(charts(wrapper)[1]!.props('option')).toMatchObject({
      series: [{ data: [{ value: 25 }] }],
    })
    expect(charts(wrapper)[1]!.attributes('aria-label')).toBe('内存使用率 25%，已用 2 GiB，总计 8 GiB')
  })

  it('刷新失败时保留上一成功快照，并继续传入原有磁盘图参数', async () => {
    request.mockResolvedValueOnce(response(snapshot(41.19, [disk('/data', 72.3)])))
      .mockRejectedValueOnce(new Error('offline'))
    const wrapper = mountMonitor()
    await flushPromises()

    const updatedAt = wrapper.get('.updated-at').text()
    const diskChart = charts(wrapper)[2]!
    expect(wrapper.get('.disk-list').text()).toContain('/data')
    expect(diskChart.attributes('aria-label')).toBe('/data 使用率 72.3%')
    expect(diskChart.props('option')).toMatchObject({
      yAxis: { data: ['/data'] },
      series: [{
        data: [{ value: 72.3, itemStyle: { color: '#d47a28' } }],
      }],
    })

    await button(wrapper, '刷新').trigger('click')
    await flushPromises()

    expect(request).toHaveBeenCalledTimes(2)
    expect(wrapper.text()).toContain('刷新失败，当前展示上一次成功采集的数据，请稍后重试。')
    expect(wrapper.text()).toContain('/data')
    expect(wrapper.text()).toContain('CPU 使用率')
    expect(wrapper.get('.updated-at').text()).toBe(updatedAt)
    expect(charts(wrapper)).toHaveLength(3)
    expect(charts(wrapper)[2]!.props('option')).toEqual(diskChart.props('option'))
  })

  it('无磁盘时展示空状态，收到新快照后可恢复磁盘图并再次更新为空', async () => {
    request.mockResolvedValueOnce(response(snapshot(10)))
      .mockResolvedValueOnce(response(snapshot(55.55, [disk('/data', 30), disk('/boot', 90)])))
      .mockResolvedValueOnce(response(snapshot(88.88)))
    const wrapper = mountMonitor()
    await flushPromises()

    expect(wrapper.text()).toContain('暂无磁盘信息')
    expect(wrapper.text()).toContain('0 个挂载点')
    expect(charts(wrapper)).toHaveLength(2)

    await button(wrapper, '刷新').trigger('click')
    await flushPromises()
    expect(wrapper.text()).not.toContain('暂无磁盘信息')
    expect(wrapper.text()).toContain('2 个挂载点')
    expect(wrapper.findAll('.disk-list li')).toHaveLength(2)
    expect(charts(wrapper)).toHaveLength(3)
    expect(charts(wrapper)[0]!.attributes('aria-label')).toBe('CPU 使用率 55.6%，8 个逻辑核心')
    expect(charts(wrapper)[2]!.props('option')).toMatchObject({
      yAxis: { data: ['/data', '/boot'] },
      series: [{
        data: [
          { value: 30, itemStyle: { color: '#13786b' } },
          { value: 90, itemStyle: { color: '#c94d3f' } },
        ],
      }],
    })

    await button(wrapper, '刷新').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('暂无磁盘信息')
    expect(wrapper.text()).toContain('0 个挂载点')
    expect(charts(wrapper)).toHaveLength(2)
    expect(charts(wrapper)[0]!.attributes('aria-label')).toBe('CPU 使用率 88.9%，8 个逻辑核心')
  })
})
