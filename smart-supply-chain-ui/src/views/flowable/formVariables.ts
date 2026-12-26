import { prepareFields } from '../../components/formRender/fields'
import type { FormModel, FormSchema, FormWidget } from '../../components/formRender/types'

/** 复选框按数组回显，兼容 JSON 数组字符串及早期 Go 输出的 [a b] 格式 */
function checkboxValues(value: unknown): Array<string | number> {
  let items = value
  if (typeof value === 'string' && value.startsWith('[') && value.endsWith(']')) {
    try {
      items = JSON.parse(value)
    } catch {
      items = value.slice(1, -1).split(/\s+/).filter(Boolean)
    }
  }
  if (!Array.isArray(items)) return []
  return items.filter((item) => typeof item === 'string' || typeof item === 'number')
}

/** 变量回读时数字字符串可能转成数字，按字段类型还原输入和选项 */
function fieldValue(widget: FormWidget, value: unknown) {
  if (widget.type === 'checkbox') return checkboxValues(value)
  if (value == null) return undefined
  if (widget.type === 'radio' || widget.type === 'select') {
    const options = Array.isArray(widget.options.optionItems) ? widget.options.optionItems : []
    if (options.some((option) => option.value === value)) return value
    return options.find((option) => String(option.value) === String(value))?.value ?? value
  }
  if (widget.type === 'number') {
    if (value === '' || !Number.isFinite(Number(value))) return undefined
    return Number(value)
  }
  return String(value)
}

/** 仅回填当前表单声明的字段，历史字段保留实际值 */
export function initialValues(schema: FormSchema, values: FormModel = {}, disabledAll = false): FormModel {
  const result: FormModel = {}
  for (const widget of prepareFields(schema.widgetList, disabledAll).fields) {
    const value = Object.hasOwn(values, widget.id) ? values[widget.id] : undefined
    const fallback = widget.options.disabled ? undefined : widget.options.defaultValue
    result[widget.id] = fieldValue(widget, value ?? fallback)
  }
  return result
}

/** formJson 保存完整表单结构，已落库的历史字段和流程控制变量由服务端维护 */
export function submissionVariables(schema: FormSchema, values: FormModel): FormModel {
  const result: FormModel = { formJson: JSON.stringify(schema) }
  for (const widget of prepareFields(schema.widgetList).fields) {
    if (widget.options.disabled || !Object.hasOwn(values, widget.id)) continue
    const value = values[widget.id]
    if (widget.type === 'checkbox') {
      result[widget.id] = checkboxValues(value)
    } else if (value == null || typeof value === 'string' || typeof value === 'number' || typeof value === 'boolean') {
      result[widget.id] = value ?? ''
    }
  }
  return result
}
