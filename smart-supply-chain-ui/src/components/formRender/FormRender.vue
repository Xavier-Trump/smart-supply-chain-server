// 动态表单渲染器：按 widgetList JSON 渲染 Element Plus 控件，支持禁用模式与校验
<script setup lang="ts">
import { computed, ref } from 'vue'
import type { FormInstance, FormRules } from 'element-plus'
import WidgetRenderer from './WidgetRenderer.vue'
import { prepareFields } from './fields'
import type { FormModel, FormSchema } from './types'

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
const prepared = computed(() => prepareFields(props.schema.widgetList, props.disabledAll))

function setField(id: string, value: unknown) {
  emit('update:modelValue', { ...props.modelValue, [id]: value })
}

/** 由 schema 生成 required 校验规则 */
const rules = computed<FormRules>(() => {
  const result: FormRules = {}
  for (const widget of prepared.value.fields) {
    if (widget.options.disabled || !widget.options.required) continue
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
      v-for="(widget, index) in prepared.widgets"
      :key="[widget.id, index].join('-')"
      :widget="widget"
      :model="formModel"
      :disabled-all="disabledAll"
      @set-field="setField"
    />
  </el-form>
</template>
