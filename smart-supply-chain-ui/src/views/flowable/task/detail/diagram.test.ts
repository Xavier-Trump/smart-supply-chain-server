import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import { VueFlow } from '@vue-flow/core'
import type { FlowRecord } from '../../../../types/workflow'
import FlowDiagram from './FlowDiagram.vue'
import { nodeStatus, parseDiagram } from './diagram'

enableAutoUnmount(afterEach)

const process = `<b:process id="review" name="采购审批">
  <b:startEvent id="start" />
  <b:userTask id="check" name="部门审核" />
  <b:sequenceFlow id="a" sourceRef="start" targetRef="check" />
</b:process>`

function withLayout(layout: string) {
  return `<definitions xmlns:b="urn:bpmn" xmlns:di="urn:di">${process}
    <di:BPMNShape bpmnElement="start"><di:Bounds x="-50" y="30" width="40" height="40" /></di:BPMNShape>
    ${layout}
    <di:BPMNEdge bpmnElement="a"><di:waypoint x="-10" y="50" /><di:waypoint x="100" y="50" /></di:BPMNEdge>
  </definitions>`
}

const originalRect = HTMLElement.prototype.getBoundingClientRect
const originalSize = Object.fromEntries(
  ['offsetWidth', 'offsetHeight', 'clientWidth', 'clientHeight'].map((name) => [
    name,
    Object.getOwnPropertyDescriptor(HTMLElement.prototype, name),
  ]),
)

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
      this.callback([{ target, contentRect: target.getBoundingClientRect() } as ResizeObserverEntry], this as unknown as ResizeObserver)
    })
  }

  unobserve(target: Element) {
    this.targets.delete(target)
  }

  disconnect() {
    this.targets.clear()
  }
}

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
  for (const [name, fallback] of [['offsetWidth', 800], ['clientWidth', 800], ['offsetHeight', 400], ['clientHeight', 400]] as const) {
    Object.defineProperty(HTMLElement.prototype, name, {
      configurable: true,
      get(this: HTMLElement) {
        const value = Number.parseFloat(this.style[name === 'offsetWidth' || name === 'clientWidth' ? 'width' : 'height'])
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

describe('流程详情图', () => {
  it('读取不同前缀的节点、布局和连线坐标', () => {
    const graph = parseDiagram(withLayout('<di:BPMNShape bpmnElement="check"><di:Bounds x="100" y="20" width="120" height="60" /></di:BPMNShape>'))
    expect(graph.name).toBe('采购审批')
    expect(graph.nodes[1]).toMatchObject({ id: 'check', label: '部门审核', x: 100, width: 120 })
    expect(graph.edges[0]?.points).toEqual([{ x: -10, y: 50 }, { x: 100, y: 50 }])
  })

  it('局部缺少布局信息时所有节点一起重排', () => {
    const graph = parseDiagram(withLayout(''))
    expect(graph.nodes[0]?.x).not.toBe(-50)
    expect(graph.edges[0]?.points).toEqual([])
  })

  it('处理并列分支和回退环路，忽略其他流程', () => {
    const graph = parseDiagram(`<definitions><process id="p">
      <startEvent id="start" /><parallelGateway id="g" /><userTask id="a" /><userTask id="b" />
      <sequenceFlow sourceRef="start" targetRef="g" /><sequenceFlow sourceRef="g" targetRef="a" />
      <sequenceFlow sourceRef="g" targetRef="b" /><sequenceFlow sourceRef="b" targetRef="g" />
    </process><process id="other"><userTask id="ignored" /></process></definitions>`)
    expect(graph.nodes).toHaveLength(4)
    expect(graph.nodes[2]?.x).toBe(graph.nodes[3]?.x)
    expect(graph.nodes[2]?.y).not.toBe(graph.nodes[3]?.y)
    expect(graph.edges).toHaveLength(4)
  })

  it('退回后再次办理优先高亮当前节点，终止后清除高亮', () => {
    const graph = parseDiagram(withLayout(''))
    const history = [{ activityId: 'check', finishTime: '2026-01-10' }, { activityId: 'check', finishTime: null }] as FlowRecord[]
    expect(nodeStatus(graph.nodes[1]!, history, 1)).toBe('active')
    expect(nodeStatus(graph.nodes[1]!, history, 3)).toBe('done')
  })

  it('长短分支汇合时，结束节点位于最长分支之后', () => {
    const graph = parseDiagram(`<definitions><process id="p">
      <startEvent id="start" /><endEvent id="end" /><exclusiveGateway id="g" /><userTask id="a" />
      <sequenceFlow sourceRef="start" targetRef="g" /><sequenceFlow sourceRef="g" targetRef="end" />
      <sequenceFlow sourceRef="g" targetRef="a"><conditionExpression>days &gt; 3</conditionExpression></sequenceFlow>
      <sequenceFlow sourceRef="a" targetRef="end" />
    </process></definitions>`)
    expect(graph.nodes[1]!.x).toBeGreaterThan(graph.nodes[3]!.x)
    expect(graph.edges[2]?.label).toBe('days > 3')
  })

  it('通过 Vue Flow 只读渲染节点和边，并在进度变化后更新高亮', async () => {
    const diagram = parseDiagram(withLayout('').replace('部门审核', '&lt;script&gt;alert(1)&lt;/script&gt;'))
    const view = mount(FlowDiagram, {
      props: { diagram, records: [], status: 1 },
      global: { stubs: { ElButtonGroup: true, ElButton: true } },
    })
    await nextTick()
    const flow = view.findComponent(VueFlow)
    expect(flow.exists()).toBe(true)
    expect(flow.props('nodesDraggable')).toBe(false)
    expect(flow.props('nodesConnectable')).toBe(false)
    expect(flow.props('edgesUpdatable')).toBe(false)
    expect(flow.props('panOnDrag')).toBe(true)
    expect(flow.props('zoomOnScroll')).toBe(true)
    expect(view.find('[aria-label="采购审批流程图"]').exists()).toBe(true)
    expect(view.findAll('.vue-flow__node')).toHaveLength(2)
    expect(view.findAll('.vue-flow__edge')).toHaveLength(1)
    expect(view.find('.workflow-edge-path').attributes('d')).toMatch(/^M /)
    expect(view.find('script').exists()).toBe(false)
    expect(view.text()).toContain('<script>alert(1)</script>')
    expect(view.find('.vue-flow__node.idle').exists()).toBe(true)

    await view.setProps({
      records: [{ activityId: 'check', finishTime: null }] as FlowRecord[],
      status: 1,
    })
    await nextTick()
    expect(view.find('.vue-flow__node.active').exists()).toBe(true)
    expect(view.find('.node.active').exists()).toBe(true)
  })

  it('渲染时保留 DI 折点和分支标注', async () => {
    const diagram = parseDiagram(
      withLayout('<di:BPMNShape bpmnElement="check"><di:Bounds x="100" y="20" width="120" height="60" /></di:BPMNShape>')
        .replace('targetRef="check" />', 'targetRef="check" name="同意" />'),
    )
    const view = mount(FlowDiagram, {
      props: { diagram, records: [], status: 1 },
      global: { stubs: { ElButtonGroup: true, ElButton: true } },
    })
    await nextTick()
    expect(view.find('.workflow-edge-path').attributes('d')).toBe('M -10 50 L 100 50')
    expect(view.find('.edge-label').text()).toContain('同意')
  })

  it('节点初始化后通过 fitView 将长流程缩放到画布内', async () => {
    const tasks = Array.from({ length: 8 }, (_, index) => `<userTask id="task${index}" name="审批${index}" />`).join('')
    const flows = ['start', ...Array.from({ length: 8 }, (_, index) => `task${index}`)]
      .slice(0, -1)
      .map((source, index) => `<sequenceFlow sourceRef="${source}" targetRef="task${index}" />`)
      .join('')
    const diagram = parseDiagram(`<definitions><process id="long" name="长流程"><startEvent id="start" />${tasks}${flows}</process></definitions>`)
    const view = mount(FlowDiagram, {
      props: { diagram, records: [], status: 1 },
      global: { stubs: { ElButtonGroup: true, ElButton: true } },
    })
    expect(view.find('.vue-flow').attributes('aria-label')).toBe('长流程流程图')
    await vi.waitFor(() => {
      const transform = view.find('.vue-flow__transformationpane').attributes('style') || ''
      const scale = Number(transform.match(/scale\(([^)]+)\)/)?.[1])
      expect(scale).toBeGreaterThan(0)
      expect(scale).toBeLessThan(0.5)
    })
  })

  it('拒绝文档类型、无效 XML 与悬空连线', () => {
    expect(() => parseDiagram('<!DOCTYPE definitions>' + withLayout(''))).toThrow('文档类型')
    expect(() => parseDiagram('<definitions>')).toThrow('解析')
    expect(() => parseDiagram(withLayout('').replace('targetRef="check"', 'targetRef="bad"'))).toThrow('连线')
  })
})
