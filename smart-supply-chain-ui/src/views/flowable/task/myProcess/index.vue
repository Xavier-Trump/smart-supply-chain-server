<script setup lang="ts">
// 我发起的流程列表页
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { CircleClose, RefreshLeft, Search, View } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { cancelProcess, listMyProcesses, revokeProcess } from '../../../../api/workflow'
import { useUserStore } from '../../../../stores/user'
import type { ProcessInstance } from '../../../../types/workflow'
import { formatDateTime } from '../../../../utils/format'

type TagType = 'primary' | 'success' | 'info' | 'warning' | 'danger'

interface ProcessStatusMeta {
  label: string
  type: TagType
}

const processStatusMap: Record<number, ProcessStatusMeta> = {
  1: { label: '运行中', type: 'primary' },
  2: { label: '已结束', type: 'success' },
  3: { label: '已取消', type: 'info' },
}

const router = useRouter()
const userStore = useUserStore()
const query = reactive({ pageNum: 1, pageSize: 10, keyword: '' })
const rows = ref<ProcessInstance[]>([])
const total = ref(0)
const loading = ref(false)
const actionInstanceId = ref('')

const canOpenDetail = computed(
  () => router.hasRoute('FlowDetail') && userStore.hasPermission('flowable:instance:query'),
)
const canCancel = computed(() => userStore.hasPermission('flowable:instance:cancel'))

/** 查询我发起的流程分页列表 */
async function load() {
  loading.value = true
  try {
    const response = await listMyProcesses(query)
    rows.value = response.rows ?? []
    total.value = response.total
  } finally {
    loading.value = false
  }
}

function search() {
  query.pageNum = 1
  load()
}

function resetSearch() {
  Object.assign(query, { pageNum: 1, pageSize: 10, keyword: '' })
  load()
}

function processStatus(status: number): ProcessStatusMeta {
  return processStatusMap[status] ?? { label: `未知（${status}）`, type: 'info' }
}

function isRunning(row: ProcessInstance) {
  return row.status === 1
}

function openDetail(row: ProcessInstance) {
  router.push({ name: 'FlowDetail', params: { instanceId: row.id } })
}

async function handleRevoke(row: ProcessInstance) {
  const confirmed = await ElMessageBox.confirm(
    '撤回后流程将回到发起人节点，请在我的待办中重新办理。确认撤回该流程吗？',
    '撤回流程',
    { type: 'warning', confirmButtonText: '撤回' },
  ).catch(() => false)
  if (!confirmed) return

  actionInstanceId.value = row.id
  try {
    await revokeProcess(row.id)
    ElMessage.success('撤回成功')
    await load()
  } finally {
    actionInstanceId.value = ''
  }
}

async function handleCancel(row: ProcessInstance) {
  const confirmed = await ElMessageBox.confirm(
    '取消申请会终止流程并标记为已取消，该操作不可恢复。确认取消该申请吗？',
    '取消申请',
    { type: 'warning', confirmButtonText: '取消申请' },
  ).catch(() => false)
  if (!confirmed) return

  actionInstanceId.value = row.id
  try {
    await cancelProcess(row.id)
    ElMessage.success('取消申请成功')
    await load()
  } finally {
    actionInstanceId.value = ''
  }
}

onMounted(load)
</script>

<template>
  <section class="page">
    <el-alert
      class="tip"
      type="info"
      :closable="false"
      show-icon
      title="撤回会将流程退回发起人节点并继续运行，取消申请会终止流程并标记为已取消"
    />

    <el-form class="filters" :inline="true" :model="query">
      <el-form-item label="流程编号">
        <el-input
          v-model="query.keyword"
          clearable
          placeholder="请输入流程编号"
          @keyup.enter="search"
        />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" :icon="Search" @click="search">查询</el-button>
        <el-button @click="resetSearch">重置</el-button>
      </el-form-item>
    </el-form>

    <el-table v-loading="loading" :data="rows" border>
      <el-table-column prop="id" label="流程编号" min-width="165" show-overflow-tooltip />
      <el-table-column prop="procDefId" label="流程定义编号" min-width="150" show-overflow-tooltip />
      <el-table-column v-if="rows.some(row => row.businessKey)" label="业务关联键" min-width="110" show-overflow-tooltip>
        <template #default="{ row }">{{ row.businessKey || '-' }}</template>
      </el-table-column>
      <el-table-column label="发起时间" min-width="170">
        <template #default="{ row }">{{ formatDateTime(row.startTime) || '-' }}</template>
      </el-table-column>
      <el-table-column label="结束时间" min-width="170">
        <template #default="{ row }">{{ formatDateTime(row.endTime) || '-' }}</template>
      </el-table-column>
      <el-table-column label="流程状态" width="92" align="center">
        <template #default="{ row }">
          <el-tag :type="processStatus(row.status).type" size="small">
            {{ processStatus(row.status).label }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="结束原因" min-width="105" show-overflow-tooltip>
        <template #default="{ row }">{{ row.deleteReason || '-' }}</template>
      </el-table-column>
      <el-table-column label="操作" width="244" fixed="right">
        <template #default="{ row }">
          <el-button v-if="canOpenDetail" link type="primary" :icon="View" @click="openDetail(row)">
            详情
          </el-button>
          <el-button
            v-if="canCancel && isRunning(row)"
            link
            type="warning"
            :icon="RefreshLeft"
            :loading="actionInstanceId === row.id"
            @click="handleRevoke(row)"
          >
            撤回
          </el-button>
          <el-button
            v-if="canCancel && isRunning(row)"
            link
            type="danger"
            :icon="CircleClose"
            :loading="actionInstanceId === row.id"
            @click="handleCancel(row)"
          >
            取消申请
          </el-button>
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
.tip { margin-bottom: 16px; }
.filters { margin-bottom: 4px; }
.el-table .el-button + .el-button { margin-left: 6px; }
.pagination { justify-content: flex-end; margin-top: 18px; }
</style>
