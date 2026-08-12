// 动态表单渲染器：按 widgetList JSON 渲染 Element Plus 控件，支持禁用模式与校验
<script setup lang="ts">
import { computed, ref } from 'vue'
import type { FormInstance, FormRules } from 'element-plus'
import WidgetRenderer from './WidgetRenderer.vue'
import type { FormModel, FormSchema, FormWidget } from './types'

const props = withDefaults(defineProps<{
  schema: FormSchema
  modelValue?: FormModel
  disabledAll?: boolean
}>(), { modelValue: () => ({}), disabledAll: false })

const emit = defineEmits<{
  'update:modelValue': [model: FormModel]
}>()

const formRef = ref<FormInstance>()

const formModel = computed(() => props.modelValue)

function setField(id: string, value: unknown) {
  emit('update:modelValue', { ...props.modelValue, [id]: value })
}

function isContainer(widget: FormWidget) {
  return widget.type === 'card' || widget.category === 'container'
}

function isFormField(widget: FormWidget) {
  return !isContainer(widget) && widget.type !== 'html-text'
}

/** 扁平收集所有表单字段（含容器内嵌套字段） */
function collectFields(widgets: FormWidget[]): FormWidget[] {
  const result: FormWidget[] = []
  for (const widget of widgets) {
    if (isContainer(widget)) {
      result.push(...collectFields(widget.widgetList || []))
    } else if (isFormField(widget)) {
      result.push(widget)
    }
  }
  return result
}

/** 由 schema 生成 required 校验规则 */
const rules = computed<FormRules>(() => {
  const result: FormRules = {}
  for (const widget of collectFields(props.schema.widgetList || [])) {
    if (!widget.options.required) continue
    const trigger = ['checkbox', 'date', 'select', 'radio'].includes(widget.type) ? 'change' : 'blur'
    result[widget.id] = [{ required: true, message: `${widget.options.label ?? widget.id}不能为空`, trigger }]
  }
  return result
})

async function validate(): Promise<FormModel> {
  await formRef.value!.validate()
  return formModel.value
}

function clearValidate() {
  formRef.value?.clearValidate()
}

defineExpose({ validate, clearValidate, formRef })
</script>

<template>
  <el-form ref="formRef" :model="formModel" :rules="rules" label-width="100px">
    <WidgetRenderer
      v-for="widget in schema.widgetList || []"
      :key="widget.id"
      :widget="widget"
      :model="formModel"
      :disabled-all="disabledAll"
      @set-field="setField"
    />
  </el-form>
</template>
