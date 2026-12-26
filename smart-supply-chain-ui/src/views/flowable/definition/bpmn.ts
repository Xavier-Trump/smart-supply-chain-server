import { connectPoints, parseBpmnDocument, parseDiagram } from '../task/detail/diagram'
import { nodeLabels, nodeSize, type Assignment, type DesignerNode, type Draft } from './designer'

const model = 'http://www.omg.org/spec/BPMN/20100524/MODEL'
const flowable = 'http://flowable.org/bpmn'
const bpmndi = 'http://www.omg.org/spec/BPMN/20100524/DI'
const dc = 'http://www.omg.org/spec/DD/20100524/DC'
const di = 'http://www.omg.org/spec/DD/20100524/DI'
const xsi = 'http://www.w3.org/2001/XMLSchema-instance'
const assignmentTypes = ['assignee', 'candidateUsers', 'candidateGroups'] as const

function children(parent: Element, name: string) {
  return Array.from(parent.children).filter(child => child.localName === name)
}

// 旧版流程既有无前缀属性，也有使用不同命名空间前缀的 Flowable 属性
function attribute(element: Element, name: string) {
  return Array.from(element.attributes).find(attr => attr.localName === name)?.value ?? ''
}

function readAssignment(task: Element): Assignment {
  const type = attribute(task, 'userType')
  const userType = assignmentTypes.find(item => item === type)
    ?? (attribute(task, 'candidateGroups') ? 'candidateGroups' : attribute(task, 'candidateUsers') ? 'candidateUsers' : 'assignee')
  if (attribute(task, 'dataType') === 'dynamic') return { userType, mode: 'dynamic', value: '' }
  const value = attribute(task, userType).trim()
  const mode = value.startsWith('${') && value.endsWith('}') ? 'expression' : 'fixed'
  return { userType, mode, value }
}

function readProcess(doc: Document) {
  const processes = children(doc.documentElement, 'process')
  if (doc.documentElement.localName !== 'definitions' || processes.length !== 1) {
    throw new Error('流程设计器需要包含单个流程的 BPMN 文件')
  }
  const process = processes[0]!
  const ids = new Set<string>()
  for (const item of doc.querySelectorAll('[id]')) {
    const id = item.getAttribute('id')!
    if (!id || ids.has(id)) throw new Error('流程元素编号为空或重复：' + id)
    ids.add(id)
  }
  for (const child of process.children) {
    if (Object.hasOwn(nodeLabels, child.localName)) continue
    if (['documentation', 'extensionElements', 'property', 'ioSpecification'].includes(child.localName)) continue
    if (child.localName !== 'sequenceFlow') throw new Error('暂不支持编辑流程元素：' + child.localName)
  }
  // 部分旧文件的顺序流未指定编号，补齐后才能在画布上独立选中
  let sequence = 0
  for (const flow of children(process, 'sequenceFlow')) {
    if (flow.hasAttribute('id')) continue
    let id: string
    do { id = 'flow_' + ++sequence } while (ids.has(id))
    flow.setAttribute('id', id)
    ids.add(id)
  }
  return process
}

/** 与详情图共用布局和缺失坐标的回退算法，单独读取可编辑的名称、审批配置和条件 */
export function parseBpmn(xml: string): Draft {
  const doc = parseBpmnDocument(xml)
  const process = readProcess(doc)
  const graph = parseDiagram(doc)
  const items = new Map(Array.from(process.children, item => [item.getAttribute('id'), item]))
  const nodes = graph.nodes.map(({ id, kind, x, y }) => {
    const item = items.get(id)!
    const node: DesignerNode = { id, kind, x, y, label: item.getAttribute('name') || '' }
    if (kind === 'userTask') {
      node.assignment = readAssignment(item)
      if (children(item, 'multiInstanceLoopCharacteristics').length) node.multiInstance = true
    }
    return node
  })
  const edges = graph.edges.map(({ id, source, target }) => {
    const item = items.get(id)!
    const label = item.getAttribute('name') || ''
    const condition = children(item, 'conditionExpression')[0]?.textContent?.trim() || ''
    return { id, source, target, label, condition }
  })
  return { key: process.getAttribute('id') || '', name: graph.name, nodes, edges, xml }
}

function append(parent: Element, namespace: string | null, name: string, attrs: Record<string, string | number> = {}) {
  const element = parent.ownerDocument.createElementNS(namespace, name)
  for (const [key, value] of Object.entries(attrs)) element.setAttribute(key, String(value))
  parent.appendChild(element)
  return element
}

function createDocument() {
  const doc = document.implementation.createDocument(model, 'definitions')
  const root = doc.documentElement
  root.setAttribute('targetNamespace', 'http://flowable.org/processdef')
  for (const [name, url] of Object.entries({ flowable, bpmndi, dc, di, xsi })) {
    root.setAttributeNS('http://www.w3.org/2000/xmlns/', 'xmlns:' + name, url)
  }
  append(root, model, 'process', { isExecutable: 'true' })
  return doc
}

function writeAssignment(task: Element, assignment: Assignment) {
  const { userType, mode, value } = assignment
  const previous = readAssignment(task)
  if (previous.userType === userType && previous.mode === mode && previous.value === value) return
  const fields = new Set(['userType', 'dataType', 'expId', ...assignmentTypes])
  for (const attr of Array.from(task.attributes)) {
    if (fields.has(attr.localName)) task.removeAttributeNode(attr)
  }
  task.setAttributeNS(flowable, 'flowable:userType', userType)
  task.setAttributeNS(flowable, 'flowable:dataType', mode === 'dynamic' ? 'dynamic' : 'fixed')
  if (mode !== 'dynamic') task.setAttributeNS(flowable, 'flowable:' + userType, value.trim())
}

function writeLayout(doc: Document, draft: Draft, originalKey: string) {
  const root = doc.documentElement
  const diagram = children(root, 'BPMNDiagram')[0] ?? append(root, bpmndi, 'bpmndi:BPMNDiagram')
  const plane = children(diagram, 'BPMNPlane')[0] ?? append(diagram, bpmndi, 'bpmndi:BPMNPlane')
  if (!plane.hasAttribute('bpmnElement') || plane.getAttribute('bpmnElement') === originalKey) {
    plane.setAttribute('bpmnElement', draft.key)
  }
  const nodes = new Map(draft.nodes.map(node => [node.id, { ...node, ...nodeSize(node.kind) }]))
  const elements = new Map(Array.from(plane.children, item => [item.getAttribute('bpmnElement'), item]))
  const moved = new Set<string>()
  for (const node of nodes.values()) {
    const shape = elements.get(node.id) ?? append(plane, bpmndi, 'bpmndi:BPMNShape', { bpmnElement: node.id })
    const bounds = children(shape, 'Bounds')[0] ?? append(shape, dc, 'dc:Bounds')
    const { x, y, width, height } = node
    const samePosition = bounds.hasAttribute('x') && bounds.hasAttribute('y')
      && Number(bounds.getAttribute('x')) === x && Number(bounds.getAttribute('y')) === y
    const oldWidth = Number(bounds.getAttribute('width'))
    const oldHeight = Number(bounds.getAttribute('height'))
    if (samePosition && oldWidth > 0 && oldHeight > 0 && Number.isFinite(oldWidth + oldHeight)) {
      node.width = oldWidth
      node.height = oldHeight
    } else {
      moved.add(node.id)
      for (const [name, value] of Object.entries({ x, y, width, height })) bounds.setAttribute(name, String(value))
    }
  }
  for (const edge of draft.edges) {
    const line = elements.get(edge.id) ?? append(plane, bpmndi, 'bpmndi:BPMNEdge', { bpmnElement: edge.id })
    const points = children(line, 'waypoint')
    if (points.length >= 2 && !moved.has(edge.source) && !moved.has(edge.target)) continue
    for (const point of points) point.remove()
    const from = nodes.get(edge.source)
    const to = nodes.get(edge.target)
    if (!from || !to) throw new Error('连线缺少起点或终点：' + edge.id)
    const label = children(line, 'BPMNLabel')[0]
    for (const { x, y } of connectPoints(from, to)) {
      const point = append(line, di, 'di:waypoint', { x, y })
      if (label) line.insertBefore(point, label)
    }
  }
}

/** 基于原文档更新画布管理的元素，保留表单、会签、监听器及未改动连线的折点 */
export function serializeBpmn(draft: Draft) {
  const doc = draft.xml ? parseBpmnDocument(draft.xml) : createDocument()
  const process = readProcess(doc)
  const originalKey = process.getAttribute('id') || ''
  const prefix = process.prefix ? process.prefix + ':' : ''
  const create = (parent: Element, name: string) => append(parent, process.namespaceURI, prefix + name)
  process.setAttribute('id', draft.key)
  process.setAttribute('name', draft.name)
  const items = new Map(Array.from(process.children, item => [item.getAttribute('id'), item]))
  const kept = new Set([...draft.nodes, ...draft.edges].map(item => item.id))
  const removed = new Set<string>()
  for (const [id, item] of items) {
    if (!id || kept.has(id)) continue
    if (item.localName === 'sequenceFlow' || Object.hasOwn(nodeLabels, item.localName)) {
      item.remove()
      removed.add(id)
    }
  }
  for (const item of doc.querySelectorAll('[bpmnElement]')) {
    if (removed.has(item.getAttribute('bpmnElement')!)) item.remove()
  }
  for (const node of draft.nodes) {
    let item = items.get(node.id)
    const template = node.templateId && items.get(node.templateId)
    if (!item && template) {
      item = template.cloneNode(true) as Element
      process.appendChild(item)
      for (const child of item.querySelectorAll('[id]')) child.setAttribute('id', node.id + '_' + child.id)
    }
    item ??= create(process, node.kind)
    item.setAttribute('id', node.id)
    item.setAttribute('name', node.label)
    if (node.assignment && !node.multiInstance) writeAssignment(item, node.assignment)
    // 引擎按顺序流的两端建立引用，清除旧文件中已失效的引用
    for (const ref of [...children(item, 'incoming'), ...children(item, 'outgoing')]) {
      if (template || removed.has(ref.textContent?.trim() || '')) ref.remove()
    }
    if (template || removed.has(item.getAttribute('default') || '')) item.removeAttribute('default')
  }
  for (const edge of draft.edges) {
    const item = items.get(edge.id) ?? create(process, 'sequenceFlow')
    item.setAttribute('id', edge.id)
    item.setAttribute('sourceRef', edge.source)
    item.setAttribute('targetRef', edge.target)
    item.setAttribute('name', edge.label)
    const existing = children(item, 'conditionExpression')[0]
    if (!edge.condition.trim()) existing?.remove()
    else if (existing?.textContent?.trim() !== edge.condition.trim()) {
      const condition = existing ?? create(item, 'conditionExpression')
      condition.setAttributeNS(xsi, 'xsi:type', prefix + 'tFormalExpression')
      condition.textContent = edge.condition.trim()
    }
  }
  writeLayout(doc, draft, originalKey)
  return new XMLSerializer().serializeToString(doc)
}
