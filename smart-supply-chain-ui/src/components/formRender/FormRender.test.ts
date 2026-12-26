// FormRender 组件测试：覆盖渲染、校验、禁用与数据流
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import ElementPlus, {
  ElCheckbox,
  ElDatePicker,
  ElFormItem,
  ElInput,
  ElInputNumber,
  ElRadio,
  ElSelect,
} from 'element-plus'
import FormRender from './FormRender.vue'
import type { FormModel, FormSchema, FormWidget } from './types'

// jsdom 缺少 ResizeObserver，Element Plus 弹层/选择器组件依赖该 API，这里统一 polyfill
class ResizeObserverMock {
  observe() {}
  unobserve() {}
  disconnect() {}
}
globalThis.ResizeObserver = ResizeObserverMock as unknown as typeof ResizeObserver

// 便捷构造部件：默认 input 类型、空 options，按需覆盖
function baseWidget(overrides: Partial<FormWidget>): FormWidget {
  return { id: 'w', type: 'input', options: {}, ...overrides }
}

// 挂载 FormRender 的辅助函数：与 main.ts 一致，全量注册 Element Plus
function mountForm(schema: FormSchema, modelValue: FormModel = {}, disabledAll = false) {
  return mount(FormRender, {
    props: { schema, modelValue, disabledAll },
    global: { plugins: [ElementPlus] },
  })
}

// 取出组件暴露的 validate（script setup 通过 defineExpose 暴露）

describe('FormRender 渲染', () => {
  it('input 类型渲染出 el-input', () => {
    const wrapper = mountForm({ widgetList: [baseWidget({ id: 'name', type: 'input' })] })
    expect(wrapper.findComponent(ElInput).exists()).toBe(true)
  })

  it('textarea 类型渲染出原生 textarea', () => {
    const wrapper = mountForm({ widgetList: [baseWidget({ id: 'desc', type: 'textarea' })] })
    expect(wrapper.find('textarea').exists()).toBe(true)
  })

  it('number 类型渲染出 el-input-number', () => {
    const wrapper = mountForm({ widgetList: [baseWidget({ id: 'age', type: 'number' })] })
    expect(wrapper.findComponent(ElInputNumber).exists()).toBe(true)
  })

  it('select 类型渲染出 el-select', () => {
    const wrapper = mountForm({
      widgetList: [
        baseWidget({
          id: 'city',
          type: 'select',
          options: { optionItems: [{ label: '北京', value: 'bj' }] },
        }),
      ],
    })
    expect(wrapper.findComponent(ElSelect).exists()).toBe(true)
  })

  it('date 类型渲染出 el-date-picker', () => {
    const wrapper = mountForm({ widgetList: [baseWidget({ id: 'birth', type: 'date' })] })
    expect(wrapper.findComponent(ElDatePicker).exists()).toBe(true)
  })

  it('radio 类型渲染出对应数量的选项', () => {
    const wrapper = mountForm({
      widgetList: [
        baseWidget({
          id: 'gender',
          type: 'radio',
          options: {
            optionItems: [
              { label: '男', value: '1' },
              { label: '女', value: '2' },
            ],
          },
        }),
      ],
    })
    expect(wrapper.findAllComponents(ElRadio)).toHaveLength(2)
  })

  it('checkbox 类型渲染出对应数量的选项', () => {
    const wrapper = mountForm({
      widgetList: [
        baseWidget({
          id: 'hobbies',
          type: 'checkbox',
          options: {
            optionItems: [
              { label: '读书', value: 'read' },
              { label: '运动', value: 'sport' },
            ],
          },
        }),
      ],
    })
    expect(wrapper.findAllComponents(ElCheckbox)).toHaveLength(2)
  })

  it('html-text 保留文本排版且不产生 el-form-item', () => {
    const wrapper = mountForm({
      widgetList: [
        baseWidget({ id: 'tip', type: 'html-text', options: { htmlContent: '<p>使用说明</p>' } }),
      ],
    })
    expect(wrapper.get('.html-text p').text()).toBe('使用说明')
    expect(wrapper.findComponent(ElFormItem).exists()).toBe(false)
  })

  it('表单说明只重建允许的标签，去除事件、样式、链接和脚本', () => {
    const htmlContent = '<p onclick="x()"><strong style="display:none">注意</strong><br>' +
      '<a href="https://example.org">说明</a><img src="x" onerror="x()"><script>不可见</script></p>'
    const wrapper = mountForm({ widgetList: [baseWidget({ type: 'html-text', options: { htmlContent } })] })
    const text = wrapper.get('.html-text')
    expect(text.get('strong').text()).toBe('注意')
    expect(text.find('br').exists()).toBe(true)
    expect(text.text()).toBe('注意说明')
    expect(text.find('a,img,script,[onclick],[onerror],[style]').exists()).toBe(false)
  })

  it('card 容器内嵌套的子字段也正常渲染', () => {
    const wrapper = mountForm({
      widgetList: [
        baseWidget({
          id: 'card1',
          type: 'card',
          options: { label: '基本信息' },
          widgetList: [baseWidget({ id: 'innerName', type: 'input' })],
        }),
      ],
    })
    expect(wrapper.findComponent(ElInput).exists()).toBe(true)
    expect(wrapper.text()).toContain('基本信息')
  })
})

describe('FormRender 校验', () => {
  // 校验规则由 schema 的 options.required 生成，直接验证 el-form 收到的 rules（数据层事实，jsdom 下稳定）
  // el-form 的 rules prop 结构为 { 字段ID: Array<验证规则> }
  function rulesOf(wrapper: ReturnType<typeof mountForm>): Record<string, Array<{ required?: boolean; trigger?: string }>> {
    return (wrapper.findComponent({ name: 'ElForm' }).vm as { rules?: Record<string, Array<{ required?: boolean; trigger?: string }>> }).rules ?? {}
  }

  it('必填字段生成 required 校验规则', () => {
    const wrapper = mountForm({
      widgetList: [baseWidget({ id: 'name', type: 'input', options: { label: '姓名', required: true } })],
    })
    const rules = rulesOf(wrapper)
    expect(Array.isArray(rules.name)).toBe(true)
    expect(rules.name[0]).toMatchObject({ required: true, trigger: 'blur' })
  })

  it('select/checkbox/date/radio 必填校验用 change 触发', () => {
    const wrapper = mountForm({
      widgetList: [
        baseWidget({ id: 't', type: 'select', options: { label: '类型', required: true } }),
        baseWidget({ id: 'd', type: 'date', options: { label: '日期', required: true } }),
        baseWidget({ id: 'c', type: 'checkbox', options: { label: '材料', required: true } }),
        baseWidget({ id: 'r', type: 'radio', options: { label: '加急', required: true } }),
      ],
    })
    const rules = rulesOf(wrapper)
    for (const id of ['t', 'd', 'c', 'r']) {
      expect(rules[id][0].trigger).toBe('change')
    }
  })

  it('非必填字段不生成校验规则', () => {
    const wrapper = mountForm({
      widgetList: [baseWidget({ id: 'email', type: 'input', options: { label: '邮箱' } })],
    })
    const rules = rulesOf(wrapper)
    expect(rules.email).toBeUndefined()
  })

  it('隐藏、嵌套只读及重复的历史字段不触发必填校验', async () => {
    const child = baseWidget({ id: 'past', options: { required: true } })
    const wrapper = mountForm({ widgetList: [
      baseWidget({ type: 'card', options: { disabled: true }, widgetList: [child] }),
      child,
      baseWidget({ id: 'hidden', options: { hidden: true, required: true } }),
    ] })
    expect(wrapper.findAll('input')).toHaveLength(1)
    expect(wrapper.get('input').element.disabled).toBe(true)
    expect(rulesOf(wrapper)).toEqual({})
    await expect(wrapper.vm.validate()).resolves.toEqual({})
    wrapper.getComponent(ElInput).vm.$emit('update:modelValue', '修改历史值')
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
  })

  it('整表只读时取消嵌套必填校验', () => {
    const child = baseWidget({ id: 'memo', options: { required: true } })
    const wrapper = mountForm({ widgetList: [baseWidget({ type: 'card', widgetList: [child] })] }, {}, true)
    expect(rulesOf(wrapper)).toEqual({})
  })
})

describe('FormRender 禁用', () => {
  it('disabledAll=true 时所有控件禁用', () => {
    const wrapper = mountForm(
      { widgetList: [baseWidget({ id: 'a', type: 'input' }), baseWidget({ id: 'b', type: 'input' })] },
      {},
      true,
    )
    const inputs = wrapper.findAll('input')
    expect(inputs).toHaveLength(2)
    for (const input of inputs) {
      expect((input.element as HTMLInputElement).disabled).toBe(true)
    }
  })

  it('单字段 options.disabled=true 时仅该字段禁用，其他字段正常', () => {
    const wrapper = mountForm({
      widgetList: [
        baseWidget({ id: 'a', type: 'input', options: { disabled: true } }),
        baseWidget({ id: 'b', type: 'input' }),
      ],
    })
    const inputs = wrapper.findAll('input')
    expect((inputs[0].element as HTMLInputElement).disabled).toBe(true)
    expect((inputs[1].element as HTMLInputElement).disabled).toBe(false)
  })

  it('disabledAll 优先于 options.disabled', () => {
    const wrapper = mountForm(
      { widgetList: [baseWidget({ id: 'a', type: 'input', options: { disabled: false } })] },
      {},
      true,
    )
    expect((wrapper.find('input').element as HTMLInputElement).disabled).toBe(true)
  })
})

describe('FormRender 数据流', () => {
  it('修改 input 值触发 update:modelValue 且新对象包含更新后的值', async () => {
    const wrapper = mountForm({ widgetList: [baseWidget({ id: 'name', type: 'input' })] }, { name: '旧值' })
    await wrapper.find('input').setValue('新值')
    const last = wrapper.emitted('update:modelValue')!.at(-1)!
    expect(last[0]).toEqual({ name: '新值' })
  })

  it('未知 type 渲染不支持的组件类型提示且不崩溃', () => {
    const wrapper = mountForm({ widgetList: [baseWidget({ id: 'x', type: 'weird' })] })
    expect(wrapper.find('.unsupported').text()).toContain('不支持的组件类型')
  })
})
