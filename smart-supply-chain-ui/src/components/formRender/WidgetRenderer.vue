// 部件渲染器：按 widget.type 递归渲染单个部件，表单字段值通过 setField 冒泡到根组件
<script setup lang="ts">
import { h, type VNodeChild } from 'vue'
import type { FormModel, FormWidget } from './types'

const props = defineProps<{
  widget: FormWidget
  model: FormModel
  disabledAll: boolean
}>()

const emit = defineEmits<{
  setField: [id: string, value: unknown]
}>()

function setField(id: string, value: unknown) {
  if (fieldDisabled(props.widget)) return
  emit('setField', id, value)
}

function isContainer(widget: FormWidget) {
  return widget.type === 'card' || widget.category === 'container'
}

function fieldDisabled(widget: FormWidget) {
  return props.disabledAll || !!widget.options.disabled
}

function dateFormat(widget: FormWidget) {
  return widget.options.dateType === 'datetime' ? 'YYYY-MM-DD HH:mm:ss' : 'YYYY-MM-DD'
}

/** 使用惰性模板解析说明文字，只重建排版标签和文本，丢弃原有属性、外链和脚本 */
function FormText({ content }: { content?: string }) {
  const template = document.createElement('template')
  template.innerHTML = typeof content === 'string' ? content : ''
  const allowed = new Set([
    'p', 'br', 'b', 'strong', 'i', 'em', 'u', 's', 'ul', 'ol', 'li', 'span', 'div',
    'h1', 'h2', 'h3', 'h4', 'h5', 'h6', 'blockquote', 'pre', 'code', 'sub', 'sup', 'hr',
  ])
  function render(node: Node): VNodeChild {
    if (node.nodeType === Node.TEXT_NODE) return node.textContent
    if (!(node instanceof Element)) return null
    const tag = node.localName
    if (tag === 'a') return node.textContent
    if (!allowed.has(tag)) return null
    return h(tag, Array.from(node.childNodes, render))
  }
  return Array.from(template.content.childNodes, render)
}
</script>

<template>
  <!-- 容器部件：el-card 包裹并递归渲染子部件 -->
  <el-card v-if="isContainer(widget)" class="widget-card">
    <template #header>{{ widget.options.label }}</template>
    <WidgetRenderer
      v-for="(child, index) in widget.widgetList || []"
      :key="[child.id, index].join('-')"
      :widget="child"
      :model="model"
      :disabled-all="fieldDisabled(widget)"
      @set-field="setField"
    />
  </el-card>

  <!-- 富文本部件：只展示，不参与校验与表单数据 -->
  <div v-else-if="widget.type === 'html-text'" class="html-text">
    <FormText :content="widget.options.htmlContent" />
  </div>

  <!-- 表单字段部件 -->
  <el-form-item
    v-else
    :prop="[widget.id]"
    :label="widget.options.label"
  >
    <el-input
      v-if="widget.type === 'input'"
      :model-value="(model[widget.id] as string)"
      :placeholder="widget.options.placeholder"
      :disabled="fieldDisabled(widget)"
      @update:model-value="setField(widget.id, $event)"
    />
    <el-input
      v-else-if="widget.type === 'textarea'"
      type="textarea"
      :rows="widget.options.rows ?? 3"
      :model-value="(model[widget.id] as string)"
      :placeholder="widget.options.placeholder"
      :disabled="fieldDisabled(widget)"
      @update:model-value="setField(widget.id, $event)"
    />
    <el-input-number
      v-else-if="widget.type === 'number'"
      :model-value="(model[widget.id] as number)"
      :min="widget.options.min"
      :max="widget.options.max"
      :step="widget.options.step"
      :precision="widget.options.precision"
      :controls-position="(widget.options.controlsPosition as '' | 'right')"
      :disabled="fieldDisabled(widget)"
      @update:model-value="setField(widget.id, $event)"
    />
    <el-select
      v-else-if="widget.type === 'select'"
      :model-value="model[widget.id]"
      :placeholder="widget.options.placeholder"
      :disabled="fieldDisabled(widget)"
      clearable
      @update:model-value="setField(widget.id, $event)"
    >
      <el-option
        v-for="opt in widget.options.optionItems || []"
        :key="opt.value"
        :label="opt.label"
        :value="opt.value"
      />
    </el-select>
    <el-date-picker
      v-else-if="widget.type === 'date'"
      :model-value="(model[widget.id] as string)"
      :type="(widget.options.dateType as 'date' | 'datetime') || 'date'"
      :value-format="dateFormat(widget)"
      :placeholder="widget.options.placeholder"
      :disabled="fieldDisabled(widget)"
      @update:model-value="setField(widget.id, $event)"
    />
    <el-radio-group
      v-else-if="widget.type === 'radio'"
      :model-value="model[widget.id]"
      :disabled="fieldDisabled(widget)"
      @update:model-value="setField(widget.id, $event)"
    >
      <el-radio
        v-for="opt in widget.options.optionItems || []"
        :key="opt.value"
        :value="opt.value"
      >{{ opt.label }}</el-radio>
    </el-radio-group>
    <el-checkbox-group
      v-else-if="widget.type === 'checkbox'"
      :model-value="(model[widget.id] as Array<string | number>) || []"
      :disabled="fieldDisabled(widget)"
      @update:model-value="setField(widget.id, $event)"
    >
      <el-checkbox
        v-for="opt in widget.options.optionItems || []"
        :key="opt.value"
        :value="opt.value"
      >{{ opt.label }}</el-checkbox>
    </el-checkbox-group>
    <!-- 未知类型容错提示 -->
    <div v-else class="unsupported">不支持的组件类型: {{ widget.type }}</div>
  </el-form-item>
</template>

<style scoped>
.widget-card { margin-bottom: 16px; }
.html-text { margin-bottom: 12px; }
.unsupported { color: #e6a23c; }
</style>
