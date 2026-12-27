<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { Delete, Download, Edit, Key, Plus, Search } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { changeUserStatus, createUser, deleteUser, exportUsers, getDepartmentOptions, getUser, listUsers, resetUserPwd, updateUser } from '../../../api/system'
import { useUserStore } from '../../../stores/user'
import type { SystemUser, TreeOption } from '../../../types/api'
import { downloadFile } from '../../../utils/download'
import UserImport from './UserImport.vue'

const userStore = useUserStore()
const loading = ref(false)
const exporting = ref(false)
const dialogVisible = ref(false)
const dialogTitle = ref('')
const formRef = ref<FormInstance>()
const resetPasswordVisible = ref(false)
const resetPasswordSubmitting = ref(false)
const resetPasswordRef = ref<FormInstance>()
const users = ref<SystemUser[]>([])
const total = ref(0)
const departments = ref<TreeOption[]>([])
const query = reactive({ pageNum: 1, pageSize: 10, userName: '', phonenumber: '', status: '' })
const form = reactive<Record<string, string | number | undefined>>({})
const resetPasswordForm = reactive({ userId: undefined as number | undefined, userName: '', password: '' })

function validLoginPassword(value: string) {
  const length = new TextEncoder().encode(value).length
  return length >= 5 && length <= 20
}

function createLoginPasswordValidator(requiredMessage: string) {
  return (_rule: unknown, value: string, callback: (error?: Error) => void) => {
    if (!value) callback(new Error(requiredMessage))
    else if (validLoginPassword(value)) callback()
    else callback(new Error('密码长度必须为 5–20 字节'))
  }
}

const formRules: FormRules = {
  userName: [{ required: true, message: '请输入用户名称', trigger: 'blur' }],
  nickName: [{ required: true, message: '请输入用户昵称', trigger: 'blur' }],
  password: [{ validator: createLoginPasswordValidator('请输入密码'), trigger: 'blur' }],
}

const resetPasswordRules: FormRules = {
  password: [{ validator: createLoginPasswordValidator('请输入新密码'), trigger: 'blur' }],
}

function resetForm() {
  Object.assign(form, { userId: undefined, userName: '', nickName: '', password: '', deptId: undefined, email: '', phonenumber: '', sex: '0', status: '0', remark: '' })
  formRef.value?.clearValidate()
}

function flattenOptions(items: TreeOption[]): TreeOption[] {
  return items.flatMap((item) => [item, ...flattenOptions(item.children || [])])
}

async function loadDepartments() {
  if (!userStore.hasPermission('system:dept:list')) return
  try {
    const response = await getDepartmentOptions()
    departments.value = flattenOptions(response.data)
  } catch {
    // 部门树仅用于辅助选择，加载失败不阻塞新增或编辑用户
  }
}

async function load() {
  loading.value = true
  try {
    const response = await listUsers(query)
    users.value = response.rows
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
  Object.assign(query, { pageNum: 1, pageSize: 10, userName: '', phonenumber: '', status: '' })
  load()
}

function create() {
  resetForm()
  dialogTitle.value = '新增用户'
  dialogVisible.value = true
  void loadDepartments()
}

async function edit(row: SystemUser) {
  const response = await getUser(row.userId)
  resetForm()
  Object.assign(form, response.data.user || row)
  delete form.password
  dialogTitle.value = '编辑用户'
  dialogVisible.value = true
  void loadDepartments()
}

async function submit() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return
  const payload: Record<string, unknown> = { ...form, deptId: form.deptId || undefined }
  if (form.userId) {
    delete payload.password
    await updateUser(payload)
  } else {
    await createUser(payload)
  }
  ElMessage.success('保存成功')
  dialogVisible.value = false
  load()
}

function clearResetPasswordForm() {
  resetPasswordForm.userId = undefined
  resetPasswordForm.userName = ''
  resetPasswordForm.password = ''
  resetPasswordRef.value?.clearValidate()
}

function openResetPassword(row: SystemUser) {
  if (resetPasswordSubmitting.value || row.userId === 1 || !userStore.hasPermission('system:user:resetPwd')) return
  resetPasswordForm.userId = row.userId
  resetPasswordForm.userName = row.userName
  resetPasswordForm.password = ''
  resetPasswordVisible.value = true
}

function closeResetPassword() {
  if (resetPasswordSubmitting.value) return
  resetPasswordForm.password = ''
  resetPasswordVisible.value = false
}

async function submitResetPassword() {
  if (resetPasswordSubmitting.value) return
  resetPasswordSubmitting.value = true
  try {
    const valid = await resetPasswordRef.value?.validate().catch(() => false)
    if (!valid) return
    const { userId, password } = resetPasswordForm
    if (userId === undefined) return
    await resetUserPwd(userId, password)
    resetPasswordForm.password = ''
    resetPasswordVisible.value = false
    ElMessage.success('密码重置成功')
  } catch {
    // 请求拦截器已提示错误，保留弹窗和输入以便重试
  } finally {
    resetPasswordSubmitting.value = false
  }
}

async function remove(row: SystemUser) {
  await ElMessageBox.confirm(`确认删除用户“${row.userName}”吗`, '删除用户', { type: 'warning' })
  await deleteUser(row.userId)
  ElMessage.success('删除成功')
  load()
}

async function changeStatus(row: SystemUser) {
  const nextStatus = row.status === '1' ? '0' : '1'
  try {
    await changeUserStatus(row.userId, nextStatus)
    row.status = nextStatus
    ElMessage.success('状态已更新')
  } catch {
    // 请求失败时沿用原状态，错误由请求拦截器提示
  }
}

async function handleExport() {
  if (exporting.value) return
  exporting.value = true
  try {
    const blob = await exportUsers({ userName: query.userName, phonenumber: query.phonenumber, status: query.status })
    downloadFile(blob, '用户数据.xlsx')
  } finally {
    exporting.value = false
  }
}

onMounted(load)
</script>

<template>
  <section class="page">
    <el-form class="filters" :inline="true" :model="query">
      <el-form-item label="用户名称"><el-input v-model="query.userName" clearable placeholder="用户名称" @keyup.enter="search" /></el-form-item>
      <el-form-item label="手机号码"><el-input v-model="query.phonenumber" clearable placeholder="手机号码" @keyup.enter="search" /></el-form-item>
      <el-form-item label="状态"><el-select v-model="query.status" clearable placeholder="全部"><el-option label="正常" value="0" /><el-option label="停用" value="1" /></el-select></el-form-item>
      <el-form-item><el-button type="primary" :icon="Search" @click="search">查询</el-button><el-button @click="resetSearch">重置</el-button></el-form-item>
    </el-form>
    <div class="toolbar">
      <el-button v-if="userStore.hasPermission('system:user:add')" type="primary" :icon="Plus" @click="create">新增用户</el-button>
      <UserImport @success="load" />
      <el-button v-if="userStore.hasPermission('system:user:export')" type="warning" :icon="Download" :loading="exporting" @click="handleExport">导出</el-button>
    </div>
    <el-table v-loading="loading" :data="users" border>
      <el-table-column prop="userId" label="编号" width="86" />
      <el-table-column prop="userName" label="用户名称" min-width="120" />
      <el-table-column prop="nickName" label="用户昵称" min-width="120" />
      <el-table-column prop="phonenumber" label="手机号码" min-width="130" />
      <el-table-column prop="email" label="邮箱" min-width="180" show-overflow-tooltip />
      <el-table-column label="状态" width="100">
        <template #default="{ row }">
          <!-- 与登录校验一致，旧数据中的空状态可登录，开关始终接收布尔值 -->
          <el-switch :model-value="row.status !== '1'" :disabled="row.userId === 1 || !userStore.hasPermission('system:user:edit')" @change="changeStatus(row)" />
        </template>
      </el-table-column>
      <el-table-column prop="createTime" label="创建时间" min-width="170" />
      <el-table-column label="操作" width="248" fixed="right">
        <template #default="{ row }">
          <el-button v-if="userStore.hasPermission('system:user:edit')" link type="primary" :icon="Edit" @click="edit(row)">编辑</el-button>
          <el-button v-if="row.userId !== 1 && userStore.hasPermission('system:user:resetPwd')" link type="primary" :icon="Key" @click="openResetPassword(row)">重置密码</el-button>
          <el-button v-if="row.userId !== 1 && userStore.hasPermission('system:user:remove')" link type="danger" :icon="Delete" @click="remove(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>
    <el-pagination v-model:current-page="query.pageNum" v-model:page-size="query.pageSize" class="pagination" background layout="total, sizes, prev, pager, next" :total="total" @change="load" />
    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="620px" destroy-on-close>
      <el-form ref="formRef" :model="form" label-width="88px" :rules="formRules">
        <el-row :gutter="16"><el-col :span="12"><el-form-item label="用户名称" prop="userName"><el-input v-model="form.userName" :disabled="Boolean(form.userId)" /></el-form-item></el-col><el-col :span="12"><el-form-item label="用户昵称" prop="nickName"><el-input v-model="form.nickName" /></el-form-item></el-col></el-row>
        <el-row :gutter="16"><el-col v-if="!form.userId" :span="12"><el-form-item label="密码" prop="password"><el-input v-model="form.password" type="password" autocomplete="new-password" placeholder="请输入 5–20 字节的密码" /></el-form-item></el-col><el-col :span="form.userId ? 24 : 12"><el-form-item label="归属部门"><el-select v-model="form.deptId" clearable filterable placeholder="请选择"><el-option v-for="item in departments" :key="item.id" :label="item.label" :value="item.id" /></el-select></el-form-item></el-col></el-row>
        <el-row :gutter="16"><el-col :span="12"><el-form-item label="手机号码"><el-input v-model="form.phonenumber" /></el-form-item></el-col><el-col :span="12"><el-form-item label="邮箱"><el-input v-model="form.email" /></el-form-item></el-col></el-row>
        <el-row :gutter="16"><el-col :span="12"><el-form-item label="性别"><el-radio-group v-model="form.sex"><el-radio value="0">男</el-radio><el-radio value="1">女</el-radio></el-radio-group></el-form-item></el-col><el-col :span="12"><el-form-item label="状态"><el-radio-group v-model="form.status"><el-radio value="0">正常</el-radio><el-radio value="1">停用</el-radio></el-radio-group></el-form-item></el-col></el-row>
        <el-form-item label="备注"><el-input v-model="form.remark" type="textarea" /></el-form-item>
      </el-form>
      <template #footer><el-button @click="dialogVisible = false">取消</el-button><el-button type="primary" @click="submit">确定</el-button></template>
    </el-dialog>
    <el-dialog
      v-model="resetPasswordVisible"
      title="重置密码"
      width="min(460px, 94vw)"
      destroy-on-close
      :show-close="!resetPasswordSubmitting"
      :close-on-click-modal="false"
      :close-on-press-escape="!resetPasswordSubmitting"
      @closed="clearResetPasswordForm"
    >
      <p class="reset-password-tip">为用户“{{ resetPasswordForm.userName }}”设置新密码</p>
      <el-form ref="resetPasswordRef" :model="resetPasswordForm" :rules="resetPasswordRules" label-width="88px" @submit.prevent="submitResetPassword">
        <el-form-item label="新密码" prop="password">
          <el-input v-model="resetPasswordForm.password" type="password" autocomplete="new-password" placeholder="请输入 5–20 字节的新密码" :disabled="resetPasswordSubmitting" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button :disabled="resetPasswordSubmitting" @click="closeResetPassword">取消</el-button>
        <el-button type="primary" :loading="resetPasswordSubmitting" :disabled="resetPasswordSubmitting" @click="submitResetPassword">确定</el-button>
      </template>
    </el-dialog>
  </section>
</template>

<style scoped>
.filters .el-select { width: 130px; }
.page { background: #fff; padding: 20px; border: 1px solid #dce5e2; border-radius: 6px; }.filters { margin-bottom: 4px; }.toolbar { display: flex; align-items: center; flex-wrap: wrap; row-gap: 8px; margin: 12px 0; }.pagination { justify-content: flex-end; margin-top: 18px; }
.reset-password-tip { margin: 0 0 16px; color: #606266; }
</style>
