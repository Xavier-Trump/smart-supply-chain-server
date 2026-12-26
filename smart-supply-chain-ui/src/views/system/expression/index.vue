<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { Delete, Download, Edit, Plus, Search } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import {
  createExpression,
  deleteExpressions,
  exportExpressions,
  getExpression,
  listExpressions,
  updateExpression,
} from '../../../api/flowCatalog'
import { getDictDataByType } from '../../../api/dict'
import { useUserStore } from '../../../stores/user'
import type { FlowExpression, FlowExpressionForm, FlowExpressionQuery } from '../../../types/flowCatalog'
import { downloadFile } from '../../../utils/download'
import { formatDateTime } from '../../../utils/format'

const userStore = useUserStore()
const loading = ref(false)
const saving = ref(false)
const expressionList = ref<FlowExpression[]>([])
const selectedIds = ref<number[]>([])
const dialogVisible = ref(false)
const formRef = ref<FormInstance>()
const total = ref(0)
const dataTypeOptions = reactive<Record<string, string>>({ fixed: '系统指定', dynamic: '动态选择' })
const statusOptions = reactive<Record<string, string>>({ '0': '正常', '1': '停用' })
const query = reactive<FlowExpressionQuery>({
  pageNum: 1,
  pageSize: 10,
  name: '',
  expression: '',
  status: '',
})
const form = reactive<FlowExpressionForm>({
  name: '',
  expression: '',
  dataType: 'fixed',
  status: 0,
  remark: '',
})

const rules: FormRules = {
  name: [
    { required: true, whitespace: true, message: '请输入表达式名称', trigger: 'blur' },
    { max: 50, message: '表达式名称不能超过 50 个字符', trigger: 'blur' },
  ],
  expression: [
    { required: true, whitespace: true, message: '请输入表达式内容', trigger: 'blur' },
    { max: 255, message: '表达式内容不能超过 255 个字符', trigger: 'blur' },
  ],
  dataType: [{ required: true, message: '请选择指定类型', trigger: 'change' }],
  status: [{ required: true, type: 'number', message: '请选择状态', trigger: 'change' }],
}

function filters(): Omit<FlowExpressionQuery, 'pageNum' | 'pageSize'> {
  return {
    name: query.name,
    expression: query.expression,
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
    const response = await listExpressions({
      ...filters(),
      pageNum: query.pageNum,
      pageSize: query.pageSize,
    })
    if (id !== requestId) return
    expressionList.value = response.rows
    total.value = response.total
    selectedIds.value = []
  } catch {
    if (id !== requestId) return
    expressionList.value = []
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
    expression: '',
    status: '',
  })
  search()
}

function handleSelectionChange(rows: FlowExpression[]) {
  selectedIds.value = rows.map((row) => row.id)
}

function resetForm() {
  Object.assign(form, {
    id: undefined,
    name: '',
    expression: '',
    dataType: 'fixed',
    status: 0,
    remark: '',
  })
  formRef.value?.clearValidate()
}

function openCreate() {
  resetForm()
  dialogVisible.value = true
}

async function openEdit(row: FlowExpression) {
  const { data } = await getExpression(row.id)
  Object.assign(form, {
    id: data.id,
    name: data.name ?? '',
    expression: data.expression ?? '',
    dataType: data.dataType || 'fixed',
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
    if (form.id !== undefined) await updateExpression(form)
    else await createExpression(form)
    ElMessage.success('保存成功')
    dialogVisible.value = false
    await load()
  } finally {
    saving.value = false
  }
}

async function remove(row?: FlowExpression) {
  const ids = row ? [row.id] : selectedIds.value
  if (!ids.length) return
  const tip = row ? `确认删除流程表达式“${row.name}”吗` : `确认删除选中的 ${ids.length} 个流程表达式吗`
  const confirmed = await ElMessageBox.confirm(tip, '删除流程表达式', { type: 'warning' }).catch(() => false)
  if (!confirmed) return
  await deleteExpressions(ids.join(','))
  ElMessage.success('删除成功')
  if (query.pageNum > 1 && ids.length === expressionList.value.length) query.pageNum--
  await load()
}

async function handleExport() {
  const blob = await exportExpressions(filters())
  downloadFile(blob, '流程表达式数据.xlsx')
}

async function loadLabels(dictType: string, labels: Record<string, string>) {
  try {
    const { data } = await getDictDataByType(dictType)
    for (const item of data) {
      if (Object.hasOwn(labels, item.dictValue)) labels[item.dictValue] = item.dictLabel
    }
  } catch {
    // 字典接口暂不可用时保留枚举回退标签
  }
}

onMounted(load)
onMounted(() => loadLabels('sys_normal_disable', statusOptions))
onMounted(() => loadLabels('exp_data_type', dataTypeOptions))
</script>

<template>
  <section class="page">
    <el-form class="filters" :inline="true" :model="query" @submit.prevent="search">
      <el-form-item label="表达式名称">
        <el-input v-model.trim="query.name" clearable placeholder="表达式名称" />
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
      <el-button v-if="userStore.hasPermission('system:expression:add')" type="primary" :icon="Plus" @click="openCreate">新增表达式</el-button>
      <el-button v-if="userStore.hasPermission('system:expression:remove')" type="danger" :icon="Delete" :disabled="!selectedIds.length" @click="remove()">批量删除</el-button>
      <el-button v-if="userStore.hasPermission('system:expression:export')" type="warning" :icon="Download" @click="handleExport">导出</el-button>
    </div>

    <el-table v-loading="loading" :data="expressionList" border @selection-change="handleSelectionChange">
      <el-table-column type="selection" width="55" />
      <el-table-column prop="id" label="编号" width="68" />
      <el-table-column prop="name" label="名称" min-width="144" show-overflow-tooltip />
      <el-table-column prop="expression" label="表达式内容" min-width="205" show-overflow-tooltip />
      <el-table-column label="指定类型" width="110">
        <template #default="{ row }">
          <el-tag :type="row.dataType === 'dynamic' ? 'warning' : 'primary'">
            {{ dataTypeOptions[row.dataType] || row.dataType || '-' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="80">
        <template #default="{ row }">
          <el-tag :type="statusTagType(row.status)">{{ statusLabel(row.status) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="remark" label="备注" min-width="107" show-overflow-tooltip />
      <el-table-column label="创建时间" min-width="170">
        <template #default="{ row }">{{ formatDateTime(row.createTime) }}</template>
      </el-table-column>
      <el-table-column label="操作" width="148" fixed="right">
        <template #default="{ row }">
          <el-button v-if="userStore.hasPermission('system:expression:edit') && userStore.hasPermission('system:expression:query')" link type="primary" :icon="Edit" @click="openEdit(row)">修改</el-button>
          <el-button v-if="userStore.hasPermission('system:expression:remove')" link type="danger" :icon="Delete" @click="remove(row)">删除</el-button>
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
      :title="form.id !== undefined ? '修改流程表达式' : '新增流程表达式'"
      width="min(620px, 95vw)"
      destroy-on-close
      :show-close="!saving"
      :close-on-click-modal="!saving"
      :close-on-press-escape="!saving"
    >
      <el-form ref="formRef" :model="form" :rules="rules" label-width="110px" :disabled="saving">
        <el-form-item label="表达式名称" prop="name">
          <el-input v-model.trim="form.name" placeholder="请输入表达式名称" maxlength="50" />
        </el-form-item>
        <el-form-item label="表达式内容" prop="expression">
          <el-input v-model="form.expression" type="textarea" :rows="3" placeholder="请输入表达式内容" maxlength="255" show-word-limit />
        </el-form-item>
        <el-form-item label="指定类型" prop="dataType">
          <el-radio-group v-model="form.dataType">
            <el-radio v-for="(label, value) in dataTypeOptions" :key="value" :value="value">{{ label }}</el-radio>
          </el-radio-group>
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
.pagination { justify-content: flex-end; margin-top: 18px; }
</style>
