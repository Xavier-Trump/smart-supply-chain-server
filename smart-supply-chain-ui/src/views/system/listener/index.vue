<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { Delete, Download, Edit, Plus, Search } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import {
  createListener,
  deleteListeners,
  exportListeners,
  getListener,
  listListeners,
  updateListener,
} from '../../../api/flowCatalog'
import { getDictDataByType } from '../../../api/dict'
import { useUserStore } from '../../../stores/user'
import type { FlowListener, FlowListenerForm, FlowListenerQuery } from '../../../types/flowCatalog'
import { downloadFile } from '../../../utils/download'
import { formatDateTime } from '../../../utils/format'

const taskEventOptions = [
  { label: 'create', value: 'create' },
  { label: 'assignment', value: 'assignment' },
  { label: 'complete', value: 'complete' },
  { label: 'delete', value: 'delete' },
]
const executionEventOptions = [
  { label: 'start', value: 'start' },
  { label: 'end', value: 'end' },
  { label: 'take', value: 'take' },
]

const userStore = useUserStore()
const loading = ref(false)
const saving = ref(false)
const listenerList = ref<FlowListener[]>([])
const selectedIds = ref<number[]>([])
const dialogVisible = ref(false)
const formRef = ref<FormInstance>()
const total = ref(0)
const typeOptions = reactive<Record<string, string>>({ '1': '任务监听', '2': '执行监听' })
const valueTypeOptions = reactive<Record<string, string>>({
  classListener: 'JAVA类',
  expressionListener: '表达式',
  delegateExpressionListener: '代理表达式',
})
const statusOptions = reactive<Record<string, string>>({ '0': '正常', '1': '停用' })
const query = reactive<FlowListenerQuery>({
  pageNum: 1,
  pageSize: 10,
  name: '',
  type: '',
  eventType: '',
  valueType: '',
  value: '',
  status: '',
})
const form = reactive<FlowListenerForm>({
  name: '',
  type: '1',
  eventType: '',
  valueType: 'classListener',
  value: '',
  status: 0,
  remark: '',
})

const eventOptions = computed(() => {
  if (form.type === '1') return taskEventOptions
  if (form.type === '2') return executionEventOptions
  return []
})

const valuePlaceholder = computed(() => {
  if (form.valueType === 'classListener') return '请输入监听器类名'
  if (form.valueType === 'expressionListener') return '请输入表达式'
  if (form.valueType === 'delegateExpressionListener') return '请输入代理表达式'
  return '请输入执行内容'
})

const rules: FormRules = {
  name: [
    { required: true, whitespace: true, message: '请输入监听名称', trigger: 'blur' },
    { max: 128, message: '监听名称不能超过 128 个字符', trigger: 'blur' },
  ],
  type: [{ required: true, message: '请选择监听类型', trigger: 'change' }],
  eventType: [{ required: true, message: '请选择事件类型', trigger: 'change' }],
  valueType: [{ required: true, message: '请选择值类型', trigger: 'change' }],
  value: [
    { required: true, whitespace: true, message: '请输入执行内容', trigger: 'blur' },
    { max: 255, message: '执行内容不能超过 255 个字符', trigger: 'blur' },
  ],
  status: [{ required: true, type: 'number', message: '请选择状态', trigger: 'change' }],
}

watch(() => form.type, () => {
  if (!eventOptions.value.some((item) => item.value === form.eventType)) {
    form.eventType = ''
    formRef.value?.clearValidate('eventType')
  }
})

function filters(): Omit<FlowListenerQuery, 'pageNum' | 'pageSize'> {
  return {
    name: query.name,
    type: query.type,
    eventType: query.eventType,
    valueType: query.valueType,
    value: query.value,
    status: query.status,
  }
}

function statusLabel(status: number | null | undefined) {
  if (status === null || status === undefined) return '-'
  return statusOptions[String(status)] || String(status)
}

function statusTagType(status: number | null | undefined): 'success' | 'info' {
  return status === 0 ? 'success' : 'info'
}

let requestId = 0
async function load() {
  const id = ++requestId
  loading.value = true
  try {
    const response = await listListeners({
      ...filters(),
      pageNum: query.pageNum,
      pageSize: query.pageSize,
    })
    if (id !== requestId) return
    listenerList.value = response.rows
    total.value = response.total
    selectedIds.value = []
  } catch {
    if (id !== requestId) return
    listenerList.value = []
    total.value = 0
    selectedIds.value = []
  } finally {
    if (id === requestId) loading.value = false
  }
}

function search() {
  query.pageNum = 1
  load()
}

function resetSearch() {
  Object.assign(query, {
    pageSize: 10,
    name: '',
    type: '',
    eventType: '',
    valueType: '',
    value: '',
    status: '',
  })
  search()
}

function handleSelectionChange(rows: FlowListener[]) {
  selectedIds.value = rows.map((row) => row.id)
}

function resetForm() {
  Object.assign(form, {
    id: undefined,
    name: '',
    type: '1',
    eventType: '',
    valueType: 'classListener',
    value: '',
    status: 0,
    remark: '',
  })
  formRef.value?.clearValidate()
}

function openCreate() {
  resetForm()
  dialogVisible.value = true
}

async function openEdit(row: FlowListener) {
  const { data } = await getListener(row.id)
  Object.assign(form, {
    id: data.id,
    name: data.name ?? '',
    type: data.type || '1',
    eventType: data.eventType ?? '',
    valueType: data.valueType || 'classListener',
    value: data.value ?? '',
    status: data.status ?? 0,
    remark: data.remark ?? '',
  })
  formRef.value?.clearValidate()
  dialogVisible.value = true
}

async function submit() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid || saving.value) return
  saving.value = true
  try {
    if (form.id !== undefined) await updateListener(form)
    else await createListener(form)
    ElMessage.success('保存成功')
    dialogVisible.value = false
    await load()
  } finally {
    saving.value = false
  }
}

async function remove(row?: FlowListener) {
  const ids = row ? [row.id] : selectedIds.value
  if (!ids.length) return
  const tip = row ? `确认删除流程监听“${row.name}”吗` : `确认删除选中的 ${ids.length} 个流程监听吗`
  const confirmed = await ElMessageBox.confirm(tip, '删除流程监听', { type: 'warning' }).catch(() => false)
  if (!confirmed) return
  await deleteListeners(ids.join(','))
  ElMessage.success('删除成功')
  if (query.pageNum > 1 && ids.length === listenerList.value.length) query.pageNum--
  await load()
}

async function handleExport() {
  const blob = await exportListeners(filters())
  downloadFile(blob, '流程监听数据.xlsx')
}

async function loadLabels(dictType: string, labels: Record<string, string>) {
  try {
    const { data } = await getDictDataByType(dictType)
    for (const item of data) labels[item.dictValue] = item.dictLabel
  } catch {
    // 字典接口暂不可用时保留枚举回退标签
  }
}

onMounted(load)
onMounted(() => loadLabels('sys_listener_type', typeOptions))
onMounted(() => loadLabels('sys_listener_value_type', valueTypeOptions))
onMounted(() => loadLabels('sys_normal_disable', statusOptions))
</script>

<template>
  <section class="page">
    <el-form class="filters" :inline="true" :model="query" @submit.prevent="search">
      <el-form-item label="监听名称">
        <el-input v-model.trim="query.name" clearable placeholder="监听名称" />
      </el-form-item>
      <el-form-item label="监听类型">
        <el-select v-model="query.type" clearable placeholder="全部">
          <el-option v-for="(label, value) in typeOptions" :key="value" :label="label" :value="value" />
        </el-select>
      </el-form-item>
      <el-form-item label="状态">
        <el-select v-model="query.status" clearable placeholder="全部">
          <el-option v-for="(label, value) in statusOptions" :key="value" :label="label" :value="Number(value)" />
        </el-select>
      </el-form-item>
      <el-form-item>
        <el-button type="primary" :icon="Search" native-type="submit">查询</el-button>
        <el-button @click="resetSearch">重置</el-button>
      </el-form-item>
    </el-form>

    <div class="toolbar">
      <el-button v-if="userStore.hasPermission('system:listener:add')" type="primary" :icon="Plus" @click="openCreate">新增监听</el-button>
      <el-button v-if="userStore.hasPermission('system:listener:remove')" type="danger" :icon="Delete" :disabled="!selectedIds.length" @click="remove()">批量删除</el-button>
      <el-button v-if="userStore.hasPermission('system:listener:export')" type="warning" :icon="Download" @click="handleExport">导出</el-button>
    </div>

    <el-table v-loading="loading" :data="listenerList" border @selection-change="handleSelectionChange">
      <el-table-column type="selection" width="55" />
      <el-table-column prop="id" label="编号" width="66" />
      <el-table-column prop="name" label="名称" min-width="112" show-overflow-tooltip />
      <el-table-column label="监听类型" width="96">
        <template #default="{ row }">
          <el-tag :type="row.type === '2' ? 'warning' : 'primary'">{{ typeOptions[row.type] || row.type || '-' }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="eventType" label="事件类型" width="106" />
      <el-table-column label="值类型" width="98">
        <template #default="{ row }">{{ valueTypeOptions[row.valueType] || row.valueType || '-' }}</template>
      </el-table-column>
      <el-table-column prop="value" label="执行内容" min-width="125" show-overflow-tooltip />
      <el-table-column label="状态" width="76">
        <template #default="{ row }">
          <el-tag :type="statusTagType(row.status)">{{ statusLabel(row.status) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="remark" label="备注" min-width="86" show-overflow-tooltip />
      <el-table-column label="创建时间" min-width="170">
        <template #default="{ row }">{{ formatDateTime(row.createTime) }}</template>
      </el-table-column>
      <el-table-column label="操作" width="148" fixed="right">
        <template #default="{ row }">
          <el-button v-if="userStore.hasPermission('system:listener:edit') && userStore.hasPermission('system:listener:query')" link type="primary" :icon="Edit" @click="openEdit(row)">修改</el-button>
          <el-button v-if="userStore.hasPermission('system:listener:remove')" link type="danger" :icon="Delete" @click="remove(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-pagination
      v-model:current-page="query.pageNum"
      v-model:page-size="query.pageSize"
      class="pagination"
      background
      layout="total, sizes, prev, pager, next"
      :total="total"
      @change="load"
    />

    <el-dialog
      v-model="dialogVisible"
      :title="form.id !== undefined ? '修改流程监听' : '新增流程监听'"
      width="min(620px, 95vw)"
      destroy-on-close
      :show-close="!saving"
      :close-on-click-modal="!saving"
      :close-on-press-escape="!saving"
    >
      <el-form ref="formRef" :model="form" :rules="rules" label-width="90px" :disabled="saving">
        <el-form-item label="监听名称" prop="name">
          <el-input v-model.trim="form.name" placeholder="请输入监听名称" maxlength="128" />
        </el-form-item>
        <el-form-item label="监听类型" prop="type">
          <el-select v-model="form.type" class="full-width" placeholder="请选择监听类型">
            <el-option v-for="(label, value) in typeOptions" :key="value" :label="label" :value="value" />
          </el-select>
        </el-form-item>
        <el-form-item label="事件类型" prop="eventType">
          <el-select v-model="form.eventType" class="full-width" placeholder="请选择事件类型">
            <el-option v-for="item in eventOptions" :key="item.value" :label="item.label" :value="item.value" />
          </el-select>
        </el-form-item>
        <el-form-item label="值类型" prop="valueType">
          <el-radio-group v-model="form.valueType">
            <el-radio v-for="(label, value) in valueTypeOptions" :key="value" :value="value">{{ label }}</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="执行内容" prop="value">
          <el-input v-model="form.value" type="textarea" :rows="2" :placeholder="valuePlaceholder" maxlength="255" show-word-limit />
        </el-form-item>
        <el-form-item label="状态" prop="status">
          <el-radio-group v-model="form.status">
            <el-radio v-for="(label, value) in statusOptions" :key="value" :value="Number(value)">{{ label }}</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="备注" prop="remark">
          <el-input v-model="form.remark" type="textarea" :rows="2" placeholder="请输入备注" maxlength="255" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button :disabled="saving" @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="submit">确定</el-button>
      </template>
    </el-dialog>
  </section>
</template>

<style scoped>
.page { background: #fff; padding: 20px; border: 1px solid #dce5e2; border-radius: 6px; }
.filters { margin-bottom: 4px; }
.filters .el-select { width: 140px; }
.toolbar { margin: 12px 0; }
.full-width { width: 100%; }
.pagination { justify-content: flex-end; margin-top: 18px; }
</style>
