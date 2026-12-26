<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useId } from 'vue'
import { Download, ZoomIn, ZoomOut } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { MarkerType, VueFlow, useVueFlow, type Edge, type Node } from '@vue-flow/core'
import '@vue-flow/core/dist/style.css'
import type { FlowRecord } from '../../../../types/workflow'
import {
  connectPoints,
  edgeLabel,
  progressStatuses,
  statusNames,
  pointsToPath,
  shortName,
  type Diagram,
  type DiagramNode,
  type NodeStatus,
} from './diagram'
import { exportDiagramPng } from './diagramPng'

interface FlowNodeData extends DiagramNode {
  status: NodeStatus
  description: string
  shortLabel: string
}

interface FlowEdgeData {
  path: string
  label: string
  fullLabel: string
  labelX: number
  labelY: number
}

const props = defineProps<{
  diagram: Diagram
  records: FlowRecord[]
  status: number
}>()

const emit = defineEmits<{ select: [id: string] }>()
const statuses = computed(() => progressStatuses(props.diagram, props.records, props.status))
const exporting = ref(false)

async function download() {
  if (exporting.value) return
  exporting.value = true
  try {
    await exportDiagramPng(props.diagram, statuses.value)
  } catch (error) {
    ElMessage.error(error instanceof Error ? error.message : '导出流程图失败')
  } finally {
    exporting.value = false
  }
}

const flowId = useId()
const { viewport, dimensions, fitView, zoomTo } = useVueFlow(flowId)
const viewportEl = ref<HTMLElement>()
const minZoom = 0.2
const maxZoom = 2
const zoomPercent = computed(() => Math.round(viewport.value.zoom * 100))
const zoomedOut = computed(() => viewport.value.zoom <= minZoom)
const zoomedIn = computed(() => viewport.value.zoom >= maxZoom)

const markerEnd = {
  type: MarkerType.ArrowClosed,
  color: '#87999a',
  width: 16,
  height: 12,
}

const nodes = computed<Node<FlowNodeData>[]>(() => props.diagram.nodes.map((node) => {
  const status = statuses.value.get(node.id) ?? 'idle'
  const labelWidth = node.kind === 'userTask' ? node.width - 16 : 136
  return {
    id: node.id,
    type: 'workflow',
    position: { x: node.x, y: node.y },
    width: node.width,
    height: node.height,
    class: ['flow-node', status],
    draggable: false,
    selectable: false,
    connectable: false,
    focusable: false,
    deletable: false,
    ariaLabel: node.label,
    data: { ...node, status, description: node.label + '，' + statusNames[status], shortLabel: shortName(node.label, labelWidth) },
  }
}))

const edges = computed<Edge<FlowEdgeData>[]>(() => {
  const nodeMap = new Map(props.diagram.nodes.map((node) => [node.id, node]))
  return props.diagram.edges.map((edge) => {
    const points = edge.points.length
      ? edge.points
      : connectPoints(nodeMap.get(edge.source)!, nodeMap.get(edge.target)!)
    const label = edgeLabel(points, edge.label)
    return {
      id: edge.id,
      type: 'workflow',
      source: edge.source,
      target: edge.target,
      markerEnd,
      selectable: false,
      focusable: false,
      deletable: false,
      updatable: false,
      data: {
        path: pointsToPath(points),
        label: label.text,
        fullLabel: edge.label,
        labelX: label.x,
        labelY: label.y,
      },
    }
  })
})

function diamondPath(width: number, height: number) {
  return 'M ' + width / 2 + ' 0 L ' + width + ' ' + height / 2 + ' L ' + width / 2 + ' ' + height + ' L 0 ' + height / 2 + ' Z'
}

let fitted = false
let resizeObserver: ResizeObserver | undefined

async function runFit(force = false) {
  await nextTick()
  if (fitted && !force) return
  const element = viewportEl.value
  if (!element?.clientWidth || !element.clientHeight || !dimensions.value.width || !dimensions.value.height) return
  fitted = await fitView({ padding: 0.2, minZoom, maxZoom: 1 })
}

function initialFit() {
  void runFit()
}

function changeZoom(delta: number) {
  const next = Math.min(maxZoom, Math.max(minZoom, Math.round((viewport.value.zoom + delta) * 100) / 100))
  void zoomTo(next, { duration: 120 })
}

function resetZoom() {
  void runFit(true)
}

onMounted(() => {
  if (typeof ResizeObserver === 'undefined') return
  resizeObserver = new ResizeObserver((entries) => {
    const size = entries[0]?.contentRect
    if (!fitted && size && size.width > 0 && size.height > 0) void runFit()
  })
  if (viewportEl.value) resizeObserver.observe(viewportEl.value)
})

onBeforeUnmount(() => {
  resizeObserver?.disconnect()
})
</script>

<template>
  <div class="diagram">
    <div class="toolbar">
      <span v-for="(label, state) in statusNames" :key="state" :class="state">{{ label }}</span>
      <el-button-group>
        <el-button aria-label="缩小流程图" :icon="ZoomOut" size="small" :disabled="zoomedOut" @click="changeZoom(-0.25)" />
        <el-button aria-label="重置流程图比例" size="small" @click="resetZoom">{{ zoomPercent }}%</el-button>
        <el-button aria-label="放大流程图" :icon="ZoomIn" size="small" :disabled="zoomedIn" @click="changeZoom(0.25)" />
      </el-button-group>
      <el-button :icon="Download" size="small" :loading="exporting" aria-label="导出 PNG" @click="download">导出 PNG</el-button>
    </div>
    <div ref="viewportEl" class="viewport">
      <VueFlow
        :id="flowId"
        class="flow"
        :nodes="nodes"
        :edges="edges"
        :min-zoom="minZoom"
        :max-zoom="maxZoom"
        :nodes-draggable="false"
        :nodes-connectable="false"
        :elements-selectable="false"
        :edges-updatable="false"
        :connect-on-click="false"
        :auto-connect="false"
        :fit-view-on-init="false"
        :nodes-focusable="false"
        :edges-focusable="false"
        :disable-keyboard-a11y="true"
        :zoom-on-scroll="true"
        :zoom-on-pinch="true"
        :zoom-on-double-click="false"
        :pan-on-drag="true"
        :prevent-scrolling="true"
        :delete-key-code="null"
        :selection-key-code="false"
        role="group"
        :aria-label="diagram.name + '流程图'"
        @nodes-initialized="initialFit"
      >
        <template #node-workflow="{ data }">
          <svg
            class="node"
            :class="data.status"
            :width="data.width"
            :height="data.height"
            :viewBox="'0 0 ' + data.width + ' ' + data.height"
            role="button"
            tabindex="0"
            :aria-label="data.description"
            @click.stop="emit('select', data.id)"
            @keydown.enter.prevent.stop="emit('select', data.id)"
            @keydown.space.prevent.stop="emit('select', data.id)"
          >
            <title>{{ data.label }}</title>
            <template v-if="data.kind === 'userTask'">
              <rect :width="data.width" :height="data.height" rx="8" />
              <text :x="data.width / 2" :y="data.height / 2">{{ data.shortLabel }}</text>
            </template>
            <template v-else>
              <template v-if="data.kind.endsWith('Gateway')">
                <path class="gateway" :d="diamondPath(data.width, data.height)" vector-effect="non-scaling-stroke" />
                <text class="symbol" :x="data.width / 2" :y="data.height / 2">
                  {{ data.kind === 'exclusiveGateway' ? '×' : '+' }}
                </text>
              </template>
              <template v-else>
                <ellipse :cx="data.width / 2" :cy="data.height / 2" :rx="data.width / 2" :ry="data.height / 2" :class="{ end: data.kind === 'endEvent' }" />
                <text :x="data.width / 2" :y="data.height + 18">{{ data.shortLabel }}</text>
              </template>
            </template>
          </svg>
        </template>
        <template #edge-workflow="{ id, data, markerEnd }">
          <g class="workflow-edge">
            <path :id="id" class="vue-flow__edge-path workflow-edge-path" :d="data.path" :marker-end="markerEnd" />
            <text v-if="data.label" class="edge-label" :x="data.labelX" :y="data.labelY">
              <title>{{ data.fullLabel }}</title>{{ data.label }}
            </text>
          </g>
        </template>
      </VueFlow>
    </div>
  </div>
</template>

<style scoped>
.diagram { border: 1px solid #dce5e2; border-radius: 6px; overflow: hidden; }
.toolbar { display: flex; flex-wrap: wrap; align-items: center; gap: 12px; padding: 12px 16px; font-size: 13px; }
.toolbar span::before { display: inline-block; content: ''; width: 9px; height: 9px; border-radius: 50%; margin-right: 6px; background: var(--line); }
.el-button-group { margin-left: auto; }
.viewport { width: 100%; height: clamp(260px, 56vh, 560px); min-height: 260px; background: #f7faf9; }
.flow { width: 100%; height: 100%; background: #f7faf9; }
.flow :deep(.vue-flow__edge) { pointer-events: none; }
.idle { --line: #a5b6b7; --fill: #fff; color: #56686b; }
.active { --line: #e47f32; --fill: #fff2e5; color: #954809; }
.done { --line: #198271; --fill: #e0f5ef; color: #11675c; }
.node { display: block; overflow: visible; cursor: pointer; pointer-events: all; }
.node:hover, .node:focus-visible { filter: drop-shadow(0 2px 4px #23594e42); }
.node:focus-visible { outline: 2px solid #198271; outline-offset: 4px; }
.node rect, .node ellipse, .node .gateway { stroke: var(--line); stroke-width: 2; fill: var(--fill); }
.node .end { stroke-width: 4; }
.node text { fill: currentColor; text-anchor: middle; dominant-baseline: central; font-size: 13px; font-weight: 500; }
.node .symbol { font-size: 22px; }
.workflow-edge-path { stroke: #87999a; stroke-width: 1.5; fill: none; stroke-linejoin: round; }
.edge-label { fill: #586867; font-size: 12px; font-weight: 500; text-anchor: middle; dominant-baseline: central; paint-order: stroke; stroke: #f7faf9; stroke-width: 5px; pointer-events: none; }
@media (max-width: 720px) { .viewport { height: 36vh; } }
</style>
