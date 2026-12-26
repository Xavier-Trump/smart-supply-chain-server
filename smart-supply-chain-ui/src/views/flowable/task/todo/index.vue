<script setup lang="ts">
// 待办任务列表页
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Check, Search, View } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { claimTask, getTask, listTodoTasks } from '../../../../api/workflow'
import { useUserStore } from '../../../../stores/user'
import type { FlowTask } from '../../../../types/workflow'
import { formatDateTime } from '../../../../utils/format'
import ApprovalDialog from '../ApprovalDialog.vue'

const router = useRouter()
const userStore = useUserStore()
const query = reactive({ pageNum: 1, pageSize: 10, keyword: '' })
const rows = ref<FlowTask[]>([])
const total = ref(0)
const loading = ref(false)
const actionTaskId = ref('')
const current = ref<FlowTask>()

const canComplete = computed(() => userStore.hasPermission('flowable:task:complete'))
const canQuery = computed(() => userStore.hasPermission('flowable:task:query'))
const canQueryForm = computed(() => userStore.hasPermission('flowable:form:query'))
const canHandle = computed(() => canComplete.value && canQuery.value && canQueryForm.value)
const canOpenDetail = computed(
  () => router.hasRoute('FlowDetail') && userStore.hasPermission('flowable:instance:query'),
)

/** 查询待办任务分页列表 */
async function load() {
  loading.value = true
  try {
    const response = await listTodoTasks(query)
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

function openDetail(row: FlowTask) {
  router.push({
    name: 'FlowDetail',
    params: { instanceId: row.procInsId },
    query: { taskId: row.taskId },
  })
}

function openApproval(row: FlowTask) {
  current.value = row
}

function containsUser(value: string, userId: string) {
  return Boolean(userId) && value.split(',').some((item) => item.trim() === userId)
}

/** 零值办理人可能来自候选池或多人会签，点击时再确认真实任务状态 */
async function handleAction(row: FlowTask) {
  if (row.assigneeId) {
    openApproval(row)
    return
  }
  if (actionTaskId.value) return

  actionTaskId.value = row.taskId
  try {
    const detail = (await getTask(row.taskId)).data
    const userId = String(userStore.profile?.user.userId ?? '')
    if (detail.status !== 1) {
      ElMessage.warning('任务已被处理')
      await load()
      return
    }
    if (containsUser(detail.assignee, userId)) {
      current.value = { ...row, assigneeId: Number(userId) }
      return
    }
    if (detail.assignee) {
      ElMessage.warning('任务已由其他办理人认领')
      await load()
      return
    }
    if (!containsUser(detail.candidates, userId)) {
      ElMessage.warning('你不是该任务的候选人，无法认领')
      await load()
      return
    }

    const confirmed = await ElMessageBox.confirm(
      `确认认领任务“${row.taskName}”吗？`,
      '认领任务',
      { type: 'info', confirmButtonText: '认领' },
    ).catch(() => false)
    if (!confirmed) return

    await claimTask(row.taskId)
    ElMessage.success('认领成功')
    await load()
  } finally {
    actionTaskId.value = ''
  }
}

function handleApprovalSuccess() {
  load()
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
      <el-table-column prop="taskName" label="当前节点" min-width="140" show-overflow-tooltip />
      <el-table-column label="流程版本" width="100" align="center">
        <template #default="{ row }">
          <el-tag size="small">v{{ row.procDefVersion || '-' }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="流程发起人" min-width="160">
        <template #default="{ row }">
          <span>{{ row.startUserName || '-' }}</span>
          <el-tag v-if="row.startDeptName" class="dept-tag" type="info" size="small">
            {{ row.startDeptName }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="当前办理人" min-width="160">
        <template #default="{ row }">
          <el-tag v-if="!row.assigneeId" type="warning" size="small">待认领或多人办理</el-tag>
          <template v-else>
            <span>{{ row.assigneeName || '-' }}</span>
            <el-tag v-if="row.assigneeDeptName" class="dept-tag" type="info" size="small">
              {{ row.assigneeDeptName }}
            </el-tag>
          </template>
        </template>
      </el-table-column>
      <el-table-column label="接收时间" min-width="170">
        <template #default="{ row }">{{ formatDateTime(row.createTime) || '-' }}</template>
      </el-table-column>
      <el-table-column label="操作" width="310" fixed="right">
        <template #default="{ row }">
          <el-button v-if="canOpenDetail" text type="primary" :icon="View" @click="openDetail(row)">
            详情
          </el-button>
          <el-button
            v-if="canHandle"
            text
            type="primary"
            :icon="row.assigneeId ? View : Check"
            :loading="actionTaskId === row.taskId"
            @click="handleAction(row)"
          >
            {{ row.assigneeId ? '处理' : '认领或处理' }}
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

    <ApprovalDialog
      v-if="current"
      :task="current"
      @close="current = undefined"
      @success="handleApprovalSuccess"
    />
  </section>
</template>

<style scoped>
.page { background: #fff; padding: 20px; border: 1px solid #dce5e2; border-radius: 6px; }
.filters { margin-bottom: 4px; }
.pagination { justify-content: flex-end; margin-top: 18px; }
.dept-tag { margin-left: 6px; }
</style>
