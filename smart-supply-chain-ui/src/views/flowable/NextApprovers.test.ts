// 动态审批人回归测试：覆盖选择校验、去重合入和节点变化
import { afterEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { defineComponent } from 'vue'
import ElementPlus, { ElAlert, ElMessage } from 'element-plus'
import NextApprovers from './NextApprovers.vue'
import type { NextNode } from '../../types/workflow'

const ApproverSelectStub = defineComponent({
  name: 'ApproverSelect',
  props: {
    modelValue: { type: String, default: '' },
    groups: Boolean,
    multiple: Boolean,
  },
  emits: ['update:modelValue'],
  template: '<div class="approver-select-stub">{{ modelValue }}</div>',
})

// 构造下一节点默认值，测试只覆盖与场景有关的属性
function nextNode(overrides: Partial<NextNode> = {}): NextNode {
  return {
    nodeKey: 'approve',
    nodeName: '部门审批',
    type: 'assignee',
    dataType: 'dynamic',
    vars: 'approval',
    assignee: '',
    candidates: '',
    ...overrides,
  }
}

function mountApprovers(nodes: NextNode[]) {
  const wrapper = mount(NextApprovers, {
    props: { nodes },
    global: {
      plugins: [ElementPlus],
      stubs: { ApproverSelect: ApproverSelectStub },
    },
  })
  const api = wrapper.vm as unknown as {
    getVariables: () => Record<string, string> | null
  }
  const select = () => wrapper.findComponent({ name: 'ApproverSelect' })
  return { wrapper, api, select }
}

afterEach(() => {
  vi.restoreAllMocks()
})

describe('NextApprovers 动态审批人', () => {
  it('动态单选只接受一个审批人编号并清理空格', async () => {
    const warning = vi.spyOn(ElMessage, 'warning').mockImplementation(() => undefined as never)
    const { wrapper, api, select } = mountApprovers([nextNode()])

    expect(select().props()).toMatchObject({ groups: false, multiple: false, modelValue: '' })
    expect(api.getVariables()).toBeNull()
    expect(warning).toHaveBeenLastCalledWith('请为“部门审批”选择审批人')

    select().vm.$emit('update:modelValue', ' 102 ')
    await wrapper.vm.$nextTick()
    expect(api.getVariables()).toEqual({ approval: '102' })

    select().vm.$emit('update:modelValue', '102,103')
    await wrapper.vm.$nextTick()
    expect(api.getVariables()).toBeNull()
    expect(warning).toHaveBeenLastCalledWith('请为“部门审批”选择审批人')
  })

  it.each([
    ['candidateUsers', false],
    ['candidateGroups', true],
    ['multiInstance', false],
  ] as const)('动态多选类型 %s 去重并保持首次选择顺序', async (type, groups) => {
    const { wrapper, api, select } = mountApprovers([
      nextNode({ type, nodeName: groups ? '审批角色' : '会签审批人' }),
    ])

    expect(select().props()).toMatchObject({ groups, multiple: true })
    select().vm.$emit('update:modelValue', ' 102, 103,102 ,104, 103 ')
    await wrapper.vm.$nextTick()
    expect(api.getVariables()).toEqual({ approval: '102,103,104' })
  })

  it.each(['__proto__', 'prototype', 'constructor', 'INITIATOR', 'formJson'])(
    '保留变量 %s 禁用选择并阻止提交',
    (vars) => {
      const error = vi.spyOn(ElMessage, 'error').mockImplementation(() => undefined as never)
      const { wrapper, api, select } = mountApprovers([nextNode({ vars })])

      expect(select().exists()).toBe(false)
      expect(wrapper.getComponent(ElAlert).props('title')).toBe('审批人变量冲突，请检查流程定义')
      expect(api.getVariables()).toBeNull()
      expect(error).toHaveBeenCalledWith('流程定义中的审批人变量无效')
    },
  )

  it('并行节点共用变量但分配类型冲突时禁止选择', () => {
    const error = vi.spyOn(ElMessage, 'error').mockImplementation(() => undefined as never)
    const { wrapper, api, select } = mountApprovers([
      nextNode({ nodeKey: 'parallel-user', nodeName: '业务初审', type: 'candidateUsers' }),
      nextNode({ nodeKey: 'parallel-role', nodeName: '财务会签', type: 'candidateGroups' }),
    ])

    expect(select().exists()).toBe(false)
    expect(wrapper.getComponent(ElAlert).props('title')).toBe('审批人变量冲突，请检查流程定义')
    expect(wrapper.text()).toContain('业务初审、财务会签')
    expect(api.getVariables()).toBeNull()
    expect(error).toHaveBeenCalledWith('流程定义中的审批人变量无效')
  })

  it('并行节点共用同一变量且类型一致时只渲染一个选择器', async () => {
    const { wrapper, api, select } = mountApprovers([
      nextNode({ nodeKey: 'first', nodeName: '初审' }),
      nextNode({ nodeKey: 'second', nodeName: '复核' }),
    ])

    expect(wrapper.findAllComponents({ name: 'ApproverSelect' })).toHaveLength(1)
    expect(wrapper.text()).toContain('初审、复核')
    select().vm.$emit('update:modelValue', '201')
    await wrapper.vm.$nextTick()
    expect(api.getVariables()).toEqual({ approval: '201' })
  })

  it('空下一节点数组提示流程将直接结束并允许提交', () => {
    const { wrapper, api } = mountApprovers([])

    expect(wrapper.text()).toContain('当前分支没有下一审批节点')
    expect(wrapper.findAllComponents({ name: 'ApproverSelect' })).toHaveLength(0)
    expect(api.getVariables()).toEqual({})
  })

  it('节点变化时清空旧选项并要求重新选择', async () => {
    const warning = vi.spyOn(ElMessage, 'warning').mockImplementation(() => undefined as never)
    const { wrapper, api, select } = mountApprovers([nextNode({ nodeName: '部门审批' })])

    select().vm.$emit('update:modelValue', '102')
    await wrapper.vm.$nextTick()
    expect(api.getVariables()).toEqual({ approval: '102' })

    await wrapper.setProps({ nodes: [nextNode({ nodeName: '财务审批' })] })
    expect(select().props('modelValue')).toBe('')
    expect(api.getVariables()).toBeNull()
    expect(warning).toHaveBeenLastCalledWith('请为“财务审批”选择审批人')

    select().vm.$emit('update:modelValue', '205')
    await wrapper.vm.$nextTick()
    expect(api.getVariables()).toEqual({ approval: '205' })
  })
})
