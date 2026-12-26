<script setup lang="ts">
import { onMounted, reactive, ref, shallowRef, watchEffect } from 'vue'
import { RefreshLeft, RefreshRight } from '@element-plus/icons-vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { avatarUrl, getUserProfile, updateUserProfile, updateUserPwd, uploadAvatar } from '../../../../api/profile'
import { useUserStore } from '../../../../stores/user'
import type { ProfileForm, ProfileResponse } from '../../../../types/profile'
import { formatDateTime } from '../../../../utils/format'

const userStore = useUserStore()
const loading = ref(true)
const profile = ref<ProfileResponse>()
const activeTab = ref('userinfo')
const formRef = ref<FormInstance>()
const passwordRef = ref<FormInstance>()
const saving = ref(false)
const form = reactive<ProfileForm>({ nickName: '', phonenumber: '', email: '', sex: '' })
const password = reactive({ oldPassword: '', newPassword: '', confirmPassword: '' })

const rules: FormRules = {
  nickName: [{ required: true, whitespace: true, message: '请输入用户昵称', trigger: 'blur' }],
  phonenumber: [
    { required: true, message: '请输入手机号码', trigger: 'blur' },
    { pattern: /^1[3-9]\d{9}$/, message: '请输入正确的手机号码', trigger: 'blur' },
  ],
  email: [
    { required: true, message: '请输入邮箱地址', trigger: 'blur' },
    { type: 'email', message: '请输入正确的邮箱地址', trigger: 'blur' },
  ],
}

const passwordRules: FormRules = {
  oldPassword: [{ required: true, message: '请输入旧密码', trigger: 'blur' }],
  newPassword: [
    { required: true, whitespace: true, message: '请输入新密码', trigger: 'blur' },
    {
      validator: (_, value: string) => Array.from(value).length >= 6 && new TextEncoder().encode(value).length <= 20,
      message: '密码至少 6 个字符，最多 20 字节',
      trigger: 'blur',
    },
    { pattern: /^[^<>"'|\\]+$/, message: '新密码不能包含尖括号、引号、竖线或反斜杠', trigger: 'blur' },
    { validator: (_, value) => value !== password.oldPassword, message: '新密码不能与旧密码相同', trigger: 'blur' },
  ],
  confirmPassword: [
    { required: true, message: '请再次输入新密码', trigger: 'blur' },
    { validator: (_, value) => value === password.newPassword, message: '两次输入的密码不一致', trigger: 'blur' },
  ],
}

/** 仅回填允许本人修改的字段 */
function resetForm() {
  if (!profile.value) return
  const { nickName, phonenumber, email, sex } = profile.value.data
  Object.assign(form, { nickName, phonenumber, email, sex })
  formRef.value?.clearValidate()
}

/** 同步当前登录用户的昵称和头像 */
function syncUser() {
  const current = userStore.profile?.user
  const user = profile.value?.data
  if (current && user && current.userId === user.userId) {
    current.nickName = user.nickName
    current.avatar = user.avatar
  }
}

async function load() {
  loading.value = true
  try {
    const response = await getUserProfile()
    if (!response?.data) return
    profile.value = response
    resetForm()
    syncUser()
  } catch {
    // 请求拦截器已提示错误，保留重新加载入口
    profile.value = undefined
  } finally {
    loading.value = false
  }
}

/** 保存成功后再更新左侧个人信息 */
async function submit() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid || saving.value || !profile.value) return
  saving.value = true
  try {
    const data = { ...form }
    await updateUserProfile(data)
    Object.assign(profile.value.data, data)
    syncUser()
    ElMessage.success('个人资料修改成功')
  } finally {
    saving.value = false
  }
}

/** 确认密码仅用于前端校验 */
async function submitPassword() {
  const valid = await passwordRef.value?.validate().catch(() => false)
  if (!valid || saving.value) return
  saving.value = true
  try {
    await updateUserPwd(password.oldPassword, password.newPassword)
    passwordRef.value?.resetFields()
    ElMessage.success('密码修改成功')
  } finally {
    saving.value = false
  }
}

const fileInput = ref<HTMLInputElement>()
const avatarVisible = ref(false)
const image = shallowRef<HTMLImageElement>()
const canvas = ref<HTMLCanvasElement>()
const crop = reactive({ zoom: 1, rotation: 0, x: 0, y: 0 })
const decoding = ref(false)
const uploading = ref(false)

/** 先在本地解码图片，选定裁剪区域后再上传 */
async function selectAvatar() {
  const input = fileInput.value
  const file = input?.files?.[0]
  if (!input || !file) return
  input.value = ''
  if (!['image/jpeg', 'image/png'].includes(file.type) || file.size > 5 * 1024 * 1024) {
    ElMessage.warning('请选择 5 MB 以内的 JPG 或 PNG 图片')
    return
  }
  const source = new Image()
  decoding.value = true
  source.src = URL.createObjectURL(file)
  try {
    await source.decode()
    image.value = source
    Object.assign(crop, { zoom: 1, rotation: 0, x: 0, y: 0 })
    avatarVisible.value = true
  } catch {
    ElMessage.error('无法读取图片，请重新选择')
  } finally {
    URL.revokeObjectURL(source.src)
    decoding.value = false
  }
}

/** 限制平移范围，确保旋转缩放后图片仍覆盖整个头像 */
watchEffect(() => {
  const source = image.value
  const context = canvas.value?.getContext('2d')
  if (!context || !source) return
  const size = context.canvas.width
  const scale = size / Math.min(source.naturalWidth, source.naturalHeight) * crop.zoom
  const width = source.naturalWidth * scale
  const height = source.naturalHeight * scale
  const swapped = crop.rotation % 180 !== 0
  const maxX = ((swapped ? height : width) - size) / 2
  const maxY = ((swapped ? width : height) - size) / 2
  crop.x = Math.min(maxX, Math.max(-maxX, crop.x))
  crop.y = Math.min(maxY, Math.max(-maxY, crop.y))
  context.clearRect(0, 0, size, size)
  context.save()
  context.translate(size / 2 + crop.x, size / 2 + crop.y)
  context.rotate(crop.rotation * Math.PI / 180)
  context.drawImage(source, -width / 2, -height / 2, width, height)
  context.restore()
})

function moveAvatar(event: PointerEvent) {
  const preview = canvas.value
  if (!preview?.hasPointerCapture(event.pointerId) || uploading.value) return
  const ratio = preview.width / preview.clientWidth
  crop.x += event.movementX * ratio
  crop.y += event.movementY * ratio
}

async function submitAvatar() {
  const preview = canvas.value
  if (!preview || !profile.value || uploading.value) return
  uploading.value = true
  try {
    const file = await new Promise<Blob | null>((resolve) => preview.toBlob(resolve, 'image/png'))
    if (!file) {
      ElMessage.error('生成头像失败，请重新选择图片')
      return
    }
    const response = await uploadAvatar(file)
    profile.value.data.avatar = response.imgUrl
    syncUser()
    avatarVisible.value = false
    ElMessage.success('头像修改成功')
  } finally {
    uploading.value = false
  }
}

onMounted(load)
</script>

<template>
  <section v-loading="loading" class="page">
    <template v-if="profile">
      <el-card shadow="never" header="个人信息">
        <div class="avatar">
          <el-avatar :size="96" :src="avatarUrl(profile.data.avatar)">{{ profile.data.nickName.slice(0, 1) }}</el-avatar>
          <input ref="fileInput" type="file" hidden accept="image/jpeg,image/png" @change="selectAvatar" />
          <el-button text type="primary" :loading="decoding" @click="fileInput?.click()">更换头像</el-button>
        </div>
        <dl>
          <dt>用户名称</dt><dd>{{ profile.data.userName }}</dd>
          <dt>手机号码</dt><dd>{{ profile.data.phonenumber || '-' }}</dd>
          <dt>用户邮箱</dt><dd>{{ profile.data.email || '-' }}</dd>
          <dt>所属部门</dt><dd>{{ profile.data.dept?.deptName || '-' }}</dd>
          <dt>所属岗位</dt><dd>{{ profile.postGroup || '-' }}</dd>
          <dt>所属角色</dt><dd>{{ profile.roleGroup || '-' }}</dd>
          <dt>创建日期</dt><dd>{{ formatDateTime(profile.data.createTime) || '-' }}</dd>
        </dl>
      </el-card>
      <el-card shadow="never">
        <el-tabs v-model="activeTab" @tab-change="passwordRef?.resetFields()">
          <el-tab-pane label="基本资料" name="userinfo">
            <el-form ref="formRef" :model="form" :rules="rules" label-width="90px" :disabled="saving" @submit.prevent="submit">
              <el-form-item label="用户昵称" prop="nickName">
                <el-input v-model.trim="form.nickName" maxlength="30" placeholder="请输入用户昵称" />
              </el-form-item>
              <el-form-item label="手机号码" prop="phonenumber">
                <el-input v-model.trim="form.phonenumber" maxlength="11" placeholder="请输入手机号码" />
              </el-form-item>
              <el-form-item label="邮箱" prop="email">
                <el-input v-model.trim="form.email" maxlength="50" placeholder="请输入邮箱地址" />
              </el-form-item>
              <el-form-item label="性别">
                <el-radio-group v-model="form.sex"><el-radio value="0">男</el-radio><el-radio value="1">女</el-radio></el-radio-group>
              </el-form-item>
              <el-form-item>
                <el-button type="primary" native-type="submit" :loading="saving">保存</el-button>
                <el-button @click="resetForm">重置</el-button>
              </el-form-item>
            </el-form>
          </el-tab-pane>
          <el-tab-pane label="修改密码" name="password">
            <el-form ref="passwordRef" :model="password" :rules="passwordRules" label-width="90px" :disabled="saving" @submit.prevent="submitPassword">
              <el-form-item label="旧密码" prop="oldPassword">
                <el-input v-model="password.oldPassword" type="password" show-password autocomplete="current-password" placeholder="请输入旧密码" />
              </el-form-item>
              <el-form-item label="新密码" prop="newPassword">
                <el-input v-model="password.newPassword" type="password" show-password autocomplete="new-password" placeholder="至少 6 个字符，最多 20 字节" />
              </el-form-item>
              <el-form-item label="确认密码" prop="confirmPassword">
                <el-input v-model="password.confirmPassword" type="password" show-password autocomplete="new-password" placeholder="请再次输入新密码" />
              </el-form-item>
              <el-form-item>
                <el-button type="primary" native-type="submit" :loading="saving">保存</el-button>
                <el-button @click="passwordRef?.resetFields()">重置</el-button>
              </el-form-item>
            </el-form>
          </el-tab-pane>
        </el-tabs>
      </el-card>
    </template>
    <el-empty v-else-if="!loading" description="个人信息加载失败">
      <el-button type="primary" @click="load">重新加载</el-button>
    </el-empty>

    <el-dialog v-model="avatarVisible" title="修改头像" width="min(420px, 95vw)" destroy-on-close
      :show-close="!uploading" :close-on-press-escape="!uploading" :close-on-click-modal="false" @closed="image = undefined">
      <canvas ref="canvas" width="256" height="256" aria-label="头像预览，拖动调整位置"
        @pointerdown="canvas?.setPointerCapture($event.pointerId)" @pointermove="moveAvatar" />
      <div class="controls">
        <el-button :icon="RefreshLeft" aria-label="向左旋转" :disabled="uploading" @click="crop.rotation -= 90" />
        <el-slider v-model="crop.zoom" :min="1" :max="3" :step="0.1" :disabled="uploading" aria-label="缩放头像" />
        <el-button :icon="RefreshRight" aria-label="向右旋转" :disabled="uploading" @click="crop.rotation += 90" />
      </div>
      <template #footer>
        <el-button :disabled="uploading" @click="avatarVisible = false">取消</el-button>
        <el-button type="primary" :loading="uploading" @click="submitAvatar">保存</el-button>
      </template>
    </el-dialog>
  </section>
</template>

<style scoped>
.page { display: grid; grid-template-columns: minmax(300px, 1fr) minmax(0, 2fr); gap: 20px; min-height: 200px; }
.el-card { border: 1px solid #dce5e2; border-radius: 6px; }
.el-empty { grid-column: 1 / -1; }
.avatar { display: flex; flex-direction: column; align-items: center; gap: 6px; }
dl { display: grid; grid-template-columns: auto 1fr; margin-bottom: 0; }
dt, dd { padding: 12px 0; border-top: 1px solid #e5ebe9; font-size: 14px; }
dt { color: #607674; }
dd { margin-left: 16px; text-align: right; overflow-wrap: anywhere; }
.el-form { max-width: 520px; margin-top: 16px; }
canvas { display: block; margin: 0 auto; max-width: 100%; border-radius: 50%; touch-action: none; cursor: move; }
.controls { display: flex; align-items: center; gap: 20px; margin: 20px 12px 0; }
@media (max-width: 960px) {
  .page { grid-template-columns: minmax(0, 1fr); }
}
</style>
