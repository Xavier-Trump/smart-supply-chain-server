import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ElMessage } from 'element-plus'
import { apiRequest, BusinessError } from './request'

// 使用本地响应样本走完整的 Axios 拦截器，避免发送实际请求
function exportWithResponse(data: Blob) {
  return apiRequest<Blob>({
    method: 'post',
    url: '/monitor/operlog/export',
    responseType: 'blob',
    adapter: async (config) => ({ config, status: 200, statusText: 'OK', headers: {}, data }),
  })
}

describe('请求拦截器', () => {
  beforeEach(() => {
    vi.spyOn(ElMessage, 'error').mockImplementation(() => ({ close: vi.fn() }))
  })

  afterEach(() => {
    localStorage.removeItem('token')
    vi.restoreAllMocks()
  })

  it('HTTP 200 返回 JSON 错误时提示业务消息，阻止下载错误文件', async () => {
    const data = new Blob([JSON.stringify({ code: 403, msg: '没有导出权限' })], { type: 'application/json; charset=utf-8' })
    await expect(exportWithResponse(data)).rejects.toBeInstanceOf(BusinessError)
    expect(ElMessage.error).toHaveBeenCalledExactlyOnceWith('没有导出权限')
  })

  it('二进制响应原样交给下载工具', async () => {
    const data = new Blob([new Uint8Array([80, 75, 3, 4])], { type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' })
    await expect(exportWithResponse(data)).resolves.toBe(data)
    expect(ElMessage.error).not.toHaveBeenCalled()
  })

  it.each([
    { current: 'fixture-old', expected: null },
    { current: 'fixture-new', expected: 'fixture-new' },
  ])('旧请求返回 401 时只清除对应会话，当前凭据为 $current', async ({ current, expected }) => {
    const originalUrl = location.href
    // 在登录页接收响应，避免 jsdom 跨文档跳转
    history.replaceState(null, '', '/login')
    try {
      localStorage.setItem('token', 'fixture-old')
      const pending = apiRequest({
        method: 'get', url: '/getInfo',
        adapter: async (config) => {
          expect(config.headers.Authorization).toBe('Bearer fixture-old')
          localStorage.setItem('token', current)
          const data = { code: 401, msg: '登录过期' }
          return { config, status: 200, statusText: 'OK', headers: {}, data }
        },
      })
      await expect(pending).rejects.toBeInstanceOf(BusinessError)
      expect(localStorage.getItem('token')).toBe(expected)
    } finally {
      history.replaceState(null, '', originalUrl)
    }
  })
})
