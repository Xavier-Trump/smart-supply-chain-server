<script setup lang="ts">
import { nextTick, onMounted, reactive, ref } from 'vue'
import { Delete, Edit, FolderAdd, Plus, Search, Sort } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { createDept, deleteDept, getDept, listDeptExcludeChild, listDepts, updateDept } from '../../../api/system'
import { useUserStore } from '../../../stores/user'
import type { SystemDept, TreeOption } from '../../../types/api'
import { formatDateTime } from '../../../utils/format'

/** 部门表单结构 */
interface DeptForm {
  deptId?: number
  parentId?: number
  deptName: string
  orderNum: number
  leader: string
  phone: string
  email: string
  status: string
}

const userStore = useUserStore()
const loading = ref(false)
const saving = ref(false)
const deptList = ref<SystemDept[]>([])
const deptOptions = ref<TreeOption[]>([])
const dialogVisible = ref(false)
const dialogTitle = ref('')
const formRef = ref<FormInstance>()
// 是否全部展开
const expandAll = ref(true)
// 通过销毁重建表格让 default-expand-all 重新生效
const refreshTable = ref(true)
const query = reactive({ deptName: '', status: '' })
const form = reactive<DeptForm>({
  deptId: undefined,
  parentId: undefined,
  deptName: '',
  orderNum: 0,
  leader: '',
  phone: '',
  email: '',
  status: '0',
})

const rules: FormRules = {
  parentId: [{ required: true, message: '请选择上级部门', trigger: 'change' }],
  deptName: [{ required: true, message: '请输入部门名称', trigger: 'blur' }],
  orderNum: [{ required: true, message: '请输入显示排序', trigger: 'blur' }],
  email: [{ type: 'email', message: '请输入正确的邮箱地址', trigger: ['blur', 'change'] }],
  phone: [{ pattern: /^1[3|4|5|6|7|8|9][0-9]\d{8}$/, message: '请输入正确的手机号码', trigger: 'blur' }],
}

/** 重置表单 */
function resetForm() {
  Object.assign(form, { deptId: undefined, parentId: undefined, deptName: '', orderNum: 0, leader: '', phone: '', email: '', status: '0' })
  formRef.value?.clearValidate()
}

/** 新增时接口返回部门树，编辑时排除自己和子孙后返回平铺列表 */
function buildTree(list: SystemDept[]): TreeOption[] {
  const nodes = new Map<number, TreeOption & { disabled: boolean }>()
  list.forEach((dept) => nodes.set(dept.deptId, {
    id: dept.deptId,
    label: dept.deptName,
    disabled: dept.status === '1',
    children: dept.children?.length ? buildTree(dept.children) : [],
  }))
  const roots: TreeOption[] = []
  list.forEach((dept) => {
    const node = nodes.get(dept.deptId)
    if (!node) return
    const parent = nodes.get(dept.parentId)
    if (parent?.children) {
      parent.children.push(node)
    } else {
      roots.push(node)
    }
  })
  return roots
}

/** 查询部门树 */
async function load() {
  loading.value = true
  try {
    deptList.value = (await listDepts(query)).data || []
  } finally {
    loading.value = false
  }
}

function search() {
  load()
}

function resetSearch() {
  Object.assign(query, { deptName: '', status: '' })
  load()
}

/** 新增部门，传入行时作为父部门 */
async function openCreate(row?: SystemDept) {
  resetForm()
  if (row) {
    form.parentId = row.deptId
  }
  dialogTitle.value = row ? `新增“${row.deptName}”的子部门` : '新增部门'
  deptOptions.value = buildTree((await listDepts()).data || [])
  // 首次建部门时允许显式选择顶级，新增子部门时必须指定上级
  if (!row) {
    if (!deptOptions.value.length) form.parentId = 0
    deptOptions.value.unshift({ id: 0, label: '顶级部门' })
  }
  dialogVisible.value = true
}

/** 修改部门，下拉树排除自己及子孙 */
async function openEdit(row: SystemDept) {
  resetForm()
  const detail = (await getDept(row.deptId)).data
  Object.assign(form, {
    deptId: detail.deptId,
    parentId: detail.parentId,
    deptName: detail.deptName,
    orderNum: detail.orderNum,
    leader: detail.leader,
    phone: detail.phone,
    email: detail.email,
    status: detail.status,
  })
  dialogTitle.value = '修改部门'
  if (detail.parentId !== 0) {
    deptOptions.value = buildTree((await listDeptExcludeChild(row.deptId)).data || [])
  }
  dialogVisible.value = true
}

/** 切换展开或折叠 */
function toggleExpandAll() {
  refreshTable.value = false
  expandAll.value = !expandAll.value
  nextTick(() => {
    refreshTable.value = true
  })
}

/** 提交新增或修改 */
async function submit() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid || saving.value) return
  saving.value = true
  try {
    if (form.deptId) await updateDept(form)
    else await createDept(form)
    ElMessage.success('保存成功')
    dialogVisible.value = false
    await load()
  } finally {
    saving.value = false
  }
}

/** 删除部门 */
async function remove(row: SystemDept) {
  const confirmed = await ElMessageBox.confirm(`确认删除部门“${row.deptName}”吗`, '删除部门', { type: 'warning' }).catch(() => false)
  if (!confirmed) return
  await deleteDept(row.deptId)
  ElMessage.success('删除成功')
  load()
}

onMounted(load)
</script>

<template>
  <section class="page">
    <el-form class="filters" :inline="true" :model="query">
      <el-form-item label="部门名称">
        <el-input v-model="query.deptName" clearable placeholder="部门名称" @keyup.enter="search" />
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
      <el-button v-if="userStore.hasPermission('system:dept:add')" type="primary" :icon="Plus" @click="openCreate()">新增部门</el-button>
      <el-button type="info" plain :icon="Sort" @click="toggleExpandAll">展开/折叠</el-button>
    </div>

    <el-table v-if="refreshTable" v-loading="loading" :data="deptList" row-key="deptId" :default-expand-all="expandAll" :tree-props="{ children: 'children' }" border>
      <el-table-column prop="deptName" label="部门名称" min-width="220" />
      <el-table-column prop="orderNum" label="排序" width="90" />
      <el-table-column label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="row.status === '0' ? 'success' : 'info'">{{ row.status === '0' ? '正常' : '停用' }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="创建时间" min-width="170">
        <template #default="{ row }">{{ formatDateTime(row.createTime) }}</template>
      </el-table-column>
      <el-table-column label="操作" width="240" fixed="right">
        <template #default="{ row }">
          <el-button v-if="userStore.hasPermission('system:dept:edit') && userStore.hasPermission('system:dept:query')" text type="primary" :icon="Edit" @click="openEdit(row)">修改</el-button>
          <el-button v-if="userStore.hasPermission('system:dept:add')" :disabled="row.status === '1'" text type="primary" :icon="FolderAdd" @click="openCreate(row)">新增子部门</el-button>
          <el-button v-if="row.parentId !== 0 && userStore.hasPermission('system:dept:remove')" text type="danger" :icon="Delete" @click="remove(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="min(620px, 95vw)" destroy-on-close>
      <el-form ref="formRef" :model="form" :rules="rules" label-width="90px">
        <el-form-item v-if="!form.deptId || form.parentId !== 0" label="上级部门" prop="parentId">
          <el-tree-select v-model="form.parentId" :data="deptOptions" node-key="id" :props="{ label: 'label', children: 'children' }" check-strictly placeholder="请选择上级部门" />
        </el-form-item>
        <el-row :gutter="16">
          <el-col :span="12"><el-form-item label="部门名称" prop="deptName"><el-input v-model="form.deptName" placeholder="请输入部门名称" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="显示排序" prop="orderNum"><el-input-number v-model="form.orderNum" :min="0" /></el-form-item></el-col>
        </el-row>
        <el-row :gutter="16">
          <el-col :span="12"><el-form-item label="负责人"><el-input v-model="form.leader" placeholder="请输入负责人" maxlength="20" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="联系电话" prop="phone"><el-input v-model="form.phone" placeholder="请输入联系电话" maxlength="11" /></el-form-item></el-col>
        </el-row>
        <el-row :gutter="16">
          <el-col :span="12"><el-form-item label="邮箱" prop="email"><el-input v-model="form.email" placeholder="请输入邮箱" maxlength="50" /></el-form-item></el-col>
          <el-col :span="12">
            <el-form-item label="部门状态">
              <el-radio-group v-model="form.status"><el-radio value="0">正常</el-radio><el-radio value="1">停用</el-radio></el-radio-group>
            </el-form-item>
          </el-col>
        </el-row>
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
</style>
