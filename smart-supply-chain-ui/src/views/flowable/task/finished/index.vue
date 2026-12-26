<script setup lang="ts">
// 已办任务列表页
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { RefreshLeft, Search, View } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { listFinishedTasks, revokeProcess } from '../../../../api/workflow'
import { useUserStore } from '../../../../stores/user'
import type { FlowTask } from '../../../../types/workflow'
import { formatDateTime } from '../../../../utils/format'

const router = useRouter()
const userStore = useUserStore()
const query = reactive({ pageNum: 1, pageSize: 10, keyword: '' })
const rows = ref<FlowTask[]>([])
const total = ref(0)
const loading = ref(false)
const actionTaskId = ref('')

const canOpenDetail = computed(
  () => router.hasRoute('FlowDetail') && userStore.hasPermission('flowable:instance:query'),
)
const canRevoke = computed(() => userStore.hasPermission('flowable:instance:cancel'))
const currentUserId = computed(() => String(userStore.profile?.user.userId ?? ''))

/** 查询已办任务分页列表 */
async function load() {
  loading.value = true
  try {
    const response = await listFinishedTasks(query)
    rows.value = response.rows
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

function isStarter(row: FlowTask) {
  return Boolean(currentUserId.value && String(row.startUserId) === currentUserId.value)
}

function openDetail(row: FlowTask) {
  router.push({
    name: 'FlowDetail',
    params: { instanceId: row.procInsId },
    query: { taskId: row.taskId },
  })
}

async function handleRevoke(row: FlowTask) {
  const confirmed = await ElMessageBox.confirm(
    '撤回后流程会退回发起人节点并继续运行，需由发起人重新提交。仅运行中的流程可由发起人撤回，是否继续？',
    '撤回流程',
    { type: 'warning', confirmButtonText: '撤回' },
  ).catch(() => false)
  if (!confirmed) return

  actionTaskId.value = row.taskId
  try {
    await revokeProcess(row.procInsId)
    ElMessage.success('撤回成功')
    await load()
  } finally {
    actionTaskId.value = ''
  }
}

onMounted(load)
</script>

<template>
  <section class="page">
    <el-form class="filters" :inline="true" :model="query">
      <el-form-item label="流程名称">
        <el-input
          v-model="query.keyword"
          clearable
          placeholder="请输入流程名称"
          @keyup.enter="search"
        />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" :icon="Search" @click="search">查询</el-button>
        <el-button @click="resetSearch">重置</el-button>
      </el-form-item>
    </el-form>

    <el-table v-loading="loading" :data="rows" border>
      <el-table-column prop="taskId" label="任务编号" min-width="190" show-overflow-tooltip />
      <el-table-column prop="procDefName" label="流程名称" min-width="160" show-overflow-tooltip />
      <el-table-column prop="taskName" label="办理节点" min-width="140" show-overflow-tooltip />
      <el-table-column label="流程发起人" min-width="160">
        <template #default="{ row }">
          <span>{{ row.startUserName || '-' }}</span>
          <el-tag v-if="row.startDeptName" class="dept-tag" type="info" size="small">
            {{ row.startDeptName }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="接收时间" min-width="170">
        <template #default="{ row }">{{ formatDateTime(row.createTime) || '-' }}</template>
      </el-table-column>
      <el-table-column label="审批时间" min-width="170">
        <template #default="{ row }">{{ formatDateTime(row.finishTime) || '-' }}</template>
      </el-table-column>
      <el-table-column label="办理耗时" min-width="130">
        <template #default="{ row }">{{ row.duration || '-' }}</template>
      </el-table-column>
      <el-table-column label="操作" width="190" fixed="right">
        <template #default="{ row }">
          <el-button v-if="canOpenDetail" text type="primary" :icon="View" @click="openDetail(row)">
            详情
          </el-button>
          <el-button
            v-if="canRevoke && isStarter(row)"
            text
            type="warning"
            :icon="RefreshLeft"
            :loading="actionTaskId === row.taskId"
            @click="handleRevoke(row)"
          >
            撤回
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
.filters { margin-bottom: 4px; }
.pagination { justify-content: flex-end; margin-top: 18px; }
.dept-tag { margin-left: 6px; }
</style>
