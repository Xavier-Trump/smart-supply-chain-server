<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { Delete, Download, Search, View } from '@element-plus/icons-vue'
import { getDictDataByType } from '../../../api/dict'
import { operationLogs } from '../../../api/monitor'
import { useUserStore } from '../../../stores/user'
import type { DictData } from '../../../types/dict'
import type { OperationLog } from '../../../types/monitor'
import { formatDateTime } from '../../../utils/format'
import { useLogTable } from '../useLogTable'

const userStore = useUserStore()
const query = reactive({ operIp: '', title: '', operName: '', businessType: '', status: '' })
const {
  statusLabels, loading, rows, total, page, selection, dateRange,
  load, search, resetSearch, handleSortChange, handleSelectionChange, remove, clean, handleExport,
} = useLogTable('操作日志', operationLogs, (row) => row.operId, query)
const businessTypes = ref<DictData[]>([])
const dialogVisible = ref(false)
const detail = ref<OperationLog>()

/** 已停用的类型保留原值，便于查询历史记录 */
function typeLabel(value: number) {
  return businessTypes.value.find((item) => item.dictValue === String(value))?.dictLabel ?? String(value)
}

function openDetail(row: OperationLog) {
  detail.value = row
  dialogVisible.value = true
}

onMounted(async () => {
  businessTypes.value = (await getDictDataByType('sys_oper_type')).data || []
})
</script>

<template>
  <section class="page">
    <el-form class="filters" :inline="true" :model="query">
      <el-form-item label="操作地址">
        <el-input v-model="query.operIp" clearable placeholder="操作地址" @keyup.enter="search" />
      </el-form-item>
      <el-form-item label="系统模块">
        <el-input v-model="query.title" clearable placeholder="系统模块" @keyup.enter="search" />
      </el-form-item>
      <el-form-item label="操作人员">
        <el-input v-model="query.operName" clearable placeholder="操作人员" @keyup.enter="search" />
      </el-form-item>
      <el-form-item label="操作类型">
        <el-select v-model="query.businessType" clearable placeholder="全部">
          <el-option v-for="item in businessTypes" :key="item.dictValue" :label="item.dictLabel" :value="item.dictValue" />
        </el-select>
      </el-form-item>
      <el-form-item label="操作状态">
        <el-select v-model="query.status" clearable placeholder="全部">
          <el-option v-for="(label, value) in statusLabels" :key="value" :label="label" :value="value" />
        </el-select>
      </el-form-item>
      <el-form-item label="操作时间">
        <el-date-picker v-model="dateRange" type="daterange" value-format="YYYY-MM-DD" start-placeholder="开始日期" end-placeholder="结束日期" range-separator="至" />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" :icon="Search" @click="search">查询</el-button>
        <el-button @click="resetSearch">重置</el-button>
      </el-form-item>
    </el-form>

    <div class="toolbar">
      <template v-if="userStore.hasPermission('monitor:operlog:remove')">
        <el-button type="danger" :icon="Delete" :disabled="!selection.length" @click="remove">批量删除</el-button>
        <el-button type="danger" plain @click="clean">清空</el-button>
      </template>
      <el-button v-if="userStore.hasPermission('monitor:operlog:export')" type="warning" :icon="Download" @click="handleExport">导出</el-button>
    </div>

    <el-table ref="table" v-loading="loading" :data="rows" border @selection-change="handleSelectionChange" @sort-change="handleSortChange">
      <el-table-column v-if="userStore.hasPermission('monitor:operlog:remove')" type="selection" width="55" />
      <el-table-column prop="operId" label="日志编号" width="100" />
      <el-table-column prop="title" label="系统模块" min-width="130" show-overflow-tooltip />
      <el-table-column label="操作类型" width="110">
        <template #default="{ row }">{{ typeLabel(row.businessType) }}</template>
      </el-table-column>
      <el-table-column prop="operName" label="操作人员" sortable="custom" min-width="130" show-overflow-tooltip />
      <el-table-column prop="operIp" label="操作地址" min-width="140" show-overflow-tooltip />
      <el-table-column prop="operLocation" label="操作地点" min-width="120" show-overflow-tooltip />
      <el-table-column label="操作状态" width="100">
        <template #default="{ row }">
          <el-tag :type="row.status === 0 ? 'success' : 'danger'">{{ statusLabels[row.status] ?? row.status }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="operTime" label="操作时间" sortable="custom" min-width="180">
        <template #default="{ row }">{{ formatDateTime(row.operTime) }}</template>
      </el-table-column>
      <el-table-column prop="costTime" label="耗时" sortable="custom" width="110">
        <template #default="{ row }">{{ row.costTime }} 毫秒</template>
      </el-table-column>
      <el-table-column v-if="userStore.hasPermission('monitor:operlog:query')" label="操作" width="100" fixed="right">
        <template #default="{ row }">
          <el-button text type="primary" :icon="View" @click="openDetail(row)">详情</el-button>
        </template>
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

    <el-dialog v-model="dialogVisible" title="操作日志详情" width="min(820px, 95vw)" destroy-on-close>
      <el-descriptions v-if="detail" class="detail" :column="2" border>
        <el-descriptions-item label="系统模块">{{ detail.title }} / {{ typeLabel(detail.businessType) }}</el-descriptions-item>
        <el-descriptions-item label="操作人员">{{ detail.operName }} {{ detail.deptName }}</el-descriptions-item>
        <el-descriptions-item label="操作地址">{{ detail.operIp }} {{ detail.operLocation }}</el-descriptions-item>
        <el-descriptions-item label="操作时间">{{ formatDateTime(detail.operTime) }}</el-descriptions-item>
        <el-descriptions-item label="操作状态">{{ statusLabels[detail.status] ?? detail.status }}</el-descriptions-item>
        <el-descriptions-item label="耗时">{{ detail.costTime }} 毫秒</el-descriptions-item>
        <el-descriptions-item label="请求地址" :span="2">{{ detail.requestMethod }} {{ detail.operUrl }}</el-descriptions-item>
        <el-descriptions-item label="操作方法" :span="2">{{ detail.method }}</el-descriptions-item>
        <el-descriptions-item label="请求参数" :span="2"><pre>{{ detail.operParam }}</pre></el-descriptions-item>
        <el-descriptions-item label="返回参数" :span="2"><pre>{{ detail.jsonResult }}</pre></el-descriptions-item>
        <el-descriptions-item v-if="detail.errorMsg" label="异常信息" :span="2"><pre>{{ detail.errorMsg }}</pre></el-descriptions-item>
      </el-descriptions>
      <template #footer>
        <el-button @click="dialogVisible = false">关闭</el-button>
      </template>
    </el-dialog>
  </section>
</template>

<style scoped>
.page { background: #fff; padding: 20px; border: 1px solid #dce5e2; border-radius: 6px; }
.filters { margin-bottom: 4px; }
.filters .el-select { width: 140px; }
.toolbar { margin: 12px 0; }
.pagination { justify-content: flex-end; margin-top: 18px; }
.detail { overflow-wrap: anywhere; }
.detail :deep(.el-descriptions__label) { width: 100px; }
.detail pre { margin: 0; max-height: 180px; overflow: auto; white-space: pre-wrap; }
</style>
