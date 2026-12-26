<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { Delete, Edit, Plus, Search } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { getDictDataByType } from '../../../api/dict'
import { createNotice, deleteNotice, getNotice, listNotices, updateNotice } from '../../../api/notice'
import { useUserStore } from '../../../stores/user'
import type { NoticeForm, SystemNotice } from '../../../types/notice'
import { formatDateTime } from '../../../utils/format'

const userStore = useUserStore()
const loading = ref(false)
const saving = ref(false)
const noticeList = ref<SystemNotice[]>([])
const selectedIds = ref<number[]>([])
const dialogVisible = ref(false)
const preview = ref<SystemNotice>()
const formRef = ref<FormInstance>()
const total = ref(0)
const noticeTypes = reactive<Record<string, string>>({ '1': '通知', '2': '公告' })
const noticeStatus = reactive<Record<string, string>>({ '0': '正常', '1': '关闭' })
const query = reactive({ pageNum: 1, pageSize: 10, noticeTitle: '', createBy: '', noticeType: '' })
const form = reactive<NoticeForm>({ noticeTitle: '', noticeType: '', noticeContent: '', status: '0' })

const rules: FormRules = {
  noticeTitle: [{ required: true, whitespace: true, message: '请输入公告标题', trigger: 'blur' }],
  noticeType: [{ required: true, message: '请选择公告类型', trigger: 'change' }],
}

/** 查询公告列表，忽略过期请求的响应 */
let requestId = 0
async function load() {
  const id = ++requestId
  loading.value = true
  try {
    const response = await listNotices(query)
    if (id !== requestId) return
    noticeList.value = response.rows
    total.value = response.total
  } finally {
    if (id === requestId) loading.value = false
  }
}

function search() {
  query.pageNum = 1
  load()
}

function resetSearch() {
  Object.assign(query, { pageSize: 10, noticeTitle: '', createBy: '', noticeType: '' })
  search()
}

function handleSelectionChange(rows: SystemNotice[]) {
  selectedIds.value = rows.map((row) => row.noticeId)
}

function openCreate() {
  Object.assign(form, { noticeId: undefined, noticeTitle: '', noticeType: '', noticeContent: '', status: '0' })
  dialogVisible.value = true
}

/** 仅有查询权限的用户也可以查看公告正文 */
async function openPreview(row: SystemNotice) {
  preview.value = (await getNotice(row.noticeId)).data
}

async function openEdit(row: SystemNotice) {
  const { data } = await getNotice(row.noticeId)
  Object.assign(form, {
    noticeId: data.noticeId,
    noticeTitle: data.noticeTitle,
    noticeType: data.noticeType,
    noticeContent: data.noticeContent ?? '',
    status: data.status,
  })
  dialogVisible.value = true
}

async function submit() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid || saving.value) return
  saving.value = true
  try {
    if (form.noticeId) await updateNotice(form)
    else await createNotice(form)
    ElMessage.success('保存成功')
    dialogVisible.value = false
    await load()
  } finally {
    saving.value = false
  }
}

/** 删除公告，单条和批量共用 */
async function remove(row?: SystemNotice) {
  const ids = row ? [row.noticeId] : selectedIds.value
  if (!ids.length) return
  const tip = row ? `确认删除公告“${row.noticeTitle}”吗` : `确认删除选中的 ${ids.length} 条公告吗`
  const confirmed = await ElMessageBox.confirm(tip, '删除公告', { type: 'warning' }).catch(() => false)
  if (!confirmed) return
  await deleteNotice(ids.join(','))
  ElMessage.success('删除成功')
  if (query.pageNum > 1 && ids.length === noticeList.value.length) query.pageNum--
  await load()
}

/** 类型和状态沿用系统字典，缺少键值时保留原有标签 */
async function loadLabels(type: string, labels: Record<string, string>) {
  const { data } = await getDictDataByType(type)
  for (const item of data) {
    if (Object.hasOwn(labels, item.dictValue)) labels[item.dictValue] = item.dictLabel
  }
}

onMounted(load)
onMounted(() => loadLabels('sys_notice_type', noticeTypes))
onMounted(() => loadLabels('sys_notice_status', noticeStatus))
</script>

<template>
  <section class="page">
    <el-form class="filters" :inline="true" :model="query">
      <el-form-item label="公告标题">
        <el-input v-model="query.noticeTitle" clearable placeholder="公告标题" @keyup.enter="search" />
      </el-form-item>
      <el-form-item label="创建者">
        <el-input v-model="query.createBy" clearable placeholder="创建者" @keyup.enter="search" />
      </el-form-item>
      <el-form-item label="公告类型">
        <el-select v-model="query.noticeType" clearable placeholder="全部">
          <el-option v-for="(label, value) in noticeTypes" :key="value" :label="label" :value="value" />
        </el-select>
      </el-form-item>
      <el-form-item>
        <el-button type="primary" :icon="Search" @click="search">查询</el-button>
        <el-button @click="resetSearch">重置</el-button>
      </el-form-item>
    </el-form>

    <div class="toolbar">
      <el-button v-if="userStore.hasPermission('system:notice:add')" type="primary" :icon="Plus" @click="openCreate">新增公告</el-button>
      <el-button v-if="userStore.hasPermission('system:notice:remove')" type="danger" :icon="Delete" :disabled="!selectedIds.length" @click="remove()">批量删除</el-button>
    </div>

    <el-table v-loading="loading" :data="noticeList" border @selection-change="handleSelectionChange">
      <el-table-column type="selection" width="55" />
      <el-table-column prop="noticeId" label="公告编号" width="100" />
      <el-table-column prop="noticeTitle" label="公告标题" min-width="220" show-overflow-tooltip>
        <template #default="{ row }">
          <el-link v-if="userStore.hasPermission('system:notice:query')" type="primary" @click="openPreview(row)">{{ row.noticeTitle }}</el-link>
          <span v-else>{{ row.noticeTitle }}</span>
        </template>
      </el-table-column>
      <el-table-column label="公告类型" width="100">
        <template #default="{ row }">
          <el-tag :type="row.noticeType === '1' ? 'warning' : 'success'">{{ noticeTypes[row.noticeType] || row.noticeType }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="row.status === '0' ? 'primary' : 'danger'">{{ noticeStatus[row.status] || row.status }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="createBy" label="创建者" min-width="120" show-overflow-tooltip />
      <el-table-column label="创建时间" min-width="170">
        <template #default="{ row }">{{ formatDateTime(row.createTime) }}</template>
      </el-table-column>
      <el-table-column label="操作" width="170" fixed="right">
        <template #default="{ row }">
          <el-button v-if="userStore.hasPermission('system:notice:edit') && userStore.hasPermission('system:notice:query')" text type="primary" :icon="Edit" @click="openEdit(row)">修改</el-button>
          <el-button v-if="userStore.hasPermission('system:notice:remove')" text type="danger" :icon="Delete" @click="remove(row)">删除</el-button>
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

    <el-dialog :model-value="!!preview" :title="preview?.noticeTitle" width="680px" @closed="preview = undefined">
      <div class="notice-content">{{ preview?.noticeContent }}</div>
    </el-dialog>

    <el-dialog v-model="dialogVisible" :title="form.noticeId ? '修改公告' : '新增公告'" width="680px" destroy-on-close :show-close="!saving" :close-on-click-modal="!saving" :close-on-press-escape="!saving">
      <el-form ref="formRef" :model="form" :rules="rules" label-width="90px" :disabled="saving">
        <el-form-item label="公告标题" prop="noticeTitle">
          <el-input v-model.trim="form.noticeTitle" placeholder="请输入公告标题" maxlength="50" />
        </el-form-item>
        <el-row :gutter="16">
          <el-col :span="12">
            <el-form-item label="公告类型" prop="noticeType">
              <el-select v-model="form.noticeType" placeholder="请选择公告类型">
                <el-option v-for="(label, value) in noticeTypes" :key="value" :label="label" :value="value" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="状态">
              <el-radio-group v-model="form.status">
                <el-radio v-for="(label, value) in noticeStatus" :key="value" :value="value">{{ label }}</el-radio>
              </el-radio-group>
            </el-form-item>
          </el-col>
        </el-row>
        <el-form-item label="公告内容">
          <el-input v-model="form.noticeContent" type="textarea" :rows="10" placeholder="请输入公告内容" />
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
.notice-content { white-space: pre-wrap; overflow-wrap: anywhere; line-height: 1.8; }
.pagination { justify-content: flex-end; margin-top: 18px; }
</style>
