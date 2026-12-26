import type { FlowRecord } from '../../../../types/workflow'

export const nodeNames = {
  startEvent: '开始',
  endEvent: '结束',
  userTask: '审批',
  exclusiveGateway: '排他网关',
  parallelGateway: '并行网关',
}

type NodeKind = keyof typeof nodeNames
export interface DiagramPoint { x: number; y: number }

export interface DiagramNode extends DiagramPoint {
  id: string
  kind: NodeKind
  label: string
  width: number
  height: number
}

interface DiagramEdge {
  id: string
  source: string
  target: string
  label: string
  points: DiagramPoint[]
}

export interface Diagram {
  name: string
  nodes: DiagramNode[]
  edges: DiagramEdge[]
}

/** 按局部名读取坐标，适配不同建模工具使用的命名空间前缀 */
function readPoint(element: Element): DiagramPoint | undefined {
  const x = Number.parseFloat(element.getAttribute('x') || '')
  const y = Number.parseFloat(element.getAttribute('y') || '')
  if (Number.isFinite(x) && Number.isFinite(y)) return { x, y }
}

function readLayout(doc: Document, nodes: DiagramNode[], edges: DiagramEdge[]) {
  const bounds = new Map<string, Element>()
  for (const shape of doc.getElementsByTagNameNS('*', 'BPMNShape')) {
    const box = shape.getElementsByTagNameNS('*', 'Bounds')[0]
    if (box) bounds.set(shape.getAttribute('bpmnElement') || '', box)
  }
  // 缺少任一节点坐标时整体重排，避免混用两个坐标系
  const positions = nodes.map(({ id }) => {
    const box = bounds.get(id)
    if (!box) return
    const point = readPoint(box)
    const width = Number(box.getAttribute('width'))
    const height = Number(box.getAttribute('height'))
    if (point && width > 0 && height > 0 && Number.isFinite(width + height)) {
      return { ...point, width, height }
    }
  })
  if (positions.some((position) => !position)) return false
  nodes.forEach((node, index) => Object.assign(node, positions[index]))

  const byId = new Map(edges.map((edge) => [edge.id, edge]))
  for (const line of doc.getElementsByTagNameNS('*', 'BPMNEdge')) {
    const edge = byId.get(line.getAttribute('bpmnElement') || '')
    if (!edge) continue
    const points = Array.from(line.getElementsByTagNameNS('*', 'waypoint'), readPoint)
    if (points.length >= 2 && points.every((point) => point !== undefined)) edge.points = points
  }
  return true
}

/** 按最长前置路径分层，让汇合节点排在所有分支之后 */
function autoLayout(nodes: DiagramNode[], edges: DiagramEdge[]) {
  const outgoing = new Map<string, string[]>()
  const incoming = new Map<string, number>()
  for (const edge of edges) {
    const list = outgoing.get(edge.source) || []
    list.push(edge.target)
    outgoing.set(edge.source, list)
    incoming.set(edge.target, (incoming.get(edge.target) || 0) + 1)
  }
  const levels = new Map<string, number>()
  const columns: DiagramNode[][] = []
  const ready = new Set(nodes.filter((node) => !incoming.has(node.id)).map((node) => node.id))
  const waiting = new Set<string>()
  const remaining = new Set(nodes.map((node) => node.id))
  while (remaining.size) {
    // 剩下的节点形成环路时，优先从已到达的分支继续，每个节点只处理一次
    const id = ready.values().next().value ?? waiting.values().next().value ?? remaining.values().next().value!
    ready.delete(id)
    waiting.delete(id)
    remaining.delete(id)
    for (const target of outgoing.get(id) || []) {
      if (!remaining.has(target)) continue
      levels.set(target, Math.max(levels.get(target) || 0, (levels.get(id) || 0) + 1))
      incoming.set(target, incoming.get(target)! - 1)
      if (incoming.get(target)) waiting.add(target)
      else ready.add(target)
    }
  }
  for (const node of nodes) {
    const level = levels.get(node.id) || 0
    const column = columns[level] ??= []
    column.push(node)
  }
  columns.forEach((column, level) => {
    column.forEach((node, index) => {
      node.x = level * 198 - node.width / 2
      node.y = (index - (column.length - 1) / 2) * 122 - node.height / 2
    })
  })
}

/** 只提取引擎支持的主流程元素，XML 内容一律作为文本展示 */
export function parseBpmnDocument(xml: string) {
  if (/<!DOCTYPE/i.test(xml)) throw new Error('流程定义包含不支持的文档类型')
  const doc = new DOMParser().parseFromString(xml, 'application/xml')
  if (doc.getElementsByTagNameNS('*', 'parsererror').length) {
    throw new Error('无法解析流程定义')
  }
  return doc
}

export function parseDiagram(xml: string | Document): Diagram {
  const doc = typeof xml === 'string' ? parseBpmnDocument(xml) : xml
  const process = Array.from(doc.documentElement.children).find((item) => item.localName === 'process')
  if (!process) throw new Error('无法解析流程定义')
  const nodes: DiagramNode[] = []
  const edges: DiagramEdge[] = []
  const ids = new Set<string>()
  for (const item of process.children) {
    const id = item.getAttribute('id') || ''
    const name = item.getAttribute('name') || ''
    if (item.localName === 'sequenceFlow') {
      edges.push({
        id: id || 'flow-' + edges.length,
        source: item.getAttribute('sourceRef') || '',
        target: item.getAttribute('targetRef') || '',
        label: name || item.getElementsByTagNameNS('*', 'conditionExpression')[0]?.textContent?.trim() || '',
        points: [],
      })
      continue
    }
    if (!Object.hasOwn(nodeNames, item.localName)) continue
    if (!id || ids.has(id)) throw new Error('流程节点编号缺失或重复')
    ids.add(id)
    const kind = item.localName as NodeKind
    nodes.push({
      id, kind, label: name || nodeNames[kind], x: 0, y: 0,
      width: kind === 'userTask' ? 136 : 42,
      height: kind === 'userTask' ? 56 : 42,
    })
  }
  if (!nodes.length) throw new Error('流程定义缺少可显示的节点')
  if (edges.some((line) => !ids.has(line.source) || !ids.has(line.target))) {
    throw new Error('流程连线包含无法识别的节点')
  }
  if (!readLayout(doc, nodes, edges)) autoLayout(nodes, edges)
  return { name: process.getAttribute('name') || process.getAttribute('id') || '', nodes, edges }
}

/** 同一节点可多次办理，进行中的任务优先于历史记录 */
export function nodeStatus(node: DiagramNode, records: FlowRecord[], status: number) {
  if (node.kind === 'startEvent') return 'done'
  if (node.kind === 'endEvent' && status === 2) return 'done'
  const visits = records.filter((row) => row.activityId === node.id)
  if (status === 1 && visits.some((row) => !row.finishTime)) return 'active'
  return visits.some((row) => row.finishTime) ? 'done' : 'idle'
}

export type NodeStatus = ReturnType<typeof nodeStatus>
export const statusNames: Record<NodeStatus, string> = { done: '已流转', active: '办理中', idle: '其他节点' }

/** 流转记录按审批节点返回，只有入口唯一时才能沿已知路径回溯网关 */
export function progressStatuses(diagram: Diagram, records: FlowRecord[], status: number) {
  const visits = new Map<string, FlowRecord[]>()
  for (const record of records) {
    const list = visits.get(record.activityId) ?? []
    list.push(record)
    visits.set(record.activityId, list)
  }

  const statuses = new Map<string, NodeStatus>()
  const gateways = new Set<string>()
  const reached: string[] = []
  const ends = diagram.nodes.filter(node => node.kind === 'endEvent')
  for (const node of diagram.nodes) {
    // 实例结束并不能说明每个排他分支的结束事件都执行过
    const ambiguousEnd = node.kind === 'endEvent' && ends.length > 1
    const state = ambiguousEnd ? 'idle' : nodeStatus(node, visits.get(node.id) ?? [], status)
    statuses.set(node.id, state)
    if (node.kind.endsWith('Gateway')) gateways.add(node.id)
    if (state !== 'idle') reached.push(node.id)
  }

  const predecessor = new Map<string, string | null>()
  for (const { source, target } of diagram.edges) {
    predecessor.set(target, predecessor.has(target) ? null : source)
  }
  while (reached.length) {
    const previous = predecessor.get(reached.pop()!)
    if (!previous || !gateways.has(previous) || statuses.get(previous) !== 'idle') continue
    statuses.set(previous, 'done')
    reached.push(previous)
  }
  return statuses
}

export function shortName(label: string, width: number) {
  const max = Math.max(2, Math.floor(width / 13))
  return label.length > max ? label.slice(0, max - 1) + '…' : label
}

/** 无连线坐标时从节点边界连线，回退路径从上方绕行 */
export function connectPoints(from: DiagramNode, to: DiagramNode): DiagramPoint[] {
  const start = { x: from.x + from.width, y: from.y + from.height / 2 }
  const end = { x: to.x, y: to.y + to.height / 2 }
  if (start.x < end.x) {
    const x = (start.x + end.x) / 2
    return [start, { x, y: start.y }, { x, y: end.y }, end]
  }
  const x = to.x + to.width / 2
  const y = Math.min(from.y, to.y) - 30
  return [start, { x: start.x + 24, y: start.y }, { x: start.x + 24, y }, { x, y }, { x, y: to.y }]
}

export function pointsToPath(points: DiagramPoint[]) {
  return points.map((point, index) => (index ? 'L' : 'M') + ' ' + point.x + ' ' + point.y).join(' ')
}

/** 分支标签沿进入目标节点的线段排布，避免堆在网关出口 */
export function edgeLabel(points: DiagramPoint[], label: string) {
  if (points.length < 2) return { text: '', x: 0, y: 0 }
  const before = points[points.length - 2]!
  const end = points[points.length - 1]!
  const horizontal = before.y === end.y
  return {
    text: shortName(label, horizontal ? Math.max(52, end.x - before.x) : 78),
    x: (before.x + end.x) / 2,
    y: (before.y + end.y) / 2 - 10,
  }
}
