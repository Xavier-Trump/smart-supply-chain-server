<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Delete, Download, Edit, Plus, Refresh, Search } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import {
  createDictType, deleteDictTypes, exportDictTypes, getDictStatusLabels,
  getDictType, listDictTypes, refreshDictCache, updateDictType,
} from '../../../api/dict'
import { useUserStore } from '../../../stores/user'
import type { DictType, DictTypeForm } from '../../../types/dict'
import { downloadFile } from '../../../utils/download'
import { formatDateTime } from '../../../utils/format'

const router = useRouter()
const userStore = useUserStore()
const canCreate = computed(() => userStore.hasPermission('system:dict:add'))
const canEdit = computed(() => userStore.hasPermission('system:dict:edit') && userStore.hasPermission('system:dict:query'))
const canRemove = computed(() => userStore.hasPermission('system:dict:remove'))
const canExport = computed(() => userStore.hasPermission('system:dict:export'))
const loading = ref(false)
const refreshing = ref(false)
const saving = ref(false)
const editing = ref(false)
const removing = ref(false)
const exporting = ref(false)
const typeList = ref<DictType[]>([])
const selectedIds = ref<number[]>([])
const total = ref(0)
const statusLabels = ref({ '0': '正常', '1': '停用' })
const query = reactive({ pageNum: 1, pageSize: 10, dictName: '', dictType: '', status: '' })
const dialogVisible = ref(false)
const formRef = ref<FormInstance>()
const form = reactive<DictTypeForm>({ dictName: '', dictType: '', status: '0', remark: '' })

const rules: FormRules = {
  dictName: [{ required: true, whitespace: true, message: '请输入字典名称', trigger: 'blur' }],
  dictType: [{ required: true, whitespace: true, message: '请输入字典类型', trigger: 'blur' }],
}

/** 连续查询时只展示最后一次请求的结果 */
let requestId = 0
async function load() {
  const id = ++requestId
  loading.value = true
  try {
    const response = await listDictTypes({ ...query })
    if (id !== requestId) return
    typeList.value = response.rows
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
  Object.assign(query, { pageSize: 10, dictName: '', dictType: '', status: '' })
  search()
}

/** 记录选中的字典编号，供修改和批量删除使用 */
function handleSelectionChange(rows: DictType[]) {
  selectedIds.value = rows.map((row) => row.dictId)
}

function openCreate() {
  if (!canCreate.value) return
  Object.assign(form, { dictId: undefined, dictName: '', dictType: '', status: '0', remark: '' })
  formRef.value?.clearValidate()
  dialogVisible.value = true
}

/** 按字典编号查询详情，回填修改表单 */
async function openEdit(dictId = selectedIds.value[0]) {
  if (dictId === undefined || !canEdit.value || editing.value) return
  editing.value = true
  try {
    const { data } = await getDictType(dictId)
    Object.assign(form, {
      dictId: data.dictId,
      dictName: data.dictName,
      dictType: data.dictType,
      status: data.status,
      remark: data.remark ?? '',
    })
    formRef.value?.clearValidate()
    dialogVisible.value = true
  } finally {
    editing.value = false
  }
}

/** 提交新增或修改，类型改名后由后端同步更新字典数据 */
async function submit() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid || saving.value) return
  saving.value = true
  try {
    if (form.dictId !== undefined) await updateDictType(form)
    else await createDictType(form)
    ElMessage.success('保存成功')
    dialogVisible.value = false
    await load()
  } finally {
    saving.value = false
  }
}

/** 删除字典类型，单条和批量共用 */
async function remove(row?: DictType) {
  if (!canRemove.value || removing.value) return
  const ids = row ? [row.dictId] : selectedIds.value
  if (!ids.length) return
  const tip = row ? `确认删除字典“${row.dictName}”吗` : `确认删除选中的 ${ids.length} 个字典类型吗`
  removing.value = true
  try {
    const confirmed = await ElMessageBox.confirm(tip, '删除字典类型', { type: 'warning' }).catch(() => false)
    if (!confirmed) return
    await deleteDictTypes(ids.join(','))
    ElMessage.success('删除成功')
    if (ids.length === typeList.value.length && query.pageNum > 1) query.pageNum--
    await load()
  } finally {
    removing.value = false
  }
}

/** 按当前筛选条件导出全部字典类型 */
async function handleExport() {
  if (!canExport.value || exporting.value) return
  const { dictName, dictType, status } = query
  exporting.value = true
  try {
    const blob = await exportDictTypes({ dictName, dictType, status })
    downloadFile(blob, '字典类型.xlsx')
  } finally {
    exporting.value = false
  }
}

/** 刷新服务端缓存后重新读取状态字典 */
async function handleRefreshCache() {
  if (!canRemove.value || refreshing.value) return
  refreshing.value = true
  try {
    await refreshDictCache()
    statusLabels.value = await getDictStatusLabels()
    ElMessage.success('刷新缓存成功')
  } finally {
    refreshing.value = false
  }
}

onMounted(load)
onMounted(async () => {
  statusLabels.value = await getDictStatusLabels()
})
</script>

<template>
  <section class="page">
    <el-form class="filters" :inline="true" :model="query" @submit.prevent="search">
      <el-form-item label="字典名称">
        <el-input v-model.trim="query.dictName" clearable placeholder="字典名称" />
      </el-form-item>
      <el-form-item label="字典类型">
        <el-input v-model.trim="query.dictType" clearable placeholder="字典类型" />
      </el-form-item>
      <el-form-item label="状态">
        <el-select v-model="query.status" clearable placeholder="全部">
          <el-option v-for="(label, value) in statusLabels" :key="value" :label="label" :value="value" />
        </el-select>
      </el-form-item>
      <el-form-item>
        <el-button type="primary" :icon="Search" native-type="submit">查询</el-button>
        <el-button @click="resetSearch">重置</el-button>
      </el-form-item>
    </el-form>

    <div class="toolbar">
      <el-button v-if="canCreate" type="primary" :icon="Plus" @click="openCreate">新增字典类型</el-button>
      <el-button v-if="canEdit" type="success" :icon="Edit" :disabled="selectedIds.length !== 1 || editing" :loading="editing" @click="openEdit()">修改</el-button>
      <el-button v-if="canRemove" type="danger" :icon="Delete" :disabled="!selectedIds.length || removing" :loading="removing" @click="remove()">批量删除</el-button>
      <el-button v-if="canExport" type="warning" :icon="Download" :loading="exporting" @click="handleExport">导出</el-button>
      <el-button v-if="canRemove" :icon="Refresh" :loading="refreshing" @click="handleRefreshCache">刷新缓存</el-button>
    </div>

    <el-table v-loading="loading" :data="typeList" border @selection-change="handleSelectionChange">
      <el-table-column type="selection" width="55" />
      <el-table-column prop="dictId" label="字典编号" width="100" />
      <el-table-column prop="dictName" label="字典名称" min-width="140" show-overflow-tooltip />
      <el-table-column label="字典类型" min-width="180" show-overflow-tooltip>
        <template #default="{ row }">
          <router-link v-if="router.hasRoute('DictData')" class="dict-link" :to="{ name: 'DictData', params: { dictId: row.dictId } }">
            {{ row.dictType }}
          </router-link>
          <span v-else>{{ row.dictType }}</span>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="90">
        <template #default="{ row }">
          <el-tag :type="row.status === '0' ? 'success' : 'info'">{{ row.status === '0' ? statusLabels['0'] : statusLabels['1'] }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="remark" label="备注" min-width="140" show-overflow-tooltip />
      <el-table-column label="创建时间" min-width="170">
        <template #default="{ row }">{{ formatDateTime(row.createTime) }}</template>
      </el-table-column>
      <el-table-column label="操作" width="170" fixed="right">
        <template #default="{ row }">
          <el-button v-if="canEdit" text type="primary" :icon="Edit" :disabled="editing" @click="openEdit(row.dictId)">修改</el-button>
          <el-button v-if="canRemove" text type="danger" :icon="Delete" :disabled="removing" @click="remove(row)">删除</el-button>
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

    <el-dialog v-model="dialogVisible" :title="form.dictId === undefined ? '新增字典类型' : '修改字典类型'" width="min(560px, 94vw)" destroy-on-close>
      <el-form ref="formRef" :model="form" :rules="rules" label-width="90px">
        <el-form-item label="字典名称" prop="dictName">
          <el-input v-model.trim="form.dictName" placeholder="请输入字典名称" maxlength="100" />
        </el-form-item>
        <el-form-item label="字典类型" prop="dictType">
          <el-input v-model.trim="form.dictType" placeholder="请输入字典类型" maxlength="100" />
        </el-form-item>
        <el-form-item label="状态">
          <el-radio-group v-model="form.status">
            <el-radio v-for="(label, value) in statusLabels" :key="value" :value="value">{{ label }}</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="form.remark" type="textarea" placeholder="请输入备注" maxlength="500" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="submit">确定</el-button>
      </template>
    </el-dialog>
  </section>
</template>

<style scoped>
.page { background: #fff; padding: 20px; border: 1px solid #dce5e2; border-radius: 6px; }
.filters { margin-bottom: 4px; }
.filters .el-select { width: 130px; }
.toolbar { display: flex; flex-wrap: wrap; gap: 12px; margin: 12px 0; }
.toolbar .el-button { margin: 0; }
.dict-link { color: var(--el-color-primary); }
.pagination { justify-content: flex-end; flex-wrap: wrap; margin-top: 18px; }
</style>
