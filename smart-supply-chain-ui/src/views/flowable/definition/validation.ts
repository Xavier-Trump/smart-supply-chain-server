import type { Assignment, DesignerEdge, DesignerNode, Draft } from './designer'

type ValidationIssue = { message: string; id?: string }

const NCNAME_PATTERN = /^[\p{L}_][\p{L}\p{N}_.-]*$/u
const KEY_PATTERN_MESSAGE = '流程标识须以中文、英文或下划线开头，后续仅可包含字母、数字、下划线、点或横线'
const USER_TYPES = new Set<Assignment['userType']>(['assignee', 'candidateUsers', 'candidateGroups'])
const ASSIGNMENT_MODES = new Set<Assignment['mode']>(['fixed', 'dynamic', 'expression'])

const characterCount = (value: string) => Array.from(value).length
const locator = (id?: string) => id?.trim() ? id : undefined
const nodeLabel = (node: DesignerNode) => node.label?.trim() || node.id || '未命名节点'

function addIssue(issues: ValidationIssue[], message: string, id?: string) {
  const target = locator(id)
  issues.push(target ? { message, id: target } : { message })
}

function registerId(issues: ValidationIssue[], ids: Set<string>, id: string, kind: string) {
  if (!id.trim()) addIssue(issues, `${kind}编号不能为空`)
  else if (ids.has(id)) addIssue(issues, `${kind}编号“${id}”与其他元素编号重复`, id)
  else {
    ids.add(id)
    return true
  }
  return false
}

function validateAssignment(issues: ValidationIssue[], node: DesignerNode) {
  if (node.kind !== 'userTask' || node.multiInstance) return
  const id = locator(node.id)
  const label = nodeLabel(node)
  const assignment = node.assignment
  const report = (message: string) => addIssue(issues, `审批任务“${label}”${message}`, id)
  if (!assignment) return report('未配置审批人')
  if (!USER_TYPES.has(assignment.userType)) return report('的审批人类型无效')
  if (!ASSIGNMENT_MODES.has(assignment.mode)) return report('的分配方式无效')
  if (assignment.mode === 'dynamic') return

  const value = assignment.value || ''
  if (assignment.mode === 'expression') {
    const expression = value.trim()
    const valid = expression.startsWith('${') && expression.endsWith('}')
      && expression.slice(2, -1).trim() !== ''
    if (!valid) report('的表达式必须为非空的 \${...} 格式')
    return
  }
  if (!value.trim()) return report('的固定审批人不能为空')

  if (value.includes('，')) return report('的多个编号请用英文逗号分隔')
  const values = value.split(',')
  if (assignment.userType === 'assignee' && values.length > 1) report('的指定人员只能配置一人')
  else if (assignment.userType !== 'assignee' && values.some(item => !item.trim())) report('的候选配置不能包含空项')
}

function edgeProblem(edge: DesignerEdge, source?: DesignerNode, target?: DesignerNode) {
  if (!source || !target) {
    const missing = [!source && `起点“${edge.source}”`, !target && `终点“${edge.target}”`].filter(Boolean).join('、')
    return `连线引用了不存在的节点：${missing}`
  }
  if (edge.source === edge.target) return `节点“${nodeLabel(source)}”不能连接到自身`
  if (source.kind === 'endEvent') return `结束事件“${nodeLabel(source)}”不能作为连线起点`
  if (target.kind === 'startEvent') return `开始事件“${nodeLabel(target)}”不能作为连线终点`
  return ''
}

function traverse(starts: string[], adjacency: Map<string, Set<string>>) {
  const visited = new Set(starts)
  const queue = [...starts]
  for (let index = 0; index < queue.length; index++) {
    for (const next of adjacency.get(queue[index]!) ?? []) {
      if (visited.has(next)) continue
      visited.add(next)
      queue.push(next)
    }
  }
  return visited
}

export function validateDraft(draft: Draft): ValidationIssue[] {
  const issues: ValidationIssue[] = []
  const name = draft.name ?? ''
  if (!name.trim()) addIssue(issues, '流程名称不能为空')
  else if (characterCount(name) > 255) addIssue(issues, '流程名称不能超过255个字符')

  const key = draft.key ?? ''
  const hasKey = key.trim().length > 0
  if (!hasKey) addIssue(issues, '流程标识不能为空')
  else if (characterCount(key) > 43) addIssue(issues, '流程标识不能超过43个字符')
  else if (!NCNAME_PATTERN.test(key)) addIssue(issues, KEY_PATTERN_MESSAGE)

  const ids = new Set<string>(hasKey ? [key] : [])
  const nodeByID = new Map<string, DesignerNode>()
  let nodesUsable = true
  for (const node of draft.nodes) {
    if (registerId(issues, ids, node.id ?? '', '节点')) nodeByID.set(node.id, node)
    else nodesUsable = false
  }
  for (const edge of draft.edges) registerId(issues, ids, edge.id ?? '', '连线')

  const outgoing = new Map<string, Set<string>>()
  const incoming = new Map<string, Set<string>>()
  for (const id of nodeByID.keys()) {
    outgoing.set(id, new Set())
    incoming.set(id, new Set())
  }

  let edgesUsable = nodesUsable
  if (nodesUsable) {
    for (const edge of draft.edges) {
      const id = locator(edge.id)
      const source = nodeByID.get(edge.source)
      const target = nodeByID.get(edge.target)
      const problem = edgeProblem(edge, source, target)
      if (problem) {
        addIssue(issues, problem, id)
        edgesUsable = false
        continue
      }
      const targets = outgoing.get(edge.source)!
      if (targets.has(edge.target)) {
        addIssue(issues, '“' + nodeLabel(source!) + '”到“' + nodeLabel(target!) + '”的连线重复', id)
      }
      if (source!.kind === 'parallelGateway' && edge.condition.trim()) {
        addIssue(issues, '并行网关“' + nodeLabel(source!) + '”的出口不能设置条件', id)
      }
      targets.add(edge.target)
      incoming.get(edge.target)!.add(edge.source)
    }
  }

  const nodes = Array.from(nodeByID.values())
  const startNodes = nodes.filter(node => node.kind === 'startEvent')
  const endNodes = nodes.filter(node => node.kind === 'endEvent')
  if (nodesUsable && startNodes.length === 0) addIssue(issues, '流程必须包含一个开始事件')
  if (nodesUsable && startNodes.length > 1) addIssue(issues, '流程只能包含一个开始事件')
  if (nodesUsable && endNodes.length === 0) addIssue(issues, '流程至少需要一个结束事件')

  const graphReady = nodesUsable && edgesUsable && startNodes.length === 1 && endNodes.length > 0
  if (graphReady) {
    const reachable = traverse([startNodes[0]!.id], outgoing)
    const reachesEnd = traverse(endNodes.map(node => node.id), incoming)
    for (const node of nodes) {
      const connected = (outgoing.get(node.id)?.size ?? 0) > 0 || (incoming.get(node.id)?.size ?? 0) > 0
      if (!connected) addIssue(issues, `节点“${nodeLabel(node)}”未连接任何连线，属于孤立节点`, node.id)
      else if (!reachable.has(node.id)) addIssue(issues, `节点“${nodeLabel(node)}”无法从开始事件到达`, node.id)
      else if (!reachesEnd.has(node.id)) addIssue(issues, `节点“${nodeLabel(node)}”无法到达结束事件`, node.id)
    }
  }

  if (nodesUsable) nodes.forEach(node => validateAssignment(issues, node))
  return issues
}
