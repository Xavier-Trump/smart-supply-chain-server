import type { FormWidget } from './types'

const fieldTypes = new Set(['input', 'textarea', 'number', 'select', 'date', 'radio', 'checkbox'])
const reservedNames = new Set(['INITIATOR', 'formJson', 'approval', '__proto__', 'constructor', 'prototype'])

/** 渲染、校验和流程变量提交共用同一份字段列表，历史卡片的禁用状态传递给子字段 */
export function prepareFields(widgets: FormWidget[], disabledAll = false) {
  const fields: FormWidget[] = []
  const seen = new Set<string>()

  function visit(items: FormWidget[], disabled: boolean): FormWidget[] {
    const visible: FormWidget[] = []
    if (!Array.isArray(items)) return visible
    for (const item of items) {
      if (!item || item.options?.hidden) continue
      const options = disabled ? { ...item.options, disabled: true } : item.options ?? {}
      const widget = { ...item, options }
      if (widget.type === 'card' || widget.category === 'container') {
        widget.widgetList = visit(widget.widgetList || [], !!options.disabled)
      } else if (fieldTypes.has(widget.type)) {
        // 退回同一节点时后端可能再次追加表单，保留先出现的历史字段
        const id = widget.id
        if (typeof id !== 'string' || !id.trim() || reservedNames.has(id) || seen.has(id)) continue
        seen.add(id)
        fields.push(widget)
      }
      visible.push(widget)
    }
    return visible
  }

  const visible = visit(widgets, disabledAll)
  return { widgets: visible, fields }
}
