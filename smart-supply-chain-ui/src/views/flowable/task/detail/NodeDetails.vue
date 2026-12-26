<script setup lang="ts">
import { computed, ref, shallowRef, watch } from 'vue'
import { getTaskForm } from '../../../../api/workflow'
import FormRender from '../../../../components/formRender/FormRender.vue'
import type { FormModel, FormSchema } from '../../../../components/formRender/types'
import { useUserStore } from '../../../../stores/user'
import type { FlowRecord, ProcessInstance } from '../../../../types/workflow'
import { formatDateTime } from '../../../../utils/format'
import { initialValues } from '../../formVariables'
import { nodeNames, type Diagram, type DiagramNode } from './diagram'
import FlowRecords from './FlowRecords.vue'

const props = defineProps<{
  node: DiagramNode
  diagram: Diagram
  instance: ProcessInstance
  records: FlowRecord[]
  recordError: string
}>()
const emit = defineEmits<{ close: [] }>()
const userStore = useUserStore()
const visible = ref(true)
const canRead = computed(() => userStore.hasPermission('flowable:form:query'))
const visits = computed(() => props.records.filter(row => row.activityId === props.node.id))
const outgoing = computed(() => {
  const labels = new Map(props.diagram.nodes.map(node => [node.id, node.label]))
  return props.diagram.edges.filter(edge => edge.source === props.node.id)
    .map(edge => ({ ...edge, name: labels.get(edge.target) }))
})

// 表单变量按实例保存，优先使用待办编号，其次使用最近一次已办活动编号
const taskId = computed(() => {
  if (props.node.kind !== 'userTask' || props.recordError || !canRead.value) return
  let latest: FlowRecord | undefined
  for (const row of visits.value) {
    if (!row.finishTime && props.instance.status === 1) return row.taskId
    if (row.finishTime && (!latest?.finishTime || Date.parse(row.finishTime) > Date.parse(latest.finishTime))) latest = row
  }
  return latest?.taskId
})
const form = shallowRef<{ schema: FormSchema; values: FormModel }>()
const loading = ref(false)
const failed = ref(false)
const retry = ref(0)

watch([taskId, retry], async ([id], _, onCleanup) => {
  form.value = undefined
  failed.value = false
  loading.value = !!id
  if (!id) return
  let stale = false
  onCleanup(() => { stale = true })
  try {
    const { data } = await getTaskForm(id)
    if (stale) return
    const { formJson, ...variables } = data
    const values = initialValues(formJson, variables, true)
    if (Object.keys(values).length) form.value = { schema: formJson, values }
  } catch {
    if (!stale) failed.value = true
  } finally {
    if (!stale) loading.value = false
  }
}, { immediate: true })
</script>

<template>
  <el-drawer v-model="visible" append-to-body size="min(460px, 100vw)" :title="node.label" @closed="emit('close')">
    <div class="details">
      <el-tag type="info">{{ nodeNames[node.kind] }}</el-tag>
      <span class="identifier">{{ node.id }}</span>
      <template v-if="node.kind === 'userTask'">
        <h3>审批记录</h3>
        <p v-if="recordError || !visits.length">{{ recordError || '暂无审批记录' }}</p>
        <template v-else>
          <FlowRecords :records="visits" :status="instance.status" />
          <h3>当前流程表单</h3>
          <p v-if="!canRead">暂无表单查询权限</p>
          <p v-else-if="loading">表单加载中…</p>
          <p v-else-if="failed">表单加载失败 <el-button link type="primary" @click="retry++">重试</el-button></p>
          <FormRender v-else-if="form" :schema="form.schema" :model-value="form.values" disabled-all />
          <p v-else>暂无可查看的表单字段</p>
        </template>
      </template>
      <p v-else-if="node.kind === 'startEvent'">发起时间　{{ formatDateTime(instance.startTime) || '-' }}</p>
      <p v-else-if="node.kind === 'endEvent'">实例结束时间　{{ formatDateTime(instance.endTime) || '-' }}</p>
      <template v-if="outgoing.length && node.kind !== 'userTask'">
        <h3>后续节点</h3>
        <p v-for="edge in outgoing" :key="edge.id">{{ edge.name }} <span v-if="edge.label">（{{ edge.label }}）</span></p>
      </template>
    </div>
  </el-drawer>
</template>

<style scoped>
.details { overflow-wrap: anywhere; font-size: 14px; }
.identifier { margin-left: 10px; color: #606266; }
.details :deep(.el-form) { --el-disabled-text-color: #475b5c; }
h3 { font-size: 16px; margin: 24px 0 16px; }
p { color: #606266; line-height: 1.6; }
</style>
