<script setup lang="ts">
// 流程发起页 选择流程 填写表单 预览下一节点并提交
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  getStartForm,
  listActiveDefinitions,
  previewStart,
  startProcess,
} from '../../../api/workflow'
import FormRender from '../../../components/formRender/FormRender.vue'
import type { FormModel, FormSchema } from '../../../components/formRender/types'
import { useUserStore } from '../../../stores/user'
import type { ProcessDefinition } from '../../../types/api'
import type { NextNode } from '../../../types/workflow'
import { BusinessError } from '../../../utils/request'
import NextApprovers from '../NextApprovers.vue'
import { initialValues, submissionVariables } from '../formVariables'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

const canStart = computed(() => userStore.hasPermission('flowable:instance:start'))
const canLoadDefinitions = computed(() => userStore.hasPermission('flowable:definition:list'))
const canQueryForm = computed(() => userStore.hasPermission('flowable:form:query'))
const canPreview = computed(() => userStore.hasPermission('flowable:task:query'))
const canDeployForm = computed(() => router.hasRoute('FlowFormDeploy') && userStore.hasPermission('flowable:form:add'))

const definitions = ref<ProcessDefinition[]>([])
const selectedDefinitionId = ref('')
const definitionsLoading = ref(false)
const listError = ref('')

const formSchema = ref<FormSchema | null>(null)
const formModel = ref<FormModel>({})
const formLoading = ref(false)
const formError = ref('')
const formUnbound = ref(false)
const formRenderRef = ref<InstanceType<typeof FormRender> | null>(null)

const nodes = ref<NextNode[]>([])
const hasPreviewed = ref(false)
const previewing = ref(false)
const approversRef = ref<InstanceType<typeof NextApprovers> | null>(null)
const submitting = ref(false)

let selectionVersion = 0

const selectedDefinition = computed(() => {
  return definitions.value.find((item) => item.id === selectedDefinitionId.value) ?? null
})

const requestedDefinitionId = computed(() => {
  const value = route.query.procDefId
  if (typeof value === 'string') return value
  if (Array.isArray(value) && typeof value[0] === 'string') return value[0]
  return ''
})

const canProceed = computed(() => Boolean(formSchema.value) || formUnbound.value)

/** 从统一响应错误中读取业务提示 */
function errorMessage(error: unknown, fallback: string) {
  return error instanceof BusinessError ? error.message : fallback
}

/** 仅后端明确返回未挂载表单时允许无表单发起 */
function isFormNotConfigured(error: unknown) {
  return error instanceof BusinessError && error.message === '请先配置流程表单'
}

/** 清空当前下一节点预览 */
function clearPreview() {
  nodes.value = []
  hasPreviewed.value = false
}

/** 清空当前流程的表单和预览状态 */
function resetFormState() {
  formSchema.value = null
  formModel.value = {}
  formError.value = ''
  formUnbound.value = false
  clearPreview()
}

/** 按流程定义加载初始表单 */
async function loadStartForm(definitionId: string) {
  const version = ++selectionVersion
  resetFormState()
  previewing.value = false
  formLoading.value = false

  if (!definitionId) return
  if (!canQueryForm.value) {
    formError.value = '当前账号缺少表单查询权限 flowable:form:query'
    return
  }

  formLoading.value = true
  try {
    const response = await getStartForm(definitionId)
    if (version !== selectionVersion) return

    const schema = response.data
    if (!schema || !Array.isArray(schema.widgetList)) {
      formError.value = '表单配置格式错误，缺少 widgetList 数组'
      return
    }
    formSchema.value = schema
    formModel.value = initialValues(schema)
  } catch (error) {
    if (version !== selectionVersion) return
    if (isFormNotConfigured(error)) {
      formUnbound.value = true
      formError.value = '该流程尚未挂载表单，可继续发起流程'
      return
    }
    formError.value = errorMessage(error, '加载流程表单失败，请稍后重试')
  } finally {
    if (version === selectionVersion) {
      formLoading.value = false
    }
  }
}

async function handleDefinitionChange(definitionId: string) {
  await loadStartForm(definitionId || '')
}

/** 加载可发起的激活流程并按地址参数预选 */
async function loadDefinitions() {
  if (!canStart.value) return
  if (!canLoadDefinitions.value) {
    listError.value = '当前账号缺少流程定义列表查询权限 flowable:definition:list'
    return
  }

  definitionsLoading.value = true
  listError.value = ''
  try {
    const response = await listActiveDefinitions()
    definitions.value = Array.isArray(response.data) ? response.data : []

    const requestedId = requestedDefinitionId.value
    if (!requestedId) return

    const matched = definitions.value.find((item) => item.id === requestedId)
    if (!matched) return
    selectedDefinitionId.value = matched.id
    await loadStartForm(matched.id)
  } catch (error) {
    definitions.value = []
    listError.value = errorMessage(error, '加载可发起流程失败，请稍后重试')
  } finally {
    definitionsLoading.value = false
  }
}

/** 表单变化后使已有预览失效 */
function handleFormUpdate() {
  if (hasPreviewed.value) {
    clearPreview()
  }
}

/** 校验表单并组装提交变量 */
async function collectFormVariables(): Promise<Record<string, unknown> | null> {
  if (!formSchema.value) {
    return formUnbound.value ? {} : null
  }
  if (!formRenderRef.value) return null

  try {
    const validatedModel = await formRenderRef.value.validate()
    return submissionVariables(formSchema.value, validatedModel)
  } catch {
    ElMessage.warning('请完善必填项')
    return null
  }
}

/** 校验表单并获取下一节点预览 */
async function handlePreview() {
  if (previewing.value || submitting.value || hasPreviewed.value) return
  if (!canPreview.value) {
    ElMessage.warning('当前账号缺少下一节点预览权限')
    return
  }
  if (!selectedDefinitionId.value || !canProceed.value) {
    ElMessage.warning('请先选择可用流程')
    return
  }

  previewing.value = true
  const version = selectionVersion
  clearPreview()
  try {
    const variables = await collectFormVariables()
    if (!variables || version !== selectionVersion) return

    const response = await previewStart(selectedDefinitionId.value, variables)
    if (version !== selectionVersion) return

    if (!Array.isArray(response.data)) {
      ElMessage.error('流程预览数据格式错误，请重新预览')
      return
    }
    nodes.value = response.data
    hasPreviewed.value = true
  } catch {
    if (version === selectionVersion) {
      clearPreview()
    }
  } finally {
    if (version === selectionVersion) {
      previewing.value = false
    }
  }
}

/** 发起成功后按当前账号可访问的菜单跳转 */
async function navigateAfterStart(instanceId: string) {
  if (instanceId && router.hasRoute('FlowDetail') && userStore.hasPermission('flowable:instance:query')) {
    await router.push({ name: 'FlowDetail', params: { instanceId } })
  } else if (router.hasRoute('FlowMyProcess') && userStore.hasPermission('flowable:instance:list')) {
    await router.push({ name: 'FlowMyProcess' })
  } else {
    selectedDefinitionId.value = ''
    resetFormState()
  }
}

/** 确认后按当前校验结果发起流程 */
async function handleSubmit() {
  if (submitting.value || !canStart.value) return
  if (!selectedDefinitionId.value || !canProceed.value || !hasPreviewed.value) {
    ElMessage.warning('请先预览下一节点')
    return
  }

  submitting.value = true
  const version = selectionVersion
  const definitionId = selectedDefinitionId.value
  const definitionName = selectedDefinition.value?.name || definitionId

  try {
    const formVariables = await collectFormVariables()
    if (!formVariables || version !== selectionVersion) return

    const approverVariables = approversRef.value?.getVariables()
    if (!approverVariables) return
    const variables = { ...formVariables, ...approverVariables }

    const nextNodeNames = nodes.value
      .map((node) => node.nodeName || node.nodeKey)
      .filter(Boolean)
      .join('、')
    const nextNodeText = nextNodeNames ? `下一节点为“${nextNodeNames}”` : '流程将直接结束'
    const confirmed = await ElMessageBox.confirm(
      `确认发起流程“${definitionName}”吗？提交后${nextNodeText}`,
      '确认发起流程',
      {
        type: 'warning',
        confirmButtonText: '确认发起',
        cancelButtonText: '返回检查',
      },
    ).catch(() => false)
    if (!confirmed || version !== selectionVersion) return

    const response = await startProcess(definitionId, variables)
    ElMessage.success(response.msg || '流程发起成功')
    await navigateAfterStart(response.data?.id || '')
  } finally {
    submitting.value = false
  }
}

watch(requestedDefinitionId, async (definitionId) => {
  if (
    !definitionId ||
    definitionsLoading.value ||
    !canStart.value ||
    !canLoadDefinitions.value
  ) {
    return
  }

  const matched = definitions.value.find((item) => item.id === definitionId)
  if (!matched) return
  if (selectedDefinitionId.value === matched.id) return

  selectedDefinitionId.value = matched.id
  await loadStartForm(matched.id)
})

onMounted(loadDefinitions)

onBeforeUnmount(() => {
  selectionVersion++
})
</script>

<template>
  <section class="page">
    <el-alert
      v-if="!canStart"
      type="warning"
      :closable="false"
      show-icon
      title="当前账号无权发起流程"
    />

    <template v-else>
      <el-card shadow="never" class="step-card">
        <template #header>选择流程</template>

        <el-alert
          v-if="listError"
          :type="canLoadDefinitions ? 'error' : 'warning'"
          :closable="false"
          show-icon
          :title="listError"
        />
        <template v-else>
          <div class="selector-row">
            <el-select
              v-model="selectedDefinitionId"
              class="flow-select"
              placeholder="请选择可发起的流程"
              filterable
              clearable
              :loading="definitionsLoading"
              :disabled="formLoading || previewing || submitting"
              @change="handleDefinitionChange"
            >
              <el-option
                v-for="definition in definitions"
                :key="definition.id"
                :label="`${definition.name}（v${definition.version}）`"
                :value="definition.id"
              />
            </el-select>
            <div v-if="selectedDefinition" class="definition-meta">
              <span>{{ selectedDefinition.name }}</span>
              <el-tag size="small" type="info">v{{ selectedDefinition.version }}</el-tag>
              <span>{{ selectedDefinition.processKey }}</span>
            </div>
          </div>
        </template>
      </el-card>

      <el-card v-if="selectedDefinitionId" shadow="never" class="step-card">
        <template #header>填写申请表单</template>
        <div v-loading="formLoading" class="form-body">
          <el-alert
            v-if="formError"
            :type="formUnbound ? 'warning' : 'error'"
            :closable="false"
            show-icon
            :title="formError"
          />
          <div v-if="formUnbound && canDeployForm" class="deploy-guide">
            <router-link v-slot="{ navigate }" custom :to="{ name: 'FlowFormDeploy' }">
              <el-button type="primary" link @click="navigate">前往表单挂载</el-button>
            </router-link>
          </div>

          <FormRender
            v-if="formSchema"
            ref="formRenderRef"
            v-model="formModel"
            :schema="formSchema"
            :disabled-all="previewing || submitting"
            @update:model-value="handleFormUpdate"
          />

          <template v-if="canProceed">
            <el-alert
              v-if="!canPreview"
              class="feedback"
              type="warning"
              :closable="false"
              show-icon
              title="当前账号缺少下一节点预览权限 flowable:task:query"
            />
            <div v-else-if="!hasPreviewed" class="actions">
              <el-button type="primary" plain :loading="previewing" @click="handlePreview">
                预览下一节点
              </el-button>
            </div>
          </template>
        </div>
      </el-card>

      <el-card v-if="hasPreviewed" shadow="never" class="step-card">
        <template #header>下一节点预览</template>
        <NextApprovers ref="approversRef" :nodes="nodes" />
        <div class="actions">
          <el-button type="primary" :loading="submitting" @click="handleSubmit">
            提交申请
          </el-button>
        </div>
      </el-card>
    </template>
  </section>
</template>

<style scoped>
.page {
  background: #fff;
  padding: 20px;
  border: 1px solid #dce5e2;
  border-radius: 6px;
}
.step-card {
  margin-bottom: 16px;
  border-color: #e1e9e6;
}
.step-card:last-child {
  margin-bottom: 0;
}
.selector-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 16px;
}
.flow-select {
  width: min(420px, 100%);
}
.definition-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  color: #71827d;
  font-size: 13px;
}
.form-body {
  min-height: 64px;
}
.feedback {
  margin-top: 14px;
}
.deploy-guide {
  margin-top: 8px;
}
.actions {
  display: flex;
  justify-content: flex-end;
  margin-top: 18px;
  padding-top: 16px;
  border-top: 1px solid #edf2f0;
}
@media (max-width: 640px) {
  .page {
    padding: 14px;
  }
  .actions .el-button {
    width: 100%;
  }
}
</style>
