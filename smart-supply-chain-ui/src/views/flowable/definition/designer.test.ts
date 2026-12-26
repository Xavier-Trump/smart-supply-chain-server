import { afterEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, mount } from '@vue/test-utils'
import { computed, defineComponent, h, nextTick } from 'vue'
import { VueFlow } from '@vue-flow/core'
import { matchedRouteKey } from 'vue-router'
import { setupVueFlowTestDom } from '../vueFlowTest'
import FlowDesigner from './FlowDesigner.vue'
import { nodeSize, useDesigner, type NodeKind } from './designer'

enableAutoUnmount(afterEach)
afterEach(() => vi.restoreAllMocks())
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

    designer.duplicate()
    const copy = designer.node.value!
    const copyId = copy.id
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
    designer.duplicate()
    const secondCopy = designer.node.value!
    const firstCopy = designer.draft.value.nodes.find(item => item.id === copyId)!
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

describe('BPMN 设计器 Vue Flow 画布', () => {
  it('真实画布保留新建连线并支持重复拦截和撤销重做', async () => {
    const errorSpy = vi.spyOn(console, 'error').mockImplementation(() => {})
    const warnSpy = vi.spyOn(console, 'warn').mockImplementation(() => {})
    const routeRecord = {
      leaveGuards: new Set<() => unknown>(),
      updateGuards: new Set<() => unknown>(),
    }
    const view = mount(FlowDesigner, {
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
})
