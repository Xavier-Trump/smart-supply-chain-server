<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { Delete, Download, Edit, Plus, Search } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { createPost, deletePost, exportPosts, getPost, listPosts, updatePost } from '../../../api/system'
import { useUserStore } from '../../../stores/user'
import type { SystemPost } from '../../../types/api'
import { downloadFile } from '../../../utils/download'
import { formatDateTime } from '../../../utils/format'

/** 岗位表单结构 */
interface PostForm {
  postId?: number
  postCode: string
  postName: string
  postSort: number
  status: string
  remark: string
}

const userStore = useUserStore()
const loading = ref(false)
const saving = ref(false)
const postList = ref<SystemPost[]>([])
// 表格选中的岗位编号
const selectedIds = ref<number[]>([])
const dialogVisible = ref(false)
const dialogTitle = ref('')
const formRef = ref<FormInstance>()
const total = ref(0)
const query = reactive({ pageNum: 1, pageSize: 10, postCode: '', postName: '', status: '' })
const form = reactive<PostForm>({
  postId: undefined,
  postCode: '',
  postName: '',
  postSort: 0,
  status: '0',
  remark: '',
})

const rules: FormRules = {
  postCode: [{ required: true, message: '请输入岗位编码', trigger: 'blur' }],
  postName: [{ required: true, message: '请输入岗位名称', trigger: 'blur' }],
}

/** 重置表单 */
function resetForm() {
  Object.assign(form, { postId: undefined, postCode: '', postName: '', postSort: 0, status: '0', remark: '' })
  formRef.value?.clearValidate()
}

/** 查询岗位分页列表 */
async function load() {
  loading.value = true
  try {
    const response = await listPosts(query)
    postList.value = response.rows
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
  Object.assign(query, { pageNum: 1, pageSize: 10, postCode: '', postName: '', status: '' })
  load()
}

/** 记录表格选中的岗位 */
function handleSelectionChange(rows: SystemPost[]) {
  selectedIds.value = rows.map((row) => row.postId)
}

/** 新增岗位 */
function openCreate() {
  resetForm()
  dialogTitle.value = '新增岗位'
  dialogVisible.value = true
}

/** 修改岗位，先拉取详情回填表单 */
async function openEdit(row: SystemPost) {
  resetForm()
  const detail = (await getPost(row.postId)).data
  Object.assign(form, {
    postId: detail.postId,
    postCode: detail.postCode,
    postName: detail.postName,
    postSort: detail.postSort,
    status: detail.status,
    remark: detail.remark ?? '',
  })
  dialogTitle.value = '修改岗位'
  dialogVisible.value = true
}

/** 提交新增或修改 */
async function submit() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid || saving.value) return
  saving.value = true
  try {
    if (form.postId) await updatePost(form)
    else await createPost(form)
    ElMessage.success('保存成功')
    dialogVisible.value = false
    await load()
  } finally {
    saving.value = false
  }
}

/** 删除岗位，单条和批量共用 */
async function remove(row?: SystemPost) {
  const ids = row ? [row.postId] : selectedIds.value
  if (!ids.length) return
  const tip = row ? `确认删除岗位“${row.postName}”吗` : `确认删除选中的 ${ids.length} 个岗位吗`
  const confirmed = await ElMessageBox.confirm(tip, '删除岗位', { type: 'warning' }).catch(() => false)
  if (!confirmed) return
  await deletePost(ids.join(','))
  ElMessage.success('删除成功')
  if (ids.length === postList.value.length && query.pageNum > 1) query.pageNum--
  else await load()
}

/** 导出岗位数据 */
async function handleExport() {
  const blob = await exportPosts({ postCode: query.postCode, postName: query.postName, status: query.status })
  downloadFile(blob, '岗位数据.xlsx')
}

onMounted(load)
</script>

<template>
  <section class="page">
    <el-form class="filters" :inline="true" :model="query">
      <el-form-item label="岗位编码">
        <el-input v-model="query.postCode" clearable placeholder="岗位编码" @keyup.enter="search" />
      </el-form-item>
      <el-form-item label="岗位名称">
        <el-input v-model="query.postName" clearable placeholder="岗位名称" @keyup.enter="search" />
      </el-form-item>
      <el-form-item label="状态">
        <el-select v-model="query.status" clearable placeholder="全部">
          <el-option label="正常" value="0" />
          <el-option label="停用" value="1" />
        </el-select>
      </el-form-item>
      <el-form-item>
        <el-button type="primary" :icon="Search" @click="search">查询</el-button>
        <el-button @click="resetSearch">重置</el-button>
      </el-form-item>
    </el-form>

    <div class="toolbar">
      <el-button v-if="userStore.hasPermission('system:post:add')" type="primary" :icon="Plus" @click="openCreate">新增岗位</el-button>
      <el-button v-if="userStore.hasPermission('system:post:remove')" type="danger" :icon="Delete" :disabled="!selectedIds.length" @click="remove()">批量删除</el-button>
      <el-button v-if="userStore.hasPermission('system:post:export')" type="warning" :icon="Download" @click="handleExport">导出</el-button>
    </div>

    <el-table v-loading="loading" :data="postList" border @selection-change="handleSelectionChange">
      <el-table-column type="selection" width="55" />
      <el-table-column prop="postId" label="岗位编号" width="100" />
      <el-table-column prop="postCode" label="岗位编码" min-width="140" />
      <el-table-column prop="postName" label="岗位名称" min-width="160" />
      <el-table-column prop="postSort" label="岗位排序" width="100" />
      <el-table-column label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="row.status === '0' ? 'success' : 'info'">{{ row.status === '0' ? '正常' : '停用' }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="创建时间" min-width="170">
        <template #default="{ row }">{{ formatDateTime(row.createTime) }}</template>
      </el-table-column>
      <el-table-column label="操作" width="170" fixed="right">
        <template #default="{ row }">
          <el-button v-if="userStore.hasPermission('system:post:edit') && userStore.hasPermission('system:post:query')" text type="primary" :icon="Edit" @click="openEdit(row)">修改</el-button>
          <el-button v-if="userStore.hasPermission('system:post:remove')" text type="danger" :icon="Delete" @click="remove(row)">删除</el-button>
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

    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="min(560px, 95vw)" destroy-on-close>
      <el-form ref="formRef" :model="form" :rules="rules" label-width="90px">
        <el-row :gutter="16">
          <el-col :span="12"><el-form-item label="岗位编码" prop="postCode"><el-input v-model="form.postCode" placeholder="请输入岗位编码" maxlength="64" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="岗位名称" prop="postName"><el-input v-model="form.postName" placeholder="请输入岗位名称" maxlength="50" /></el-form-item></el-col>
        </el-row>
        <el-row :gutter="16">
          <el-col :span="12"><el-form-item label="岗位排序" prop="postSort"><el-input-number v-model="form.postSort" :min="0" /></el-form-item></el-col>
          <el-col :span="12">
            <el-form-item label="状态">
              <el-radio-group v-model="form.status"><el-radio value="0">正常</el-radio><el-radio value="1">停用</el-radio></el-radio-group>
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
.filters .el-select { width: 140px; }
.toolbar { margin: 12px 0; }
.pagination { justify-content: flex-end; margin-top: 18px; }
</style>
