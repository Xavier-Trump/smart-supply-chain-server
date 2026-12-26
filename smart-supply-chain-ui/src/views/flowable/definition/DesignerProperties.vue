<script setup lang="ts">
import { computed, ref } from 'vue'
import { listExpressions } from '../../../api/flowCatalog'
import { useUserStore } from '../../../stores/user'
import type { FlowExpression } from '../../../types/flowCatalog'
import ApproverSelect from '../ApproverSelect.vue'
import type { DesignerNode, DesignerEdge, Assignment } from './designer'
import { nodeLabels } from './designer'

type UserType = Assignment['userType']
type AssignmentMode = Assignment['mode']

const props = defineProps<{
  node?: DesignerNode
  edge?: DesignerEdge
  source?: DesignerNode
  processName: string
  processKey: string
  keyLocked: boolean
}>()

const emit = defineEmits<{
  rename: [name: string]
  assign: [assignment: Assignment]
  condition: [expression: string]
  changeKey: [value: string]
}>()

const userStore = useUserStore()
const canListExpressions = computed(() => userStore.hasPermission('system:expression:list'))

const DEFAULT_ASSIGNMENT: Assignment = {
  userType: 'assignee',
  mode: 'fixed',
  value: '',
}
const expressionItems = ref<FlowExpression[]>([])
const expressionLoading = ref(false)
let expressionRequestId = 0

const elementName = computed(() => props.node?.label ?? props.edge?.label ?? props.processName)
const currentAssignment = computed(() => props.node?.assignment ?? DEFAULT_ASSIGNMENT)

const userTypeOptions: Array<{ label: string; value: UserType }> = [
  { label: '指定人员', value: 'assignee' },
  { label: '候选人', value: 'candidateUsers' },
  { label: '候选组', value: 'candidateGroups' },
]

const modeOptions: Array<{ label: string; value: AssignmentMode }> = [
  { label: '固定配置', value: 'fixed' },
  { label: '运行时动态选择', value: 'dynamic' },
  { label: '表达式', value: 'expression' },
]

const elementType = computed(() => {
  if (props.node) return '节点'
  if (props.edge) return '连线'
  return '流程'
})

const panelBadge = computed(() => {
  if (props.node) return nodeLabels[props.node.kind]
  if (props.edge) return '顺序流'
  return '流程'
})

const isUserTask = computed(() => props.node?.kind === 'userTask')
const isMultiInstance = computed(() => Boolean(props.node?.multiInstance))
const isParallelOutgoing = computed(
  () => Boolean(props.edge) && props.source?.kind === 'parallelGateway',
)

const approvalValueLabel = computed(() => {
  if (currentAssignment.value.userType === 'assignee') return '指定人员'
  if (currentAssignment.value.userType === 'candidateUsers') return '候选人'
  return '候选组'
})

const fixedValueHint = computed(() => {
  if (currentAssignment.value.userType === 'assignee') return '选择一位固定审批人，保存对应的用户编号'
  if (currentAssignment.value.userType === 'candidateUsers') return '可选择多位候选人，任一候选人均可办理'
  return '可选择多个候选组，运行时按角色展开为候选审批人'
})

const dynamicValueHint = computed(() => {
  if (currentAssignment.value.userType === 'assignee') {
    return '运行到该节点时从流程变量 approval 读取一名审批人'
  }
  if (currentAssignment.value.userType === 'candidateUsers') {
    return '运行到该节点时从流程变量 approval 读取候选人编号'
  }
  return '运行到该节点时从流程变量 approval 读取候选组编号并按角色展开'
})

function updateKey(value: string) {
  if (!props.keyLocked) emit('changeKey', value)
}

function changeUserType(userType: UserType) {
  emit('assign', { ...currentAssignment.value, userType, value: '' })
}

function changeAssignmentMode(mode: AssignmentMode) {
  emit('assign', { ...currentAssignment.value, mode, value: '' })
}

function updateApprovalValue(value: string) {
  emit('assign', { ...currentAssignment.value, value })
}

function updateExpression(expression: string) {
  if (props.edge) emit('condition', expression)
  else updateApprovalValue(expression)
}

async function searchCatalogExpressions(keyword: string) {
  if (!canListExpressions.value) return

  const requestId = ++expressionRequestId
  expressionLoading.value = true
  try {
    const response = await listExpressions({
      pageNum: 1,
      pageSize: 30,
      name: keyword.trim(),
      expression: '',
      status: 0,
    })
    if (requestId === expressionRequestId) expressionItems.value = response.rows
  } catch {
    if (requestId === expressionRequestId) expressionItems.value = []
  } finally {
    if (requestId === expressionRequestId) expressionLoading.value = false
  }
}

function openExpressionOptions(visible: boolean) {
  if (visible) searchCatalogExpressions('')
}

function applyCatalogExpression(id: number) {
  const selected = expressionItems.value.find(item => item.id === id)
  if (selected) updateExpression(selected.expression)
}
</script>

<template>
  <aside class="properties-panel" aria-label="属性设置">
    <header class="panel-header">
      <h2>{{ elementType }}属性</h2>
      <span class="panel-badge">{{ panelBadge }}</span>
    </header>

    <el-scrollbar class="panel-scroll">
      <div class="panel-content">
        <el-form class="properties-form" label-position="top" size="small" @submit.prevent>
          <p v-if="!node && !edge" class="empty-hint">选择节点或连线可编辑对应属性</p>
          <el-form-item :label="elementType + '名称'">
            <el-input :model-value="elementName" clearable :placeholder="'请输入' + elementType + '名称'"
              :maxlength="!node && !edge ? 255 : undefined"
              @update:model-value="emit('rename', $event)" />
          </el-form-item>

          <template v-if="!node && !edge">
            <el-form-item label="流程标识">
              <el-input
                class="key-input"
                :class="{ 'is-locked': keyLocked }"
                :model-value="processKey"
                :readonly="keyLocked"
                :clearable="!keyLocked"
                maxlength="43"
                placeholder="例如 purchase_apply"
                @update:model-value="updateKey"
              />
            </el-form-item>
            <p class="field-hint">
              <template v-if="keyLocked">已有流程定义的流程标识不可修改。</template>
              以中文、字母或下划线开头，可包含中文、字母、数字、短横线和点，最长 43 个字符
            </p>
          </template>

          <p v-if="isParallelOutgoing" class="field-hint field-hint-box">
            并行网关会同时启用全部出线，本连线仅设置名称
            <template v-if="edge?.condition">
              <code class="legacy-condition">{{ edge.condition }}</code>
              <el-button link type="primary" @click="emit('condition', '')">清除原有条件</el-button>
            </template>
          </p>
          <p v-else-if="isMultiInstance" class="field-hint field-hint-box">已保留原流程的会签配置</p>
          <section v-else-if="isUserTask || edge" class="config-section">
            <h3 class="section-title">{{ edge ? '流转条件' : '审批设置' }}</h3>
            <template v-if="isUserTask">
              <el-form-item label="审批人类型">
                <el-select
                  :model-value="currentAssignment.userType"
                  popper-class="designer-properties-popper"
                  @update:model-value="changeUserType"
                >
                  <el-option
                    v-for="item in userTypeOptions"
                    :key="item.value"
                    :label="item.label"
                    :value="item.value"
                  />
                </el-select>
              </el-form-item>

              <el-form-item label="分配方式">
                <el-select
                  :model-value="currentAssignment.mode"
                  popper-class="designer-properties-popper"
                  @update:model-value="changeAssignmentMode"
                >
                  <el-option
                    v-for="item in modeOptions"
                    :key="item.value"
                    :label="item.label"
                    :value="item.value"
                  />
                </el-select>
              </el-form-item>

              <template v-if="currentAssignment.mode === 'fixed'">
                <el-form-item :label="approvalValueLabel">
                  <ApproverSelect
                    :key="currentAssignment.userType"
                    :model-value="currentAssignment.value"
                    :groups="currentAssignment.userType === 'candidateGroups'"
                    :multiple="currentAssignment.userType !== 'assignee'"
                    @update:model-value="updateApprovalValue"
                  />
                </el-form-item>
                <p class="field-hint">{{ fixedValueHint }}</p>
              </template>

              <p v-else-if="currentAssignment.mode === 'dynamic'" class="field-hint field-hint-box">
                {{ dynamicValueHint }}
              </p>
            </template>

            <template v-if="edge || currentAssignment.mode === 'expression'">
              <el-form-item :label="edge ? '条件表达式' : '表达式'">
                <div class="field-stack">
                  <el-select v-if="canListExpressions" model-value="" filterable remote
                    :loading="expressionLoading" :remote-method="searchCatalogExpressions"
                    popper-class="designer-properties-popper" placeholder="引用已启用表达式"
                    @visible-change="openExpressionOptions" @change="applyCatalogExpression">
                    <el-option v-for="item in expressionItems" :key="item.id" :label="item.name" :value="item.id">
                      <div class="expression-option">
                        <span class="expression-name">{{ item.name }}</span>
                        <code class="expression-code">{{ item.expression }}</code>
                      </div>
                    </el-option>
                  </el-select>
                  <el-input v-if="edge" class="expression-input" type="textarea" :rows="3" resize="none"
                    :model-value="edge.condition" placeholder="例如 ${days > 3}" @update:model-value="updateExpression" />
                  <el-input v-else class="expression-input" clearable :model-value="currentAssignment.value"
                    placeholder="例如 ${INITIATOR}" @update:model-value="updateExpression" />
                </div>
              </el-form-item>
              <p v-if="edge" class="field-hint">条件结果为 true 时沿该连线流转，留空表示无条件通过</p>
              <p v-else class="field-hint">表达式应返回审批人或候选组的编号</p>
            </template>
          </section>
        </el-form>
      </div>
    </el-scrollbar>
  </aside>
</template>

<style scoped>
.properties-panel {
  --el-color-primary: #0f766e;
  --el-color-primary-light-3: #3d948c;
  --el-color-primary-light-5: #71b3ad;
  --el-color-primary-light-7: #a5d1cd;
  --el-color-primary-light-8: #bfdcd9;
  --el-color-primary-light-9: #e7f2f1;
  --el-color-primary-dark-2: #0b5f59;
  display: flex;
  flex-direction: column;
  width: 100%;
  height: 100%;
  overflow: hidden;
  color: #243b39;
  background: #fff;
}

.panel-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex: 0 0 auto;
  min-height: 54px;
  padding: 14px 16px;
  border-bottom: 1px solid #e5ecea;
}

.panel-header h2 {
  margin: 0;
  color: #173f3b;
  font-size: 15px;
  font-weight: 600;
  line-height: 1.4;
}

.panel-badge {
  flex: 0 0 auto;
  padding: 2px 8px;
  color: #0b5f59;
  font-size: 12px;
  line-height: 20px;
  background: #e7f2f1;
  border: 1px solid #c7e0dd;
  border-radius: 10px;
}

.panel-scroll {
  flex: 1 1 0;
  min-height: 0;
}

.panel-content {
  padding: 16px 16px 24px;
}

.properties-form :deep(.el-form-item) {
  margin-bottom: 16px;
}

.properties-form :deep(.el-form-item:last-child) {
  margin-bottom: 0;
}

.properties-form :deep(.el-form-item__label) {
  height: auto;
  padding-bottom: 6px;
  color: #526865;
  font-size: 12px;
  line-height: 1.4;
}

.properties-form :deep(.el-select),
.properties-form :deep(.el-input) {
  width: 100%;
}

.properties-form :deep(.el-input__wrapper),
.properties-form :deep(.el-select__wrapper),
.properties-form :deep(.el-textarea__inner) {
  background: #fff;
  box-shadow: 0 0 0 1px #d5e0dd inset;
}

.properties-form :deep(.el-input__wrapper:hover),
.properties-form :deep(.el-select__wrapper:hover),
.properties-form :deep(.el-textarea__inner:hover) {
  box-shadow: 0 0 0 1px #8ab9b4 inset;
}

.properties-form :deep(.el-input__wrapper.is-focus),
.properties-form :deep(.el-select__wrapper.is-focused),
.properties-form :deep(.el-textarea__inner:focus) {
  box-shadow: 0 0 0 1px #0f766e inset;
}

.empty-hint {
  margin: 0 0 18px;
  padding: 10px 12px;
  color: #607672;
  font-size: 12px;
  line-height: 1.7;
  background: #f5f9f8;
  border-left: 3px solid #8ab9b4;
  border-radius: 0 4px 4px 0;
}

.config-section {
  padding-top: 16px;
  border-top: 1px solid #e8efed;
}

.section-title {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 0 0 14px;
  color: #173f3b;
  font-size: 13px;
  font-weight: 600;
  line-height: 1.4;
}

.section-title::before {
  width: 3px;
  height: 12px;
  background: #0f766e;
  border-radius: 2px;
  content: '';
}

.field-stack {
  display: grid;
  gap: 8px;
  width: 100%;
}

.field-hint {
  margin: -4px 0 16px;
  color: #6a7f7b;
  font-size: 12px;
  line-height: 1.65;
}

.legacy-condition {
  display: block;
  margin: 6px 0;
  overflow-wrap: anywhere;
}

.field-hint-box {
  margin: 0;
  padding: 9px 11px;
  color: #526865;
  background: #f3f8f7;
  border: 1px solid #e0ecea;
  border-radius: 4px;
}

.expression-input :deep(.el-input__inner),
.expression-input :deep(.el-textarea__inner) {
  font-family: Consolas, Monaco, monospace;
  font-size: 12px;
}

.key-input :deep(.el-input__inner) {
  font-family: Consolas, Monaco, monospace;
}

.key-input.is-locked :deep(.el-input__wrapper) {
  background: #f5f8f7;
  box-shadow: 0 0 0 1px #dce5e2 inset;
}

.expression-option {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  min-width: 0;
}

.expression-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.expression-code {
  max-width: 132px;
  overflow: hidden;
  color: #78908b;
  font-family: Consolas, Monaco, monospace;
  font-size: 11px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

:global(.designer-properties-popper) {
  --el-color-primary: #0f766e;
  --el-color-primary-light-9: #e7f2f1;
  --el-color-primary-dark-2: #0b5f59;
}
</style>
