import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { defineComponent, nextTick } from 'vue'
import { getTaskForm } from '../../../../api/workflow'
import type { FormModel, FormSchema } from '../../../../components/formRender/types'
import { useUserStore } from '../../../../stores/user'
import type { FlowRecord, ProcessInstance } from '../../../../types/workflow'
import NodeDetails from './NodeDetails.vue'
import type { Diagram, DiagramNode } from './diagram'

vi.mock('../../../../api/workflow', () => ({ getTaskForm: vi.fn() }))

enableAutoUnmount(afterEach)

const approvalNode: DiagramNode = {
  id: 'approve',
  kind: 'userTask',
  label: '部门审批',
  x: 0,
  y: 0,
  width: 136,
  height: 56,
}

const diagram: Diagram = {
  name: '采购审批',
  nodes: [
    approvalNode,
    { id: 'finance', kind: 'userTask', label: '财务审核', x: 198, y: 0, width: 136, height: 56 },
  ],
  edges: [{ id: 'next', source: 'approve', target: 'finance', label: '同意', points: [] }],
}

const runningInstance: ProcessInstance = {
  id: 'instance-1',
  procDefId: 'purchase',
  businessKey: 'business-1',
  startUserId: 1,
  startTime: '2026-01-01T08:00:00Z',
  endTime: null,
  status: 1,
  deleteReason: '',
}

const readOnlySchema: FormSchema = {
  widgetList: [
    { id: 'memo', type: 'input', options: { defaultValue: '默认意见' } },
    { id: 'note', type: 'input', options: { defaultValue: '默认备注' } },
    { id: 'days', type: 'number', options: { defaultValue: 3 } },
  ],
}

type FormTaskResponse = Awaited<ReturnType<typeof getTaskForm>>

function makeRecord(overrides: Partial<FlowRecord> = {}): FlowRecord {
  return {
    taskId: 'task-1',
    taskName: '部门审批',
    activityId: 'approve',
    activityType: 'userTask',
    typeName: '',
    assigneeId: 1,
    assigneeName: '审批人',
    deptName: '',
    createTime: '2026-01-01T08:00:00Z',
    finishTime: null,
    duration: '',
    comment: null,
    ...overrides,
  }
}

function formResponse(formJson: FormSchema, variables: FormModel = {}): FormTaskResponse {
  return { code: 200, msg: '成功', data: { ...variables, formJson } }
}

function deferred<T>() {
  let resolve!: (value: T | PromiseLike<T>) => void
  let reject!: (reason?: unknown) => void
  const promise = new Promise<T>((resolvePromise, rejectPromise) => {
    resolve = resolvePromise
    reject = rejectPromise
  })
  return { promise, resolve, reject }
}

const ElDrawerStub = defineComponent({
  name: 'ElDrawer',
  props: { modelValue: Boolean, title: String },
  emits: ['update:modelValue', 'closed'],
  template: '<section class="drawer"><slot /></section>',
})

const ElTagStub = defineComponent({
  name: 'ElTag',
  template: '<span class="tag"><slot /></span>',
})

const ElButtonStub = defineComponent({
  name: 'ElButton',
  emits: ['click'],
  template: `<button type="button" @click="$emit('click')"><slot /></button>`,
})

const FormRenderStub = defineComponent({
  name: 'FormRender',
  props: { schema: Object, modelValue: Object, disabledAll: Boolean },
  template: '<div class="form-stub" :data-disabled="String(Boolean(disabledAll))" :data-model="JSON.stringify(modelValue)" />',
})

const FlowRecordsStub = defineComponent({
  name: 'FlowRecords',
  props: ['records', 'status'],
  template: `<div class="records-stub" :data-ids="(records || []).map((row) => row.taskId).join(',')" :data-status="status" />`,
})

function grantPermissions(permissions: string[]) {
  useUserStore().profile = {
    user: { userId: 1, userName: 'tester', nickName: '测试用户' },
    roles: [],
    permissions,
  }
}

function mountDetails(options: {
  node?: DiagramNode
  diagram?: Diagram
  instance?: ProcessInstance
  records?: FlowRecord[]
  recordError?: string
} = {}) {
  return mount(NodeDetails, {
    props: {
      node: options.node ?? approvalNode,
      diagram: options.diagram ?? diagram,
      instance: options.instance ?? runningInstance,
      records: options.records ?? [],
      recordError: options.recordError ?? '',
    },
    global: {
      stubs: {
        ElDrawer: ElDrawerStub,
        ElTag: ElTagStub,
        ElButton: ElButtonStub,
        FormRender: FormRenderStub,
        FlowRecords: FlowRecordsStub,
      },
    },
  })
}

beforeEach(() => {
  setActivePinia(createPinia())
  vi.mocked(getTaskForm).mockReset()
})

describe('节点详情', () => {
  it('按当前节点过滤多次审批，并优先使用运行中的待办编号', async () => {
    grantPermissions(['flowable:form:query'])
    vi.mocked(getTaskForm).mockResolvedValue(formResponse(readOnlySchema, { memo: '待办表单' }))
    const view = mountDetails({
      records: [
        makeRecord({ taskId: 'other-task', activityId: 'finance' }),
        makeRecord({ taskId: 'history-new', finishTime: '2026-01-03T08:00:00Z' }),
        makeRecord({ taskId: 'pending-task', finishTime: null }),
        makeRecord({ taskId: 'history-old', finishTime: '2026-01-01T08:00:00Z' }),
      ],
    })

    await flushPromises()

    expect(view.find('.records-stub').attributes('data-ids')).toBe('history-new,pending-task,history-old')
    expect(getTaskForm).toHaveBeenCalledExactlyOnceWith('pending-task')
    expect(view.find('.form-stub').attributes('data-model')).toBe('{"memo":"待办表单"}')
  })

  it('实例已结束时忽略未完成任务，使用最近一次已办编号', async () => {
    grantPermissions(['flowable:form:query'])
    vi.mocked(getTaskForm).mockResolvedValue(formResponse(readOnlySchema, { memo: '历史表单' }))
    const view = mountDetails({
      instance: { ...runningInstance, status: 2, endTime: '2026-01-04T08:00:00Z' },
      records: [
        makeRecord({ taskId: 'history-old', finishTime: '2026-01-01T08:00:00Z' }),
        makeRecord({ taskId: 'unfinished', finishTime: null }),
        makeRecord({ taskId: 'history-new', finishTime: '2026-01-03T08:00:00Z' }),
      ],
    })

    await flushPromises()

    expect(getTaskForm).toHaveBeenCalledExactlyOnceWith('history-new')
    expect(view.find('.form-stub').attributes('data-model')).toBe('{"memo":"历史表单"}')
  })

  it('只读表单保留已保存值，不回填字段默认值', async () => {
    grantPermissions(['flowable:form:query'])
    vi.mocked(getTaskForm).mockResolvedValue(formResponse(readOnlySchema, { memo: '已保存意见' }))
    const view = mountDetails({ records: [makeRecord({ taskId: 'task-form' })] })

    await flushPromises()

    const form = view.find('.form-stub')
    expect(form.attributes('data-disabled')).toBe('true')
    expect(JSON.parse(form.attributes('data-model') || '{}')).toEqual({ memo: '已保存意见' })
  })

  it('缺少表单查询权限时不请求表单', async () => {
    grantPermissions([])
    const view = mountDetails({ records: [makeRecord({ taskId: 'task-no-permission' })] })

    await flushPromises()

    expect(getTaskForm).not.toHaveBeenCalled()
    expect(view.text()).toContain('暂无表单查询权限')
    expect(view.find('.form-stub').exists()).toBe(false)
  })

  it('没有审批记录或记录加载失败时不请求表单', async () => {
    grantPermissions(['flowable:form:query'])
    const empty = mountDetails({ records: [] })
    const broken = mountDetails({ records: [makeRecord({ taskId: 'task-broken' })], recordError: '流转记录加载失败' })

    await flushPromises()

    expect(empty.text()).toContain('暂无审批记录')
    expect(broken.text()).toContain('流转记录加载失败')
    expect(getTaskForm).not.toHaveBeenCalled()
  })

  it('慢返回的旧表单不会覆盖后来切换到的待办表单', async () => {
    grantPermissions(['flowable:form:query'])
    const first = deferred<FormTaskResponse>()
    const second = deferred<FormTaskResponse>()
    vi.mocked(getTaskForm).mockReturnValueOnce(first.promise).mockReturnValueOnce(second.promise)
    const view = mountDetails({ records: [makeRecord({ taskId: 'task-old' })] })

    expect(getTaskForm).toHaveBeenLastCalledWith('task-old')
    expect(view.text()).toContain('表单加载中')

    await view.setProps({ records: [makeRecord({ taskId: 'task-new' })] })
    await nextTick()
    expect(getTaskForm).toHaveBeenLastCalledWith('task-new')

    second.resolve(formResponse(readOnlySchema, { memo: '新待办表单' }))
    await flushPromises()
    expect(view.find('.form-stub').attributes('data-model')).toBe('{"memo":"新待办表单"}')

    first.resolve(formResponse(readOnlySchema, { memo: '旧表单' }))
    await flushPromises()
    expect(view.find('.form-stub').attributes('data-model')).toBe('{"memo":"新待办表单"}')
    expect(view.text()).not.toContain('表单加载中')
  })

  it('表单加载失败后显示重试，点击重试可恢复表单', async () => {
    grantPermissions(['flowable:form:query'])
    vi.mocked(getTaskForm)
      .mockRejectedValueOnce(new Error('暂时不可用'))
      .mockResolvedValueOnce(formResponse(readOnlySchema, { memo: '重试成功' }))
    const view = mountDetails({ records: [makeRecord({ taskId: 'task-retry' })] })

    await flushPromises()
    expect(view.text()).toContain('表单加载失败')
    expect(view.find('.form-stub').exists()).toBe(false)

    await view.get('button').trigger('click')
    await flushPromises()

    expect(getTaskForm).toHaveBeenCalledTimes(2)
    expect(getTaskForm).toHaveBeenNthCalledWith(1, 'task-retry')
    expect(getTaskForm).toHaveBeenNthCalledWith(2, 'task-retry')
    expect(view.find('.form-stub').attributes('data-model')).toBe('{"memo":"重试成功"}')
  })
})
