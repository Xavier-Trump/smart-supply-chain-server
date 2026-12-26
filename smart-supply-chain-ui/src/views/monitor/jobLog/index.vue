<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { Delete, Download, Search, View } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  cleanJobLogs,
  deleteJobLogs,
  exportJobLogs,
  getJobLog,
  listJobLogs,
  type JobLogItem,
} from '../../../api/job'
import { useUserStore } from '../../../stores/user'
import { downloadFile } from '../../../utils/download'
import { formatDateTime } from '../../../utils/format'
import { useCompactLayout } from '../../../utils/screen'

const userStore = useUserStore()
const compact = useCompactLayout()
const jobGroups = [
  { label: '默认', value: 'DEFAULT' },
  { label: '系统', value: 'SYSTEM' },
] as const
const statuses = [
  { label: '成功', value: '0' },
  { label: '失败', value: '1' },
] as const

const loading = ref(false)
const exporting = ref(false)
const deleting = ref(false)
const deletingLogId = ref<number>()
const cleaning = ref(false)
const logs = ref<JobLogItem[]>([])
const selectedRows = ref<JobLogItem[]>([])
const total = ref(0)
const dateRange = ref<[string, string]>(['', ''])
const detailVisible = ref(false)
const detailLoading = ref(false)
const detailLogId = ref<number>()
const detail = ref<JobLogItem>()
const query = reactive({ pageNum: 1, pageSize: 10, jobName: '', jobGroup: '', status: '' })

let listRequestId = 0
let detailRequestId = 0

function optionLabel(options: readonly { label: string; value: string }[], value: string | number) {
  return options.find((item) => item.value === String(value))?.label ?? String(value)
}

function groupLabel(value: string) {
  return optionLabel(jobGroups, value)
}

function statusLabel(value: string | number) {
  return optionLabel(statuses, value)
}

function filters() {
  const [beginTime, endTime] = dateRange.value || []
  return {
    jobName: query.jobName,
    jobGroup: query.jobGroup,
    status: query.status,
    beginTime,
    endTime,
  }
}

async function load() {
  const requestId = ++listRequestId
  loading.value = true
  try {
    const response = await listJobLogs({ ...filters(), pageNum: query.pageNum, pageSize: query.pageSize })
    if (requestId !== listRequestId) return
    logs.value = response.rows || []
    total.value = response.total
    selectedRows.value = []
  } finally {
    if (requestId === listRequestId) loading.value = false
  }
}

function search() {
  // 切回首页时由分页组件触发查询
  if (query.pageNum === 1) return load()
  query.pageNum = 1
}

function resetSearch() {
  dateRange.value = ['', '']
  Object.assign(query, { jobName: '', jobGroup: '', status: '' })
  search()
}

function handleSelectionChange(rows: JobLogItem[]) {
  selectedRows.value = rows
}

async function openDetail(row: JobLogItem) {
  if (detailLoading.value && detailLogId.value === row.jobLogId) return
  const requestId = ++detailRequestId
  detailLogId.value = row.jobLogId
  detail.value = undefined
  detailVisible.value = true
  detailLoading.value = true
  try {
    const { data } = await getJobLog(row.jobLogId)
    if (requestId !== detailRequestId) return
    detail.value = data
  } finally {
    if (requestId === detailRequestId) {
      detailLoading.value = false
      detailLogId.value = undefined
    }
  }
}

function cancelDetailRequest() {
  detailRequestId += 1
  detailLoading.value = false
  detailLogId.value = undefined
}

async function remove(row?: JobLogItem) {
  if (deleting.value || cleaning.value) return
  const rows = row ? [row] : selectedRows.value
  if (!rows.length) return
  deleting.value = true
  deletingLogId.value = row?.jobLogId
  try {
    const message = row
      ? `确认删除任务日志 #${row.jobLogId} 吗？`
      : `确认删除选中的 ${rows.length} 条任务日志吗？`
    const confirmed = await ElMessageBox.confirm(message, '删除日志', { type: 'warning' }).catch(() => false)
    if (!confirmed) return
    await deleteJobLogs(rows.map((item) => item.jobLogId))
    ElMessage.success('删除成功')
    const lastPage = Math.max(1, Math.ceil((total.value - rows.length) / query.pageSize))
    if (query.pageNum > lastPage) query.pageNum = lastPage
    else await load()
  } finally {
    deleting.value = false
    deletingLogId.value = undefined
  }
}

async function clean() {
  if (deleting.value || cleaning.value) return
  cleaning.value = true
  try {
    const message = '确认清空全部定时任务日志吗？这将同时删除未匹配当前筛选条件的记录，且无法恢复。'
    const confirmed = await ElMessageBox.confirm(message, '清空日志', {
      type: 'warning',
      confirmButtonText: '清空全部',
    }).catch(() => false)
    if (!confirmed) return
    await cleanJobLogs()
    ElMessage.success('清空成功')
    await search()
  } finally {
    cleaning.value = false
  }
}

async function handleExport() {
  if (exporting.value) return
  exporting.value = true
  try {
    downloadFile(await exportJobLogs(filters()), '定时任务调度日志.xlsx')
  } finally {
    exporting.value = false
  }
}

onMounted(load)
</script>

<template>
  <section class="page">
    <el-form class="filters" :inline="true" :model="query">
      <el-form-item label="任务名称">
        <el-input v-model="query.jobName" clearable placeholder="任务名称" @keyup.enter="search" />
      </el-form-item>
      <el-form-item label="任务组">
        <el-select v-model="query.jobGroup" clearable placeholder="全部">
          <el-option v-for="item in jobGroups" :key="item.value" :label="item.label" :value="item.value" />
        </el-select>
      </el-form-item>
      <el-form-item label="执行状态">
        <el-select v-model="query.status" clearable placeholder="全部">
          <el-option v-for="item in statuses" :key="item.value" :label="item.label" :value="item.value" />
        </el-select>
      </el-form-item>
      <template v-if="compact">
        <el-form-item label="开始日期">
          <el-input v-model="dateRange[0]" type="date" />
        </el-form-item>
        <el-form-item label="结束日期">
          <el-input v-model="dateRange[1]" type="date" />
        </el-form-item>
      </template>
      <el-form-item v-else label="执行时间">
        <el-date-picker
          :model-value="dateRange[0] && dateRange[1] ? dateRange : null"
          @update:model-value="dateRange = $event || ['', '']"
          type="daterange"
          value-format="YYYY-MM-DD"
          start-placeholder="开始日期"
          end-placeholder="结束日期"
          range-separator="至"
        />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" :icon="Search" @click="search">查询</el-button>
        <el-button @click="resetSearch">重置</el-button>
      </el-form-item>
    </el-form>

    <div class="toolbar">
      <template v-if="userStore.hasPermission('monitor:job:remove')">
        <el-button
          type="danger"
          :icon="Delete"
          :disabled="!selectedRows.length || deleting || cleaning"
          :loading="deleting && deletingLogId === undefined"
          @click="remove()"
        >
          批量删除
        </el-button>
        <el-button
          type="danger"
          plain
          :disabled="deleting"
          :loading="cleaning"
          @click="clean"
        >
          清空
        </el-button>
      </template>
      <el-button
        v-if="userStore.hasPermission('monitor:job:export')"
        type="warning"
        :icon="Download"
        :loading="exporting"
        @click="handleExport"
      >
        导出
      </el-button>
    </div>

    <el-table v-loading="loading" :data="logs" border @selection-change="handleSelectionChange">
      <el-table-column v-if="userStore.hasPermission('monitor:job:remove')" type="selection" width="48" />
      <el-table-column prop="jobLogId" label="日志编号" width="96" />
      <el-table-column prop="jobName" label="任务名称" min-width="150" show-overflow-tooltip />
      <el-table-column label="任务组" width="92">
        <template #default="{ row }">
          <el-tag :type="row.jobGroup === 'SYSTEM' ? 'warning' : 'info'" effect="plain">{{ groupLabel(row.jobGroup) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="invokeTarget" label="调用目标" min-width="160" show-overflow-tooltip>
        <template #default="{ row }"><code class="code">{{ row.invokeTarget }}</code></template>
      </el-table-column>
      <el-table-column label="执行状态" width="96">
        <template #default="{ row }">
          <el-tag :type="String(row.status) === '0' ? 'success' : 'danger'">{{ statusLabel(row.status) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="jobMessage" label="任务消息" min-width="180" show-overflow-tooltip />
      <el-table-column label="执行时间" min-width="168">
        <template #default="{ row }">{{ formatDateTime(row.createTime) || '-' }}</template>
      </el-table-column>
      <el-table-column label="耗时" width="100">
        <template #default="{ row }">{{ row.duration }} 毫秒</template>
      </el-table-column>
      <el-table-column
        v-if="userStore.hasPermission('monitor:job:query') || userStore.hasPermission('monitor:job:remove')"
        label="操作"
        width="176"
        :fixed="compact ? false : 'right'"
      >
        <template #default="{ row }">
          <el-button
            v-if="userStore.hasPermission('monitor:job:query')"
            text
            type="primary"
            :icon="View"
            :loading="detailLoading && detailLogId === row.jobLogId"
            @click="openDetail(row)"
          >
            详情
          </el-button>
          <el-button
            v-if="userStore.hasPermission('monitor:job:remove')"
            text
            type="danger"
            :icon="Delete"
            :loading="deleting && deletingLogId === row.jobLogId"
            :disabled="deleting || cleaning"
            @click="remove(row)"
          >
            删除
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-pagination
      v-model:current-page="query.pageNum"
      v-model:page-size="query.pageSize"
      class="pagination"
      background
      :layout="compact ? 'total, prev, next' : 'total, sizes, prev, pager, next'"
      :total="total"
      @change="load"
    />

    <el-dialog v-model="detailVisible" title="任务日志详情" width="min(820px, 95vw)" destroy-on-close @closed="cancelDetailRequest">
      <div v-loading="detailLoading" class="detail-wrap">
        <el-descriptions v-if="detail" class="detail" :column="compact ? 1 : 2" border>
          <el-descriptions-item label="日志编号">{{ detail.jobLogId }}</el-descriptions-item>
          <el-descriptions-item label="任务编号">{{ detail.jobId }}</el-descriptions-item>
          <el-descriptions-item label="任务名称">{{ detail.jobName }}</el-descriptions-item>
          <el-descriptions-item label="任务组">{{ groupLabel(detail.jobGroup) }}（{{ detail.jobGroup }}）</el-descriptions-item>
          <el-descriptions-item label="调用目标"><code class="code">{{ detail.invokeTarget }}</code></el-descriptions-item>
          <el-descriptions-item label="执行状态">{{ statusLabel(detail.status) }}</el-descriptions-item>
          <el-descriptions-item label="执行时间">{{ formatDateTime(detail.createTime) || '-' }}</el-descriptions-item>
          <el-descriptions-item label="耗时">{{ detail.duration }} 毫秒</el-descriptions-item>
          <el-descriptions-item label="任务消息" :span="2"><pre>{{ detail.jobMessage || '-' }}</pre></el-descriptions-item>
          <el-descriptions-item label="异常信息" :span="2"><pre>{{ detail.exceptionInfo || '无' }}</pre></el-descriptions-item>
        </el-descriptions>
      </div>
      <template #footer>
        <el-button @click="detailVisible = false">关闭</el-button>
      </template>
    </el-dialog>
  </section>
</template>

<style scoped>
.page { padding: 20px; background: #fff; border: 1px solid #dce5e2; border-radius: 6px; }
.filters { margin-bottom: 4px; }
.filters .el-select { width: 120px; }
.toolbar { display: flex; flex-wrap: wrap; row-gap: 8px; align-items: center; margin: 12px 0; }
.pagination { justify-content: flex-end; margin-top: 18px; }
.code { font-family: Consolas, "Courier New", monospace; font-size: 12px; overflow-wrap: anywhere; }
.detail-wrap { min-height: 140px; }
.detail { overflow-wrap: anywhere; }
.detail :deep(.el-descriptions__label) { width: 100px; }
.detail pre { max-height: 180px; margin: 0; overflow: auto; white-space: pre-wrap; word-break: break-word; }
@media (max-width: 720px) {
  .page { padding: 14px; }
  .filters :deep(.el-form-item) { display: flex; margin: 0 0 12px; }
  .filters .el-select { width: 100%; }
  .toolbar { gap: 8px; }
  .toolbar .el-button { margin-left: 0; }
  .pagination { justify-content: center; flex-wrap: wrap; }
}
@media (max-width: 360px) {
  .filters :deep(.el-form-item) { flex-direction: column; align-items: stretch; }
  .filters :deep(.el-form-item__label) { justify-content: flex-start; height: 24px; line-height: 24px; }
}
</style>
