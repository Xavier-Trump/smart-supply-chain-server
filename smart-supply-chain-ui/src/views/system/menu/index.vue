<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { Delete, Edit, FolderAdd, Plus, Search } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox, type FormInstance } from 'element-plus'
import { createMenu, deleteMenu, getMenu, listMenus, updateMenu } from '../../../api/system'
import { useUserStore } from '../../../stores/user'
import type { MenuItem } from '../../../types/api'

const userStore = useUserStore()
const menus = ref<MenuItem[]>([])
const loading = ref(false)
const dialogVisible = ref(false)
const dialogTitle = ref('')
const formRef = ref<FormInstance>()
const query = reactive({ menuName: '', status: '' })
const form = reactive<Record<string, string | number | undefined>>({})

function resetForm() {
  Object.assign(form, { menuId: undefined, parentId: 0, menuName: '', menuType: 'M', orderNum: 0, path: '', component: '', query: '', routeName: '', isFrame: '1', isCache: '0', visible: '0', status: '0', perms: '', icon: 'menu', remark: '' })
  formRef.value?.clearValidate()
}

function flatten(items: MenuItem[]): MenuItem[] { return items.flatMap((item) => [item, ...flatten(item.children || [])]) }

async function load() {
  loading.value = true
  try { menus.value = (await listMenus(query)).data } finally { loading.value = false }
}

function search() { load() }
function resetSearch() { Object.assign(query, { menuName: '', status: '' }); load() }

function openCreate(parent?: MenuItem) {
  resetForm()
  form.parentId = parent?.menuId || 0
  dialogTitle.value = parent ? `新增“${parent.menuName}”的子菜单` : '新增菜单'
  dialogVisible.value = true
}

async function openEdit(row: MenuItem) {
  resetForm()
  Object.assign(form, (await getMenu(row.menuId)).data, { perms: row.perms || '' })
  dialogTitle.value = '编辑菜单'
  dialogVisible.value = true
}

async function submit() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return
  const payload = { ...form, perms: form.perms || null }
  if (form.menuId) await updateMenu(payload)
  else await createMenu(payload)
  ElMessage.success('保存成功')
  dialogVisible.value = false
  load()
}

async function remove(row: MenuItem) {
  await ElMessageBox.confirm(`确认删除菜单“${row.menuName}”吗`, '删除菜单', { type: 'warning' })
  await deleteMenu(row.menuId)
  ElMessage.success('删除成功')
  load()
}

onMounted(load)
</script>

<template>
  <section class="page">
    <el-form class="filters" :inline="true" :model="query"><el-form-item label="菜单名称"><el-input v-model="query.menuName" clearable @keyup.enter="search" /></el-form-item><el-form-item label="状态"><el-select v-model="query.status" clearable><el-option label="正常" value="0" /><el-option label="停用" value="1" /></el-select></el-form-item><el-form-item><el-button type="primary" :icon="Search" @click="search">查询</el-button><el-button @click="resetSearch">重置</el-button></el-form-item></el-form>
    <div class="toolbar"><el-button v-if="userStore.hasPermission('system:menu:add')" type="primary" :icon="Plus" @click="openCreate()">新增菜单</el-button></div>
    <el-table v-loading="loading" :data="menus" row-key="menuId" border default-expand-all :tree-props="{ children: 'children' }"><el-table-column prop="menuName" label="菜单名称" min-width="170" /><el-table-column prop="menuType" label="类型" width="90"><template #default="{ row }"><el-tag size="small" :type="row.menuType === 'M' ? 'success' : row.menuType === 'C' ? 'primary' : 'info'">{{ row.menuType === 'M' ? '目录' : row.menuType === 'C' ? '菜单' : '按钮' }}</el-tag></template></el-table-column><el-table-column prop="path" label="路由地址" min-width="150" /><el-table-column prop="component" label="组件路径" min-width="170" /><el-table-column prop="perms" label="权限标识" min-width="180" /><el-table-column prop="orderNum" label="排序" width="70" /><el-table-column label="状态" width="80"><template #default="{ row }"><el-tag :type="row.status === '0' ? 'success' : 'info'">{{ row.status === '0' ? '正常' : '停用' }}</el-tag></template></el-table-column><el-table-column label="操作" width="190" fixed="right"><template #default="{ row }"><el-button v-if="userStore.hasPermission('system:menu:edit')" text type="primary" :icon="Edit" @click="openEdit(row)">编辑</el-button><el-button v-if="userStore.hasPermission('system:menu:add')" text type="primary" :icon="FolderAdd" @click="openCreate(row)">新增</el-button><el-button v-if="userStore.hasPermission('system:menu:remove')" text type="danger" :icon="Delete" @click="remove(row)">删除</el-button></template></el-table-column></el-table>
    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="680px" destroy-on-close><el-form ref="formRef" :model="form" label-width="92px" :rules="{ menuName: [{ required: true, message: '请输入菜单名称', trigger: 'blur' }], menuType: [{ required: true, message: '请选择菜单类型', trigger: 'change' }], path: [{ required: form.menuType !== 'F', message: '请输入路由地址', trigger: 'blur' }] }"><el-row :gutter="16"><el-col :span="12"><el-form-item label="上级菜单"><el-select v-model="form.parentId" filterable><el-option label="主目录" :value="0" /><el-option v-for="item in flatten(menus)" :key="item.menuId" :label="item.menuName" :value="item.menuId" :disabled="item.menuId === form.menuId" /></el-select></el-form-item></el-col><el-col :span="12"><el-form-item label="菜单类型" prop="menuType"><el-radio-group v-model="form.menuType"><el-radio value="M">目录</el-radio><el-radio value="C">菜单</el-radio><el-radio value="F">按钮</el-radio></el-radio-group></el-form-item></el-col></el-row><el-row :gutter="16"><el-col :span="12"><el-form-item label="菜单名称" prop="menuName"><el-input v-model="form.menuName" /></el-form-item></el-col><el-col :span="12"><el-form-item label="显示排序"><el-input-number v-model="form.orderNum" :min="0" /></el-form-item></el-col></el-row><el-row v-if="form.menuType !== 'F'" :gutter="16"><el-col :span="12"><el-form-item label="路由地址" prop="path"><el-input v-model="form.path" /></el-form-item></el-col><el-col :span="12"><el-form-item label="图标"><el-input v-model="form.icon" /></el-form-item></el-col></el-row><el-row v-if="form.menuType === 'C'" :gutter="16"><el-col :span="12"><el-form-item label="组件路径"><el-input v-model="form.component" placeholder="system/user/index" /></el-form-item></el-col><el-col :span="12"><el-form-item label="路由名称"><el-input v-model="form.routeName" /></el-form-item></el-col></el-row><el-row v-if="form.menuType !== 'M'" :gutter="16"><el-col :span="12"><el-form-item label="权限标识"><el-input v-model="form.perms" /></el-form-item></el-col><el-col :span="12"><el-form-item label="是否缓存"><el-radio-group v-model="form.isCache"><el-radio value="0">缓存</el-radio><el-radio value="1">不缓存</el-radio></el-radio-group></el-form-item></el-col></el-row><el-row :gutter="16"><el-col :span="12"><el-form-item label="显示状态"><el-radio-group v-model="form.visible"><el-radio value="0">显示</el-radio><el-radio value="1">隐藏</el-radio></el-radio-group></el-form-item></el-col><el-col :span="12"><el-form-item label="菜单状态"><el-radio-group v-model="form.status"><el-radio value="0">正常</el-radio><el-radio value="1">停用</el-radio></el-radio-group></el-form-item></el-col></el-row><el-form-item label="备注"><el-input v-model="form.remark" type="textarea" /></el-form-item></el-form><template #footer><el-button @click="dialogVisible = false">取消</el-button><el-button type="primary" @click="submit">确定</el-button></template></el-dialog>
  </section>
</template>

<style scoped>.page { background: #fff; padding: 20px; border: 1px solid #dce5e2; border-radius: 6px; }.filters { margin-bottom: 4px; }.toolbar { margin: 12px 0; }</style>
