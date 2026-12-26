<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { Search, SwitchButton } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { forceLogout, listOnlineUsers } from '../../../api/monitor'
import { useUserStore } from '../../../stores/user'
import type { OnlineUser } from '../../../types/monitor'
import { formatDateTime } from '../../../utils/format'

const userStore = useUserStore()
const loading = ref(false)
const sessions = ref<OnlineUser[]>([])
const query = reactive({ ipaddr: '', userName: '' })
const pageNum = ref(1)
const pageSize = ref(10)
let requestId = 0

/** 在线用户接口返回匹配的全部会话，前端分页展示 */
const pageRows = computed(() => {
  const start = (pageNum.value - 1) * pageSize.value
  return sessions.value.slice(start, start + pageSize.value)
})

function loginTime(value: OnlineUser['loginTime']) {
  if (typeof value === 'string') return formatDateTime(value)
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? '' : formatDateTime(date.toISOString())
}

async function load() {
  const id = ++requestId
  loading.value = true
  try {
    const response = await listOnlineUsers({ ...query })
    if (id !== requestId) return
    sessions.value = response.rows || []
    const lastPage = Math.max(1, Math.ceil(sessions.value.length / pageSize.value))
    pageNum.value = Math.min(pageNum.value, lastPage)
  } finally {
    if (id === requestId) loading.value = false
  }
}

function search() {
  pageNum.value = 1
  load()
}

function resetSearch() {
  Object.assign(query, { ipaddr: '', userName: '' })
  search()
}

/** 只下线所选会话，保留同一用户在其他终端的登录状态 */
async function logout(row: OnlineUser) {
  const message = `确认强制下线用户“${row.userName}”在 ${row.ipaddr} 的这次登录吗？`
  const confirmed = await ElMessageBox.confirm(message, '强制下线', { type: 'warning', confirmButtonText: '强制下线' }).catch(() => false)
  if (!confirmed) return
  await forceLogout(row.tokenId)
  ElMessage.success('下线成功')
  await load()
}

onMounted(load)
</script>

<template>
  <section class="page">
    <el-form class="filters" :inline="true" :model="query">
      <el-form-item label="登录地址">
        <el-input v-model="query.ipaddr" clearable placeholder="登录地址" @keyup.enter="search" />
      </el-form-item>
      <el-form-item label="用户名称">
        <el-input v-model="query.userName" clearable placeholder="用户名称" @keyup.enter="search" />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" :icon="Search" @click="search">查询</el-button>
        <el-button @click="resetSearch">重置</el-button>
      </el-form-item>
    </el-form>

    <el-table v-loading="loading" :data="pageRows" border>
      <el-table-column label="序号" width="70">
        <template #default="{ $index }">{{ (pageNum - 1) * pageSize + $index + 1 }}</template>
      </el-table-column>
      <el-table-column prop="userName" label="用户名称" min-width="120" show-overflow-tooltip />
      <el-table-column prop="deptName" label="部门名称" min-width="130" show-overflow-tooltip />
      <el-table-column prop="ipaddr" label="登录地址" min-width="140" show-overflow-tooltip />
      <el-table-column prop="loginLocation" label="登录地点" min-width="120" show-overflow-tooltip />
      <el-table-column prop="browser" label="浏览器" min-width="110" show-overflow-tooltip />
      <el-table-column prop="os" label="操作系统" min-width="120" show-overflow-tooltip />
      <el-table-column label="登录时间" min-width="180">
        <template #default="{ row }">{{ loginTime(row.loginTime) }}</template>
      </el-table-column>
      <el-table-column v-if="userStore.hasPermission('monitor:online:forceLogout')" label="操作" width="130" fixed="right">
        <template #default="{ row }">
          <el-button text type="danger" :icon="SwitchButton" @click="logout(row)">强制下线</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-pagination
      v-model:current-page="pageNum"
      v-model:page-size="pageSize"
      class="pagination"
      background
      layout="total, sizes, prev, pager, next"
      :total="sessions.length"
    />
  </section>
</template>

<style scoped>
.page { background: #fff; padding: 20px; border: 1px solid #dce5e2; border-radius: 6px; }
.filters { margin-bottom: 4px; }
.pagination { justify-content: flex-end; margin-top: 18px; }
</style>
