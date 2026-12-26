import { computed, shallowRef } from 'vue'
import type { DiagramNode, DiagramPoint } from '../task/detail/diagram'

export type NodeKind = DiagramNode['kind']
export const nodeLabels: Record<NodeKind, string> = {
  startEvent: '开始事件',
  userTask: '审批任务',
  exclusiveGateway: '排他网关',
  parallelGateway: '并行网关',
  endEvent: '结束事件',
}

export interface Assignment {
  userType: 'assignee' | 'candidateUsers' | 'candidateGroups'
  mode: 'fixed' | 'dynamic' | 'expression'
  value: string
}

export interface DesignerNode extends DiagramPoint {
  id: string
  kind: NodeKind
  label: string
  assignment?: Assignment
  multiInstance?: boolean
  templateId?: string
}

export interface DesignerEdge {
  id: string
  source: string
  target: string
  label: string
  condition: string
}

export interface Draft {
  key: string
  name: string
  nodes: DesignerNode[]
  edges: DesignerEdge[]
  xml?: string
}

export function nodeSize(kind: NodeKind) {
  if (kind === 'userTask') return { width: 152, height: 64 }
  const size = kind === 'startEvent' || kind === 'endEvent' ? 48 : 52
  return { width: size, height: size }
}

// 只记录业务数据，Vue Flow 的缩放、选中和节点测量不进入撤销历史
export function useDesigner(initial?: Draft) {
  const draft = shallowRef<Draft>(initial ?? { key: '', name: '未命名流程', nodes: [], edges: [] })
  const selectedId = shallowRef('')
  const node = computed(() => draft.value.nodes.find(item => item.id === selectedId.value))
  const edge = computed(() => draft.value.edges.find(item => item.id === selectedId.value))
  const source = computed(() => draft.value.nodes.find(item => item.id === edge.value?.source))
  const history = shallowRef([draft.value])
  const cursor = shallowRef(0)
  const canUndo = computed(() => cursor.value > 0)
  const canRedo = computed(() => cursor.value < history.value.length - 1)
  let sequence = 0
  let editing = ''

  // 切换流程时重置历史，避免把上一个流程的操作带入新画布
  function replace(next: Draft) {
    draft.value = next
    history.value = [next]
    cursor.value = 0
    select('')
  }

  function nextId(prefix: string) {
    const { key, nodes, edges, xml } = draft.value
    let id: string
    do {
      id = prefix + '_' + ++sequence
    } while (id === key || nodes.some(item => item.id === id) || edges.some(item => item.id === id) || xml?.includes(id))
    return id
  }

  function finishEdit() {
    editing = ''
  }

  function select(id: string) {
    finishEdit()
    selectedId.value = id
  }

  // 同一输入框连续输入只产生一次变更，新操作清除旧的重做分支
  function commit(next: Draft, field = '') {
    const merge = field && field === editing
    const entries = history.value.slice(0, cursor.value + (merge ? 0 : 1))
    entries.push(next)
    history.value = entries.slice(-101)
    cursor.value = history.value.length - 1
    draft.value = next
    editing = field
  }

  function restore(index: number) {
    finishEdit()
    cursor.value = index
    draft.value = history.value[index]!
    if (!node.value && !edge.value) selectedId.value = ''
  }

  function undo() {
    if (canUndo.value) restore(cursor.value - 1)
  }

  function redo() {
    if (canRedo.value) restore(cursor.value + 1)
  }

  function add(kind: NodeKind, point: DiagramPoint) {
    const item: DesignerNode = { id: nextId(kind), kind, label: nodeLabels[kind], ...point }
    if (kind === 'userTask') item.assignment = { userType: 'assignee', mode: 'fixed', value: '' }
    commit({ ...draft.value, nodes: [...draft.value.nodes, item] })
    select(item.id)
  }

  function canConnect(from: string, to: string) {
    if (from === to) return false
    const { nodes, edges } = draft.value
    const start = nodes.find(item => item.id === from)
    const end = nodes.find(item => item.id === to)
    if (!start || !end || start.kind === 'endEvent' || end.kind === 'startEvent') return false
    return !edges.some(line => line.source === from && line.target === to)
  }

  function connect(from: string, to: string) {
    if (!canConnect(from, to)) return
    const line = { id: nextId('flow'), source: from, target: to, label: '', condition: '' }
    commit({ ...draft.value, edges: [...draft.value.edges, line] })
    select(line.id)
  }

  function updateNode(item: DesignerNode, field = '') {
    const nodes = draft.value.nodes.map(current => current.id === item.id ? item : current)
    commit({ ...draft.value, nodes }, field)
  }

  function updateEdge(item: DesignerEdge, field: string) {
    const edges = draft.value.edges.map(current => current.id === item.id ? item : current)
    commit({ ...draft.value, edges }, field)
  }

  function move(id: string, point: DiagramPoint) {
    const item = draft.value.nodes.find(current => current.id === id)
    if (item && (item.x !== point.x || item.y !== point.y)) {
      updateNode({ ...item, x: point.x, y: point.y })
    }
    select(id)
  }

  function changeKey(key: string) {
    if (key !== draft.value.key) commit({ ...draft.value, key }, 'key')
  }

  function rename(label: string) {
    if (node.value) {
      if (node.value.label !== label) updateNode({ ...node.value, label }, 'name')
    } else if (edge.value) {
      if (edge.value.label !== label) updateEdge({ ...edge.value, label }, 'name')
    } else if (draft.value.name !== label) {
      commit({ ...draft.value, name: label }, 'name')
    }
  }

  function assign(assignment: Assignment) {
    const item = node.value
    if (!item || item.kind !== 'userTask') return
    const last = item.assignment
    const sameMode = last?.userType === assignment.userType && last.mode === assignment.mode
    if (sameMode && last.value === assignment.value) return
    updateNode({ ...item, assignment: { ...assignment } }, sameMode && assignment.mode === 'expression' ? 'expression' : '')
  }

  function condition(expression: string) {
    if (!edge.value || edge.value.condition === expression) return
    // 允许清除旧文件中的并行出口条件
    if (source.value?.kind === 'parallelGateway' && expression) return
    updateEdge({ ...edge.value, condition: expression }, 'condition')
  }

  // 点击添加和复制节点时，为连线手柄与节点下方的名称留出空间
  function occupied(kind: NodeKind, x: number, y: number) {
    const size = nodeSize(kind)
    return draft.value.nodes.some(other => {
      const box = nodeSize(other.kind)
      const top = other.y - (kind === 'userTask' ? 16 : 28)
      const bottom = other.y + box.height + (other.kind === 'userTask' ? 16 : 28)
      return x < other.x + box.width + 20 && x + size.width + 20 > other.x
        && y < bottom && y + size.height > top
    })
  }

  function duplicate() {
    const item = node.value
    if (!item) return
    const copy = { ...item, id: nextId(item.kind), x: item.x + 40, y: item.y + 80 }
    if (draft.value.xml) copy.templateId = item.templateId ?? item.id
    while (occupied(copy.kind, copy.x, copy.y)) copy.y += 80
    if (item.assignment) copy.assignment = { ...item.assignment }
    commit({ ...draft.value, nodes: [...draft.value.nodes, copy] })
    select(copy.id)
  }

  function remove() {
    const id = selectedId.value
    if (!id) return
    const nodes = draft.value.nodes.filter(item => item.id !== id)
    const edges = draft.value.edges.filter(line => line.id !== id && line.source !== id && line.target !== id)
    commit({ ...draft.value, nodes, edges })
    select('')
  }

  return {
    draft, selectedId, node, edge, source, canUndo, canRedo, select, finishEdit, replace, changeKey,
    add, occupied, canConnect, connect, move, rename, assign, condition, duplicate, remove, undo, redo,
  }
}
