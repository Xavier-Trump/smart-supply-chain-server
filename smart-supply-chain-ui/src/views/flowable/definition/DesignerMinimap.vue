<script setup lang="ts">
import { computed, ref } from 'vue'
import { useVueFlow } from '@vue-flow/core'
import { nodeSize, type DesignerEdge, type DesignerNode } from './designer'

const props = defineProps<{
  nodes: DesignerNode[]
  edges: DesignerEdge[]
  flowId: string
  selectedId: string
}>()

const VIEW_PADDING = 28
const MIN_VIEW_WIDTH = 260
const MIN_VIEW_HEIGHT = 164

const board = ref<SVGSVGElement>()
const dragging = ref(false)
let activePointer: number | null = null
const { viewport, dimensions, setCenter } = useVueFlow(props.flowId)

const miniNodes = computed(() => props.nodes.map(node => ({
  ...node, ...nodeSize(node.kind), selected: node.id === props.selectedId,
})))

// 节点直接使用流程坐标，动态 viewBox 负责缩放并兼容负坐标
const viewBox = computed(() => {
  if (!miniNodes.value.length) return ''
  let minX = Infinity, maxX = -Infinity, minY = Infinity, maxY = -Infinity
  for (const node of miniNodes.value) {
    minX = Math.min(minX, node.x)
    maxX = Math.max(maxX, node.x + node.width)
    minY = Math.min(minY, node.y)
    maxY = Math.max(maxY, node.y + node.height)
  }
  const width = Math.max(maxX - minX + VIEW_PADDING * 2, MIN_VIEW_WIDTH)
  const height = Math.max(maxY - minY + VIEW_PADDING * 2, MIN_VIEW_HEIGHT)
  return `${(minX + maxX - width) / 2} ${(minY + maxY - height) / 2} ${width} ${height}`
})

const miniEdges = computed(() => {
  const nodes = new Map(miniNodes.value.map(node => [node.id, node]))
  return props.edges.flatMap(edge => {
    const source = nodes.get(edge.source)
    const target = nodes.get(edge.target)
    if (!source || !target) return []
    return [{
      id: edge.id,
      x1: source.x + source.width / 2, y1: source.y + source.height / 2,
      x2: target.x + target.width / 2, y2: target.y + target.height / 2,
    }]
  })
})

const viewportRect = computed(() => {
  const { width, height } = dimensions.value
  const { x, y, zoom } = viewport.value
  if (width <= 0 || height <= 0 || !Number.isFinite(zoom) || zoom <= 0) return null
  return { x: -x / zoom, y: -y / zoom, width: width / zoom, height: height / zoom }
})

function gatewayPoints(x: number, y: number, size: number) {
  const half = size / 2
  return `${x + half},${y} ${x + size},${y + half} ${x + half},${y + size} ${x},${y + half}`
}

// 平移只定位中心并沿用当前缩放比例
function moveToPointer(event: PointerEvent) {
  const svg = board.value
  const zoom = viewport.value.zoom
  if (!svg || typeof svg.getScreenCTM !== 'function' || typeof DOMPoint === 'undefined' || !Number.isFinite(zoom) || zoom <= 0) return
  const matrix = svg.getScreenCTM()?.inverse()
  if (!matrix) return
  const point = new DOMPoint(event.clientX, event.clientY).matrixTransform(matrix)
  void setCenter(point.x, point.y, { zoom })
}

function startPan(event: PointerEvent) {
  if (!board.value || event.button !== 0 || activePointer !== null) return
  activePointer = event.pointerId
  dragging.value = true
  if (typeof board.value.setPointerCapture === 'function') board.value.setPointerCapture(event.pointerId)
  moveToPointer(event)
}

function dragPan(event: PointerEvent) {
  if (event.pointerId === activePointer) moveToPointer(event)
}

function endPan(event: PointerEvent) {
  if (event.pointerId !== activePointer) return
  const target = board.value
  if (typeof target?.hasPointerCapture === 'function' && target.hasPointerCapture(event.pointerId)) {
    target.releasePointerCapture(event.pointerId)
  }
  activePointer = null
  dragging.value = false
}
</script>

<template>
  <div v-if="viewBox" class="designer-minimap" :class="{ 'is-dragging': dragging }">
    <svg ref="board" :viewBox="viewBox" preserveAspectRatio="xMidYMid meet" role="img" aria-label="流程小地图"
      @pointerdown.stop.prevent="startPan" @pointermove.stop.prevent="dragPan"
      @pointerup.stop.prevent="endPan" @pointercancel.stop.prevent="endPan"
      @lostpointercapture.stop="endPan">
      <line v-for="edge in miniEdges" :key="edge.id" class="mini-edge" :x1="edge.x1" :y1="edge.y1"
        :x2="edge.x2" :y2="edge.y2" vector-effect="non-scaling-stroke" />
      <g v-for="node in miniNodes" :key="node.id" class="mini-node"
        :class="{
          'is-task': node.kind === 'userTask',
          'is-event': node.kind === 'startEvent' || node.kind === 'endEvent',
          'is-selected': node.selected,
        }">
        <rect v-if="node.kind === 'userTask'" :x="node.x" :y="node.y" :width="node.width"
          :height="node.height" rx="2" vector-effect="non-scaling-stroke" />
        <circle v-else-if="node.kind === 'startEvent' || node.kind === 'endEvent'"
          :cx="node.x + node.width / 2" :cy="node.y + node.height / 2" :r="node.width / 2"
          vector-effect="non-scaling-stroke" />
        <polygon v-else :points="gatewayPoints(node.x, node.y, node.width)" vector-effect="non-scaling-stroke" />
      </g>
      <rect v-if="viewportRect" class="viewport-window" :x="viewportRect.x" :y="viewportRect.y"
        :width="viewportRect.width" :height="viewportRect.height" rx="2" vector-effect="non-scaling-stroke" />
    </svg>
  </div>
</template>

<style scoped>
.designer-minimap { position: absolute; right: 16px; bottom: 20px; z-index: 5; width: 158px; height: 100px; overflow: hidden; border: 1px solid #cfdcd9; border-radius: 8px; background: #fafcfb; box-shadow: 0 4px 14px rgba(27, 63, 57, 0.12); cursor: pointer; touch-action: none; user-select: none; }
.designer-minimap.is-dragging { cursor: grabbing; }
.designer-minimap svg { display: block; width: 100%; height: 100%; }
.mini-edge, .mini-node, .viewport-window { pointer-events: none; }
.mini-edge { stroke: #a0b3b0; stroke-width: 1; stroke-linecap: round; opacity: 0.72; }
.mini-node { fill: #91a7a4; stroke: #fafcfb; stroke-width: 1; }
.mini-node.is-event { fill: #a9bab7; }
.mini-node.is-task { fill: #70918d; }
.mini-node.is-selected { fill: #e47f32; stroke: #fff8f1; stroke-width: 1.4; }
.viewport-window { fill: rgba(25, 130, 113, 0.11); stroke: #168573; stroke-width: 1.4; }
@media (max-width: 900px) { .designer-minimap { right: 10px; bottom: 10px; } }
@media (max-width: 720px), (max-height: 480px) { .designer-minimap { display: none; } }
</style>
