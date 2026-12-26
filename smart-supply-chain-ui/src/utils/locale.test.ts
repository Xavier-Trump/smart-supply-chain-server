import { afterEach, describe, expect, it, vi } from 'vitest'

const STORAGE_KEY = 'smart-supply-chain:locale'

describe('界面语言', () => {
  afterEach(() => {
    localStorage.clear()
    document.documentElement.lang = ''
    vi.resetModules()
  })

  it('回退非法存储值并在切换后持久化，重新加载可恢复语言', async () => {
    localStorage.setItem(STORAGE_KEY, 'fr-CA')
    const first = await import('./locale')
    expect(first.locale.value).toBe('zh-CN')
    expect(document.documentElement.lang).toBe('zh-CN')
    expect(document.title).toBe('智慧供应链管理系统')

    first.toggleLocale()
    expect(first.locale.value).toBe('en')
    await vi.waitFor(() => {
      expect(localStorage.getItem(STORAGE_KEY)).toBe('en')
      expect(document.documentElement.lang).toBe('en')
      expect(document.title).toBe('Smart Supply Chain Management System')
    })

    vi.resetModules()
    document.documentElement.lang = ''
    const reloaded = await import('./locale')
    expect(reloaded.locale.value).toBe('en')
    expect(document.documentElement.lang).toBe('en')
    reloaded.toggleLocale()
    await vi.waitFor(() => {
      expect(reloaded.locale.value).toBe('zh-CN')
      expect(localStorage.getItem(STORAGE_KEY)).toBe('zh-CN')
    })
  })

  it('英文模式翻译内置菜单并对自定义菜单名称回退', async () => {
    const { locale, toggleLocale, translateSystemLabel } = await import('./locale')
    expect(locale.value).toBe('zh-CN')
    expect(translateSystemLabel('工作台')).toBe('工作台')

    toggleLocale()
    expect(locale.value).toBe('en')
    expect(translateSystemLabel('工作台')).toBe('Workbench')
    expect(translateSystemLabel('供应链自定义菜单')).toBe('供应链自定义菜单')

    toggleLocale()
    expect(locale.value).toBe('zh-CN')
    expect(translateSystemLabel('工作台')).toBe('工作台')
  })
})
