<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  completeTask, delegateTask, getTask, getTaskForm, listReturnNodes, previewNext,
  rejectTask, resolveTask, returnTask, transferTask, unclaimTask,
} from '../../../api/workflow'
import FormRender from '../../../components/formRender/FormRender.vue'
import type { FormModel, FormSchema } from '../../../components/formRender/types'
import type { FlowTask, NextNode, TaskDetail } from '../../../types/workflow'
import ApproverSelect from '../ApproverSelect.vue'
import NextApprovers from '../NextApprovers.vue'
import { initialValues, submissionVariables } from '../formVariables'

const props = defineProps<{ task: FlowTask }>()
const emit = defineEmits<{ close: []; success: [] }>()
const taskId = props.task.taskId
const loading = ref(false)
const saving = ref(false)
const detail = ref<TaskDetail>()
const schema = ref<FormSchema>()
const values = ref<FormModel>({})
const form = ref<InstanceType<typeof FormRender>>()
const approvers = ref<InstanceType<typeof NextApprovers>>()
const comment = ref('')
const targetKey = ref('')
const recipient = ref('')
const returnNodes = ref<NextNode[]>([])
const nodes = ref<NextNode[]>()
const actions = { approve: '通过', reject: '驳回', back: '退回', delegate: '委派', transfer: '转办' }
type Action = keyof typeof actions
const action = ref<Action>('approve')
const delegated = computed(() => detail.value?.delegationState === 1)
const canUnclaim = computed(() => detail.value?.candidates && !delegated.value && !detail.value.owner)
const needsRecipient = computed(() => action.value === 'delegate' || action.value === 'transfer')
const title = computed(() => delegated.value ? '归还委派任务' : actions[action.value])
const ready = computed(() => !!schema.value && detail.value?.status === 1)

/** 加载任务的实际委派状态及后端合并好的表单 */
async function load() {
  loading.value = true
  try {
    const [task, data] = await Promise.all([getTask(taskId), getTaskForm(taskId)])
    detail.value = task.data
    const { formJson, ...variables } = data.data
    values.value = initialValues(formJson, variables)
    schema.value = formJson
  } finally {
    loading.value = false
  }
}

// 只有表单数据的变化才需要重新计算网关，填写意见不影响预览
watch(values, () => { nodes.value = undefined }, { deep: true })
watch(action, async (value) => {
  recipient.value = ''
  targetKey.value = ''
  nodes.value = undefined
  if (value !== 'back') return
  loading.value = true
  try {
    returnNodes.value = (await listReturnNodes(taskId)).data || []
  } finally {
    loading.value = false
  }
})

async function preview() {
  if (!schema.value || loading.value || saving.value) return
  if (form.value && !await form.value.validate().catch(() => false)) return
  const snapshot = values.value
  loading.value = true
  try {
    const result = await previewNext(taskId, submissionVariables(schema.value, snapshot))
    if (snapshot === values.value && action.value === 'approve') nodes.value = result.data || []
  } finally {
    loading.value = false
  }
}

/** 涉及任务归属或流程方向的变更由用户确认后执行 */
async function submit(release = false) {
  if (!ready.value || loading.value || saving.value || !schema.value) return
  const label = release ? '取消认领' : title.value
  const opinion = comment.value.trim()
  let execute: () => Promise<unknown>
  if (release) {
    execute = () => unclaimTask(taskId)
  } else if (delegated.value) {
    execute = () => resolveTask(taskId)
  } else if (needsRecipient.value) {
    if (!/^[1-9][0-9]*$/.test(recipient.value)) return ElMessage.warning('请选择接收人')
    const assign = action.value === 'delegate' ? delegateTask : transferTask
    execute = () => assign(taskId, recipient.value)
  } else {
    if (!opinion) return ElMessage.warning('请填写审批意见')
    if (action.value === 'back') {
      if (!targetKey.value) return ElMessage.warning('请选择退回节点')
      execute = () => returnTask(taskId, targetKey.value, opinion)
    } else if (action.value === 'reject') {
      execute = () => rejectTask(taskId, opinion)
    } else {
      const selected = approvers.value?.getVariables()
      if (!nodes.value || !selected) return
      const variables = { ...submissionVariables(schema.value, values.value), ...selected }
      execute = () => completeTask(taskId, opinion, variables)
    }
  }
  saving.value = true
  try {
    const confirmed = await ElMessageBox.confirm('确认' + label + '任务“' + props.task.taskName + '”吗？', '任务处理', {
      type: 'warning', confirmButtonText: label,
    }).catch(() => false)
    if (!confirmed) return
    try {
      await execute()
    } catch {
      // 并行分支的进度可能已经变化，失败后允许重新预览和选人
      if (!release && action.value === 'approve') nodes.value = undefined
      return
    }
    ElMessage.success(label + '成功')
    emit('success')
    emit('close')
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<template>
  <el-dialog :model-value="true" :title="'处理任务 · ' + task.taskName" width="min(720px, 95vw)"
    :close-on-click-modal="false" :close-on-press-escape="!saving" :show-close="!saving" @close="emit('close')">
    <section v-loading="loading" class="approval">
      <template v-if="ready && schema">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="流程">{{ task.procDefName }}</el-descriptions-item>
          <el-descriptions-item label="发起人">{{ task.startUserName || task.startUserId }}</el-descriptions-item>
        </el-descriptions>
        <FormRender v-if="schema.widgetList?.length" ref="form" v-model="values" :schema="schema"
          :disabled-all="delegated || action !== 'approve' || saving" />
        <el-alert v-if="delegated" title="归还后由原办理人继续审批" :closable="false" type="info" />
        <el-form v-else label-width="100px" :disabled="saving || loading">
          <el-form-item label="处理方式">
            <el-radio-group v-model="action">
              <el-radio-button v-for="(label, value) in actions" :key="value" :value="value">{{ label }}</el-radio-button>
            </el-radio-group>
          </el-form-item>
          <el-form-item v-if="needsRecipient" required :label="actions[action] + '给'">
            <ApproverSelect :key="action" v-model="recipient" exclude-self />
          </el-form-item>
          <el-form-item v-if="action === 'back'" required label="退回节点">
            <el-select v-model="targetKey" placeholder="选择已办理节点" no-data-text="没有可退回的节点">
              <el-option v-for="node in returnNodes" :key="node.nodeKey" :value="node.nodeKey" :label="node.nodeName || node.nodeKey" />
            </el-select>
          </el-form-item>
          <el-form-item v-if="!needsRecipient" required label="审批意见">
            <el-input v-model="comment" type="textarea" :rows="3" maxlength="500" show-word-limit placeholder="填写审批意见" />
          </el-form-item>
          <el-form-item v-if="action === 'approve' && nodes" label="下一节点">
            <NextApprovers ref="approvers" :nodes="nodes" />
          </el-form-item>
        </el-form>
      </template>
      <el-empty v-else-if="!loading" :description="detail?.status === 2 ? '任务已处理' : '任务资料加载失败'">
        <el-button v-if="!detail" @click="load">重新加载</el-button>
      </el-empty>
    </section>
    <template #footer>
      <el-button v-if="canUnclaim" type="warning" plain :disabled="saving || loading" @click="submit(true)">取消认领</el-button>
      <el-button :disabled="saving" @click="emit('close')">取消</el-button>
      <el-button v-if="!delegated && action === 'approve' && !nodes" type="primary" :disabled="!ready" :loading="loading" @click="preview">预览下一节点</el-button>
      <el-button v-else type="primary" :loading="saving" :disabled="!ready || loading || (action === 'back' && !targetKey)" @click="submit()">确认{{ title }}</el-button>
    </template>
  </el-dialog>
</template>

<style scoped>
.approval { display: grid; gap: 20px; min-height: 120px; max-height: 62vh; overflow: auto; padding: 4px 8px 0 0; }
</style>
