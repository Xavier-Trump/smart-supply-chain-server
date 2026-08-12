<script setup lang="ts">
// 表单编辑页 左侧JSON编辑 右侧实时预览
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { createForm, getForm, updateForm } from '../../../api/form'
import FormRender from '../../../components/formRender/FormRender.vue'
import type { FormSchema } from '../../../components/formRender/types'

const route = useRoute()
const router = useRouter()
const formId = ref<number | null>(null)
const formName = ref('')
const formContent = ref('')
const parsedSchema = ref<FormSchema | null>(null)
const parseError = ref('')
const saving = ref(false)

// 示例模板
const exampleJson = JSON.stringify(
  {
    widgetList: [
      { id: 'title', type: 'input', options: { label: '标题', placeholder: '请输入', required: true } },
      { id: 'amount', type: 'number', options: { label: '金额', min: 0, max: 100000 } },
      { id: 'reason', type: 'textarea', options: { label: '事由', rows: 3, required: true } },
      { id: 'type', type: 'select', options: { label: '类型', optionItems: [{ label: '请假', value: 'leave' }, { label: '报销', value: 'expense' }] } },
      { id: 'date', type: 'date', options: { label: '日期' } },
      { id: 'urgent', type: 'radio', options: { label: '是否加急', optionItems: [{ label: '是', value: 'yes' }, { label: '否', value: 'no' }] } },
      { id: 'attachments', type: 'checkbox', options: { label: '材料', optionItems: [{ label: '发票', value: 'invoice' }, { label: '合同', value: 'contract' }] } },
    ],
    formConfig: {},
  },
  null,
  2,
)

// 防抖解析 JSON 更新预览
let timer: ReturnType<typeof setTimeout> | undefined
watch(formContent, (value) => {
  if (timer) clearTimeout(timer)
  timer = setTimeout(() => {
    if (!value.trim()) {
      parsedSchema.value = null
      parseError.value = ''
      return
    }
    try {
      parsedSchema.value = JSON.parse(value) as FormSchema
      parseError.value = ''
    } catch (error) {
      parsedSchema.value = null
      parseError.value = `JSON 解析失败：${(error as Error).message}`
    }
  }, 300)
})

const pageTitle = computed(() => (formId.value ? '编辑表单' : '新增表单'))

function fillExample() {
  formContent.value = exampleJson
}

async function loadDetail() {
  const id = Number(route.query.formId)
  if (!id) return
  const response = await getForm(id)
  formId.value = response.data.formId
  formName.value = response.data.formName
  formContent.value = response.data.formContent
}

async function save() {
  if (!formName.value.trim()) {
    ElMessage.warning('请输入表单名称')
    return
  }
  let schema: { widgetList?: unknown[] }
  try {
    schema = JSON.parse(formContent.value)
  } catch {
    ElMessage.error('表单内容不是合法的 JSON')
    return
  }
  if (!Array.isArray(schema?.widgetList)) {
    ElMessage.error('表单内容需包含 widgetList 数组')
    return
  }
  saving.value = true
  try {
    if (formId.value) await updateForm({ formId: formId.value, formName: formName.value, formContent: formContent.value })
    else await createForm({ formName: formName.value, formContent: formContent.value })
    ElMessage.success('保存成功')
    router.back()
  } finally {
    saving.value = false
  }
}

onMounted(loadDetail)
</script>

<template>
  <section class="page">
    <div class="toolbar">
      <el-input v-model="formName" class="name-input" placeholder="请输入表单名称" clearable />
      <el-button @click="fillExample">示例 JSON</el-button>
      <el-button type="primary" :loading="saving" @click="save">保存</el-button>
      <el-button @click="router.back()">返回</el-button>
    </div>
    <h3 class="title">{{ pageTitle }}</h3>
    <el-row :gutter="16">
      <el-col :span="12">
        <el-input v-model="formContent" type="textarea" :rows="30" placeholder="请输入表单 JSON" />
      </el-col>
      <el-col :span="12">
        <el-alert v-if="parseError" :title="parseError" type="error" :closable="false" />
        <FormRender v-else-if="parsedSchema" :schema="parsedSchema" />
        <el-empty v-else description="暂无预览内容" />
      </el-col>
    </el-row>
  </section>
</template>

<style scoped>
.page { background: #fff; padding: 20px; border: 1px solid #dce5e2; border-radius: 6px; }
.toolbar { display: flex; gap: 12px; align-items: center; }
.name-input { width: 280px; }
.title { margin: 16px 0; }
</style>
