<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { Document, Download, Folder, Refresh, Search, View } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import {
  downloadGenCode,
  getGenTable,
  listGenTables,
  previewGenCode,
  type GenColumn,
  type GenPreviewFile,
  type GenSpec,
  type GenTable,
} from '../../../api/gen'
import { useUserStore } from '../../../stores/user'
import { downloadFile } from '../../../utils/download'

interface FileTreeNode {
  id: string
  label: string
  path?: string
  file?: GenPreviewFile
  children?: FileTreeNode[]
}

const moduleNamePattern = /^[a-z][a-z0-9]{0,31}$/
const classNamePattern = /^[A-Z][A-Za-z0-9]{0,47}$/
const labelPattern = /^[\p{Script=Han}A-Za-z0-9_ ]{1,64}$/u
const integerGoTypePattern = /^(?:u?int(?:8|16|32|64)?)$/

const userStore = useUserStore()
const canList = computed(() => userStore.hasPermission('tool:gen:list'))
const canPreview = computed(() => userStore.hasPermission('tool:gen:preview'))
const canDownload = computed(() => userStore.hasPermission('tool:gen:code'))

const tableKeyword = ref('')
const tables = ref<GenTable[]>([])
const tablesLoading = ref(false)
const tablesLoaded = ref(false)
const tableError = ref('')
let tableRequestId = 0

const selectedTableName = ref('')
const spec = ref<GenSpec | null>(null)
const specLoading = ref(false)
const specError = ref('')
let specRequestId = 0

const previewFiles = ref<GenPreviewFile[]>([])
const previewLoading = ref(false)
const previewedSignature = ref('')
const selectedPath = ref('')
let previewRequestId = 0

const downloading = ref(false)
let disposed = false

function displayLength(value: string) {
  return Array.from(value).length
}

function normalizeSpec(data: GenSpec): GenSpec {
  return {
    tableName: data.tableName,
    moduleName: data.moduleName ?? '',
    className: data.className ?? '',
    title: data.title ?? '',
    columns: (data.columns ?? []).map((column) => ({
      ...column,
      label: column.label ?? '',
      primaryKey: Boolean(column.primaryKey),
      nullable: Boolean(column.nullable),
      editable: column.primaryKey ? false : Boolean(column.editable),
      inList: Boolean(column.inList),
    })),
  }
}

function buildPayload(source: GenSpec): GenSpec {
  return {
    tableName: source.tableName,
    moduleName: source.moduleName.trim(),
    className: source.className.trim(),
    title: source.title.trim(),
    columns: source.columns.map((column) => ({
      columnName: column.columnName,
      goName: column.goName,
      jsonName: column.jsonName,
      goType: column.goType,
      label: column.label.trim(),
      primaryKey: column.primaryKey,
      nullable: column.nullable,
      editable: column.primaryKey ? false : column.editable,
      inList: column.inList,
    })),
  }
}

function specSignature(value: GenSpec) {
  return JSON.stringify(value)
}

function currentPayload() {
  return spec.value ? buildPayload(spec.value) : null
}

const currentSignature = computed(() => {
  const payload = currentPayload()
  return payload ? specSignature(payload) : ''
})

function invalidatePreview() {
  previewRequestId += 1
  previewLoading.value = false
  previewFiles.value = []
  previewedSignature.value = ''
  selectedPath.value = ''
}

watch([selectedTableName, spec], invalidatePreview, { deep: true })

const moduleNameError = computed(() => {
  const value = spec.value?.moduleName.trim() ?? ''
  if (!value) return '请输入模块名'
  if (/^(con|prn|aux|nul|com[1-9]|lpt[1-9])$/.test(value)) return '请避开系统保留文件名'
  if (!moduleNamePattern.test(value)) return '模块名须以小写字母开头，仅包含小写字母和数字，最长 32 个字符'
  return ''
})

const classNameError = computed(() => {
  const value = spec.value?.className.trim() ?? ''
  if (!value) return '请输入类名'
  if (!classNamePattern.test(value)) return '类名须为英文大驼峰，仅包含英文字母和数字，最长 48 个字符'
  return ''
})

const titleError = computed(() => {
  const value = spec.value?.title.trim() ?? ''
  if (!value) return '请输入业务标题'
  if (displayLength(value) > 64) return '业务标题不能超过 64 个字符'
  if (!labelPattern.test(value)) return '业务标题仅支持中文、英文字母、数字、空格和下划线'
  return ''
})

function labelError(column: GenColumn) {
  const value = column.label.trim()
  if (!value) return '请输入展示名'
  if (displayLength(value) > 64) return '展示名不能超过 64 个字符'
  if (!labelPattern.test(value)) return '展示名仅支持中文、英文字母、数字、空格和下划线'
  return ''
}

const editableCount = computed(() =>
  spec.value?.columns.filter((column) => !column.primaryKey && column.editable).length ?? 0)

const inListCount = computed(() =>
  spec.value?.columns.filter((column) => column.inList).length ?? 0)

const structuralIssues = computed(() => {
  if (!spec.value) return []
  const issues: string[] = []
  const primaryKeys = spec.value.columns.filter((column) => column.primaryKey)
  if (primaryKeys.length !== 1) {
    issues.push('仅支持包含且仅包含一个主键的数据表')
  } else if (
    primaryKeys[0]!.nullable
    || !integerGoTypePattern.test(primaryKeys[0]!.goType.trim().toLowerCase())
  ) {
    issues.push('仅支持整数自增单主键表，当前主键类型不受支持')
  }
  if (!spec.value.columns.some((column) => !column.primaryKey && column.editable)) {
    issues.push('至少保留一列非主键字段可写')
  }
  if (!spec.value.columns.some((column) => column.inList)) {
    issues.push('至少保留一列在列表中展示')
  }
  return issues
})

const validationIssues = computed(() => {
  if (!spec.value) return []
  const issues = [
    moduleNameError.value,
    classNameError.value,
    titleError.value,
  ].filter(Boolean)
  for (const column of spec.value.columns) {
    const error = labelError(column)
    if (error) issues.push(`字段 ${column.columnName}：${error}`)
  }
  issues.push(...structuralIssues.value)
  return issues
})

const fileTree = computed<FileTreeNode[]>(() => {
  const roots: FileTreeNode[] = []
  const nodes = new Map<string, FileTreeNode>()
  for (const file of previewFiles.value) {
    const parts = file.path.replace(/\\/g, '/').split('/').filter(Boolean)
    if (!parts.length) continue
    let siblings = roots
    let prefix = ''
    parts.forEach((part, index) => {
      prefix = prefix ? `${prefix}/${part}` : part
      const isFile = index === parts.length - 1
      const id = `${isFile ? 'file' : 'dir'}:${prefix}`
      let node = nodes.get(id)
      if (!node) {
        node = isFile
          ? { id, label: part, path: file.path, file }
          : { id, label: part, children: [] }
        nodes.set(id, node)
        siblings.push(node)
      }
      if (!isFile) {
        if (!node.children) node.children = []
        siblings = node.children
      }
    })
  }
  return roots
})

const selectedFile = computed(() =>
  previewFiles.value.find((file) => file.path === selectedPath.value) ?? null)

const previewIsFresh = computed(() =>
  previewFiles.value.length > 0 && previewedSignature.value === currentSignature.value)

async function loadTables() {
  if (!canList.value) return
  const requestId = ++tableRequestId
  tablesLoading.value = true
  tableError.value = ''
  try {
    const response = await listGenTables(tableKeyword.value.trim())
    if (disposed || requestId !== tableRequestId) return
    const nextTables = response.data ?? []
    tables.value = nextTables
    tablesLoaded.value = true
    if (selectedTableName.value && !nextTables.some((table) => table.tableName === selectedTableName.value)) {
      clearSelection()
    }
  } catch {
    if (!disposed && requestId === tableRequestId) {
      tablesLoaded.value = true
      tableError.value = '数据表列表加载失败，请稍后重试'
    }
  } finally {
    if (!disposed && requestId === tableRequestId) tablesLoading.value = false
  }
}

function resetTableSearch() {
  tableKeyword.value = ''
  void loadTables()
}

function clearSelection() {
  specRequestId += 1
  selectedTableName.value = ''
  spec.value = null
  specLoading.value = false
  specError.value = ''
  invalidatePreview()
}

async function loadTableSpec(tableName: string) {
  if (!canList.value || !tableName) return
  const requestId = ++specRequestId
  selectedTableName.value = tableName
  spec.value = null
  specLoading.value = true
  specError.value = ''
  invalidatePreview()
  try {
    const response = await getGenTable(tableName)
    if (disposed || requestId !== specRequestId || selectedTableName.value !== tableName) return
    if (!response.data) {
      specError.value = '未获取到数据表配置'
      return
    }
    spec.value = normalizeSpec(response.data)
  } catch {
    if (!disposed && requestId === specRequestId && selectedTableName.value === tableName) {
      specError.value = '数据表配置加载失败，请稍后重试'
    }
  } finally {
    if (!disposed && requestId === specRequestId) specLoading.value = false
  }
}

function selectFile(node: FileTreeNode) {
  if (node.file) selectedPath.value = node.file.path
}

async function handlePreview() {
  if (!canPreview.value || !spec.value || specLoading.value || previewLoading.value) return
  if (validationIssues.value.length) {
    ElMessage.warning(validationIssues.value[0]!)
    return
  }
  const tableName = spec.value.tableName
  const payload = buildPayload(spec.value)
  const signature = specSignature(payload)
  const requestId = ++previewRequestId
  previewLoading.value = true
  previewFiles.value = []
  selectedPath.value = ''
  previewedSignature.value = ''
  try {
    const response = await previewGenCode(payload)
    const latest = spec.value
    if (
      disposed
      || requestId !== previewRequestId
      || selectedTableName.value !== tableName
      || !latest
      || specSignature(buildPayload(latest)) !== signature
    ) return
    const files = (response.data ?? []).map((file) => ({ path: file.path, content: file.content }))
    previewFiles.value = files
    selectedPath.value = files[0]?.path ?? ''
    previewedSignature.value = signature
  } catch {
    if (!disposed && requestId === previewRequestId) {
      previewFiles.value = []
      selectedPath.value = ''
      previewedSignature.value = ''
    }
  } finally {
    if (!disposed && requestId === previewRequestId) previewLoading.value = false
  }
}

async function handleDownload() {
  if (!canDownload.value || !spec.value || specLoading.value || downloading.value) return
  if (validationIssues.value.length) {
    ElMessage.warning(validationIssues.value[0]!)
    return
  }
  const payload = buildPayload(spec.value)
  downloading.value = true
  try {
    const blob = await downloadGenCode(payload)
    if (disposed) return
    downloadFile(blob, `gen-${payload.moduleName}-${payload.className}.zip`)
    ElMessage.success('代码包已开始下载')
  } catch {
    // 请求拦截器已统一提示失败原因
  } finally {
    if (!disposed) downloading.value = false
  }
}

onMounted(() => {
  if (canList.value) void loadTables()
})

onBeforeUnmount(() => {
  disposed = true
  tableRequestId += 1
  specRequestId += 1
  previewRequestId += 1
})
</script>

<template>
  <section class="gen-page">
    <el-result
      v-if="!canList"
      icon="warning"
      title="无代码生成查看权限"
      sub-title="当前账号缺少 tool:gen:list 权限，无法查看数据表和生成配置。"
    />

    <template v-else>
      <div class="workspace">
        <section class="panel table-panel" aria-labelledby="gen-table-title">
          <div class="panel-header">
            <div>
              <h2 id="gen-table-title">选择数据表</h2>
              <p>仅列出支持生成的整数自增单主键表。</p>
            </div>
            <div class="panel-actions">
              <el-button text :icon="Refresh" :disabled="tablesLoading" @click="resetTableSearch">重置</el-button>
            </div>
          </div>

          <div class="table-search">
            <el-input
              v-model="tableKeyword"
              placeholder="输入表名筛选"
              clearable
              @keyup.enter="loadTables"
            />
            <el-button type="primary" :icon="Search" :loading="tablesLoading" @click="loadTables">查询</el-button>
          </div>

          <div v-if="tableError" class="inline-error" role="alert">{{ tableError }}</div>
          <div v-loading="tablesLoading" class="table-list">
            <button
              v-for="table in tables"
              :key="table.tableName"
              class="table-item"
              :class="{ active: selectedTableName === table.tableName }"
              type="button"
              :data-table-name="table.tableName"
              :aria-pressed="selectedTableName === table.tableName"
              @click="loadTableSpec(table.tableName)"
            >
              <span class="table-name">{{ table.tableName }}</span>
              <span class="table-comment">{{ table.tableComment || '暂无表说明' }}</span>
            </button>
            <el-empty
              v-if="!tablesLoading && tablesLoaded && !tables.length"
              :image-size="70"
              description="没有匹配的数据表"
            />
            <div v-else-if="!tablesLoading && !tablesLoaded" class="empty-copy">输入表名后查询，或直接加载全部数据表。</div>
          </div>
        </section>

        <section class="panel config-panel" aria-labelledby="gen-config-title">
          <div class="panel-header">
            <h2 id="gen-config-title">生成配置</h2>
            <el-tag v-if="selectedTableName" effect="plain">{{ selectedTableName }}</el-tag>
          </div>

          <div v-loading="specLoading" class="config-body">
            <div v-if="!selectedTableName" class="panel-empty">
              <el-empty :image-size="72" description="选择数据表以加载字段" />
            </div>

            <el-result
              v-else-if="specError"
              icon="error"
              title="表配置加载失败"
              :sub-title="specError"
            >
              <template #extra>
                <el-button type="primary" @click="loadTableSpec(selectedTableName)">重新加载</el-button>
              </template>
            </el-result>

            <div v-else-if="!spec" class="loading-copy">正在加载表配置…</div>

            <template v-else>
              <el-form class="config-grid" label-position="top">
                <el-form-item label="模块名" prop="moduleName">
                  <el-input v-model="spec.moduleName" placeholder="例如：system" maxlength="32" />
                  <span v-if="moduleNameError" class="field-error">{{ moduleNameError }}</span>
                </el-form-item>
                <el-form-item label="类名" prop="className">
                  <el-input v-model="spec.className" placeholder="例如：UserInfo" maxlength="48" />
                  <span v-if="classNameError" class="field-error">{{ classNameError }}</span>
                </el-form-item>
                <el-form-item label="业务标题" prop="title">
                  <el-input v-model="spec.title" placeholder="例如：用户信息" maxlength="64" />
                  <span v-if="titleError" class="field-error">{{ titleError }}</span>
                </el-form-item>
              </el-form>

              <section class="column-section" aria-labelledby="gen-column-title">
                <div class="section-heading">
                  <div>
                    <h3 id="gen-column-title">字段配置</h3>
                    <p>主键只读。至少保留一个可写字段和一个列表字段。</p>
                  </div>
                  <div class="count-tags">
                    <el-tag type="success" effect="plain">可写 {{ editableCount }}</el-tag>
                    <el-tag type="info" effect="plain">展示 {{ inListCount }}</el-tag>
                  </div>
                </div>

                <div v-if="structuralIssues.length" class="validation-box" role="alert">
                  <strong>当前表或字段配置不满足生成条件</strong>
                  <ul>
                    <li v-for="issue in structuralIssues" :key="issue">{{ issue }}</li>
                  </ul>
                </div>

                <div class="column-table">
                  <div class="column-head" aria-hidden="true">
                    <span>展示名</span>
                    <span>字段信息</span>
                    <span>可写</span>
                    <span>列表</span>
                  </div>

                  <div
                    v-for="column in spec.columns"
                    :key="column.columnName"
                    class="column-row"
                    :data-column-name="column.columnName"
                  >
                    <div class="cell label-cell">
                      <span class="cell-label">展示名</span>
                      <el-input
                        v-model="column.label"
                        placeholder="列展示名"
                        maxlength="64"
                        :aria-label="`${column.columnName} 展示名`"
                      />
                      <span v-if="labelError(column)" class="field-error">{{ labelError(column) }}</span>
                    </div>

                    <div class="cell field-cell">
                      <div class="field-main">
                        <code>{{ column.columnName }}</code>
                        <el-tag v-if="column.primaryKey" type="warning" size="small" effect="plain">主键</el-tag>
                      </div>
                      <div class="field-meta">
                        <code>{{ column.goName }}</code>
                        <span>{{ column.goType }}</span>
                        <span>{{ column.nullable ? '可空' : '非空' }}</span>
                      </div>
                    </div>

                    <div class="cell check-cell">
                      <el-checkbox
                        v-model="column.editable"
                        :disabled="column.primaryKey"
                        :aria-label="`${column.columnName} 可写`"
                        data-field="editable"
                      >
                        可写
                      </el-checkbox>
                    </div>

                    <div class="cell check-cell">
                      <el-checkbox
                        v-model="column.inList"
                        :aria-label="`${column.columnName} 列表展示`"
                        data-field="in-list"
                      >
                        展示
                      </el-checkbox>
                    </div>
                  </div>
                </div>
              </section>

              <div class="action-bar">
                <div class="action-hint" aria-live="polite">
                  <template v-if="previewLoading">正在生成代码预览…</template>
                  <template v-else-if="previewFiles.length">已生成 {{ previewFiles.length }} 个文件</template>
                  <template v-else>生成的文件仅供下载，不会写入服务器。</template>
                </div>
                <div class="action-buttons">
                  <el-button
                    v-if="canPreview"
                    type="primary"
                    :icon="View"
                    :loading="previewLoading"
                    :disabled="specLoading || downloading"
                    @click="handlePreview"
                  >
                    预览代码
                  </el-button>
                  <el-button
                    v-if="canDownload"
                    type="primary"
                    plain
                    :icon="Download"
                    :loading="downloading"
                    :disabled="specLoading || previewLoading || downloading"
                    @click="handleDownload"
                  >
                    打包下载
                  </el-button>
                </div>
                <p v-if="!canPreview && !canDownload" class="permission-hint">
                  当前账号可查看配置，缺少预览和下载权限。
                </p>
              </div>
            </template>
          </div>
        </section>
      </div>

      <section class="panel preview-panel" aria-labelledby="gen-preview-title">
        <div class="panel-header">
          <div>
            <h2 id="gen-preview-title">代码预览</h2>
            <p>修改配置后需要重新预览。</p>
          </div>
          <div class="preview-meta">
            <el-tag v-if="previewIsFresh" type="success" effect="plain" size="small">当前配置</el-tag>
            <span v-if="previewFiles.length">{{ previewFiles.length }} 个文件</span>
          </div>
        </div>

        <div v-loading="previewLoading" class="preview-body" aria-live="polite">
          <div v-if="previewFiles.length" class="preview-workspace">
            <aside class="file-pane" aria-label="生成文件树">
              <el-tree
                :data="fileTree"
                node-key="id"
                :indent="12"
                default-expand-all
                :expand-on-click-node="false"
                highlight-current
                :props="{ label: 'label', children: 'children' }"
                @node-click="selectFile"
              >
                <template #default="{ data }">
                  <span class="tree-item" :class="{ 'is-folder': !data.file }">
                    <el-icon>
                      <Folder v-if="!data.file" />
                      <Document v-else />
                    </el-icon>
                    <span>{{ data.label }}</span>
                  </span>
                </template>
              </el-tree>
            </aside>

            <section class="code-pane">
              <header class="code-header">
                <code>{{ selectedFile?.path || '请选择文件' }}</code>
                <span v-if="selectedFile">{{ selectedFile.content.length }} 字符</span>
              </header>
              <pre v-if="selectedFile" class="code-preview" aria-label="生成代码内容"><code>{{ selectedFile.content }}</code></pre>
              <el-empty v-else :image-size="64" description="请选择文件查看内容" />
            </section>
          </div>

          <el-empty
            v-else-if="!previewLoading"
            :image-size="76"
            description="点击“预览代码”查看生成文件"
          />
          <div v-else class="preview-placeholder">正在生成代码预览…</div>
        </div>
      </section>
    </template>
  </section>
</template>

<style scoped>
.gen-page {
  --el-color-primary: #13786b;
  --el-color-primary-light-3: #3d948c;
  --el-color-primary-light-5: #71b3ad;
  --el-color-primary-light-7: #a5d1cd;
  --el-color-primary-light-8: #bfdcd9;
  --el-color-primary-light-9: #e7f2f1;
  --el-color-primary-dark-2: #0b5f59;
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 14px;
  color: #243b39;
}

.workspace {
  display: grid;
  grid-template-columns: minmax(250px, .72fr) minmax(0, 1.68fr);
  gap: 14px;
  align-items: start;
}

.panel {
  min-width: 0;
  overflow: hidden;
  background: #fff;
  border: 1px solid #dce5e2;
  border-radius: 6px;
}

.panel-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  padding: 16px 18px;
  border-bottom: 1px solid #e5eeeb;
}

.config-panel .panel-header :deep(.el-tag) {
  max-width: 100%;
  white-space: normal;
  overflow-wrap: anywhere;
  height: auto;
  min-height: 24px;
}

.panel-header h2 {
  margin: 0;
  color: #1e3735;
  font-size: 15px;
  line-height: 1.4;
}

.panel-header p {
  margin: 3px 0 0;
  color: #718782;
  font-size: 12px;
  line-height: 1.5;
}

.panel-actions .el-button {
  margin-left: 0;
}

.table-search {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 8px;
  padding: 14px 16px;
}

.table-search .el-button {
  margin-left: 0;
}

.table-list {
  position: relative;
  min-height: 220px;
  max-height: 520px;
  padding: 8px;
  overflow: auto;
  background: #fbfdfc;
  border-top: 1px solid #edf3f1;
}

.table-item {
  display: block;
  width: 100%;
  padding: 10px 12px;
  color: #304b48;
  text-align: left;
  background: #fff;
  border: 1px solid transparent;
  border-radius: 5px;
  cursor: pointer;
}

.table-item + .table-item {
  margin-top: 6px;
}

.table-item:hover {
  border-color: #c8ddda;
  background: #f5faf9;
}

.table-item:focus-visible {
  outline: 2px solid #e47f32;
  outline-offset: 1px;
}

.table-item.active {
  border-color: #8fc3bb;
  background: #eaf5f2;
  box-shadow: inset 3px 0 0 #13786b;
}

.table-name,
.table-comment {
  display: block;
  overflow-wrap: anywhere;
}

.table-name {
  color: #1f403c;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 13px;
  font-weight: 600;
}

.table-comment {
  margin-top: 4px;
  color: #748985;
  font-size: 12px;
  line-height: 1.45;
}

.empty-copy,
.loading-copy,
.preview-placeholder {
  padding: 28px 14px;
  color: #7b8f8c;
  text-align: center;
  font-size: 13px;
}

.inline-error {
  margin: 0 16px 10px;
  padding: 8px 10px;
  color: #a23c3c;
  background: #fff2f2;
  border: 1px solid #f3cccc;
  border-radius: 4px;
  font-size: 12px;
}

.config-body {
  position: relative;
  min-height: 260px;
  padding: 16px 18px 18px;
}

.panel-empty {
  padding: 36px 0;
}

.config-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
}

.config-grid :deep(.el-form-item) {
  margin-bottom: 0;
}

.config-grid :deep(.el-form-item__label) {
  color: #3d5855;
  font-weight: 600;
}

.column-section {
  margin-top: 18px;
}

.section-heading {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 10px;
}

.section-heading h3 {
  margin: 0;
  color: #1e3735;
  font-size: 14px;
}

.section-heading p {
  margin: 3px 0 0;
  color: #718782;
  font-size: 12px;
  line-height: 1.5;
}

.count-tags {
  display: flex;
  gap: 6px;
  flex: 0 0 auto;
}

.validation-box {
  margin-bottom: 10px;
  padding: 9px 12px;
  color: #8a471a;
  background: #fff8f0;
  border: 1px solid #f1d1b4;
  border-radius: 5px;
  font-size: 12px;
  line-height: 1.55;
}

.validation-box strong {
  font-weight: 700;
}

.validation-box ul {
  margin: 4px 0 0;
  padding-left: 18px;
}

.column-table {
  overflow: hidden;
  border: 1px solid #e0ebe8;
  border-radius: 5px;
}

.column-head,
.column-row {
  display: grid;
  grid-template-columns: minmax(145px, 1.1fr) minmax(165px, 1.25fr) 68px 68px;
  gap: 12px;
  align-items: start;
  padding: 10px 12px;
}

.column-head {
  color: #607773;
  background: #f3f8f7;
  font-size: 12px;
  font-weight: 600;
}

.column-row {
  border-top: 1px solid #e8f0ed;
}

.column-row:hover {
  background: #fcfefd;
}

.cell {
  min-width: 0;
}

.cell-label {
  display: none;
}

.field-main,
.field-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  min-width: 0;
}

.field-main code {
  color: #214845;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 12px;
  font-weight: 600;
  overflow-wrap: anywhere;
}

.field-meta {
  margin-top: 5px;
  color: #718782;
  font-size: 11px;
}

.field-meta code {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  overflow-wrap: anywhere;
}

.check-cell {
  padding-top: 2px;
}

.check-cell :deep(.el-checkbox) {
  height: 30px;
  margin-right: 0;
}

.field-error {
  display: block;
  margin-top: 3px;
  color: #c45656;
  font-size: 11px;
  line-height: 1.4;
}

.action-bar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: 10px;
  margin-top: 16px;
  padding-top: 14px;
  border-top: 1px solid #e8f0ed;
}

.action-hint {
  min-width: 0;
  color: #667d79;
  font-size: 12px;
}

.action-buttons {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.action-buttons .el-button {
  margin-left: 0;
}

.permission-hint {
  flex: 1 0 100%;
  margin: 0;
  color: #8a6a42;
  font-size: 12px;
}

.preview-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  color: #718782;
  font-size: 12px;
  white-space: nowrap;
}

.preview-body {
  position: relative;
  min-height: 280px;
}

.preview-workspace {
  display: grid;
  grid-template-columns: minmax(220px, .62fr) minmax(0, 1.75fr);
  min-height: 390px;
}

.file-pane {
  min-width: 0;
  max-height: 540px;
  padding: 10px 8px;
  overflow: auto;
  background: #fbfdfc;
  border-right: 1px solid #e3ecea;
}

.file-pane :deep(.el-tree) {
  background: transparent;
  color: #34514d;
  font-size: 13px;
}

.file-pane :deep(.el-tree-node__content) {
  min-height: 32px;
  height: auto;
  white-space: normal;
  border-radius: 4px;
}

.file-pane :deep(.el-tree-node__content:hover) {
  background: #eef6f4;
}

.file-pane :deep(.el-tree-node.is-current > .el-tree-node__content) {
  background: #e0f0ec;
}

.tree-item {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
  padding: 5px 6px 5px 0;
  overflow-wrap: anywhere;
  white-space: normal;
}

.tree-item .el-icon {
  flex: 0 0 auto;
  color: #13786b;
}

.tree-item.is-folder {
  color: #5d7571;
  font-weight: 600;
}

.code-pane {
  min-width: 0;
  background: #fff;
}

.code-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  min-height: 42px;
  padding: 8px 14px;
  color: #657c78;
  background: #f5f9f8;
  border-bottom: 1px solid #e3ecea;
  font-size: 12px;
}

.code-header code {
  min-width: 0;
  color: #2a4a47;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  overflow-wrap: anywhere;
}

.code-header span {
  flex: 0 0 auto;
}

.code-preview {
  max-height: 540px;
  margin: 0;
  padding: 16px;
  overflow: auto;
  color: #243b39;
  background: #fbfdfc;
  font: 12px/1.65 ui-monospace, SFMono-Regular, Menlo, monospace;
  tab-size: 2;
  white-space: pre;
}

:deep(.el-result) {
  padding: 34px 16px;
}

@media (max-width: 1120px) {
  .workspace {
    grid-template-columns: minmax(0, 1fr);
  }

  .table-list {
    max-height: 260px;
    min-height: 0;
  }
}

@media (max-width: 860px) {
  .panel-header,
  .config-body {
    padding: 14px;
  }

  .table-search {
    grid-template-columns: minmax(0, 1fr);
    padding: 12px 14px;
  }

  .config-grid {
    grid-template-columns: minmax(0, 1fr);
  }

  .section-heading {
    flex-wrap: wrap;
  }

  .column-head {
    display: none;
  }

  .column-row {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px;
    padding: 14px;
  }

  .column-row .label-cell,
  .column-row .field-cell {
    grid-column: 1 / -1;
  }

  .cell-label {
    display: block;
    margin-bottom: 5px;
    color: #6c817e;
    font-size: 11px;
    font-weight: 600;
  }

  .action-bar {
    align-items: stretch;
  }

  .action-buttons {
    display: grid;
    width: 100%;
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .preview-workspace {
    grid-template-columns: minmax(0, 1fr);
  }

  .file-pane {
    max-height: 220px;
    border-right: 0;
    border-bottom: 1px solid #e3ecea;
  }

  .code-preview {
    max-height: 420px;
  }
}

@media (max-width: 440px) {
  .action-buttons {
    grid-template-columns: minmax(0, 1fr);
  }

  .preview-meta {
    flex-wrap: wrap;
    gap: 4px;
  }
  .panel-header {
    flex-wrap: wrap;
  }
}
</style>
