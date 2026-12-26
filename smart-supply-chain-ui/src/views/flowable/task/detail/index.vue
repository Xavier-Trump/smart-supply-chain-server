<script setup lang="ts">
import { computed, ref, shallowRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Back, Refresh } from '@element-plus/icons-vue'
import { getDefinitionXml, getFlowRecord, getInstance } from '../../../../api/workflow'
import { useUserStore } from '../../../../stores/user'
import type { FlowRecord, ProcessInstance } from '../../../../types/workflow'
import { formatDateTime } from '../../../../utils/format'
import { parseDiagram, type Diagram } from './diagram'
import FlowRecords from './FlowRecords.vue'
import NodeDetails from './NodeDetails.vue'
import FlowDiagram from './FlowDiagram.vue'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const loading = ref(false)
const instance = ref<ProcessInstance>()
const diagram = shallowRef<Diagram>()
const selectedId = ref('')
const selectedNode = computed(() => diagram.value?.nodes.find(node => node.id === selectedId.value))
const records = ref<FlowRecord[]>([])
const diagramError = ref('')
const recordError = ref('')
const canRead = computed(() => userStore.hasPermission('flowable:instance:query'))
const statusNames: Record<number, string> = { 1: '运行中', 2: '已结束', 3: '已取消' }
let requestId = 0

function goBack() {
  if (window.history.state?.back) router.back()
  else router.replace(router.hasRoute('FlowMyProcess') ? { name: 'FlowMyProcess' } : '/')
}

/** 实例详情、流程图、流转记录分别鉴权，缺少一项时仍展示其余内容 */
async function load() {
  const id = ++requestId
  const instanceId = String(route.params.instanceId || '')
  loading.value = false
  instance.value = undefined
  selectedId.value = ''
  diagram.value = undefined
  records.value = []
  diagramError.value = ''
  recordError.value = ''
  if (!instanceId || !canRead.value) return
  loading.value = true
  try {
    const { data } = await getInstance(instanceId)
    if (id !== requestId || !data) return
    instance.value = data
    const canReadXml = userStore.hasPermission('flowable:definition:query')
    const canReadRecords = userStore.hasPermission('flowable:task:list')
    const [xml, history] = await Promise.allSettled([
      canReadXml ? getDefinitionXml(data.procDefId) : null,
      canReadRecords ? getFlowRecord(instanceId) : null,
    ])
    if (id !== requestId) return
    if (!canReadXml) diagramError.value = '暂无流程定义查询权限'
    else if (xml.status === 'rejected' || !xml.value?.data) diagramError.value = '流程定义加载失败'
    else {
      try {
        diagram.value = parseDiagram(xml.value.data)
      } catch (error) {
        diagramError.value = error instanceof Error ? error.message : '流程图解析失败'
      }
    }
    if (!canReadRecords) recordError.value = '暂无流转记录查询权限'
    else if (history.status === 'rejected') recordError.value = '流转记录加载失败'
    else records.value = history.value?.data?.flowList || []
  } catch {
    // 请求错误已由拦截器提示，页面保留重新加载入口
    if (id === requestId) instance.value = undefined
  } finally {
    if (id === requestId) loading.value = false
  }
}

watch(() => route.params.instanceId, load, { immediate: true })
</script>

<template>
  <section v-loading="loading" class="page">
    <div class="heading">
      <el-button :icon="Back" @click="goBack">返回</el-button>
      <h2>{{ diagram?.name || instance?.procDefId || '流程详情' }}</h2>
      <el-tag v-if="instance" :type="instance.status === 3 ? 'info' : instance.status === 2 ? 'success' : 'primary'">
        {{ statusNames[instance.status] || '未知状态' }}
      </el-tag>
      <el-button v-if="canRead" class="refresh" :icon="Refresh" :disabled="loading" @click="load">刷新</el-button>
    </div>
    <template v-if="instance">
      <dl class="summary">
        <div><dt>流程编号</dt><dd>{{ instance.id }}</dd></div>
        <div><dt>发起时间</dt><dd>{{ formatDateTime(instance.startTime) || '-' }}</dd></div>
        <div v-if="instance.endTime"><dt>结束时间</dt><dd>{{ formatDateTime(instance.endTime) }}</dd></div>
        <div v-if="instance.businessKey"><dt>业务标识</dt><dd>{{ instance.businessKey }}</dd></div>
        <div v-if="instance.deleteReason"><dt>终止原因</dt><dd>{{ instance.deleteReason }}</dd></div>
      </dl>
      <h3>流程图 <small v-if="diagram">点击节点查看详情</small></h3>
      <FlowDiagram v-if="diagram" :diagram="diagram" :records="records" :status="instance.status" @select="selectedId = $event" />
      <el-empty v-else-if="!loading" :description="diagramError" :image-size="64" />
      <NodeDetails
        v-if="diagram && selectedNode" :key="selectedNode.id"
        :node="selectedNode" :diagram="diagram" :instance="instance"
        :records="records" :record-error="recordError" @close="selectedId = ''"
      />
      <h3>流转记录</h3>
      <FlowRecords v-if="records.length" :records="records" :status="instance.status" />
      <el-empty v-else-if="!loading" :description="recordError || '暂无流转记录'" :image-size="64" />
    </template>
    <el-empty v-else-if="!loading" :description="canRead ? '流程实例不存在或加载失败' : '暂无流程实例查询权限'" />
  </section>
</template>

<style scoped>
.page { min-height: 240px; background: #fff; padding: 20px; border: 1px solid #dce5e2; border-radius: 6px; }
.heading, .summary { display: flex; align-items: center; flex-wrap: wrap; gap: 12px; }
h2, h3 { font-size: 16px; margin: 0; overflow-wrap: anywhere; }
h3 { margin: 24px 0 16px; }
small { color: #606266; font-weight: normal; margin-left: 8px; }
.refresh { margin-left: auto; }
.summary { gap: 16px 40px; margin: 20px 0; font-size: 14px; }
dt { color: #606266; }
dd { margin: 6px 0 0; overflow-wrap: anywhere; }
@media (max-width: 720px) { .page { padding: 12px; } }
</style>
