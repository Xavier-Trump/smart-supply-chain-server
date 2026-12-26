import { afterEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, mount } from '@vue/test-utils'
import { computed, defineComponent, h, nextTick } from 'vue'
import { VueFlow } from '@vue-flow/core'
import { matchedRouteKey } from 'vue-router'
import { setupVueFlowTestDom } from '../vueFlowTest'
import FlowDesigner from './FlowDesigner.vue'
import { nodeSize, useDesigner, type NodeKind } from './designer'

const importDefinitionJsonMock = vi.hoisted(() => vi.fn())
vi.mock('../../../api/definition', () => ({
  importDefinitionJson: importDefinitionJsonMock,
}))

enableAutoUnmount(afterEach)
afterEach(() => {
  importDefinitionJsonMock.mockReset()
  vi.restoreAllMocks()
})
setupVueFlowTestDom()

describe('BPMN 设计器核心状态', () => {
  it('添加五种节点并初始化审批任务配置', () => {
    const designer = useDesigner()
    const expected: Array<[NodeKind, string, number, number]> = [
      ['startEvent', '开始事件', 48, 48],
      ['userTask', '审批任务', 152, 64],
      ['exclusiveGateway', '排他网关', 52, 52],
      ['parallelGateway', '并行网关', 52, 52],
      ['endEvent', '结束事件', 48, 48],
    ]

    expected.forEach(([kind], index) => designer.add(kind, { x: index * 100, y: index * 40 }))

    expect(designer.draft.value.nodes.map(({ kind, label }) => [kind, label])).toEqual(
      expected.map(([kind, label]) => [kind, label]),
    )
    expected.forEach(([kind, , width, height]) => {
      expect(nodeSize(kind)).toEqual({ width, height })
    })
    expect(designer.draft.value.nodes[1]?.assignment).toEqual({
      userType: 'assignee',
      mode: 'fixed',
      value: '',
    })
    expect(
      designer.draft.value.nodes
        .filter(item => item.kind !== 'userTask')
        .every(item => item.assignment === undefined),
    ).toBe(true)
  })

  it('拦截自连、反向、缺失和重复连线', () => {
    const designer = useDesigner()
    designer.add('startEvent', { x: 0, y: 0 })
    designer.add('userTask', { x: 100, y: 0 })
    designer.add('endEvent', { x: 300, y: 0 })
    const [start, task, end] = designer.draft.value.nodes

    expect(designer.canConnect(start!.id, start!.id)).toBe(false)
    expect(designer.canConnect(start!.id, task!.id)).toBe(true)
    expect(designer.canConnect(end!.id, task!.id)).toBe(false)
    expect(designer.canConnect(task!.id, start!.id)).toBe(false)
    expect(designer.canConnect('missing', task!.id)).toBe(false)

    designer.connect(start!.id, task!.id)
    designer.connect(start!.id, task!.id)
    designer.connect(end!.id, task!.id)
    designer.connect(task!.id, start!.id)
    designer.connect('missing', task!.id)

    expect(designer.draft.value.edges).toHaveLength(1)
    expect(designer.canConnect(start!.id, task!.id)).toBe(false)
    expect(designer.canConnect(task!.id, end!.id)).toBe(true)
    expect(designer.selectedId.value).toBe(designer.draft.value.edges[0]?.id)
  })

  it('更新审批人配置且不引用外部对象', () => {
    const designer = useDesigner()
    designer.add('userTask', { x: 10, y: 20 })
    const input = {
      userType: 'candidateGroups' as const,
      mode: 'fixed' as const,
      value: 'finance',
    }

    designer.assign(input)
    expect(designer.node.value?.assignment).toEqual(input)
    expect(designer.node.value?.assignment).not.toBe(input)

    input.value = 'changed'
    expect(designer.node.value?.assignment?.value).toBe('finance')

    designer.assign({ userType: 'candidateGroups', mode: 'fixed', value: 'finance' })
    designer.undo()
    expect(designer.node.value?.assignment).toEqual({
      userType: 'assignee',
      mode: 'fixed',
      value: '',
    })
    designer.redo()
    expect(designer.node.value?.assignment?.value).toBe('finance')
  })

  it('合并条件输入并禁止给并行网关出线设置条件', () => {
    const designer = useDesigner()
    designer.add('exclusiveGateway', { x: 0, y: 0 })
    designer.add('parallelGateway', { x: 0, y: 120 })
    designer.add('userTask', { x: 160, y: 60 })
    const [exclusive, parallel, task] = designer.draft.value.nodes

    designer.connect(exclusive!.id, task!.id)
    designer.condition('days > 3')
    designer.condition('days > 5')
    expect(designer.edge.value?.condition).toBe('days > 5')
    designer.undo()
    expect(designer.edge.value?.condition).toBe('')
    designer.redo()
    expect(designer.edge.value?.condition).toBe('days > 5')

    designer.connect(parallel!.id, task!.id)
    designer.condition('false')
    expect(designer.edge.value?.condition).toBe('')
    designer.undo()
    expect(designer.draft.value.edges).toHaveLength(1)
  })

  it('连续输入表达式只合并为一个历史步骤', () => {
    const designer = useDesigner()
    designer.add('userTask', { x: 10, y: 20 })

    designer.assign({ userType: 'assignee', mode: 'expression', value: '' })
    designer.assign({ userType: 'assignee', mode: 'expression', value: '${A}' })
    designer.assign({ userType: 'assignee', mode: 'expression', value: '${B}' })

    expect(designer.node.value?.assignment?.value).toBe('${B}')
    designer.undo()
    expect(designer.node.value?.assignment).toEqual({
      userType: 'assignee',
      mode: 'expression',
      value: '',
    })
    designer.redo()
    expect(designer.node.value?.assignment?.value).toBe('${B}')
  })

  it('合并连续名称编辑并清理撤销后的重做分支', () => {
    const designer = useDesigner()
    designer.add('userTask', { x: 10, y: 20 })
    designer.rename('初审')
    designer.rename('复审')

    designer.undo()
    expect(designer.node.value?.label).toBe('审批任务')
    expect(designer.canRedo.value).toBe(true)

    designer.rename('终审')
    expect(designer.canRedo.value).toBe(false)
    designer.redo()
    expect(designer.node.value?.label).toBe('终审')
    designer.undo()
    expect(designer.node.value?.label).toBe('审批任务')
  })

  it('移动节点坐标且忽略相同位置的提交', () => {
    const designer = useDesigner()
    designer.add('userTask', { x: 10, y: 20 })
    const id = designer.draft.value.nodes[0]!.id

    designer.move(id, { x: 10, y: 20 })
    designer.undo()
    expect(designer.draft.value.nodes).toHaveLength(0)
    designer.redo()

    designer.move(id, { x: 80, y: 120 })
    expect(designer.node.value).toMatchObject({ x: 80, y: 120 })
    designer.undo()
    expect(designer.node.value).toMatchObject({ x: 10, y: 20 })
  })

  it('复制节点时隔离审批配置和历史快照', () => {
    const designer = useDesigner()
    designer.add('userTask', { x: 10, y: 20 })
    const originalId = designer.draft.value.nodes[0]!.id
    designer.assign({ userType: 'candidateGroups', mode: 'fixed', value: 'finance' })
    const original = designer.draft.value.nodes.find(item => item.id === originalId)!
    const originalAssignment = original.assignment

    const copyId = designer.duplicate()
    const copy = designer.node.value!
    expect(copyId).toBe(copy.id)
    expect(designer.selectedId.value).toBe(copyId)
    expect(copy.id).not.toBe(original.id)
    expect(copy).toMatchObject({ x: original.x + 40, y: original.y + 80 })
    expect(copy.assignment).toEqual(original.assignment)
    expect(copy.assignment).not.toBe(original.assignment)

    designer.assign({ userType: 'candidateGroups', mode: 'fixed', value: 'audit' })
    expect(designer.draft.value.nodes.find(item => item.id === original.id)?.assignment?.value).toBe('finance')
    designer.undo()
    const restoredCopy = designer.draft.value.nodes.find(item => item.id === copyId)!
    expect(restoredCopy.assignment?.value).toBe('finance')
    expect(restoredCopy.assignment).not.toBe(originalAssignment)

    designer.select(original.id)
    const secondCopyId = designer.duplicate()
    const secondCopy = designer.node.value!
    const firstCopy = designer.draft.value.nodes.find(item => item.id === copyId)!
    expect(secondCopyId).toBe(secondCopy.id)
    expect(designer.selectedId.value).toBe(secondCopyId)
    expect(designer.draft.value.nodes).toHaveLength(3)
    expect(secondCopy.id).not.toBe(original.id)
    expect(secondCopy.id).not.toBe(copyId)
    expect(secondCopy).toMatchObject({ x: original.x + 40, y: original.y + 160 })
    expect(firstCopy).toMatchObject({
      x: original.x + 40,
      y: original.y + 80,
      assignment: { userType: 'candidateGroups', mode: 'fixed', value: 'finance' },
    })
  })

  it('首次保存锁定流程标识并折叠仅修改标识的历史步骤', () => {
    const designer = useDesigner()
    designer.changeKey('purchaseApproval')
    designer.changeKey('purchaseApprovalV2')
    designer.add('startEvent', { x: 0, y: 0 })
    const snapshot = designer.draft.value

    expect(designer.keyLocked.value).toBe(false)
    designer.markSaved(snapshot)

    expect(designer.keyLocked.value).toBe(true)
    expect(designer.dirty.value).toBe(false)
    const saved = designer.draft.value
    designer.changeKey('forbidden')
    expect(designer.draft.value).toBe(saved)
    expect(designer.draft.value.key).toBe('purchaseApprovalV2')

    designer.undo()
    expect(designer.draft.value).toMatchObject({
      key: 'purchaseApprovalV2',
      nodes: [],
      edges: [],
    })
    expect(designer.canUndo.value).toBe(false)
    designer.redo()
    expect(designer.draft.value).toBe(snapshot)
    expect(designer.canRedo.value).toBe(false)
    expect(designer.dirty.value).toBe(false)
  })

  it('保存后保留当前选择和双向撤销重做', () => {
    const designer = useDesigner()
    designer.changeKey('approval')
    designer.add('startEvent', { x: 0, y: 0 })
    designer.add('userTask', { x: 160, y: 0 })
    const [start, task] = designer.draft.value.nodes
    designer.connect(start!.id, task!.id)
    designer.undo()
    designer.select(task!.id)
    const snapshot = designer.draft.value

    expect(designer.canUndo.value).toBe(true)
    expect(designer.canRedo.value).toBe(true)
    designer.markSaved(snapshot)

    expect(designer.selectedId.value).toBe(task!.id)
    expect(designer.node.value).toBe(task)
    expect(designer.dirty.value).toBe(false)
    expect(designer.canUndo.value).toBe(true)
    expect(designer.canRedo.value).toBe(true)

    designer.changeKey('forbidden')
    expect(designer.draft.value).toBe(snapshot)
    designer.undo()
    expect(designer.draft.value.key).toBe('approval')
    expect(designer.draft.value.nodes.map(node => node.id)).toEqual([start!.id])
    expect(designer.dirty.value).toBe(true)
    designer.redo()
    expect(designer.draft.value).toBe(snapshot)
    expect(designer.dirty.value).toBe(false)
    designer.redo()
    expect(designer.draft.value.edges).toHaveLength(1)
    expect(designer.dirty.value).toBe(true)
  })

  it('慢请求完成时只确认提交快照，期间的新修改保持未保存', () => {
    const designer = useDesigner()
    designer.changeKey('approval')
    designer.add('userTask', { x: 20, y: 30 })
    designer.assign({ userType: 'candidateGroups', mode: 'fixed', value: 'finance' })
    const submitted = designer.draft.value
    const taskId = designer.node.value!.id

    designer.rename('提交后修改')
    const modified = designer.draft.value
    designer.markSaved(submitted)

    expect(designer.draft.value).toBe(modified)
    expect(designer.selectedId.value).toBe(taskId)
    expect(designer.keyLocked.value).toBe(true)
    expect(designer.dirty.value).toBe(true)
    designer.undo()
    expect(designer.draft.value).toBe(submitted)
    expect(designer.dirty.value).toBe(false)
    designer.redo()
    expect(designer.draft.value).toBe(modified)
    expect(designer.dirty.value).toBe(true)
  })

  it('删除节点连带移除相关连线并可通过历史完整恢复', () => {
    const designer = useDesigner()
    designer.add('startEvent', { x: 0, y: 0 })
    designer.add('userTask', { x: 100, y: 0 })
    designer.add('endEvent', { x: 300, y: 0 })
    const [start, task, end] = designer.draft.value.nodes
    designer.connect(start!.id, task!.id)
    designer.connect(task!.id, end!.id)

    designer.select(task!.id)
    designer.remove()

    expect(designer.draft.value.nodes.map(item => item.id)).toEqual([start!.id, end!.id])
    expect(designer.draft.value.edges).toEqual([])
    expect(designer.selectedId.value).toBe('')

    designer.undo()
    expect(designer.draft.value.nodes).toHaveLength(3)
    expect(designer.draft.value.edges.map(({ source, target }) => [source, target])).toEqual([
      [start!.id, task!.id],
      [task!.id, end!.id],
    ])
    designer.redo()
    expect(designer.draft.value.nodes).toHaveLength(2)
    expect(designer.draft.value.edges).toEqual([])
  })
})

const DialogStub = defineComponent({
  inheritAttrs: false,
  setup(_, { slots }) {
    return () => h('div', [slots.header?.(), slots.default?.()])
  },
})

function mountDesigner() {
  const routeRecord = {
    leaveGuards: new Set<() => unknown>(),
    updateGuards: new Set<() => unknown>(),
  }
  return mount(FlowDesigner, {
    global: {
      provide: {
        [matchedRouteKey as symbol]: computed(() => routeRecord),
      },
      stubs: {
        ElDialog: DialogStub,
        ElButton: true,
        ElDivider: true,
        DesignerProperties: true,
      },
    },
  })
}

function paneTransform(view: ReturnType<typeof mountDesigner>) {
  const style = view.find('.vue-flow__transformationpane').attributes('style') || ''
  const match = style.match(
    /translate\(\s*([-+\d.eE]+)px\s*,\s*([-+\d.eE]+)px\s*\)\s*scale\(\s*([-+\d.eE]+)\s*\)/,
  )
  expect(match, style).not.toBeNull()
  return {
    x: Number(match![1]),
    y: Number(match![2]),
    zoom: Number(match![3]),
  }
}

function canvasBounds(view: ReturnType<typeof mountDesigner>) {
  const flow = view.findComponent(VueFlow)
  const nodes = flow.props('nodes') as Array<{
    position: { x: number; y: number }
    width: number
    height: number
  }>
  expect(nodes.length).toBeGreaterThan(0)
  expect(nodes.every(node => [node.position.x, node.position.y, node.width, node.height]
    .every(Number.isFinite))).toBe(true)
  const transform = paneTransform(view)
  const rawLeft = Math.min(...nodes.map(node => node.position.x))
  const rawTop = Math.min(...nodes.map(node => node.position.y))
  const rawRight = Math.max(...nodes.map(node => node.position.x + node.width))
  const rawBottom = Math.max(...nodes.map(node => node.position.y + node.height))
  const width = (flow.element as HTMLElement).clientWidth
  const height = (flow.element as HTMLElement).clientHeight
  return {
    ...transform,
    width,
    height,
    rawLeft,
    rawTop,
    rawRight,
    rawBottom,
    left: transform.x + rawLeft * transform.zoom,
    top: transform.y + rawTop * transform.zoom,
    right: transform.x + rawRight * transform.zoom,
    bottom: transform.y + rawBottom * transform.zoom,
  }
}

async function importBpmn(
  view: ReturnType<typeof mountDesigner>,
  xml: string,
  nodeCount: number,
) {
  await nextTick()
  const input = view.find('input[type="file"]')
  Object.defineProperty(input.element, 'files', {
    configurable: true,
    value: [{ name: 'import.bpmn', text: async () => xml }],
  })
  await input.trigger('change')
  await vi.waitFor(() => expect(view.findAll('.vue-flow__node')).toHaveLength(nodeCount))
}

describe('BPMN 设计器 Vue Flow 画布', () => {
  it('真实画布保留新建连线并支持重复拦截和撤销重做', async () => {
    const errorSpy = vi.spyOn(console, 'error').mockImplementation(() => {})
    const warnSpy = vi.spyOn(console, 'warn').mockImplementation(() => {})
    const view = mountDesigner()

    await nextTick()
    const flow = view.findComponent(VueFlow)
    expect(flow.exists()).toBe(true)

    await view.find('[data-kind="startEvent"]').trigger('click')
    await view.find('[data-kind="userTask"]').trigger('click')
    await vi.waitFor(() => expect(view.findAll('.vue-flow__node')).toHaveLength(2))

    const connection = { source: 'startEvent_1', target: 'userTask_2' }
    flow.vm.$emit('connect', connection)
    await vi.waitFor(() => expect(view.findAll('.vue-flow__edge')).toHaveLength(1))
    expect(view.find('.vue-flow__edge').attributes('data-id')).toBe('flow_3')

    flow.vm.$emit('connect', connection)
    await nextTick()
    expect(view.findAll('.vue-flow__edge')).toHaveLength(1)

    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'z', ctrlKey: true }))
    await vi.waitFor(() => expect(view.findAll('.vue-flow__edge')).toHaveLength(0))

    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'y', ctrlKey: true }))
    await vi.waitFor(() => expect(view.findAll('.vue-flow__edge')).toHaveLength(1))
    expect(view.find('.vue-flow__edge').attributes('data-id')).toBe('flow_3')
    expect(errorSpy).not.toHaveBeenCalled()
    expect(warnSpy).not.toHaveBeenCalled()
  })

  it('快捷键复制当前节点并选中副本', async () => {
    const errorSpy = vi.spyOn(console, 'error').mockImplementation(() => {})
    const warnSpy = vi.spyOn(console, 'warn').mockImplementation(() => {})
    const view = mountDesigner()

    await nextTick()
    await view.find('[data-kind="userTask"]').trigger('click')
    await vi.waitFor(() => expect(view.findAll('.vue-flow__node')).toHaveLength(1))

    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'd', ctrlKey: true }))
    await vi.waitFor(() => expect(view.findAll('.vue-flow__node')).toHaveLength(2))
    const original = view.find('.vue-flow__node[data-id="userTask_1"]')
    const copy = view.find('.vue-flow__node[data-id="userTask_2"]')
    expect(original.exists()).toBe(true)
    expect(copy.exists()).toBe(true)
    expect(original.find('.designer-node').classes()).not.toContain('is-selected')
    expect(copy.find('.designer-node').classes()).toContain('is-selected')
    expect(errorSpy).not.toHaveBeenCalled()
    expect(warnSpy).not.toHaveBeenCalled()
  })

  it('导入带负坐标 DI 的流程后适配画布且小地图覆盖完整边界', async () => {
    const errorSpy = vi.spyOn(console, 'error').mockImplementation(() => {})
    const warnSpy = vi.spyOn(console, 'warn').mockImplementation(() => {})
    const view = mountDesigner()
    const xml = `<?xml version="1.0" encoding="UTF-8"?>
<definitions xmlns="http://www.omg.org/spec/BPMN/20100524/MODEL"
  xmlns:flowable="http://flowable.org/bpmn"
  xmlns:bpmndi="http://www.omg.org/spec/BPMN/20100524/DI"
  xmlns:dc="http://www.omg.org/spec/DD/20100524/DC"
  xmlns:di="http://www.omg.org/spec/DD/20100524/DI">
  <process id="negativeProcess" name="负坐标流程">
    <startEvent id="start" name="开始" />
    <userTask id="review" name="复核"
      flowable:assignee="admin" flowable:userType="assignee" flowable:dataType="fixed" />
    <endEvent id="end" name="结束" />
    <sequenceFlow id="flow1" sourceRef="start" targetRef="review" />
    <sequenceFlow id="flow2" sourceRef="review" targetRef="end" />
  </process>
  <bpmndi:BPMNDiagram id="diagram">
    <bpmndi:BPMNPlane id="plane" bpmnElement="negativeProcess">
      <bpmndi:BPMNShape id="shape_start" bpmnElement="start">
        <dc:Bounds x="-320" y="-180" width="48" height="48" />
      </bpmndi:BPMNShape>
      <bpmndi:BPMNShape id="shape_review" bpmnElement="review">
        <dc:Bounds x="-60" y="-140" width="152" height="64" />
      </bpmndi:BPMNShape>
      <bpmndi:BPMNShape id="shape_end" bpmnElement="end">
        <dc:Bounds x="300" y="-160" width="48" height="48" />
      </bpmndi:BPMNShape>
      <bpmndi:BPMNEdge id="edge_flow1" bpmnElement="flow1">
        <di:waypoint x="-272" y="-156" />
        <di:waypoint x="-60" y="-108" />
      </bpmndi:BPMNEdge>
      <bpmndi:BPMNEdge id="edge_flow2" bpmnElement="flow2">
        <di:waypoint x="92" y="-108" />
        <di:waypoint x="300" y="-136" />
      </bpmndi:BPMNEdge>
    </bpmndi:BPMNPlane>
  </bpmndi:BPMNDiagram>
</definitions>`

    await importBpmn(view, xml, 3)
    await vi.waitFor(() => {
      const bounds = canvasBounds(view)
      expect(bounds.zoom).toBeCloseTo(656 / 668)
      expect(bounds.top).toBeGreaterThanOrEqual(0)
    })
    const bounds = canvasBounds(view)
    expect(bounds.rawTop).toBe(-180)
    expect(bounds.y).toBeGreaterThan(0)
    expect(bounds.left).toBeGreaterThanOrEqual(0)
    expect(bounds.top).toBeGreaterThan(0)
    expect(bounds.right).toBeLessThanOrEqual(bounds.width + 0.5)
    expect(bounds.bottom).toBeLessThanOrEqual(bounds.height + 0.5)

    const viewBox = view.find('svg[aria-label="流程小地图"]').attributes('viewBox')!
      .split(' ')
      .map(Number)
    expect(viewBox).toHaveLength(4)
    const [viewX, viewY, viewWidth, viewHeight] = viewBox as [number, number, number, number]
    expect(viewX).toBeLessThanOrEqual(-320)
    expect(viewY).toBeLessThanOrEqual(-180)
    expect(viewX + viewWidth).toBeGreaterThanOrEqual(348)
    expect(viewY + viewHeight).toBeGreaterThanOrEqual(-76)
    expect(errorSpy).not.toHaveBeenCalled()
    expect(warnSpy).not.toHaveBeenCalled()
  })

  it('慢保存期间的新修改在响应后保持未保存并可撤销重做', async () => {
    const errorSpy = vi.spyOn(console, 'error').mockImplementation(() => {})
    const warnSpy = vi.spyOn(console, 'warn').mockImplementation(() => {})
    let finishSave!: (value: { data: { version: number } }) => void
    importDefinitionJsonMock.mockImplementationOnce(() => new Promise(resolve => {
      finishSave = resolve
    }))
    const view = mountDesigner()
    const xml = `<?xml version="1.0" encoding="UTF-8"?>
<definitions xmlns="http://www.omg.org/spec/BPMN/20100524/MODEL"
  xmlns:flowable="http://flowable.org/bpmn">
  <process id="reviewProcess" name="审批流程">
    <startEvent id="start" name="开始" />
    <userTask id="review" name="复核"
      flowable:assignee="admin" flowable:userType="assignee" flowable:dataType="fixed" />
    <endEvent id="end" name="结束" />
    <sequenceFlow id="flow1" sourceRef="start" targetRef="review" />
    <sequenceFlow id="flow2" sourceRef="review" targetRef="end" />
  </process>
</definitions>`

    await importBpmn(view, xml, 3)
    await vi.waitFor(() => {
      const bounds = canvasBounds(view)
      expect(bounds.zoom).toBeCloseTo(1.25)
      expect(bounds.top).toBeGreaterThanOrEqual(0)
    })
    const imported = canvasBounds(view)
    expect(imported.rawTop).toBeLessThan(0)
    expect(imported.x).toBeGreaterThan(0)
    expect(imported.y).toBeGreaterThan(0)
    expect(imported.left).toBeGreaterThanOrEqual(0)
    expect(imported.top).toBeGreaterThan(0)
    expect(imported.right).toBeLessThanOrEqual(imported.width + 0.5)
    expect(imported.bottom).toBeLessThanOrEqual(imported.height + 0.5)
    expect(view.find('.document span').text()).toBe('未保存')

    window.dispatchEvent(new KeyboardEvent('keydown', { key: 's', ctrlKey: true }))
    await vi.waitFor(() => expect(importDefinitionJsonMock).toHaveBeenCalledTimes(1))
    expect(view.find('.document span').text()).toBe('保存中')
    const submitted = importDefinitionJsonMock.mock.calls[0]?.[0] as { name: string; xml: string }
    expect(submitted.name).toBe('审批流程')
    expect(submitted.xml).toContain('id="reviewProcess"')

    const flow = view.findComponent(VueFlow)
    flow.vm.$emit('nodeDragStop', {
      node: { id: 'review', position: { x: 420, y: 160 } },
    })
    finishSave({ data: { version: 2 } })
    await vi.waitFor(() => expect(view.find('.document span').text()).toBe('未保存'))

    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'z', ctrlKey: true }))
    await vi.waitFor(() => expect(view.find('.document span').text()).toBe('已保存'))
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'y', ctrlKey: true }))
    await vi.waitFor(() => expect(view.find('.document span').text()).toBe('未保存'))
    expect(errorSpy).not.toHaveBeenCalled()
    expect(warnSpy).not.toHaveBeenCalled()
  })
})
