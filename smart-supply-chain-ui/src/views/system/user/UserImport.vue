<script setup lang="ts">
import { computed, ref } from 'vue'
import { Download, Upload } from '@element-plus/icons-vue'
import { ElMessage, type UploadFile, type UploadInstance, type UploadUserFile } from 'element-plus'
import { downloadUserTemplate, importUsers } from '../../../api/system'
import { useUserStore } from '../../../stores/user'
import { downloadFile } from '../../../utils/download'

const emit = defineEmits<{ success: [] }>()
const userStore = useUserStore()
const canImport = computed(() => userStore.hasPermission('system:user:import'))
const dialogVisible = ref(false)
const downloading = ref(false)
const importing = ref(false)
const updateSupport = ref(false)
const file = ref<File>()
const fileList = ref<UploadUserFile[]>([])
const uploadRef = ref<UploadInstance>()

function resetImport() {
  updateSupport.value = false
  file.value = undefined
  fileList.value = []
  uploadRef.value?.clearFiles()
}

function openImport() {
  if (importing.value) return
  resetImport()
  dialogVisible.value = true
}

function isXlsx(fileName: string) {
  return /^.+\.xlsx$/i.test(fileName)
}

function handleFileChange(uploadFile: UploadFile) {
  if (importing.value) return
  if (!uploadFile.raw || !isXlsx(uploadFile.name)) {
    file.value = undefined
    fileList.value = []
    uploadRef.value?.clearFiles()
    ElMessage.warning('请选择 .xlsx 格式的 Excel 文件')
    return
  }
  file.value = uploadFile.raw
}

function handleFileRemove() {
  file.value = undefined
}

function handleFileExceed() {
  ElMessage.warning('每次只能导入一个文件，请先移除已选文件')
}

async function downloadTemplate() {
  if (downloading.value) return
  downloading.value = true
  try {
    downloadFile(await downloadUserTemplate(), '用户导入模板.xlsx')
  } finally {
    downloading.value = false
  }
}

function hasImportProblem(message: string) {
  if (/(部分成功|全部失败|导入失败|未导入)/.test(message)) return true
  if (/(?:失败|跳过)\s*[1-9]\d*/.test(message) || /[1-9]\d*\s*条[^，。；]*?(?:失败|跳过)/.test(message)) return true
  return false
}

async function submitImport() {
  if (importing.value) return
  if (!file.value) {
    ElMessage.warning('请选择要导入的 .xlsx 文件')
    return
  }
  importing.value = true
  try {
    const response = await importUsers(file.value, updateSupport.value)
    const message = response.msg?.trim() || '用户导入完成'
    const warning = hasImportProblem(message)
    ElMessage({
      type: warning ? 'warning' : 'success',
      message,
      showClose: warning,
      duration: warning ? 6000 : 3000,
    })
    dialogVisible.value = false
    emit('success')
  } catch {
    // 请求拦截器已直接展示后端 msg，保留文件和选项供修正后重试
  } finally {
    importing.value = false
  }
}
</script>

<template>
  <template v-if="canImport">
    <el-button :icon="Download" :loading="downloading" :disabled="importing" @click="downloadTemplate">下载模板</el-button>
    <el-button type="primary" plain :icon="Upload" :disabled="downloading" @click="openImport">导入用户</el-button>
    <el-dialog
      v-model="dialogVisible"
      title="导入用户"
      width="min(620px, 94vw)"
      destroy-on-close
      :show-close="!importing"
      :close-on-click-modal="!importing"
      :close-on-press-escape="!importing"
      @closed="resetImport"
    >
      <el-upload
        ref="uploadRef"
        v-model:file-list="fileList"
        class="upload"
        drag
        action="#"
        accept=".xlsx"
        :auto-upload="false"
        :limit="1"
        :disabled="importing"
        :on-change="handleFileChange"
        :on-remove="handleFileRemove"
        :on-exceed="handleFileExceed"
      >
        <el-icon class="el-icon--upload"><Upload /></el-icon>
        <div class="el-upload__text">将 .xlsx 文件拖到此处，或<em>点击选择</em></div>
        <template #tip>
          <div class="el-upload__tip">每次导入一个 .xlsx 文件。用户名 2–20 字节，密码 5–20 字节。</div>
        </template>
      </el-upload>
      <div class="import-options">
        <el-checkbox v-model="updateSupport" :disabled="importing">更新已存在的用户</el-checkbox>
        <el-alert
          :type="updateSupport ? 'warning' : 'info'"
          :closable="false"
          show-icon
          :title="updateSupport
            ? '更新已有用户时，密码留空可保留原密码。填写新密码需要重置密码权限，否则该行导入失败。'
            : '默认仅导入新用户，已存在的用户计入失败条数'"
        />
      </div>
      <template #footer>
        <el-button :disabled="importing" @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="importing" :disabled="!file || importing" @click="submitImport">开始导入</el-button>
      </template>
    </el-dialog>
  </template>
</template>

<style scoped>
.upload { width: 100%; }
.import-options { display: grid; gap: 10px; margin-top: 16px; }
</style>
