<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { Delete, Download, Edit, Plus, Search, VideoPlay, View } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import {
  changeJobStatus,
  createJob,
  deleteJobs,
  exportJobs,
  getJob,
  listJobs,
  runJob,
  updateJob,
  type JobForm,
  type JobItem,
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
const invokeTargets = [
  { label: '刷新字典缓存', value: 'refreshDictCache' },
  { label: '刷新参数缓存', value: 'refreshConfigCache' },
] as const
const statuses = [
  { label: '正常', value: '0' },
  { label: '暂停', value: '1' },
] as const
const concurrentModes = [
  { label: '允许', value: '0' },
  { label: '禁止', value: '1' },
] as const

const loading = ref(false)
const saving = ref(false)
const exporting = ref(false)
const deleting = ref(false)
const deletingJobId = ref<number>()
const editLoadingId = ref<number>()
const jobs = ref<JobItem[]>([])
const selectedRows = ref<JobItem[]>([])
const total = ref(0)
const dialogVisible = ref(false)
const detailVisible = ref(false)
const detailLoading = ref(false)
const detailJobId = ref<number>()
const detail = ref<JobItem>()
const changingIds = reactive(new Set<number>())
const runningIds = reactive(new Set<number>())
const query = reactive({ pageNum: 1, pageSize: 10, jobName: '', jobGroup: '', status: '' })
const formRef = ref<FormInstance>()
const initialForm: JobForm = {
  jobId: undefined,
  jobName: '',
  jobGroup: 'DEFAULT',
  invokeTarget: 'refreshDictCache',
  cronExpression: '',
  concurrent: '1',
  remark: '',
}
const form = reactive({ ...initialForm })

const dialogTitle = computed(() => form.jobId === undefined ? '新增任务' : '修改任务')
const canOperate = computed(() => ['query', 'changeStatus', 'remove'].some(action =>
  userStore.hasPermission('monitor:job:' + action)))
const selectedBusy = computed(() => selectedRows.value.some((row) =>
  changingIds.has(row.jobId) || runningIds.has(row.jobId)))

const cronFields = [
  { min: 0, max: 59, allowQuestion: false },
  { min: 0, max: 59, allowQuestion: false },
  { min: 0, max: 23, allowQuestion: false },
  { min: 1, max: 31, allowQuestion: true },
  { min: 1, max: 12, allowQuestion: false },
  { min: 0, max: 6, allowQuestion: true },
] as const

function validCronField(field: string, min: number, max: number, allowQuestion: boolean) {
  if (field === '?') return allowQuestion
  return field.split(',').every((part) => {
    if (!part) return false
    const [base, step, ...rest] = part.split('/')
    if (!base || rest.length) return false
    if (step !== undefined && (!/^\d+$/.test(step) || Number(step) === 0)) return false
    if (base === '*') return true
    const bounds = base.split('-')
    if (bounds.length > 2 || !bounds.every((value) => /^\d+$/.test(value))) return false
    const start = Number(bounds[0])
    const end = bounds.length === 2 ? Number(bounds[1]) : start
    return start >= min && start <= max && end >= start && end <= max
  })
}

/** 六段依次为秒、分、时、日、月、周；周内 0 为周日 */
function isValidCron(expression: string) {
  const fields = expression.trim().split(/\s+/)
  return fields.length === 6 && fields.every((field, index) => {
    const definition = cronFields[index]
    return Boolean(definition)
      && validCronField(field, definition.min, definition.max, definition.allowQuestion)
  })
}

const rules: FormRules = {
  jobName: [
    { required: true, whitespace: true, message: '请输入任务名称', trigger: 'blur' },
    { max: 64, message: '任务名称不能超过 64 个字符', trigger: 'blur' },
  ],
  jobGroup: [{ required: true, message: '请选择任务组', trigger: 'change' }],
  invokeTarget: [{ required: true, message: '请选择调用目标', trigger: 'change' }],
  cronExpression: [
    { required: true, whitespace: true, message: '请输入 Cron 表达式', trigger: 'blur' },
    {
      validator: (_rule, value, callback) => {
        if (isValidCron(String(value ?? ''))) callback()
        else callback(new Error('请输入合法的六段 Cron 表达式，周范围为 0–6 且 0 为周日'))
      },
      trigger: 'blur',
    },
  ],
  concurrent: [{ required: true, message: '请选择是否允许并发', trigger: 'change' }],
}

let listRequestId = 0
let editRequestId = 0
let detailRequestId = 0

function optionLabel(options: readonly { label: string; value: string }[], value: string) {
  return options.find((item) => item.value === value)?.label ?? value
}

function groupLabel(value: string) {
  return optionLabel(jobGroups, value)
}

function statusLabel(value: string) {
  return optionLabel(statuses, value)
}

function concurrentLabel(value: string) {
  return optionLabel(concurrentModes, value)
}

function filters() {
  return { jobName: query.jobName, jobGroup: query.jobGroup, status: query.status }
}

async function load() {
  const requestId = ++listRequestId
  loading.value = true
  try {
    const response = await listJobs({ ...filters(), pageNum: query.pageNum, pageSize: query.pageSize })
    if (requestId !== listRequestId) return
    jobs.value = response.rows || []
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
  Object.assign(query, { jobName: '', jobGroup: '', status: '' })
  search()
}

function handleSelectionChange(rows: JobItem[]) {
  selectedRows.value = rows
}

function resetForm(data?: JobItem) {
  Object.assign(form, data ? {
    jobId: data.jobId,
    jobName: data.jobName,
    jobGroup: data.jobGroup,
    invokeTarget: data.invokeTarget,
    cronExpression: data.cronExpression,
    concurrent: data.concurrent,
    remark: data.remark ?? '',
  } : initialForm)
  formRef.value?.clearValidate()
}

function openCreate() {
  editRequestId += 1
  editLoadingId.value = undefined
  resetForm()
  dialogVisible.value = true
}

async function openEdit(row: JobItem) {
  if (editLoadingId.value === row.jobId || deleting.value || changingIds.has(row.jobId) || runningIds.has(row.jobId)) return
  const requestId = ++editRequestId
  editLoadingId.value = row.jobId
  try {
    const { data } = await getJob(row.jobId)
    if (requestId !== editRequestId) return
    resetForm(data)
    dialogVisible.value = true
  } finally {
    if (requestId === editRequestId) editLoadingId.value = undefined
  }
}

async function submit() {
  if (saving.value) return
  saving.value = true
  try {
    const valid = await formRef.value?.validate().catch(() => false)
    if (!valid) return
    const payload: JobForm = {
      jobName: form.jobName.trim(),
      jobGroup: form.jobGroup,
      invokeTarget: form.invokeTarget,
      cronExpression: form.cronExpression.trim(),
      concurrent: form.concurrent,
      remark: form.remark.trim(),
    }
    if (form.jobId !== undefined) {
      payload.jobId = form.jobId
      await updateJob(payload)
    } else {
      await createJob(payload)
    }
    ElMessage.success('保存成功')
    dialogVisible.value = false
    await load()
  } finally {
    saving.value = false
  }
}

async function changeStatus(row: JobItem, value: string | number | boolean) {
  const nextStatus = String(value)
  if (nextStatus !== '0' && nextStatus !== '1') return
  if (nextStatus === row.status || changingIds.has(row.jobId) || runningIds.has(row.jobId) || deleting.value) return
  changingIds.add(row.jobId)
  try {
    const action = nextStatus === '0' ? '启用' : '暂停'
    const confirmed = await ElMessageBox.confirm(`确认${action}定时任务“${row.jobName}”吗？`, `${action}任务`, {
      type: 'warning',
    }).catch(() => false)
    if (!confirmed) return
    await changeJobStatus(row.jobId, nextStatus)
    ElMessage.success(`任务已${action}`)
    await load()
  } finally {
    changingIds.delete(row.jobId)
  }
}

async function executeJob(row: JobItem) {
  if (runningIds.has(row.jobId) || changingIds.has(row.jobId) || deleting.value) return
  runningIds.add(row.jobId)
  try {
    const confirmed = await ElMessageBox.confirm(`确认立即执行定时任务“${row.jobName}”吗？`, '立即执行', {
      type: 'warning',
    }).catch(() => false)
    if (!confirmed) return
    await runJob(row.jobId)
    ElMessage.success('执行成功')
    await load()
  } finally {
    runningIds.delete(row.jobId)
  }
}

async function remove(row?: JobItem) {
  if (deleting.value) return
  const rows = row ? [row] : selectedRows.value
  if (!rows.length) return
  if (rows.some((item) => changingIds.has(item.jobId) || runningIds.has(item.jobId))) {
    ElMessage.warning('所选任务正在处理中，请稍后重试')
    return
  }
  deleting.value = true
  deletingJobId.value = row?.jobId
  try {
    const message = row
      ? `确认删除定时任务“${row.jobName}”吗？`
      : `确认删除选中的 ${rows.length} 个定时任务吗？`
    const confirmed = await ElMessageBox.confirm(message, '删除任务', { type: 'warning' }).catch(() => false)
    if (!confirmed) return
    await deleteJobs(rows.map((item) => item.jobId))
    ElMessage.success('删除成功')
    const lastPage = Math.max(1, Math.ceil((total.value - rows.length) / query.pageSize))
    if (query.pageNum > lastPage) query.pageNum = lastPage
    else await load()
  } finally {
    deleting.value = false
    deletingJobId.value = undefined
  }
}

async function openDetail(row: JobItem) {
  if (detailLoading.value && detailJobId.value === row.jobId) return
  const requestId = ++detailRequestId
  detailJobId.value = row.jobId
  detail.value = undefined
  detailVisible.value = true
  detailLoading.value = true
  try {
    const { data } = await getJob(row.jobId)
    if (requestId !== detailRequestId) return
    detail.value = data
  } finally {
    if (requestId === detailRequestId) {
      detailLoading.value = false
      detailJobId.value = undefined
    }
  }
}

function cancelDetailRequest() {
  detailRequestId += 1
  detailLoading.value = false
  detailJobId.value = undefined
}

async function handleExport() {
  if (exporting.value) return
  exporting.value = true
  try {
    downloadFile(await exportJobs(filters()), '定时任务.xlsx')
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
      <el-form-item label="任务状态">
        <el-select v-model="query.status" clearable placeholder="全部">
          <el-option v-for="item in statuses" :key="item.value" :label="item.label" :value="item.value" />
        </el-select>
      </el-form-item>
      <el-form-item>
        <el-button type="primary" :icon="Search" @click="search">查询</el-button>
        <el-button @click="resetSearch">重置</el-button>
      </el-form-item>
    </el-form>

    <div class="toolbar">
      <el-button v-if="userStore.hasPermission('monitor:job:add')" type="primary" :icon="Plus" @click="openCreate">新增任务</el-button>
      <el-button
        v-if="userStore.hasPermission('monitor:job:remove')"
        type="danger"
        :icon="Delete"
        :disabled="!selectedRows.length || deleting || selectedBusy"
        :loading="deleting && deletingJobId === undefined"
        @click="remove()"
      >
        批量删除
      </el-button>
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

    <el-table v-loading="loading" :data="jobs" border @selection-change="handleSelectionChange">
      <el-table-column v-if="userStore.hasPermission('monitor:job:remove')" type="selection" width="48" />
      <el-table-column prop="jobId" label="任务编号" width="96" />
      <el-table-column prop="jobName" label="任务名称" min-width="150" show-overflow-tooltip />
      <el-table-column label="状态" width="118">
        <template #default="{ row }">
          <div class="status-cell">
            <el-switch
              :model-value="row.status"
              active-value="0"
              inactive-value="1"
              :loading="changingIds.has(row.jobId)"
              :disabled="!userStore.hasPermission('monitor:job:changeStatus') || deleting || runningIds.has(row.jobId)"
              @change="changeStatus(row, $event)"
            />
            <span>{{ statusLabel(row.status) }}</span>
          </div>
        </template>
      </el-table-column>
      <el-table-column label="任务组" width="92">
        <template #default="{ row }">
          <el-tag :type="row.jobGroup === 'SYSTEM' ? 'warning' : 'info'" effect="plain">{{ groupLabel(row.jobGroup) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="invokeTarget" label="调用目标" min-width="170" show-overflow-tooltip>
        <template #default="{ row }"><code class="code">{{ row.invokeTarget }}</code></template>
      </el-table-column>
      <el-table-column prop="cronExpression" label="Cron 表达式" min-width="150" show-overflow-tooltip>
        <template #default="{ row }"><code class="code">{{ row.cronExpression }}</code></template>
      </el-table-column>
      <el-table-column label="并发" width="80">
        <template #default="{ row }">
          <el-tag :type="row.concurrent === '0' ? 'success' : 'warning'">{{ concurrentLabel(row.concurrent) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="创建时间" min-width="168">
        <template #default="{ row }">{{ formatDateTime(row.createTime) || '-' }}</template>
      </el-table-column>
      <el-table-column label="下次执行时间" min-width="168">
        <template #default="{ row }">{{ formatDateTime(row.nextValidTime) || '-' }}</template>
      </el-table-column>
      <el-table-column prop="remark" label="备注" min-width="140" show-overflow-tooltip />
      <el-table-column v-if="canOperate" label="操作" class-name="job-actions" :width="compact ? 184 : 300" :fixed="compact ? false : 'right'">
        <template #default="{ row }">
          <el-button
            v-if="userStore.hasPermission('monitor:job:query')"
            text
            type="primary"
            :icon="View"
            :loading="detailLoading && detailJobId === row.jobId"
            @click="openDetail(row)"
          >
            详情
          </el-button>
          <el-button
            v-if="userStore.hasPermission('monitor:job:edit') && userStore.hasPermission('monitor:job:query')"
            text
            type="primary"
            :icon="Edit"
            :loading="editLoadingId === row.jobId"
            :disabled="deleting || changingIds.has(row.jobId) || runningIds.has(row.jobId)"
            @click="openEdit(row)"
          >
            修改
          </el-button>
          <el-button
            v-if="userStore.hasPermission('monitor:job:changeStatus')"
            text
            type="primary"
            :icon="VideoPlay"
            :loading="runningIds.has(row.jobId)"
            :disabled="deleting || changingIds.has(row.jobId)"
            @click="executeJob(row)"
          >
            立即执行
          </el-button>
          <el-button
            v-if="userStore.hasPermission('monitor:job:remove')"
            text
            type="danger"
            :icon="Delete"
            :loading="deleting && deletingJobId === row.jobId"
            :disabled="deleting || changingIds.has(row.jobId) || runningIds.has(row.jobId)"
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

    <el-dialog
      v-model="dialogVisible"
      :title="dialogTitle"
      width="min(620px, 95vw)"
      destroy-on-close
      :show-close="!saving"
      :close-on-click-modal="!saving"
      :close-on-press-escape="!saving"
    >
      <el-form ref="formRef" class="job-form" :model="form" :rules="rules" label-width="96px" :disabled="saving">
        <el-form-item label="任务名称" prop="jobName">
          <el-input v-model.trim="form.jobName" placeholder="请输入任务名称" maxlength="64" />
        </el-form-item>
        <el-row :gutter="16">
          <el-col :span="12">
            <el-form-item label="任务组" prop="jobGroup">
              <el-select v-model="form.jobGroup" placeholder="请选择任务组">
                <el-option v-for="item in jobGroups" :key="item.value" :label="item.label" :value="item.value" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="调用目标" prop="invokeTarget">
              <el-select v-model="form.invokeTarget" placeholder="请选择调用目标">
                <el-option v-for="item in invokeTargets" :key="item.value" :label="item.label" :value="item.value" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
        <el-form-item :label="compact ? 'Cron' : 'Cron 表达式'" prop="cronExpression">
          <el-input v-model.trim="form.cronExpression" class="code-input" placeholder="例如：0 0 2 * * ?" maxlength="255" />
          <div class="form-hint">六段依次为秒、分、时、日、月、周；周取值 0–6（0 为周日），日或周可用 ?，不支持年份。</div>
        </el-form-item>
        <el-form-item label="允许并发" prop="concurrent">
          <el-radio-group v-model="form.concurrent">
            <el-radio v-for="item in concurrentModes" :key="item.value" :value="item.value">{{ item.label }}</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="备注" prop="remark">
          <el-input v-model="form.remark" type="textarea" :rows="3" placeholder="请输入备注" maxlength="500" show-word-limit />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button :disabled="saving" @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="submit">确定</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="detailVisible" title="任务详情" width="min(820px, 95vw)" destroy-on-close @closed="cancelDetailRequest">
      <div v-loading="detailLoading" class="detail-wrap">
        <el-descriptions v-if="detail" class="detail" :column="compact ? 1 : 2" border>
          <el-descriptions-item label="任务编号">{{ detail.jobId }}</el-descriptions-item>
          <el-descriptions-item label="任务名称">{{ detail.jobName }}</el-descriptions-item>
          <el-descriptions-item label="任务组">{{ groupLabel(detail.jobGroup) }}（{{ detail.jobGroup }}）</el-descriptions-item>
          <el-descriptions-item label="调用目标"><code class="code">{{ detail.invokeTarget }}</code></el-descriptions-item>
          <el-descriptions-item label="Cron 表达式" :span="2"><code class="code">{{ detail.cronExpression }}</code></el-descriptions-item>
          <el-descriptions-item label="允许并发">{{ concurrentLabel(detail.concurrent) }}</el-descriptions-item>
          <el-descriptions-item label="任务状态">{{ statusLabel(detail.status) }}</el-descriptions-item>
          <el-descriptions-item label="创建时间">{{ formatDateTime(detail.createTime) || '-' }}</el-descriptions-item>
          <el-descriptions-item label="下次执行时间">{{ formatDateTime(detail.nextValidTime) || '-' }}</el-descriptions-item>
          <el-descriptions-item label="备注" :span="2">{{ detail.remark || '-' }}</el-descriptions-item>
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
.page :deep(.job-actions .el-button) { margin-left: 0; padding-inline: 6px; }
.pagination { justify-content: flex-end; margin-top: 18px; }
.code { font-family: Consolas, "Courier New", monospace; font-size: 12px; overflow-wrap: anywhere; }
.code-input :deep(input) { font-family: Consolas, "Courier New", monospace; }
.status-cell { display: inline-flex; align-items: center; gap: 8px; white-space: nowrap; }
.job-form :deep(.el-select) { width: 100%; }
.form-hint { margin-top: 4px; color: #909399; font-size: 12px; line-height: 1.45; }
.detail-wrap { min-height: 140px; }
.detail { overflow-wrap: anywhere; }
.detail :deep(.el-descriptions__label) { width: 110px; }
@media (max-width: 720px) {
  .page { padding: 14px; }
  .filters :deep(.el-form-item) { display: flex; margin: 0 0 12px; }
  .filters .el-select { width: 100%; }
  .toolbar { gap: 8px; }
  .toolbar .el-button { margin-left: 0; }
  .pagination { justify-content: center; flex-wrap: wrap; }
  .job-form :deep(.el-col-12) { max-width: 100%; flex: 0 0 100%; }
  .page :deep(td.job-actions .cell) { display: grid; grid-template-columns: 1fr 1fr; }
  .page :deep(.job-actions .el-button) { padding-inline: 0; }
}
</style>
