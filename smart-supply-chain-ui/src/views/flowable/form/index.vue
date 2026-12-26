<script setup lang="ts">
// 表单模板列表页
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Delete, Download, Edit, Plus, Search } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { deleteForms, exportForm, listForms } from '../../../api/form'
import { useUserStore } from '../../../stores/user'
import type { FormTemplate } from '../../../types/api'
import { downloadFile } from '../../../utils/download'

const router = useRouter()
const userStore = useUserStore()
const canCreate = computed(() => router.hasRoute('FlowFormDesign') && userStore.hasPermission('flowable:form:add'))
const canEdit = computed(
  () => router.hasRoute('FlowFormDesign')
    && userStore.hasPermission('flowable:form:query')
    && userStore.hasPermission('flowable:form:edit'),
)
const canRemove = computed(() => userStore.hasPermission('flowable:form:remove'))
const canExport = computed(() => userStore.hasPermission('flowable:form:export'))
const forms = ref<FormTemplate[]>([])
const total = ref(0)
const loading = ref(false)
const navigating = ref(false)
const removing = ref(false)
const exporting = ref(false)
const selectedIds = ref<number[]>([])
const query = reactive({ pageNum: 1, pageSize: 10, formName: '' })

let requestId = 0
async function load() {
  const id = ++requestId
  loading.value = true
  try {
    const response = await listForms(query)
    if (id !== requestId) return
    forms.value = response.rows
    total.value = response.total
  } finally {
    if (id === requestId) loading.value = false
  }
}

function search() { query.pageNum = 1; load() }
function resetSearch() { Object.assign(query, { pageNum: 1, pageSize: 10, formName: '' }); load() }

function handleSelectionChange(rows: FormTemplate[]) {
  selectedIds.value = rows.map((row) => row.formId)
}

async function openDesigner(row?: FormTemplate) {
  const allowed = row ? canEdit.value : canCreate.value
  if (!allowed || navigating.value) return
  navigating.value = true
  try {
    await router.push({ name: 'FlowFormDesign', query: row ? { formId: row.formId } : {} })
  } finally {
    navigating.value = false
  }
}

async function remove(row?: FormTemplate) {
  if (!canRemove.value || removing.value) return
  const ids = row ? [row.formId] : selectedIds.value
  if (!ids.length) return
  const tip = row ? `确认删除表单"${row.formName}"吗` : `确认删除选中的 ${ids.length} 个表单吗`
  removing.value = true
  try {
    const confirmed = await ElMessageBox.confirm(tip, '删除表单', { type: 'warning' }).catch(() => false)
    if (!confirmed) return
    await deleteForms(ids.join(','))
    ElMessage.success('删除成功')
    if (ids.length === forms.value.length && query.pageNum > 1) query.pageNum--
    await load()
  } finally {
    removing.value = false
  }
}

async function handleExport() {
  if (!canExport.value || exporting.value) return
  exporting.value = true
  try {
    const blob = await exportForm({ formName: query.formName })
    downloadFile(blob, '表单数据.xlsx')
  } finally {
    exporting.value = false
  }
}

onMounted(load)
</script>

<template>
  <section class="page">
    <el-form class="filters" :inline="true" :model="query">
      <el-form-item label="表单名称">
        <el-input v-model="query.formName" clearable @keyup.enter="search" />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" :icon="Search" @click="search">搜索</el-button>
        <el-button @click="resetSearch">重置</el-button>
      </el-form-item>
    </el-form>
    <div class="toolbar">
      <el-button v-if="canCreate" type="primary" :icon="Plus" :disabled="navigating" @click="openDesigner()">新增</el-button>
      <el-button v-if="canRemove" type="danger" :icon="Delete" :disabled="!selectedIds.length || removing" :loading="removing" @click="remove()">删除</el-button>
      <el-button v-if="canExport" :icon="Download" :loading="exporting" @click="handleExport">导出</el-button>
    </div>
    <el-table v-loading="loading" :data="forms" border @selection-change="handleSelectionChange">
      <el-table-column type="selection" width="55" />
      <el-table-column prop="formId" label="表单ID" width="90" />
      <el-table-column prop="formName" label="表单名称" min-width="160" />
      <el-table-column prop="createTime" label="创建时间" min-width="170" />
      <el-table-column label="操作" width="160" fixed="right">
        <template #default="{ row }">
          <el-button v-if="canEdit" text type="primary" :icon="Edit" :disabled="navigating" @click="openDesigner(row)">编辑</el-button>
          <el-button v-if="canRemove" text type="danger" :icon="Delete" :disabled="removing" @click="remove(row)">删除</el-button>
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
  </section>
</template>

<style scoped>
.page { background: #fff; padding: 20px; border: 1px solid #dce5e2; border-radius: 6px; }
.filters { margin-bottom: 4px; }
.toolbar { margin: 12px 0; }
.pagination { justify-content: flex-end; margin-top: 18px; }
</style>
