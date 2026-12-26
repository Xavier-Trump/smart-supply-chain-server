<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Back, Delete, Download, Edit, Plus, Search } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import {
  createDictData, deleteDictData, exportDictData, getDictData, getDictStatusLabels,
  listDictData, listDictTypeOptions, updateDictData,
} from '../../../api/dict'
import { useUserStore } from '../../../stores/user'
import type { DictData, DictDataForm, DictType } from '../../../types/dict'
import { downloadFile } from '../../../utils/download'
import { formatDateTime } from '../../../utils/format'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const canCreate = computed(() => userStore.hasPermission('system:dict:add'))
const canEdit = computed(() => userStore.hasPermission('system:dict:edit') && userStore.hasPermission('system:dict:query'))
const canRemove = computed(() => userStore.hasPermission('system:dict:remove'))
const canExport = computed(() => userStore.hasPermission('system:dict:export'))
const typeOptions = ref<DictType[]>([])
const currentType = computed(() => typeOptions.value.find((item) => String(item.dictId) === route.params.dictId))
const statusLabels = ref({ '0': '正常', '1': '停用' })
const loading = ref(true)
const saving = ref(false)
const editing = ref(false)
const removing = ref(false)
const exporting = ref(false)
const dataList = ref<DictData[]>([])
const selectedCodes = ref<number[]>([])
const total = ref(0)
const query = reactive({ pageNum: 1, pageSize: 10, dictLabel: '', status: '' })
const dialogVisible = ref(false)
const formRef = ref<FormInstance>()
const form = reactive<DictDataForm>({
  dictType: '', dictLabel: '', dictValue: '', dictSort: 0, cssClass: '', listClass: 'default',
  isDefault: 'N', status: '0', remark: '',
})

const listClassOptions = [
  { value: 'default', label: '默认' },
  { value: 'primary', label: '主要' },
  { value: 'success', label: '成功' },
  { value: 'info', label: '信息' },
  { value: 'warning', label: '警告' },
  { value: 'danger', label: '危险' },
] as const

const rules: FormRules = {
  dictLabel: [{ required: true, whitespace: true, message: '请输入字典标签', trigger: 'blur' }],
  dictValue: [{ required: true, whitespace: true, message: '请输入字典键值', trigger: 'blur' }],
  dictSort: [{ required: true, type: 'integer', min: 0, message: '请输入非负整数', trigger: 'blur' }],
}

/** 兼容早期字典数据中空白或自定义的回显样式 */
function tagType(listClass?: string | null) {
  const value = listClassOptions.find((item) => item.value === listClass)?.value
  if (!value || value === 'default') return 'primary'
  return value
}

/** 路由使用字典编号，查询和导出接口使用字典类型 */
function changeType(dictId: number) {
  router.replace({ name: 'DictData', params: { dictId } })
}

let requestId = 0
async function load() {
  const id = ++requestId
  if (!currentType.value) {
    loading.value = false
    return
  }
  loading.value = true
  try {
    const response = await listDictData({ ...query, dictType: currentType.value.dictType })
    if (id !== requestId) return
    dataList.value = response.rows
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
  Object.assign(query, { pageSize: 10, dictLabel: '', status: '' })
  search()
}

/** 切换字典时清空上一类型的列表和勾选项 */
watch(() => [route.params.dictId, typeOptions.value], () => {
  dialogVisible.value = false
  selectedCodes.value = []
  dataList.value = []
  total.value = 0
  resetSearch()
})

function handleSelectionChange(rows: DictData[]) {
  selectedCodes.value = rows.map((row) => row.dictCode)
}

/** 新增时锁定当前类型，避免误写入其他字典 */
function openCreate() {
  if (!canCreate.value || !currentType.value) return
  Object.assign(form, {
    dictCode: undefined, dictType: currentType.value.dictType, dictLabel: '', dictValue: '',
    dictSort: 0, cssClass: '', listClass: 'default', isDefault: 'N', status: '0', remark: '',
  })
  formRef.value?.clearValidate()
  dialogVisible.value = true
}

/** 查询字典数据详情后回填表单 */
async function openEdit(dictCode = selectedCodes.value[0]) {
  if (dictCode === undefined || !canEdit.value || editing.value) return
  editing.value = true
  try {
    const { data } = await getDictData(dictCode)
    if (data.dictType !== currentType.value?.dictType) return
    Object.assign(form, {
      dictCode: data.dictCode,
      dictType: data.dictType,
      dictLabel: data.dictLabel,
      dictValue: data.dictValue,
      dictSort: data.dictSort,
      cssClass: data.cssClass ?? '',
      listClass: data.listClass || 'default',
      isDefault: data.isDefault || 'N',
      status: data.status,
      remark: data.remark ?? '',
    })
    formRef.value?.clearValidate()
    dialogVisible.value = true
  } finally {
    editing.value = false
  }
}

/** 维护系统开关时同步刷新本页的状态选项 */
async function reloadData() {
  await load()
  if (currentType.value?.dictType === 'sys_normal_disable') {
    statusLabels.value = await getDictStatusLabels()
  }
}

async function submit() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid || saving.value) return
  saving.value = true
  try {
    if (form.dictCode !== undefined) await updateDictData(form)
    else await createDictData(form)
    ElMessage.success('保存成功')
    dialogVisible.value = false
    await reloadData()
  } finally {
    saving.value = false
  }
}

/** 删除字典数据，单条和批量共用 */
async function remove(row?: DictData) {
  if (!canRemove.value || removing.value) return
  const codes = row ? [row.dictCode] : selectedCodes.value
  if (!codes.length) return
  const tip = row ? `确认删除字典数据“${row.dictLabel}”吗` : `确认删除选中的 ${codes.length} 条字典数据吗`
  removing.value = true
  try {
    const confirmed = await ElMessageBox.confirm(tip, '删除字典数据', { type: 'warning' }).catch(() => false)
    if (!confirmed) return
    await deleteDictData(codes.join(','))
    ElMessage.success('删除成功')
    if (codes.length === dataList.value.length && query.pageNum > 1) query.pageNum--
    await reloadData()
  } finally {
    removing.value = false
  }
}

/** 仅导出当前类型下符合筛选条件的字典数据 */
async function handleExport() {
  if (!canExport.value || !currentType.value || exporting.value) return
  const { dictLabel, status } = query
  exporting.value = true
  try {
    const blob = await exportDictData({ dictType: currentType.value.dictType, dictLabel, status })
    downloadFile(blob, '字典数据.xlsx')
  } finally {
    exporting.value = false
  }
}

onMounted(async () => {
  try {
    typeOptions.value = (await listDictTypeOptions()).data || []
  } finally {
    loading.value = false
  }
})

onMounted(async () => {
  statusLabels.value = await getDictStatusLabels()
})
</script>

<template>
  <section class="page">
    <el-form class="filters" :inline="true" :model="query" @submit.prevent="search">
      <el-form-item label="字典名称">
        <el-select :model-value="currentType?.dictId" filterable placeholder="请选择字典" @change="changeType">
          <el-option v-for="item in typeOptions" :key="item.dictId" :label="item.dictName" :value="item.dictId" />
        </el-select>
      </el-form-item>
      <el-form-item label="字典标签">
        <el-input v-model.trim="query.dictLabel" clearable placeholder="字典标签" />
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
      <el-button v-if="canCreate" type="primary" :icon="Plus" :disabled="!currentType" @click="openCreate">新增字典数据</el-button>
      <el-button v-if="canEdit" type="success" :icon="Edit" :disabled="selectedCodes.length !== 1 || editing" :loading="editing" @click="openEdit()">修改</el-button>
      <el-button v-if="canRemove" type="danger" :icon="Delete" :disabled="!selectedCodes.length || removing" :loading="removing" @click="remove()">批量删除</el-button>
      <el-button v-if="canExport" type="warning" :icon="Download" :disabled="!currentType" :loading="exporting" @click="handleExport">导出</el-button>
      <el-button v-if="router.hasRoute('SystemDict')" :icon="Back" @click="router.push({ name: 'SystemDict' })">返回字典管理</el-button>
    </div>

    <el-table v-loading="loading" :data="dataList" :empty-text="currentType ? '暂无数据' : '请选择有效的字典类型'" border @selection-change="handleSelectionChange">
      <el-table-column type="selection" width="55" />
      <el-table-column prop="dictCode" label="字典编码" width="100" />
      <el-table-column label="字典标签" min-width="130" show-overflow-tooltip>
        <template #default="{ row }">
          <span v-if="(!row.listClass || row.listClass === 'default') && !row.cssClass">{{ row.dictLabel }}</span>
          <el-tag v-else :type="tagType(row.listClass)" :class="row.cssClass">{{ row.dictLabel }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="dictValue" label="字典键值" min-width="120" show-overflow-tooltip />
      <el-table-column prop="dictSort" label="字典排序" width="100" />
      <el-table-column label="状态" width="90">
        <template #default="{ row }">
          <el-tag :type="row.status === '0' ? 'success' : 'info'">{{ row.status === '0' ? statusLabels['0'] : statusLabels['1'] }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="remark" label="备注" min-width="130" show-overflow-tooltip />
      <el-table-column label="创建时间" min-width="170">
        <template #default="{ row }">{{ formatDateTime(row.createTime) }}</template>
      </el-table-column>
      <el-table-column label="操作" width="170" fixed="right">
        <template #default="{ row }">
          <el-button v-if="canEdit" text type="primary" :icon="Edit" :disabled="editing" @click="openEdit(row.dictCode)">修改</el-button>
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

    <el-dialog v-model="dialogVisible" :title="form.dictCode === undefined ? '新增字典数据' : '修改字典数据'" width="min(620px, 94vw)" destroy-on-close>
      <el-form ref="formRef" :model="form" :rules="rules" label-width="90px">
        <el-form-item label="字典类型">
          <el-input v-model="form.dictType" disabled />
        </el-form-item>
        <el-form-item label="字典标签" prop="dictLabel">
          <el-input v-model.trim="form.dictLabel" placeholder="请输入字典标签" maxlength="100" />
        </el-form-item>
        <el-form-item label="字典键值" prop="dictValue">
          <el-input v-model.trim="form.dictValue" placeholder="请输入字典键值" maxlength="100" />
        </el-form-item>
        <el-form-item label="样式属性">
          <el-input v-model.trim="form.cssClass" placeholder="请输入样式类名" maxlength="100" />
        </el-form-item>
        <el-row :gutter="16">
          <el-col :sm="12">
            <el-form-item label="显示排序" prop="dictSort">
              <el-input-number v-model="form.dictSort" :min="0" :precision="0" controls-position="right" />
            </el-form-item>
          </el-col>
          <el-col :sm="12">
            <el-form-item label="回显样式">
              <el-select v-model="form.listClass">
                <el-option v-for="item in listClassOptions" :key="item.value" :label="item.label" :value="item.value" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="16">
          <el-col :sm="12">
            <el-form-item label="状态">
              <el-radio-group v-model="form.status">
                <el-radio v-for="(label, value) in statusLabels" :key="value" :value="value">{{ label }}</el-radio>
              </el-radio-group>
            </el-form-item>
          </el-col>
          <el-col :sm="12">
            <el-form-item label="是否默认">
              <el-radio-group v-model="form.isDefault"><el-radio value="Y">是</el-radio><el-radio value="N">否</el-radio></el-radio-group>
            </el-form-item>
          </el-col>
        </el-row>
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
.filters .el-select { width: 180px; }
.toolbar { display: flex; flex-wrap: wrap; gap: 12px; margin: 12px 0; }
.toolbar .el-button { margin: 0; }
.pagination { justify-content: flex-end; flex-wrap: wrap; margin-top: 18px; }
</style>
