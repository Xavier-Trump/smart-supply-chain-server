<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { Delete, Download, Edit, Plus, Search, SetUp } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox, type FormInstance } from 'element-plus'
import { changeRoleStatus, createRole, deleteRole, exportRoles, getMenuTreeOptions, getRole, getRoleDepartments, getRoleMenus, listRoles, updateDataScope, updateRole } from '../../../api/system'
import { useUserStore } from '../../../stores/user'
import type { SystemRole, TreeOption } from '../../../types/api'
import { downloadFile } from '../../../utils/download'

const userStore = useUserStore()
const roles = ref<SystemRole[]>([])
const total = ref(0)
const loading = ref(false)
const exporting = ref(false)
const dialogVisible = ref(false)
const scopeVisible = ref(false)
const dialogTitle = ref('')
const formRef = ref<FormInstance>()
const menuTree = ref<TreeOption[]>([])
const deptTree = ref<TreeOption[]>([])
const menuRef = ref<InstanceType<typeof import('element-plus')['ElTree']>>()
const deptRef = ref<InstanceType<typeof import('element-plus')['ElTree']>>()
const query = reactive({ pageNum: 1, pageSize: 10, roleName: '', roleKey: '', status: '' })
const form = reactive<Record<string, string | number | boolean | number[] | undefined>>({})

function resetForm() {
  Object.assign(form, { roleId: undefined, roleName: '', roleKey: '', roleSort: 0, status: '0', menuCheckStrictly: true, deptCheckStrictly: true, remark: '', menuIds: [], dataScope: '1', deptIds: [] })
  formRef.value?.clearValidate()
}

async function load() {
  loading.value = true
  try {
    const response = await listRoles(query)
    roles.value = response.rows
    total.value = response.total
  } finally {
    loading.value = false
  }
}

function search() { query.pageNum = 1; load() }
function resetSearch() { Object.assign(query, { pageNum: 1, pageSize: 10, roleName: '', roleKey: '', status: '' }); load() }

async function openCreate() {
  resetForm()
  const response = await getMenuTreeOptions()
  menuTree.value = response.data
  dialogTitle.value = '新增角色'
  dialogVisible.value = true
}

async function openEdit(row: SystemRole) {
  const [roleResponse, menuResponse] = await Promise.all([getRole(row.roleId), getRoleMenus(row.roleId)])
  resetForm()
  Object.assign(form, roleResponse.data, { menuIds: menuResponse.data.checkedKeys })
  menuTree.value = menuResponse.data.menus
  dialogTitle.value = '编辑角色'
  dialogVisible.value = true
}

function checkedMenuIDs() {
  const checked = menuRef.value?.getCheckedKeys(false) || []
  const halfChecked = menuRef.value?.getHalfCheckedKeys() || []
  return [...new Set([...checked, ...halfChecked])] as number[]
}

async function submit() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return
  const payload = { ...form, menuIds: checkedMenuIDs() }
  if (form.roleId) await updateRole(payload)
  else await createRole(payload)
  ElMessage.success('保存成功')
  dialogVisible.value = false
  load()
}

async function remove(row: SystemRole) {
  await ElMessageBox.confirm(`确认删除角色“${row.roleName}”吗`, '删除角色', { type: 'warning' })
  await deleteRole(row.roleId)
  ElMessage.success('删除成功')
  load()
}

async function changeStatus(row: SystemRole) {
  try { await changeRoleStatus(row.roleId, row.status); ElMessage.success('状态已更新') } catch { row.status = row.status === '0' ? '1' : '0' }
}

async function handleExport() {
  if (exporting.value) return
  exporting.value = true
  try {
    const blob = await exportRoles({ roleName: query.roleName, roleKey: query.roleKey, status: query.status })
    downloadFile(blob, '角色数据.xlsx')
  } finally {
    exporting.value = false
  }
}

async function openScope(row: SystemRole) {
  const [roleResponse, deptResponse] = await Promise.all([getRole(row.roleId), getRoleDepartments(row.roleId)])
  resetForm()
  Object.assign(form, roleResponse.data, { deptIds: deptResponse.data.checkedKeys })
  deptTree.value = deptResponse.data.depts
  scopeVisible.value = true
}

async function submitScope() {
  const checked = deptRef.value?.getCheckedKeys(false) || []
  const halfChecked = deptRef.value?.getHalfCheckedKeys() || []
  await updateDataScope({ roleId: form.roleId, dataScope: form.dataScope, deptIds: [...new Set([...checked, ...halfChecked])] })
  ElMessage.success('数据权限已更新')
  scopeVisible.value = false
  load()
}

onMounted(load)
</script>

<template>
  <section class="page">
    <el-form class="filters" :inline="true" :model="query"><el-form-item label="角色名称"><el-input v-model="query.roleName" clearable @keyup.enter="search" /></el-form-item><el-form-item label="权限字符"><el-input v-model="query.roleKey" clearable @keyup.enter="search" /></el-form-item><el-form-item label="状态"><el-select v-model="query.status" clearable><el-option label="正常" value="0" /><el-option label="停用" value="1" /></el-select></el-form-item><el-form-item><el-button type="primary" :icon="Search" @click="search">查询</el-button><el-button @click="resetSearch">重置</el-button></el-form-item></el-form>
    <div class="toolbar">
      <el-button v-if="userStore.hasPermission('system:role:add')" type="primary" :icon="Plus" @click="openCreate">新增角色</el-button>
      <el-button v-if="userStore.hasPermission('system:role:export')" type="warning" :icon="Download" :loading="exporting" @click="handleExport">导出</el-button>
    </div>
    <el-table v-loading="loading" :data="roles" border><el-table-column prop="roleId" label="编号" width="86" /><el-table-column prop="roleName" label="角色名称" min-width="140" /><el-table-column prop="roleKey" label="权限字符" min-width="150" /><el-table-column prop="roleSort" label="排序" width="80" /><el-table-column label="数据权限" min-width="140"><template #default="{ row }">{{ ['','全部数据权限','自定数据权限','本部门数据权限','本部门及以下数据权限','仅本人数据权限'][Number(row.dataScope)] }}</template></el-table-column><el-table-column label="状态" width="100"><template #default="{ row }"><el-switch v-model="row.status" active-value="0" inactive-value="1" :disabled="!userStore.hasPermission('system:role:edit')" @change="changeStatus(row)" /></template></el-table-column><el-table-column label="操作" width="195" fixed="right"><template #default="{ row }"><el-button v-if="userStore.hasPermission('system:role:edit')" text type="primary" :icon="Edit" @click="openEdit(row)">编辑</el-button><el-button v-if="userStore.hasPermission('system:role:edit')" text type="primary" :icon="SetUp" @click="openScope(row)">数据权限</el-button><el-button v-if="row.roleId !== 1 && userStore.hasPermission('system:role:remove')" text type="danger" :icon="Delete" @click="remove(row)">删除</el-button></template></el-table-column></el-table>
    <el-pagination v-model:current-page="query.pageNum" v-model:page-size="query.pageSize" class="pagination" background layout="total, sizes, prev, pager, next" :total="total" @change="load" />
    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="680px" destroy-on-close><el-form ref="formRef" :model="form" label-width="88px" :rules="{ roleName: [{ required: true, message: '请输入角色名称', trigger: 'blur' }], roleKey: [{ required: true, message: '请输入权限字符', trigger: 'blur' }] }"><el-row :gutter="16"><el-col :span="12"><el-form-item label="角色名称" prop="roleName"><el-input v-model="form.roleName" /></el-form-item></el-col><el-col :span="12"><el-form-item label="权限字符" prop="roleKey"><el-input v-model="form.roleKey" /></el-form-item></el-col></el-row><el-row :gutter="16"><el-col :span="12"><el-form-item label="显示排序"><el-input-number v-model="form.roleSort" :min="0" /></el-form-item></el-col><el-col :span="12"><el-form-item label="状态"><el-radio-group v-model="form.status"><el-radio value="0">正常</el-radio><el-radio value="1">停用</el-radio></el-radio-group></el-form-item></el-col></el-row><el-form-item label="菜单权限"><el-tree ref="menuRef" :data="menuTree" node-key="id" show-checkbox check-on-click-node :props="{ label: 'label', children: 'children' }" :default-checked-keys="(form.menuIds as number[])" /></el-form-item><el-form-item label="备注"><el-input v-model="form.remark" type="textarea" /></el-form-item></el-form><template #footer><el-button @click="dialogVisible = false">取消</el-button><el-button type="primary" @click="submit">确定</el-button></template></el-dialog>
    <el-dialog v-model="scopeVisible" title="分配数据权限" width="620px" destroy-on-close><el-form :model="form" label-width="88px"><el-form-item label="角色名称">{{ form.roleName }}</el-form-item><el-form-item label="数据范围"><el-select v-model="form.dataScope"><el-option label="全部数据权限" value="1" /><el-option label="自定数据权限" value="2" /><el-option label="本部门数据权限" value="3" /><el-option label="本部门及以下数据权限" value="4" /><el-option label="仅本人数据权限" value="5" /></el-select></el-form-item><el-form-item v-if="form.dataScope === '2'" label="部门范围"><el-tree ref="deptRef" :data="deptTree" node-key="id" show-checkbox :default-checked-keys="(form.deptIds as number[])" :props="{ label: 'label', children: 'children' }" /></el-form-item></el-form><template #footer><el-button @click="scopeVisible = false">取消</el-button><el-button type="primary" @click="submitScope">确定</el-button></template></el-dialog>
  </section>
</template>

<style scoped>
.page { background: #fff; padding: 20px; border: 1px solid #dce5e2; border-radius: 6px; }
.filters { margin-bottom: 4px; }
.filters .el-select { width: 130px; }
.toolbar { display: flex; align-items: center; flex-wrap: wrap; row-gap: 8px; margin: 12px 0; }
.pagination { justify-content: flex-end; margin-top: 18px; }
</style>
