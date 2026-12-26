import { afterEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import { VueFlow } from '@vue-flow/core'
import type { FlowRecord } from '../../../../types/workflow'
import { downloadFile } from '../../../../utils/download'
import { setupVueFlowTestDom } from '../../vueFlowTest'
import FlowDiagram from './FlowDiagram.vue'
import { exportDiagramPng } from './diagramPng'
import { nodeStatus, parseDiagram, progressStatuses, type Diagram, type DiagramNode } from './diagram'

vi.mock('../../../../utils/download', () => ({ downloadFile: vi.fn() }))

enableAutoUnmount(afterEach)
setupVueFlowTestDom()
afterEach(() => {
  vi.restoreAllMocks()
  vi.mocked(downloadFile).mockReset()
})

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

function graph(
  nodes: DiagramNode[],
  edges: Diagram['edges'] = [],
  name = '采购审批',
): Diagram {
  return { name, nodes, edges }
}

function diagramNode(
  id: string,
  kind: DiagramNode['kind'],
  overrides: Partial<DiagramNode> = {},
): DiagramNode {
  return {
    id,
    kind,
    label: id,
    x: 0,
    y: 0,
    width: kind === 'userTask' ? 136 : 42,
    height: kind === 'userTask' ? 56 : 42,
    ...overrides,
  }
}

function diagramEdge(
  id: string,
  source: string,
  target: string,
  points: Diagram['edges'][number]['points'] = [],
  label = '',
): Diagram['edges'][number] {
  return { id, source, target, label, points }
}

function record(activityId: string, finished: boolean): FlowRecord {
  return { activityId, finishTime: finished ? '2026-12-26 10:00:00' : null } as FlowRecord
}

function mockCanvas(options: { context?: boolean; emptyBlob?: boolean } = {}) {
  const context = {
    scale: vi.fn(),
    fillRect: vi.fn(),
    measureText: vi.fn((text: string) => ({ width: Array.from(text).length * 8 })),
    beginPath: vi.fn(),
    moveTo: vi.fn(),
    lineTo: vi.fn(),
    quadraticCurveTo: vi.fn(),
    closePath: vi.fn(),
    fill: vi.fn(),
    stroke: vi.fn(),
    arc: vi.fn(),
    ellipse: vi.fn(),
    fillText: vi.fn(),
    strokeText: vi.fn(),
    save: vi.fn(),
    translate: vi.fn(),
    restore: vi.fn(),
  }
  const blob = new Blob(['png'], { type: 'image/png' })
  const toBlob = vi.fn((callback: BlobCallback) => callback(options.emptyBlob ? null : blob))
  const canvas = {
    width: 0,
    height: 0,
    getContext: vi.fn(() => options.context === false ? null : context),
    toBlob,
  } as unknown as HTMLCanvasElement
  const createElement = document.createElement.bind(document)
  vi.spyOn(document, 'createElement').mockImplementation(((tagName: string, elementOptions?: ElementCreationOptions) => {
    if (tagName.toLowerCase() === 'canvas') return canvas
    return createElement(tagName as keyof HTMLElementTagNameMap, elementOptions)
  }) as typeof document.createElement)
  return { canvas, context, toBlob }
}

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

  it('鼠标点击及回车、空格均发出节点选择事件', async () => {
    const view = mount(FlowDiagram, {
      props: { diagram: parseDiagram(withLayout('')), records: [], status: 1 },
      global: { stubs: { ElButtonGroup: true, ElButton: true } },
    })
    await nextTick()
    const nodes = view.findAll('svg.node')
    expect(nodes).toHaveLength(2)
    expect(nodes[0]?.attributes()).toMatchObject({
      role: 'button',
      tabindex: '0',
      'aria-label': '开始，已流转',
    })

    await nodes[0]!.trigger('click')
    await nodes[1]!.trigger('keydown', { key: 'Enter' })
    await nodes[1]!.trigger('keydown', { key: ' ' })

    expect(view.emitted('select')).toEqual([['start'], ['check'], ['check']])
  })

  it('点击导出按钮生成当前整图的 PNG', async () => {
    const { toBlob } = mockCanvas()
    const view = mount(FlowDiagram, {
      props: { diagram: parseDiagram(withLayout('')), records: [], status: 1 },
      global: { stubs: { ElButtonGroup: true, ElButton: true } },
    })
    await nextTick()
    const button = view.find('[aria-label="导出 PNG"]')
    expect(button.exists()).toBe(true)

    await button.trigger('click')
    await vi.waitFor(() => expect(downloadFile).toHaveBeenCalledOnce())
    expect(toBlob).toHaveBeenCalledOnce()
    expect(vi.mocked(downloadFile).mock.calls[0]?.[0]).toBeInstanceOf(Blob)
    expect(vi.mocked(downloadFile).mock.calls[0]?.[1]).toBe('采购审批.png')
  })
})

describe('流程图进度归因', () => {
  it('回退到重复办理节点时，进行中的记录优先于历史完成记录', () => {
    const diagram = graph(
      [
        diagramNode('start', 'startEvent'),
        diagramNode('review', 'userTask'),
        diagramNode('approve', 'userTask'),
        diagramNode('end', 'endEvent'),
      ],
      [
        diagramEdge('f1', 'start', 'review'),
        diagramEdge('f2', 'review', 'approve'),
        diagramEdge('f3', 'approve', 'review'),
        diagramEdge('f4', 'approve', 'end'),
      ],
    )
    const statuses = progressStatuses(
      diagram,
      [record('review', true), record('review', false), record('approve', true)],
      1,
    )

    expect(statuses.get('review')).toBe('active')
    expect(statuses.get('approve')).toBe('done')
    expect(statuses.get('end')).toBe('idle')
  })

  it('并发分支共同经过并行网关时，沿唯一入口回溯网关状态', () => {
    const diagram = graph(
      [
        diagramNode('start', 'startEvent'),
        diagramNode('fork', 'parallelGateway'),
        diagramNode('a', 'userTask'),
        diagramNode('b', 'userTask'),
        diagramNode('join', 'parallelGateway'),
        diagramNode('after', 'userTask'),
      ],
      [
        diagramEdge('f1', 'start', 'fork'),
        diagramEdge('f2', 'fork', 'a'),
        diagramEdge('f3', 'fork', 'b'),
        diagramEdge('f4', 'a', 'join'),
        diagramEdge('f5', 'b', 'join'),
        diagramEdge('f6', 'join', 'after'),
      ],
    )
    const statuses = progressStatuses(
      diagram,
      [record('a', true), record('b', true), record('after', false)],
      1,
    )

    expect(statuses.get('fork')).toBe('done')
    expect(statuses.get('a')).toBe('done')
    expect(statuses.get('b')).toBe('done')
    expect(statuses.get('join')).toBe('done')
    expect(statuses.get('after')).toBe('active')
  })

  it('网关存在多个入口时只标记已确定的最近网关', () => {
    const diagram = graph(
      [
        diagramNode('start', 'startEvent'),
        diagramNode('before', 'exclusiveGateway'),
        diagramNode('merge', 'exclusiveGateway'),
        diagramNode('other', 'userTask'),
        diagramNode('current', 'userTask'),
      ],
      [
        diagramEdge('f1', 'start', 'before'),
        diagramEdge('f2', 'before', 'merge'),
        diagramEdge('f3', 'other', 'merge'),
        diagramEdge('f4', 'merge', 'current'),
      ],
    )
    const statuses = progressStatuses(diagram, [record('current', false)], 1)

    expect(statuses.get('merge')).toBe('done')
    expect(statuses.get('before')).toBe('idle')
    expect(statuses.get('other')).toBe('idle')
  })

  it('取消实例后清除未完成任务高亮并保留已完成节点', () => {
    const diagram = graph(
      [
        diagramNode('start', 'startEvent'),
        diagramNode('firstGateway', 'exclusiveGateway'),
        diagramNode('finished', 'userTask'),
        diagramNode('lastGateway', 'exclusiveGateway'),
        diagramNode('pending', 'userTask'),
      ],
      [
        diagramEdge('f1', 'start', 'firstGateway'),
        diagramEdge('f2', 'firstGateway', 'finished'),
        diagramEdge('f3', 'finished', 'lastGateway'),
        diagramEdge('f4', 'lastGateway', 'pending'),
      ],
    )
    const statuses = progressStatuses(
      diagram,
      [record('finished', true), record('pending', false)],
      3,
    )

    expect(statuses.get('firstGateway')).toBe('done')
    expect(statuses.get('finished')).toBe('done')
    expect(statuses.get('lastGateway')).toBe('idle')
    expect(statuses.get('pending')).toBe('idle')
  })

  it('存在多个结束节点时不会把未经过的结束节点标为完成', () => {
    const diagram = graph(
      [
        diagramNode('start', 'startEvent'),
        diagramNode('gateway', 'exclusiveGateway'),
        diagramNode('task', 'userTask'),
        diagramNode('endA', 'endEvent'),
        diagramNode('endB', 'endEvent'),
      ],
      [
        diagramEdge('f1', 'start', 'gateway'),
        diagramEdge('f2', 'gateway', 'task'),
        diagramEdge('f3', 'task', 'endA'),
        diagramEdge('f4', 'task', 'endB'),
      ],
    )
    const statuses = progressStatuses(diagram, [record('task', true)], 2)

    expect(statuses.get('gateway')).toBe('done')
    expect(statuses.get('task')).toBe('done')
    expect(statuses.get('endA')).toBe('idle')
    expect(statuses.get('endB')).toBe('idle')
  })
})

describe('流程图 PNG 导出', () => {
  it('按负坐标节点的完整范围居中绘制整图', async () => {
    const { canvas, context, toBlob } = mockCanvas()
    const diagram = graph(
      [
        diagramNode('start', 'startEvent', { label: '', x: -200, y: -80 }),
        diagramNode('review', 'userTask', { x: 160, y: 120, width: 140, height: 60 }),
      ],
      [diagramEdge('a', 'start', 'review', [{ x: -158, y: -29 }, { x: 160, y: 150 }], '同意')],
    )

    await exportDiagramPng(diagram, new Map([['start', 'done'], ['review', 'active']]))

    expect(canvas.width).toBe(1200)
    expect(canvas.height).toBe(728)
    expect(context.scale).toHaveBeenCalledWith(2, 2)
    expect(context.fillRect).toHaveBeenCalledWith(0, 0, 600, 364)
    expect(context.translate).toHaveBeenCalledWith(250, 152)
    expect(toBlob).toHaveBeenCalledWith(expect.any(Function), 'image/png')
    expect(vi.mocked(downloadFile).mock.calls[0]?.[1]).toBe('采购审批.png')
  })

  it('将节点外部的名称纳入整图边界', async () => {
    const { canvas, context } = mockCanvas()
    const diagram = graph([diagramNode('start', 'startEvent', { label: '开始' })])

    await exportDiagramPng(diagram, new Map())

    expect(context.fillRect).toHaveBeenCalledWith(0, 0, 600, 172)
    expect(canvas.height).toBe(344)
    expect(context.translate).toHaveBeenCalledWith(279, 72)
    expect(context.fillText).toHaveBeenCalledWith('开始', 21, 60, 136)
  })

  it('拒绝空图、无效尺寸、悬空边和超过像素上限的画布', async () => {
    await expect(exportDiagramPng(graph([]), new Map())).rejects.toThrow('没有可导出')
    await expect(
      exportDiagramPng(graph([diagramNode('bad', 'userTask', { width: 0 })]), new Map()),
    ).rejects.toThrow('节点尺寸无效')
    await expect(
      exportDiagramPng(
        graph(
          [diagramNode('start', 'startEvent')],
          [diagramEdge('bad', 'start', 'missing')],
        ),
        new Map(),
      ),
    ).rejects.toThrow('连线缺少对应的节点')
    await expect(
      exportDiagramPng(
        graph(
          [diagramNode('start', 'startEvent')],
          [diagramEdge('bad', 'start', 'start', [{ x: Number.NaN, y: 0 }, { x: 1, y: 1 }])],
        ),
        new Map(),
      ),
    ).rejects.toThrow('连线坐标无效')
    await expect(
      exportDiagramPng(
        graph([diagramNode('huge', 'userTask', { width: 3000, height: 2000 })]),
        new Map(),
      ),
    ).rejects.toThrow('尺寸过大')
    expect(downloadFile).not.toHaveBeenCalled()
  })

  it('浏览器无法生成位图时报告导出失败且不下载文件', async () => {
    mockCanvas({ emptyBlob: true })
    const diagram = graph([diagramNode('start', 'startEvent')])

    await expect(exportDiagramPng(diagram, new Map())).rejects.toThrow('生成 PNG 图片失败')
    expect(downloadFile).not.toHaveBeenCalled()
  })

  it('缺少 Canvas 2D 上下文时拒绝导出', async () => {
    mockCanvas({ context: false })
    const diagram = graph([diagramNode('start', 'startEvent')])

    await expect(exportDiagramPng(diagram, new Map())).rejects.toThrow('不支持导出流程图')
    expect(downloadFile).not.toHaveBeenCalled()
  })
})
