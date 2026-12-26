<script setup lang="ts">
import { computed, reactive } from 'vue'
import { Delete, Download, Search, Unlock } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { loginLogs, unlockLogin } from '../../../api/monitor'
import { useUserStore } from '../../../stores/user'
import { formatDateTime } from '../../../utils/format'
import { useLogTable } from '../useLogTable'

const userStore = useUserStore()
const query = reactive({ ipaddr: '', userName: '', status: '' })
const {
  statusLabels, loading, rows, total, page, selection, dateRange,
  load, search, resetSearch, handleSortChange, handleSelectionChange, remove, clean, handleExport,
} = useLogTable('登录日志', loginLogs, (row) => row.infoId, query)
const selectedName = computed(() => selection.value.length === 1 ? selection.value[0]?.userName : '')

/** 解锁选中记录对应的用户 */
async function unlock() {
  const name = selectedName.value
  if (!name) return
  const confirmed = await ElMessageBox.confirm(`确认解除用户“${name}”的登录锁定吗？`, '解锁用户', { type: 'warning' }).catch(() => false)
  if (!confirmed) return
  await unlockLogin(name)
  ElMessage.success('用户解锁成功')
}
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
      <el-form-item label="登录状态">
        <el-select v-model="query.status" clearable placeholder="全部">
          <el-option v-for="(label, value) in statusLabels" :key="value" :label="label" :value="value" />
        </el-select>
      </el-form-item>
      <el-form-item label="登录时间">
        <el-date-picker v-model="dateRange" type="daterange" value-format="YYYY-MM-DD" start-placeholder="开始日期" end-placeholder="结束日期" range-separator="至" />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" :icon="Search" @click="search">查询</el-button>
        <el-button @click="resetSearch">重置</el-button>
      </el-form-item>
    </el-form>

    <div class="toolbar">
      <template v-if="userStore.hasPermission('monitor:logininfor:remove')">
        <el-button type="danger" :icon="Delete" :disabled="!selection.length" @click="remove">批量删除</el-button>
        <el-button type="danger" plain @click="clean">清空</el-button>
      </template>
      <el-button v-if="userStore.hasPermission('monitor:logininfor:unlock')" type="primary" :icon="Unlock" :disabled="!selectedName" @click="unlock">解锁</el-button>
      <el-button v-if="userStore.hasPermission('monitor:logininfor:export')" type="warning" :icon="Download" @click="handleExport">导出</el-button>
    </div>

    <el-table ref="table" v-loading="loading" :data="rows" border @selection-change="handleSelectionChange" @sort-change="handleSortChange">
      <el-table-column v-if="userStore.hasPermission('monitor:logininfor:remove') || userStore.hasPermission('monitor:logininfor:unlock')" type="selection" width="55" />
      <el-table-column prop="infoId" label="访问编号" width="100" />
      <el-table-column prop="userName" label="用户名称" sortable="custom" min-width="130" show-overflow-tooltip />
      <el-table-column prop="ipaddr" label="登录地址" min-width="140" show-overflow-tooltip />
      <el-table-column prop="loginLocation" label="登录地点" min-width="120" show-overflow-tooltip />
      <el-table-column prop="browser" label="浏览器" min-width="110" show-overflow-tooltip />
      <el-table-column prop="os" label="操作系统" min-width="120" show-overflow-tooltip />
      <el-table-column label="登录状态" width="100">
        <template #default="{ row }">
          <el-tag :type="row.status === '0' ? 'success' : 'danger'">{{ statusLabels[row.status] ?? row.status }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="msg" label="操作信息" min-width="150" show-overflow-tooltip />
      <el-table-column prop="loginTime" label="登录时间" sortable="custom" min-width="180">
        <template #default="{ row }">{{ formatDateTime(row.loginTime) }}</template>
      </el-table-column>
    </el-table>

    <el-pagination
      v-model:current-page="page.pageNum"
      v-model:page-size="page.pageSize"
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
.filters .el-select { width: 140px; }
.toolbar { margin: 12px 0; }
.pagination { justify-content: flex-end; margin-top: 18px; }
</style>
