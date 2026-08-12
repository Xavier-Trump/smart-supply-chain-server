<script setup lang="ts">
// 表单模板列表页
import { onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Delete, Download, Edit, Plus, Search } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { deleteForms, exportForm, listForms } from '../../../api/form'
import type { FormTemplate } from '../../../types/api'

const router = useRouter()
const forms = ref<FormTemplate[]>([])
const total = ref(0)
const loading = ref(false)
const selectedIds = ref<number[]>([])
const query = reactive({ pageNum: 1, pageSize: 10, formName: '' })

async function load() {
  loading.value = true
  try {
    const response = await listForms(query)
    forms.value = response.rows
    total.value = response.total
  } finally {
    loading.value = false
  }
}

function search() { query.pageNum = 1; load() }
function resetSearch() { Object.assign(query, { pageNum: 1, pageSize: 10, formName: '' }); load() }

function handleSelectionChange(rows: FormTemplate[]) {
  selectedIds.value = rows.map((row) => row.formId)
}

function openCreate() {
  router.push('/flowable/form/design')
}

function openEdit(row: FormTemplate) {
  router.push({ path: '/flowable/form/design', query: { formId: row.formId } })
}

async function remove(row?: FormTemplate) {
  const ids = row ? [row.formId] : selectedIds.value
  if (!ids.length) return
  const tip = row ? `确认删除表单"${row.formName}"吗` : `确认删除选中的 ${ids.length} 个表单吗`
  await ElMessageBox.confirm(tip, '删除表单', { type: 'warning' })
  await deleteForms(ids.join(','))
  ElMessage.success('删除成功')
  load()
}

async function handleExport() {
  const blob = await exportForm({ formName: query.formName })
  const link = document.createElement('a')
  link.href = URL.createObjectURL(blob)
  link.download = '表单数据.xlsx'
  link.click()
  URL.revokeObjectURL(link.href)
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
      <el-button type="primary" :icon="Plus" @click="openCreate">新增</el-button>
      <el-button type="danger" :icon="Delete" :disabled="!selectedIds.length" @click="remove()">删除</el-button>
      <el-button :icon="Download" @click="handleExport">导出</el-button>
    </div>
    <el-table v-loading="loading" :data="forms" border @selection-change="handleSelectionChange">
      <el-table-column type="selection" width="55" />
      <el-table-column prop="formId" label="表单ID" width="90" />
      <el-table-column prop="formName" label="表单名称" min-width="160" />
      <el-table-column prop="createTime" label="创建时间" min-width="170" />
      <el-table-column label="操作" width="160" fixed="right">
        <template #default="{ row }">
          <el-button text type="primary" :icon="Edit" @click="openEdit(row)">编辑</el-button>
          <el-button text type="danger" :icon="Delete" @click="remove(row)">删除</el-button>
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
