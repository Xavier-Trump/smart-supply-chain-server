import { describe, expect, it } from 'vitest'
import type { FormSchema } from '../../components/formRender/types'
import { initialValues, submissionVariables } from './formVariables'

describe('流程表单变量', () => {
  it('只提交当前可编辑字段，保护历史和流程保留变量', () => {
    const schema: FormSchema = { widgetList: [
      { id: 'history', type: 'card', options: { disabled: true }, widgetList: [
        { id: 'amount', type: 'number', options: {} },
      ] },
      { id: 'amount', type: 'number', options: {} },
      { id: 'memo', type: 'input', options: {} },
      { id: 'hidden', type: 'input', options: { hidden: true } },
      ...['INITIATOR', 'formJson', 'approval', '__proto__'].map((id) => ({ id, type: 'input', options: {} })),
    ] }
    const values = { amount: 12, hidden: '隐藏字段', memo: '确认', INITIATOR: 42, formJson: '旧值', approval: 1, extra: 2 }
    expect(initialValues(schema, values)).toEqual({ amount: 12, memo: '确认' })
    expect(submissionVariables(schema, values)).toEqual({ formJson: JSON.stringify(schema), memo: '确认' })
    expect(schema.widgetList[0].widgetList?.[0].options.disabled).toBeUndefined()
  })

  it('复选框序列化后保留选项类型、空格和逗号，兼容旧数组字符串', () => {
    const schema: FormSchema = { widgetList: [{ id: 'docs', type: 'checkbox', options: {} }] }
    const values = { docs: ['采购 合同', 'a,b', 3] }
    const saved = submissionVariables(schema, values)
    expect(saved.docs).toEqual(values.docs)
    expect(initialValues(schema, saved)).toEqual(values)
    expect(initialValues(schema, { docs: JSON.stringify(values.docs) })).toEqual(values)
    expect(initialValues(schema, { docs: '[a b]' }).docs).toEqual(['a', 'b'])
    expect(initialValues(schema, { docs: null }).docs).toEqual([])
  })

  it('回填控件默认值并保留零值和数字字符串选项', () => {
    const schema: FormSchema = { widgetList: [
      { id: 'days', type: 'number', options: { defaultValue: 12 } },
      { id: 'category', type: 'select', options: { optionItems: [{ label: '普通', value: '1' }] } },
      { id: 'note', type: 'input', options: { defaultValue: '初始意见' } },
    ] }
    expect(initialValues(schema, { days: 0, category: 1, note: null })).toEqual({ days: 0, category: '1', note: '初始意见' })
  })
})
