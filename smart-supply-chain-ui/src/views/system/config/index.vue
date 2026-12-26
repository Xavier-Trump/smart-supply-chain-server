<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { Delete, Download, Edit, Plus, Refresh, Search } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { createConfig, deleteConfig, exportConfigs, getConfig, listConfigs, refreshConfigCache, updateConfig } from '../../../api/config'
import { getDictDataByType } from '../../../api/dict'
import { useUserStore } from '../../../stores/user'
import type { ConfigForm, SystemConfig } from '../../../types/config'
import { downloadFile } from '../../../utils/download'
import { formatDateTime } from '../../../utils/format'

const userStore = useUserStore()
const loading = ref(false)
const saving = ref(false)
const configList = ref<SystemConfig[]>([])
const selectedRows = ref<SystemConfig[]>([])
const dialogVisible = ref(false)
const formRef = ref<FormInstance>()
const total = ref(0)
const dateRange = ref<[string, string] | null>(null)
const configTypes = reactive<Record<string, string>>({ Y: '是', N: '否' })
const query = reactive({ pageNum: 1, pageSize: 10, configName: '', configKey: '', configType: '' })
const form = reactive<ConfigForm>({ configName: '', configKey: '', configValue: '', configType: 'Y', remark: '' })

const rules: FormRules = {
  configName: [{ required: true, whitespace: true, message: '请输入参数名称', trigger: 'blur' }],
  configKey: [{ required: true, whitespace: true, message: '请输入参数键名', trigger: 'blur' }],
  configValue: [{ required: true, whitespace: true, message: '请输入参数键值', trigger: 'blur' }],
}

/** 分页查询与全量导出使用相同的筛选条件 */
function filters() {
  return {
    configName: query.configName,
    configKey: query.configKey,
    configType: query.configType,
    'params[beginTime]': dateRange.value?.[0],
    'params[endTime]': dateRange.value?.[1],
  }
}

/** 连续查询时仅回填最后一次请求的结果 */
let requestId = 0
async function load() {
  const id = ++requestId
  loading.value = true
  try {
    const response = await listConfigs({ ...filters(), pageNum: query.pageNum, pageSize: query.pageSize })
    if (id !== requestId) return
    configList.value = response.rows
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
  dateRange.value = null
  Object.assign(query, { pageSize: 10, configName: '', configKey: '', configType: '' })
  search()
}

function handleSelectionChange(rows: SystemConfig[]) {
  selectedRows.value = rows
}

function openCreate() {
  Object.assign(form, { configId: undefined, configName: '', configKey: '', configValue: '', configType: 'Y', remark: '' })
  dialogVisible.value = true
}

/** 修改前重新查询详情，避免提交列表中的旧键值 */
async function openEdit(row: SystemConfig) {
  const { data } = await getConfig(row.configId)
  Object.assign(form, {
    configId: data.configId,
    configName: data.configName,
    configKey: data.configKey,
    configValue: data.configValue,
    configType: data.configType,
    remark: data.remark ?? '',
  })
  dialogVisible.value = true
}

async function submit() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid || saving.value) return
  saving.value = true
  try {
    if (form.configId) await updateConfig(form)
    else await createConfig(form)
    ElMessage.success('保存成功')
    dialogVisible.value = false
    await load()
  } finally {
    saving.value = false
  }
}

/** 内置参数允许编辑，禁止单独或批量删除 */
async function remove(row?: SystemConfig) {
  const rows = row ? [row] : selectedRows.value
  if (!rows.length) return
  if (rows.some((item) => item.configType === 'Y')) {
    ElMessage.warning('系统内置参数不能删除')
    return
  }
  const tip = row ? `确认删除参数“${row.configName}”吗` : `确认删除选中的 ${rows.length} 个参数吗`
  const confirmed = await ElMessageBox.confirm(tip, '删除参数', { type: 'warning' }).catch(() => false)
  if (!confirmed) return
  await deleteConfig(rows.map((item) => item.configId).join(','))
  ElMessage.success('删除成功')
  if (query.pageNum > 1 && rows.length === configList.value.length) query.pageNum--
  await load()
}

async function handleExport() {
  downloadFile(await exportConfigs(filters()), '参数数据.xlsx')
}

async function refreshCache() {
  await refreshConfigCache()
  ElMessage.success('参数缓存刷新成功')
}

onMounted(load)
onMounted(async () => {
  const { data } = await getDictDataByType('sys_yes_no')
  for (const item of data) {
    if (item.dictValue === 'Y' || item.dictValue === 'N') configTypes[item.dictValue] = item.dictLabel
  }
})
</script>

<template>
  <section class="page">
    <el-form class="filters" :inline="true" :model="query">
      <el-form-item label="参数名称">
        <el-input v-model="query.configName" clearable placeholder="参数名称" @keyup.enter="search" />
      </el-form-item>
      <el-form-item label="参数键名">
        <el-input v-model="query.configKey" clearable placeholder="参数键名" @keyup.enter="search" />
      </el-form-item>
      <el-form-item label="系统内置">
        <el-select v-model="query.configType" clearable placeholder="全部">
          <el-option v-for="(label, value) in configTypes" :key="value" :label="label" :value="value" />
        </el-select>
      </el-form-item>
      <el-form-item label="创建时间">
        <el-date-picker v-model="dateRange" type="daterange" value-format="YYYY-MM-DD" start-placeholder="开始日期" end-placeholder="结束日期" range-separator="至" />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" :icon="Search" @click="search">查询</el-button>
        <el-button @click="resetSearch">重置</el-button>
      </el-form-item>
    </el-form>

    <div class="toolbar">
      <el-button v-if="userStore.hasPermission('system:config:add')" type="primary" :icon="Plus" @click="openCreate">新增参数</el-button>
      <el-button v-if="userStore.hasPermission('system:config:remove')" type="danger" :icon="Delete" :disabled="!selectedRows.length" @click="remove()">批量删除</el-button>
      <el-button v-if="userStore.hasPermission('system:config:export')" type="warning" :icon="Download" @click="handleExport">导出</el-button>
      <el-button v-if="userStore.hasPermission('system:config:remove')" :icon="Refresh" @click="refreshCache">刷新缓存</el-button>
    </div>

    <el-table v-loading="loading" :data="configList" border @selection-change="handleSelectionChange">
      <el-table-column type="selection" width="55" :selectable="(row: SystemConfig) => row.configType !== 'Y'" />
      <el-table-column prop="configId" label="参数编号" width="100" />
      <el-table-column prop="configName" label="参数名称" min-width="180" show-overflow-tooltip />
      <el-table-column prop="configKey" label="参数键名" min-width="180" show-overflow-tooltip />
      <el-table-column prop="configValue" label="参数键值" min-width="140" show-overflow-tooltip />
      <el-table-column label="系统内置" width="100">
        <template #default="{ row }">
          <el-tag :type="row.configType === 'Y' ? 'primary' : 'info'">{{ configTypes[row.configType] }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="remark" label="备注" min-width="140" show-overflow-tooltip />
      <el-table-column label="创建时间" min-width="170">
        <template #default="{ row }">{{ formatDateTime(row.createTime) }}</template>
      </el-table-column>
      <el-table-column label="操作" width="170" fixed="right">
        <template #default="{ row }">
          <el-button v-if="userStore.hasPermission('system:config:edit') && userStore.hasPermission('system:config:query')" text type="primary" :icon="Edit" @click="openEdit(row)">修改</el-button>
          <el-button v-if="userStore.hasPermission('system:config:remove')" text type="danger" :icon="Delete" :disabled="row.configType === 'Y'" @click="remove(row)">删除</el-button>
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

    <el-dialog v-model="dialogVisible" :title="form.configId ? '修改参数' : '新增参数'" width="560px" destroy-on-close :show-close="!saving" :close-on-click-modal="!saving" :close-on-press-escape="!saving">
      <el-form ref="formRef" :model="form" :rules="rules" label-width="90px" :disabled="saving">
        <el-form-item label="参数名称" prop="configName">
          <el-input v-model.trim="form.configName" placeholder="请输入参数名称" maxlength="100" />
        </el-form-item>
        <el-form-item label="参数键名" prop="configKey">
          <el-input v-model.trim="form.configKey" placeholder="请输入参数键名" maxlength="100" />
        </el-form-item>
        <el-form-item label="参数键值" prop="configValue">
          <el-input v-model="form.configValue" placeholder="请输入参数键值" maxlength="500" />
        </el-form-item>
        <el-form-item label="系统内置">
          <el-radio-group v-model="form.configType">
            <el-radio v-for="(label, value) in configTypes" :key="value" :value="value">{{ label }}</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="form.remark" type="textarea" placeholder="请输入备注" maxlength="500" />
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
.filters .el-select { width: 120px; }
.toolbar { margin: 12px 0; }
.pagination { justify-content: flex-end; margin-top: 18px; }
</style>
