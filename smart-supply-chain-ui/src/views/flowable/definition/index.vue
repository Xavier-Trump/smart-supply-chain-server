<script setup lang="ts">
// 流程定义列表页
import { computed, defineAsyncComponent, onMounted, reactive, ref, shallowRef } from 'vue'
import { useRouter } from 'vue-router'
import { Delete, Edit, Promotion, Search, Share, Upload, VideoPause, VideoPlay } from '@element-plus/icons-vue'
import {
  ElMessage,
  ElMessageBox,
  type FormInstance,
  type FormRules,
  type UploadFile,
  type UploadUserFile,
} from 'element-plus'
import {
  deleteDefinition,
  importDefinitionFile,
  importDefinitionJson,
  updateDefinitionState,
} from '../../../api/definition'
import { listDefinitions } from '../../../api/form'
import { getDefinitionXml } from '../../../api/workflow'
import { useUserStore } from '../../../stores/user'
import type { ProcessDefinition } from '../../../types/api'
import { formatDateTime } from '../../../utils/format'
import { parseBpmn } from './bpmn'
import type { Draft } from './designer'

const ACTIVE_STATUS = 1 as const
const SUSPENDED_STATUS = 2 as const
const FlowDesigner = defineAsyncComponent(() => import('./FlowDesigner.vue'))
const designerOpen = ref(false)
const designerInitial = shallowRef<Draft>()
const openingDefinitionId = ref('')

const userStore = useUserStore()
const router = useRouter()
const canImport = computed(() => userStore.hasPermission('flowable:definition:import'))
const canDesignerEdit = computed(
  () => canImport.value && userStore.hasPermission('flowable:definition:query'),
)
const canEdit = computed(() => userStore.hasPermission('flowable:definition:edit'))
const canRemove = computed(() => userStore.hasPermission('flowable:definition:remove'))
const canStart = computed(() => router.hasRoute('FlowStart') && userStore.hasPermission('flowable:instance:start'))
const canOperate = computed(
  () => canStart.value || canDesignerEdit.value || canEdit.value || canRemove.value,
)

const loading = ref(false)
const definitions = ref<ProcessDefinition[]>([])
const total = ref(0)
const query = reactive({ pageNum: 1, pageSize: 10, keyword: '' })
const statusUpdatingId = ref('')
const deletingId = ref('')

const importVisible = ref(false)
const importMode = ref<'xml' | 'json'>('xml')
const importing = ref(false)
const xmlFile = ref<File | null>(null)
const xmlFiles = ref<UploadUserFile[]>([])
const jsonFormRef = ref<FormInstance>()
const jsonForm = reactive({ name: '', xml: '' })
const jsonRules: FormRules = {
  name: [{ required: true, whitespace: true, message: '请输入流程名称', trigger: 'blur' }],
  xml: [{ required: true, whitespace: true, message: '请输入 BPMN XML 内容', trigger: 'blur' }],
}

/** 连续查询时只展示最后一次请求的结果 */
let requestId = 0
async function load() {
  const id = ++requestId
  loading.value = true
  try {
    const response = await listDefinitions({ ...query })
    if (id !== requestId) return
    definitions.value = response.rows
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
  Object.assign(query, { pageSize: 10, keyword: '' })
  search()
}

/** 打开空白设计器前清理上次初始数据与会话 */
function openDesigner() {
  if (!canImport.value || openingDefinitionId.value || designerOpen.value) return
  designerInitial.value = undefined
  designerOpen.value = true
}

/** 关闭设计器并丢弃本次编辑会话 */
function closeDesigner() {
  designerOpen.value = false
  designerInitial.value = undefined
}

/** 保存后回到第一页并复用防竞态加载 */
function refreshAfterSave() {
  query.pageNum = 1
  void load().catch(() => {
    // 保存已成功，刷新失败由请求拦截器提示
  })
}

/** 编辑期间锁定入口，避免并发读取覆盖当前画布 */
async function editDefinition(row: ProcessDefinition) {
  if (!canDesignerEdit.value || openingDefinitionId.value || designerOpen.value) return
  openingDefinitionId.value = row.id
  try {
    const { data: xml } = await getDefinitionXml(row.id)
    if (!xml.trim()) {
      ElMessage.error('流程定义 XML 内容为空，无法编辑')
      return
    }
    try {
      const parsed = parseBpmn(xml)
      designerInitial.value = { ...parsed, key: row.processKey, name: row.name || parsed.name }
      designerOpen.value = true
    } catch (error) {
      ElMessage.error(error instanceof Error ? error.message : '无法解析流程定义')
    }
  } catch {
    // 接口错误由请求拦截器提示
  } finally {
    openingDefinitionId.value = ''
  }
}

/** 打开导入弹窗前清理上一次的输入 */
function openImport() {
  if (openingDefinitionId.value) return
  resetImport()
  importVisible.value = true
}

/** 关闭导入弹窗后恢复默认状态 */
function resetImport() {
  importMode.value = 'xml'
  xmlFile.value = null
  xmlFiles.value = []
  Object.assign(jsonForm, { name: '', xml: '' })
  jsonFormRef.value?.clearValidate()
}

function isXmlFile(fileName: string) {
  const lowerName = fileName.toLowerCase()
  return lowerName.endsWith('.bpmn') || lowerName.endsWith('.xml')
}

/** 记录待上传的 BPMN 文件并检查扩展名 */
function handleXmlFileChange(file: UploadFile) {
  if (!file.raw) return
  if (!isXmlFile(file.name)) {
    xmlFile.value = null
    xmlFiles.value = []
    ElMessage.warning('请选择 .bpmn 或 .xml 格式的文件')
    return
  }
  xmlFile.value = file.raw
}

function handleXmlFileRemove() {
  xmlFile.value = null
}

function handleXmlFileExceed() {
  ElMessage.warning('每次只能导入一个文件')
}

/** 根据当前选项卡上传 XML 文件或提交 JSON 请求 */
async function submitImport() {
  if (importing.value) return

  if (importMode.value === 'xml') {
    if (!xmlFile.value) {
      ElMessage.warning('请选择要导入的 BPMN 文件')
      return
    }
    importing.value = true
    try {
      const response = await importDefinitionFile(xmlFile.value)
      ElMessage.success(response.msg || '导入成功')
      importVisible.value = false
      query.pageNum = 1
      await load()
    } finally {
      importing.value = false
    }
    return
  }

  const valid = await jsonFormRef.value?.validate().catch(() => false)
  if (!valid) return

  importing.value = true
  try {
    const response = await importDefinitionJson({
      name: jsonForm.name.trim(),
      xml: jsonForm.xml,
    })
    ElMessage.success(response.msg || '导入成功')
    importVisible.value = false
    query.pageNum = 1
    await load()
  } finally {
    importing.value = false
  }
}

/** 切换流程定义的激活或挂起状态 */
async function toggleStatus(row: ProcessDefinition) {
  if (statusUpdatingId.value) return
  const nextStatus = row.status === ACTIVE_STATUS ? SUSPENDED_STATUS : ACTIVE_STATUS
  statusUpdatingId.value = row.id
  try {
    await updateDefinitionState({ id: row.id, suspensionState: nextStatus })
    ElMessage.success(nextStatus === ACTIVE_STATUS ? '激活成功' : '挂起成功')
    await load()
  } finally {
    statusUpdatingId.value = ''
  }
}

/** 删除前明确说明仅未关联流程实例的定义可删除 */
async function remove(row: ProcessDefinition) {
  if (deletingId.value) return
  const tip = `流程“${row.name}”已部署，部署编号为“${row.deploymentId}”。仅未被流程实例使用的流程定义可以删除，存在关联实例时无法删除。删除后无法恢复，确认继续吗？`
  const confirmed = await ElMessageBox.confirm(tip, '删除流程定义', {
    type: 'warning',
    confirmButtonText: '确认删除',
    cancelButtonText: '取消',
  }).catch(() => false)
  if (!confirmed) return

  deletingId.value = row.deploymentId
  try {
    await deleteDefinition(row.deploymentId)
    ElMessage.success('删除成功')
    if (definitions.value.length === 1 && query.pageNum > 1) query.pageNum--
    await load()
  } finally {
    deletingId.value = ''
  }
}

onMounted(load)
</script>

<template>
  <section class="page">
    <el-form class="filters" :inline="true" :model="query" @submit.prevent="search">
      <el-form-item label="关键字">
        <el-input
          v-model.trim="query.keyword"
          clearable
          placeholder="流程名称或标识"
          @keyup.enter="search"
        />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" :icon="Search" native-type="submit">查询</el-button>
        <el-button @click="resetSearch">重置</el-button>
      </el-form-item>
    </el-form>

    <div v-if="canImport" class="toolbar">
      <el-button
        type="primary"
        :icon="Share"
        :disabled="Boolean(openingDefinitionId)"
        @click="openDesigner"
      >
        流程设计
      </el-button>
      <el-button
        type="primary"
        plain
        :icon="Upload"
        :disabled="Boolean(openingDefinitionId)"
        @click="openImport"
      >
        导入流程
      </el-button>
    </div>

    <FlowDesigner
      v-if="designerOpen && canImport"
      :initial="designerInitial"
      @saved="refreshAfterSave"
      @close="closeDesigner"
    />

    <el-table v-loading="loading" :data="definitions" border>
      <el-table-column prop="name" label="流程名称" min-width="150" show-overflow-tooltip />
      <el-table-column prop="processKey" label="流程标识" min-width="160" show-overflow-tooltip />
      <el-table-column label="版本" width="80" align="center">
        <template #default="{ row }">
          <el-tag type="info">v{{ row.version }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="deploymentId" label="部署编号" min-width="210" show-overflow-tooltip />
      <el-table-column label="状态" width="90" align="center">
        <template #default="{ row }">
          <el-tag :type="row.status === ACTIVE_STATUS ? 'success' : 'warning'">
            {{ row.status === ACTIVE_STATUS ? '激活' : '挂起' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="创建时间" min-width="170">
        <template #default="{ row }">{{ formatDateTime(row.createTime) }}</template>
      </el-table-column>
      <el-table-column v-if="canOperate" label="操作" width="320" fixed="right">
        <template #default="{ row }">
          <el-button
            v-if="canDesignerEdit"
            link
            type="primary"
            :icon="Edit"
            :loading="openingDefinitionId === row.id"
            :disabled="Boolean(openingDefinitionId)"
            @click="editDefinition(row)"
          >
            编辑流程
          </el-button>
          <router-link
            v-if="canStart"
            v-slot="{ navigate }"
            custom
            :to="{ name: 'FlowStart', query: { procDefId: row.id } }"
          >
            <el-button
              link
              type="primary"
              :icon="Promotion"
              :disabled="row.status !== ACTIVE_STATUS"
              @click="navigate"
            >
              发起
            </el-button>
          </router-link>
          <el-button
            v-if="canEdit"
            link
            :type="row.status === ACTIVE_STATUS ? 'warning' : 'success'"
            :icon="row.status === ACTIVE_STATUS ? VideoPause : VideoPlay"
            :loading="statusUpdatingId === row.id"
            @click="toggleStatus(row)"
          >
            {{ row.status === ACTIVE_STATUS ? '挂起' : '激活' }}
          </el-button>
          <el-button
            v-if="canRemove"
            link
            type="danger"
            :icon="Delete"
            :loading="deletingId === row.deploymentId"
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
      layout="total, sizes, prev, pager, next"
      :total="total"
      @change="load"
    />

    <el-dialog
      v-model="importVisible"
      title="导入流程定义"
      width="min(680px, 94vw)"
      destroy-on-close
      :show-close="!importing"
      :close-on-click-modal="!importing"
      :close-on-press-escape="!importing"
      @closed="resetImport"
    >
      <el-tabs v-model="importMode">
        <el-tab-pane label="XML 文件" name="xml">
          <el-upload
            v-model:file-list="xmlFiles"
            class="upload"
            drag
            action="#"
            accept=".bpmn,.xml"
            :auto-upload="false"
            :limit="1"
            :disabled="importing"
            :on-change="handleXmlFileChange"
            :on-remove="handleXmlFileRemove"
            :on-exceed="handleXmlFileExceed"
          >
            <el-icon class="el-icon--upload"><Upload /></el-icon>
            <div class="el-upload__text">将 BPMN 文件拖到此处，或<em>点击选择</em></div>
            <template #tip>
              <div class="el-upload__tip">支持 .bpmn 和 .xml 文件，导入后由服务端解析流程标识和名称</div>
            </template>
          </el-upload>
        </el-tab-pane>
        <el-tab-pane label="JSON 提交" name="json">
          <el-form
            ref="jsonFormRef"
            :model="jsonForm"
            :rules="jsonRules"
            label-position="top"
            :disabled="importing"
          >
            <el-form-item label="流程名称" prop="name">
              <el-input
                v-model.trim="jsonForm.name"
                placeholder="请输入流程名称"
                maxlength="255"
              />
            </el-form-item>
            <el-form-item label="BPMN XML" prop="xml">
              <el-input
                v-model="jsonForm.xml"
                class="xml-input"
                type="textarea"
                :rows="10"
                resize="vertical"
                placeholder="<definitions ...>...</definitions>"
              />
            </el-form-item>
          </el-form>
        </el-tab-pane>
      </el-tabs>
      <template #footer>
        <el-button :disabled="importing" @click="importVisible = false">取消</el-button>
        <el-button type="primary" :loading="importing" @click="submitImport">
          {{ importMode === 'xml' ? '上传并导入' : '提交导入' }}
        </el-button>
      </template>
    </el-dialog>
  </section>
</template>

<style scoped>
.page {
  background: #fff;
  padding: 20px;
  border: 1px solid #dce5e2;
  border-radius: 6px;
}
.filters {
  margin-bottom: 4px;
}
.toolbar {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  margin: 12px 0;
}
.toolbar .el-button {
  margin: 0;
}
.pagination {
  justify-content: flex-end;
  flex-wrap: wrap;
  margin-top: 18px;
}
.upload {
  width: 100%;
}
.xml-input :deep(.el-textarea__inner) {
  font-family: Consolas, Monaco, monospace;
}
</style>
