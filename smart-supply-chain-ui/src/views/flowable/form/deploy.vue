<script setup lang="ts">
// 表单挂载页 选择表单与流程定义进行挂载
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { addDeployForm, listAllForms, listDefinitions } from '../../../api/form'
import type { FormTemplate, ProcessDefinition } from '../../../types/api'

const forms = ref<FormTemplate[]>([])
const definitions = ref<ProcessDefinition[]>([])
const total = ref(0)
const loading = ref(false)
const submitting = ref(false)
const selectedFormId = ref<number | null>(null)
const selectedDefinition = ref<ProcessDefinition | null>(null)
const query = reactive({ pageNum: 1, pageSize: 10, keyword: '' })

async function loadForms() {
  const response = await listAllForms()
  forms.value = response.data
}

async function loadDefinitions() {
  loading.value = true
  try {
    const response = await listDefinitions(query)
    definitions.value = response.rows
    total.value = response.total
  } finally {
    loading.value = false
  }
}

function search() { query.pageNum = 1; loadDefinitions() }

function selectDefinition(row: ProcessDefinition | null) {
  selectedDefinition.value = row
}

function rowClassName({ row }: { row: ProcessDefinition }) {
  return selectedDefinition.value?.id === row.id ? 'selected-row' : ''
}

async function submit() {
  if (!selectedFormId.value) {
    ElMessage.warning('请选择表单')
    return
  }
  if (!selectedDefinition.value) {
    ElMessage.warning('请选择流程定义')
    return
  }
  submitting.value = true
  try {
    await addDeployForm({ formId: selectedFormId.value, deployId: selectedDefinition.value.id })
    ElMessage.success('挂载成功')
  } finally {
    submitting.value = false
  }
}

onMounted(() => {
  loadForms()
  loadDefinitions()
})
</script>

<template>
  <section class="page">
    <el-alert
      title="一个流程只能挂载一个表单，重复挂载同一表单幂等成功"
      type="info"
      :closable="false"
      class="tip"
    />
    <el-row :gutter="16">
      <el-col :span="10">
        <el-card shadow="never" header="选择表单">
          <el-select v-model="selectedFormId" placeholder="请选择表单" clearable class="form-select">
            <el-option v-for="form in forms" :key="form.formId" :label="form.formName" :value="form.formId" />
          </el-select>
        </el-card>
      </el-col>
      <el-col :span="14">
        <el-card shadow="never" header="选择流程定义">
          <el-form :inline="true" :model="query" class="filters">
            <el-form-item label="流程关键字">
              <el-input v-model="query.keyword" clearable @keyup.enter="search" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="search">搜索</el-button>
            </el-form-item>
          </el-form>
          <el-table
            v-loading="loading"
            :data="definitions"
            border
            highlight-current-row
            :row-class-name="rowClassName"
            @current-change="selectDefinition"
          >
            <el-table-column prop="name" label="名称" min-width="140" />
            <el-table-column prop="processKey" label="流程标识" min-width="140" show-overflow-tooltip />
            <el-table-column prop="version" label="版本" width="80" />
            <el-table-column prop="deploymentId" label="部署ID" min-width="180" />
            <el-table-column label="状态" width="100">
              <template #default="{ row }">
                <el-tag :type="row.status === 1 ? 'success' : 'warning'">
                  {{ row.status === 1 ? '激活' : '挂起' }}
                </el-tag>
              </template>
            </el-table-column>
          </el-table>
          <el-pagination
            v-model:current-page="query.pageNum"
            v-model:page-size="query.pageSize"
            class="pagination"
            background
            layout="total, prev, pager, next"
            :total="total"
            @change="loadDefinitions"
          />
        </el-card>
      </el-col>
    </el-row>
    <div class="footer">
      <el-button type="primary" :loading="submitting" @click="submit">挂载</el-button>
    </div>
  </section>
</template>

<style scoped>
.page { background: #fff; padding: 20px; border: 1px solid #dce5e2; border-radius: 6px; }
.tip { margin-bottom: 16px; }
.form-select { width: 100%; }
.filters { margin-bottom: 4px; }
.pagination { justify-content: flex-end; margin-top: 14px; }
.footer { margin-top: 18px; text-align: center; }
:deep(.selected-row) { background: #ecf5ff; }
</style>
