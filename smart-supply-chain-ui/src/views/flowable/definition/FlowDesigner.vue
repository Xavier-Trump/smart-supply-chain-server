<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, useId } from 'vue'
import { onBeforeRouteLeave } from 'vue-router'
import {
  ArrowLeft, Check, CircleCheck, CopyDocument, Delete, Download, FullScreen,
  Minus, Plus, RefreshLeft, RefreshRight, Upload,
} from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  ConnectionMode, MarkerType, SmoothStepEdge, VueFlow, getTransformForBounds, isEdge, useVueFlow,
  type Connection, type Edge, type Node, type NodeDragEvent,
} from '@vue-flow/core'
import '@vue-flow/core/dist/style.css'
import { importDefinitionJson } from '../../../api/definition'
import { downloadFile } from '../../../utils/download'
import BpmnNode from './DesignerNode.vue'
import DesignerMinimap from './DesignerMinimap.vue'
import DesignerProperties from './DesignerProperties.vue'
import { parseBpmn, serializeBpmn } from './bpmn'
import { diagramBounds, nodeLabels, nodeSize, useDesigner, type DesignerNode, type Draft, type NodeKind } from './designer'
import { validateDraft } from './validation'

const props = defineProps<{ initial?: Draft }>()
const emit = defineEmits<{ close: []; saved: [] }>()
const visible = ref(true)
const canvas = ref<HTMLElement>()
const flowId = useId()
const { dimensions, viewport, screenToFlowCoordinate, zoomIn, zoomOut, zoomTo, setViewport, setCenter } = useVueFlow(flowId)
const {
  draft, selectedId, node, edge, source, canUndo, canRedo, dirty, keyLocked, markSaved,
  select, finishEdit, replace, changeKey, add, occupied, canConnect, connect, move, rename, assign,
  condition, duplicate, remove, undo, redo,
} = useDesigner(props.initial)

const fileInput = ref<HTMLInputElement>()
const saving = ref(false)
const reading = ref(false)
const busy = computed(() => saving.value || reading.value)
const checked = ref(false)
const issues = computed(() => checked.value ? validateDraft(draft.value) : [])
const status = computed(() => {
  if (saving.value) return '保存中'
  if (dirty.value) return '未保存'
  return keyLocked.value ? '已保存' : '新建流程'
})

const palette = Object.keys(nodeLabels) as NodeKind[]
const dragType = 'application/x-bpmn-node'
const gridSize = 20
const gridStyle = computed(() => {
  const { x, y, zoom } = viewport.value
  const size = gridSize * zoom
  return {
    backgroundSize: size + 'px ' + size + 'px',
    backgroundPosition: x - size / 2 + 'px ' + (y - size / 2) + 'px',
  }
})

// 画布内部的拖动和测量由 Vue Flow 处理，拖动结束后再更新草稿
const nodes = computed<Node<DesignerNode>[]>(() => draft.value.nodes.map(item => ({
  id: item.id,
  type: 'bpmn',
  ...nodeSize(item.kind),
  position: { x: item.x, y: item.y },
  data: item,
  ariaLabel: item.label || nodeLabels[item.kind],
})))

const edges = computed<Edge[]>(() => draft.value.edges.map(line => {
  const active = line.id === selectedId.value
  const color = active ? '#057c6e' : '#708988'
  const label = line.label || line.condition
  return {
    id: line.id,
    source: line.source,
    target: line.target,
    type: 'smoothstep',
    label: label.length > 24 ? label.slice(0, 23) + '…' : label,
    ariaLabel: label || '顺序流',
    labelStyle: { fill: active ? '#04685d' : '#385351', fontSize: '12px' },
    labelBgStyle: { fill: active ? '#dcf5ee' : '#ffffff' },
    labelBgBorderRadius: 4,
    labelBgPadding: [6, 4],
    interactionWidth: 20,
    markerEnd: { type: MarkerType.ArrowClosed, color },
    style: { stroke: color, strokeWidth: active ? 2.5 : 1.6 },
  }
}))

function beginDrag(event: DragEvent, kind: NodeKind) {
  if (!event.dataTransfer) return
  event.dataTransfer.setData(dragType, kind)
  event.dataTransfer.effectAllowed = 'copy'
}

function dragOver(event: DragEvent) {
  if (!event.dataTransfer?.types.includes(dragType)) return
  event.preventDefault()
  event.dataTransfer.dropEffect = 'copy'
}

/** 以光标为中心计算节点左上角，交给 Vue Flow 转换坐标并吸附网格 */
function drop(event: DragEvent) {
  const kind = palette.find(item => item === event.dataTransfer?.getData(dragType))
  if (!kind) return
  const size = nodeSize(kind)
  add(kind, screenToFlowCoordinate({
    x: event.clientX - size.width * viewport.value.zoom / 2,
    y: event.clientY - size.height * viewport.value.zoom / 2,
  }))
}

function snap(value: number) {
  return Math.round(value / gridSize) * gridSize
}

// 键盘或点击添加时从可视区域左侧依次寻找空位
function place(kind: NodeKind) {
  const bounds = canvas.value?.getBoundingClientRect()
  if (!bounds) return
  const origin = screenToFlowCoordinate({ x: bounds.left, y: bounds.top })
  const width = bounds.width / viewport.value.zoom
  const height = bounds.height / viewport.value.zoom
  const size = nodeSize(kind)
  const columns = Math.max(1, Math.floor(width / 200))
  const rows = Math.max(1, Math.floor(height / 140))
  for (let row = 0; row < rows; row++) {
    for (let column = 0; column < columns; column++) {
      const x = snap(origin.x + width * (column + 0.5) / columns - size.width / 2)
      const y = snap(origin.y + height * (row + 0.5) / rows - size.height / 2)
      if (!occupied(kind, x, y)) {
        add(kind, { x, y })
        return
      }
    }
  }
  const x = snap(origin.x + (width - size.width) / 2)
  let y = snap(origin.y + height + 40)
  while (occupied(kind, x, y)) y += 100
  add(kind, { x, y })
  requestAnimationFrame(fitCanvas)
}

function validConnection(line: Connection) {
  // Vue Flow 渲染已有连线时也会校验，不能将草稿中的连线判成重复连接
  return isEdge(line) || canConnect(line.source, line.target)
}

function endDrag({ node: moved }: NodeDragEvent) {
  move(moved.id, moved.position)
}

function fitCanvas() {
  const bounds = diagramBounds(draft.value.nodes)
  const { width, height } = dimensions.value
  if (!bounds || !width || !height) return
  void setViewport(getTransformForBounds(bounds, width, height, 0.2, 1.25, 0.22))
}

function locate(id = '') {
  select(id)
  const target = node.value ?? source.value
  if (!target) return
  const size = nodeSize(target.kind)
  void setCenter(target.x + size.width / 2, target.y + size.height / 2, { zoom: viewport.value.zoom })
}

function validate(showSuccess = false) {
  checked.value = true
  const first = issues.value[0]
  if (first) {
    locate(first.id)
    return false
  }
  checked.value = false
  if (showSuccess) ElMessage.success('流程校验通过')
  return true
}

function generateXml(source = draft.value) {
  try {
    return serializeBpmn(source)
  } catch (error) {
    ElMessage.error(error instanceof Error ? error.message : '生成 BPMN XML 失败')
  }
}

function exportXml() {
  if (!validate()) return
  const xml = generateXml()
  if (xml) downloadFile(new Blob([xml], { type: 'application/xml' }), draft.value.key + '.bpmn')
}

async function save() {
  if (busy.value || confirming.value || !validate()) return
  if (!dirty.value) {
    ElMessage.info('当前流程已保存')
    return
  }
  finishEdit()
  const submitted = draft.value
  const xml = generateXml(submitted)
  if (!xml) return
  saving.value = true
  try {
    const { data } = await importDefinitionJson({ name: submitted.name, xml })
    markSaved(submitted)
    ElMessage.success('流程已保存，当前版本 v' + data.version)
    emit('saved')
  } catch {
    // 接口错误由请求拦截器提示，保留当前草稿供重试
  } finally {
    saving.value = false
  }
}

async function importXml(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file || busy.value) return
  if (!/[.](bpmn|xml)$/i.test(file.name)) {
    ElMessage.warning('请选择 .bpmn 或 .xml 格式的文件')
    return
  }
  reading.value = true
  try {
    const next = parseBpmn(await file.text())
    if (dirty.value && !await confirmDiscard('导入将替换当前未保存的设计，确认继续吗？', '导入 XML', '替换并导入')) return
    replace(next)
    checked.value = false
    fitCanvas()
  } catch (error) {
    ElMessage.error(error instanceof Error ? error.message : '读取 BPMN 文件失败')
  } finally {
    reading.value = false
  }
}

const confirming = ref(false)
async function confirmLeave() {
  if (busy.value) return false
  if (!dirty.value) return true
  return confirmDiscard('退出后将丢弃未保存的更改，确认退出吗？', '退出流程设计', '丢弃并退出')
}

async function confirmDiscard(message: string, title: string, action: string) {
  if (confirming.value) return false
  confirming.value = true
  try {
    return await ElMessageBox.confirm(message, title, {
      confirmButtonText: action, cancelButtonText: '继续编辑', type: 'warning',
    }).then(() => true).catch(() => false)
  } finally {
    confirming.value = false
  }
}

async function close() {
  if (await confirmLeave()) visible.value = false
}

function beforeUnload(event: BeforeUnloadEvent) {
  if (dirty.value) {
    event.preventDefault()
    event.returnValue = true
  }
}

function keydown(event: KeyboardEvent) {
  if (!visible.value || confirming.value || event.defaultPrevented || event.isComposing || event.altKey) return
  const key = event.key.toLowerCase()
  const modifier = event.ctrlKey || event.metaKey
  if (modifier && key === 's') {
    event.preventDefault()
    void save()
    return
  }
  if (busy.value) return
  if (event.target instanceof Element && event.target.closest('input, textarea, select, [contenteditable], [role="combobox"]')) return
  if (modifier && key === 'z') {
    if (event.shiftKey) redo()
    else undo()
  } else if (modifier && key === 'y') redo()
  else if (modifier && key === 'd' && node.value) copySelected()
  else if (!modifier && (key === 'delete' || key === 'backspace') && selectedId.value) remove()
  else if (key === 'escape') select('')
  else return
  event.preventDefault()
}

function copySelected() {
  if (!duplicate()) return
  const copy = node.value
  if (!copy || !dimensions.value.width || !dimensions.value.height) return
  const { x, y, zoom } = viewport.value
  const left = -x / zoom
  const top = -y / zoom
  const right = (dimensions.value.width - x) / zoom
  const bottom = (dimensions.value.height - y) / zoom
  const size = nodeSize(copy.kind)
  if (copy.x < left || copy.y < top
    || copy.x + size.width > right || copy.y + size.height > bottom) {
    void setCenter(copy.x + size.width / 2, copy.y + size.height / 2, { zoom })
  }
}

onBeforeRouteLeave(confirmLeave)
onMounted(() => {
  window.addEventListener('keydown', keydown)
  window.addEventListener('beforeunload', beforeUnload)
})
onBeforeUnmount(() => {
  window.removeEventListener('keydown', keydown)
  window.removeEventListener('beforeunload', beforeUnload)
})
</script>

<template>
  <el-dialog v-model="visible" class="process-designer" title="流程设计" fullscreen append-to-body
    :show-close="false" :close-on-press-escape="false" :close-on-click-modal="false" @closed="emit('close')">
    <template #header>
      <div class="designer-header" :inert="busy">
        <el-button text :icon="ArrowLeft" @click="close">返回列表</el-button>
        <button type="button" class="document" title="编辑流程属性" @click="select('')">
          <strong :title="draft.name">{{ draft.name || '未命名流程' }}</strong>
          <span>{{ status }}</span>
        </button>
        <div class="tools">
          <el-button text :icon="RefreshLeft" :disabled="!canUndo" title="撤销 (Ctrl+Z)" aria-label="撤销" @click="undo">撤销</el-button>
          <el-button text :icon="RefreshRight" :disabled="!canRedo" title="重做 (Ctrl+Y)" aria-label="重做" @click="redo">重做</el-button>
          <el-divider direction="vertical" />
          <el-button text :icon="CopyDocument" :disabled="!node" title="复制节点 (Ctrl+D)" aria-label="复制" @click="copySelected">复制</el-button>
          <el-button text type="danger" :icon="Delete" :disabled="!selectedId" title="删除 (Delete)" aria-label="删除" @click="remove">删除</el-button>
        </div>
        <div class="actions">
          <input ref="fileInput" type="file" hidden accept=".bpmn,.xml" @change="importXml" />
          <el-button text :icon="Upload" :loading="reading" @click="fileInput?.click()">导入 XML</el-button>
          <el-button text :icon="Download" @click="exportXml">导出 XML</el-button>
          <el-button text :icon="CircleCheck" @click="validate(true)">校验</el-button>
          <el-button type="primary" :icon="Check" title="保存流程 (Ctrl+S)" :loading="saving" @click="save">保存流程</el-button>
        </div>
      </div>
    </template>
    <div class="workspace" :inert="busy">
      <aside class="palette" aria-label="节点工具箱">
        <h3>流程节点</h3>
        <button v-for="kind in palette" :key="kind" type="button" draggable="true" :data-kind="kind"
          :title="'拖入画布或点击添加' + nodeLabels[kind]" :aria-label="nodeLabels[kind]"
          @dragstart="beginDrag($event, kind)" @click="place(kind)">
          <BpmnNode :kind="kind" label="" preview />
          <span>{{ nodeLabels[kind] }}</span>
        </button>
        <p>从节点右侧拖到下一节点左侧，即可连线。</p>
        <details>
          <summary>快捷键</summary>
          <div>保存 <kbd>Ctrl+S</kbd></div>
          <div>撤销 <kbd>Ctrl+Z</kbd></div>
          <div>重做 <kbd>Ctrl+Y</kbd></div>
          <div>复制 <kbd>Ctrl+D</kbd></div>
          <div>删除 <kbd>Delete</kbd></div>
          <div>取消选择 <kbd>Esc</kbd></div>
        </details>
      </aside>
      <section ref="canvas" class="designer-canvas" :style="gridStyle" aria-label="流程画布"
        @dragover="dragOver" @drop.prevent="drop">
        <VueFlow :id="flowId" :nodes="nodes" :edges="edges" :min-zoom="0.2" :max-zoom="2"
          :connection-mode="ConnectionMode.Strict" :is-valid-connection="validConnection" :connection-radius="22"
          :snap-to-grid="true" :snap-grid="[gridSize, gridSize]" :node-drag-threshold="3"
          :delete-key-code="null" :selection-key-code="false" :multi-selection-key-code="null"
          :elements-selectable="false" :zoom-on-double-click="false" :auto-connect="false"
          @node-click="select($event.node.id)" @edge-click="select($event.edge.id)" @pane-click="select('')"
          @init="initial && fitCanvas()" @node-drag-stop="endDrag" @connect="connect($event.source, $event.target)">
          <template #node-bpmn="{ id, data }">
            <BpmnNode :kind="data.kind" :label="data.label || nodeLabels[data.kind as NodeKind]" :selected="selectedId === id" />
          </template>
          <template #edge-smoothstep="line">
            <!-- 名称或条件变化后重新测量标签，避免长文本超出原背景 -->
            <SmoothStepEdge :key="String(line.label)" v-bind="line" />
          </template>
        </VueFlow>
        <DesignerMinimap :flow-id="flowId" :nodes="draft.nodes" :edges="draft.edges" :selected-id="selectedId" />
        <div v-if="!nodes.length" class="empty">将左侧节点拖到画布，或点击节点添加</div>
        <div class="zoom">
          <el-button text :icon="Minus" aria-label="缩小" :disabled="viewport.zoom <= 0.2" @click="zoomOut()" />
          <el-button text title="恢复 100%" @click="zoomTo(1)">{{ Math.round(viewport.zoom * 100) }}%</el-button>
          <el-button text :icon="Plus" aria-label="放大" :disabled="viewport.zoom >= 2" @click="zoomIn()" />
          <el-divider direction="vertical" />
          <el-button text :icon="FullScreen" aria-label="适应画布" title="适应画布" :disabled="!nodes.length" @click="fitCanvas" />
        </div>
      </section>
      <aside class="inspector" @focusout="finishEdit">
        <div v-if="issues.length" class="issues" role="alert">
          <header>
            <strong>流程校验 · {{ issues.length }} 项待修改</strong>
            <button type="button" @click="checked = false">关闭</button>
          </header>
          <button v-for="(issue, index) in issues" :key="index" type="button" @click="locate(issue.id)">
            {{ issue.message }}
          </button>
        </div>
        <DesignerProperties :key="selectedId" :node="node" :edge="edge" :source="source" :process-name="draft.name"
          :process-key="draft.key" :key-locked="keyLocked || saving" @change-key="changeKey"
          @rename="rename" @assign="assign" @condition="condition" />
      </aside>
    </div>
  </el-dialog>
</template>

<style scoped>
:global(.el-dialog.process-designer) { padding: 0; display: flex; flex-direction: column; overflow: hidden; }
:global(.process-designer > .el-dialog__header) { padding: 0; border-bottom: 1px solid #dce5e2; }
:global(.process-designer > .el-dialog__body) { flex: 1; min-height: 0; }
.designer-header, .document, .tools, .zoom, .actions { display: flex; align-items: center; }
.designer-header { padding: 12px 18px; gap: 16px; flex-wrap: wrap; color: #213c39; }
.document { gap: 12px; min-width: 0; padding: 0 0 0 16px; border: 0; border-left: 1px solid #dce5e2; background: none; color: inherit; cursor: pointer; }
.document strong { font-size: 16px; max-width: 16vw; text-overflow: ellipsis; white-space: nowrap; overflow: hidden; }
.document span { color: #758582; font-size: 12px; }
.tools { margin-left: auto; }
.actions { gap: 4px; }
.tools .el-button, .actions .el-button, .zoom .el-button { margin: 0; }
.issues { flex: none; max-height: 36%; overflow: auto; padding: 8px 16px; border-bottom: 1px solid #efcfaa; background: #fffaf4; color: #914611; }
.issues header, details div { display: flex; justify-content: space-between; align-items: center; }
.issues button { display: block; padding: 4px 0; background: none; border: none; color: inherit; text-align: left; cursor: pointer; overflow-wrap: anywhere; }
.issues button:hover { text-decoration: underline; }
details { margin: 0 6px; font-size: 12px; color: #516c68; line-height: 2.2; }
summary { cursor: pointer; }
kbd { font-family: inherit; color: #375b54; }
.workspace { display: grid; grid-template-columns: 180px minmax(0, 1fr) 300px; height: 100%; }
.palette { padding: 22px 14px; border-right: 1px solid #dce5e2; overflow: auto; }
h3 { font-size: 15px; margin: 0 0 18px 6px; color: #243b39; }
.palette button { width: 100%; display: flex; align-items: center; gap: 12px; padding: 12px; border-radius: 6px; border: 1px solid #dce5e2; background: white; color: #2b4241; cursor: grab; margin-bottom: 10px; }
.palette button:hover { border-color: #248979; background: #f3fbf8; }
.palette button:active { cursor: grabbing; }
.palette button > * { pointer-events: none; }
.palette p { margin: 18px 6px; line-height: 1.7; font-size: 12px; color: #637d7a; }
.designer-canvas { position: relative; min-height: 0; background-color: #f6f9f9; background-image: radial-gradient(circle, #c5d4d3 1px, transparent 1.3px); }
.empty { position: absolute; width: 100%; top: 45%; padding: 12px; text-align: center; color: #58726f; pointer-events: none; }
.zoom { position: absolute; bottom: 20px; left: 16px; background: white; border: 1px solid #dae5e3; border-radius: 7px; padding: 3px; box-shadow: 0 2px 8px #1a404011; }
.zoom .el-button { padding: 6px 9px; }
.inspector { display: flex; flex-direction: column; min-height: 0; overflow: auto; border-left: 1px solid #dce5e2; }
.inspector .properties-panel { flex: 1; min-height: 0; }
.designer-canvas :deep(.vue-flow__edge) { cursor: pointer; }
.designer-canvas :deep(.vue-flow__edge-textwrapper) { cursor: pointer; pointer-events: all; }
@media (max-width: 1200px) {
  .designer-header { padding: 6px 12px; gap: 6px; }
  .tools .el-button, .actions .el-button { padding: 6px 7px; }
  .actions { margin-left: auto; }
}
@media (max-width: 960px) {
  .workspace { grid-template-columns: 66px minmax(0, 1fr) 300px; }
  .palette { padding: 16px 8px; }
  .palette button { padding: 11px; }
  .palette h3, .palette p, .palette button span, details { display: none; }
}
@media (max-width: 720px) {
  .designer-header { padding: 6px; gap: 4px; }
  .document { padding-left: 8px; }
  .tools, .actions { margin: auto; }
  .actions { gap: 0; flex-wrap: wrap; justify-content: center; }
  .actions .el-button { font-size: 12px; padding: 6px 5px; }
  .tools .el-button { padding: 6px 8px; }
  .workspace { grid-template-columns: 66px minmax(0, 1fr); grid-template-rows: minmax(200px, 1fr) minmax(130px, 35%); overflow-y: auto; }
  .inspector { grid-column: 1 / -1; border-top: 1px solid #dce5e2; }
  .zoom { bottom: 8px; left: 8px; }
}
</style>
