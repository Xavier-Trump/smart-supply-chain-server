import { afterAll, beforeAll, vi } from 'vitest'

class ResizeObserverMock {
  private readonly callback: ResizeObserverCallback
  private targets = new Set<Element>()

  constructor(callback: ResizeObserverCallback) {
    this.callback = callback
  }

  observe(target: Element) {
    this.targets.add(target)
    queueMicrotask(() => {
      if (!this.targets.has(target)) return
      this.callback(
        [{ target, contentRect: target.getBoundingClientRect() } as ResizeObserverEntry],
        this as unknown as ResizeObserver,
      )
    })
  }

  unobserve(target: Element) {
    this.targets.delete(target)
  }

  disconnect() {
    this.targets.clear()
  }
}

export function setupVueFlowTestDom() {
  const originalRect = HTMLElement.prototype.getBoundingClientRect
  const originalSize = Object.fromEntries(
    ['offsetWidth', 'offsetHeight', 'clientWidth', 'clientHeight'].map(name => [
      name,
      Object.getOwnPropertyDescriptor(HTMLElement.prototype, name),
    ]),
  )

  beforeAll(() => {
    vi.stubGlobal('ResizeObserver', ResizeObserverMock)
    vi.stubGlobal('DOMMatrixReadOnly', class {
      m22 = 1
    })
    vi.stubGlobal('DOMMatrix', class {
      a = 1
      b = 0
      c = 0
      d = 1
      e = 0
      f = 0
      isIdentity = true
    })
    for (const [name, fallback] of [
      ['offsetWidth', 800],
      ['clientWidth', 800],
      ['offsetHeight', 400],
      ['clientHeight', 400],
    ] as const) {
      Object.defineProperty(HTMLElement.prototype, name, {
        configurable: true,
        get(this: HTMLElement) {
          const value = Number.parseFloat(
            this.style[name === 'offsetWidth' || name === 'clientWidth' ? 'width' : 'height'],
          )
          return Number.isFinite(value) && value > 0 ? value : fallback
        },
      })
    }
    HTMLElement.prototype.getBoundingClientRect = function () {
      const width = this.clientWidth
      const height = this.clientHeight
      return {
        x: 0,
        y: 0,
        width,
        height,
        top: 0,
        left: 0,
        right: width,
        bottom: height,
        toJSON: () => ({}),
      } as DOMRect
    }
  })

  afterAll(() => {
    vi.unstubAllGlobals()
    HTMLElement.prototype.getBoundingClientRect = originalRect
    for (const [name, descriptor] of Object.entries(originalSize)) {
      if (descriptor) Object.defineProperty(HTMLElement.prototype, name, descriptor)
      else Reflect.deleteProperty(HTMLElement.prototype, name)
    }
  })
}
