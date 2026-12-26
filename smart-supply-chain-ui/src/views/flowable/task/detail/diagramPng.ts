import {
  connectPoints,
  edgeLabel,
  shortName,
  statusNames,
  type NodeStatus,
  type Diagram,
  type DiagramNode,
  type DiagramPoint,
} from './diagram'
import { downloadFile } from '../../../../utils/download'

const EXPORT_SCALE = 2
const MAX_CANVAS_SIDE = 8192
const MAX_CANVAS_PIXELS = 24_000_000
const CANVAS_PADDING = 32
const HEADER_HEIGHT = 72
const MIN_CANVAS_WIDTH = 600
const FONT_FAMILY = 'Inter, "Microsoft YaHei", sans-serif'
const BACKGROUND = '#f7faf9'

const STATUS_STYLES = {
  done: { line: '#198271', fill: '#e0f5ef', color: '#11675c' },
  active: { line: '#e47f32', fill: '#fff2e5', color: '#954809' },
  idle: { line: '#a5b6b7', fill: '#ffffff', color: '#56686b' },
} as const

const LEGEND = Object.keys(statusNames) as NodeStatus[]

function cleanText(value: string) {
  return value.replace(/[\u0000-\u001f\u007f]+/g, ' ').replace(/\s+/g, ' ').trim()
}

function nodeLabel(node: DiagramNode) {
  const label = cleanText(node.label)
  if (!label) return ''
  return shortName(label, node.kind === 'userTask' ? node.width - 16 : 136)
}

function fitText(context: CanvasRenderingContext2D, text: string, maxWidth: number) {
  if (context.measureText(text).width <= maxWidth) return text
  const characters = Array.from(text)
  while (characters.length) {
    characters.pop()
    const candidate = characters.join('') + '…'
    if (context.measureText(candidate).width <= maxWidth) return candidate
  }
  return ''
}

function pngFilename(name: string) {
  let stem = Array.from(
    cleanText(name)
      .replace(/[<>:"/\\|?*]+/g, '_')
      .replace(/_+/g, '_')
      .replace(/[. ]+$/g, ''),
  ).slice(0, 80).join('').replace(/[. ]+$/g, '')
  if (!stem || !stem.replace(/[_.]/g, '')) stem = '流程图'
  if (/^(con|prn|aux|nul|com[1-9]|lpt[1-9])(?:\.|$)/i.test(stem)) stem = '_' + stem
  return stem + '.png'
}

function roundedRectPath(
  context: CanvasRenderingContext2D,
  x: number,
  y: number,
  width: number,
  height: number,
  radius: number,
) {
  const r = Math.min(radius, width / 2, height / 2)
  context.beginPath()
  context.moveTo(x + r, y)
  context.lineTo(x + width - r, y)
  context.quadraticCurveTo(x + width, y, x + width, y + r)
  context.lineTo(x + width, y + height - r)
  context.quadraticCurveTo(x + width, y + height, x + width - r, y + height)
  context.lineTo(x + r, y + height)
  context.quadraticCurveTo(x, y + height, x, y + height - r)
  context.lineTo(x, y + r)
  context.quadraticCurveTo(x, y, x + r, y)
  context.closePath()
}

function drawArrow(context: CanvasRenderingContext2D, points: DiagramPoint[]) {
  const tip = points[points.length - 1]!
  let before: DiagramPoint | undefined
  for (let index = points.length - 2; index >= 0; index--) {
    const point = points[index]!
    if (point.x !== tip.x || point.y !== tip.y) {
      before = point
      break
    }
  }
  if (!before) return

  const angle = Math.atan2(tip.y - before.y, tip.x - before.x)
  const length = 9
  const halfWidth = 4.5
  const cos = Math.cos(angle)
  const sin = Math.sin(angle)
  context.beginPath()
  context.moveTo(tip.x, tip.y)
  context.lineTo(tip.x - length * cos + halfWidth * sin, tip.y - length * sin - halfWidth * cos)
  context.lineTo(tip.x - length * cos - halfWidth * sin, tip.y - length * sin + halfWidth * cos)
  context.closePath()
  context.fillStyle = '#87999a'
  context.fill()
}

function diagramEdges(diagram: Diagram) {
  const nodesById = new Map(diagram.nodes.map(node => [node.id, node]))
  return diagram.edges.map(edge => {
    // 优先使用 BPMN DI 坐标，缺失时沿用现有回退连线
    let points = edge.points
    if (!points.length) {
      const source = nodesById.get(edge.source)
      const target = nodesById.get(edge.target)
      if (!source || !target) throw new Error('流程图连线缺少对应的节点')
      points = connectPoints(source, target)
    }
    if (points.length < 2 || points.some(point => !Number.isFinite(point.x) || !Number.isFinite(point.y))) {
      throw new Error('流程图连线坐标无效')
    }
    return { points, label: edgeLabel(points, cleanText(edge.label)) }
  })
}

// 边界包含画布外的节点、连线折点和标签，允许负坐标
function diagramBounds(diagram: Diagram, edges: ReturnType<typeof diagramEdges>) {
  let minX = Infinity
  let minY = Infinity
  let maxX = -Infinity
  let maxY = -Infinity
  const include = (x: number, y: number, width: number, height: number) => {
    minX = Math.min(minX, x)
    minY = Math.min(minY, y)
    maxX = Math.max(maxX, x + width)
    maxY = Math.max(maxY, y + height)
  }

  for (const node of diagram.nodes) {
    include(node.x, node.y, node.width, node.height)
    const label = nodeLabel(node)
    if (label && node.kind !== 'userTask') {
      const width = Math.min(Array.from(label).length * 13, 136)
      include(node.x + node.width / 2 - width / 2, node.y + node.height + 10, width, 16)
    }
  }
  for (const edge of edges) {
    for (const point of edge.points) include(point.x, point.y, 0, 0)
    if (edge.label.text) {
      const width = Array.from(edge.label.text).length * 12
      include(edge.label.x - width / 2, edge.label.y - 7, width, 14)
    }
  }

  const spanX = maxX - minX
  const spanY = maxY - minY
  if (!Number.isFinite(spanX) || !Number.isFinite(spanY) || spanX <= 0 || spanY <= 0) {
    throw new Error('流程图尺寸无效，无法导出 PNG')
  }

  const canvasWidth = Math.max(MIN_CANVAS_WIDTH, Math.ceil(spanX + CANVAS_PADDING * 2))
  const canvasHeight = Math.ceil(HEADER_HEIGHT + spanY + CANVAS_PADDING)
  const pixelWidth = Math.ceil(canvasWidth * EXPORT_SCALE)
  const pixelHeight = Math.ceil(canvasHeight * EXPORT_SCALE)
  if (
    !Number.isFinite(pixelWidth) || !Number.isFinite(pixelHeight)
    || pixelWidth <= 0 || pixelHeight <= 0
    || pixelWidth > MAX_CANVAS_SIDE || pixelHeight > MAX_CANVAS_SIDE
    || pixelWidth * pixelHeight > MAX_CANVAS_PIXELS
  ) {
    throw new Error('流程图尺寸过大，导出画布不能超过 8192 像素边长或 2400 万像素')
  }
  return { minX, minY, spanX, canvasWidth, canvasHeight, pixelWidth, pixelHeight }
}

function drawHeader(context: CanvasRenderingContext2D, name: string, canvasWidth: number) {
  context.font = `500 13px ${FONT_FAMILY}`
  const legendWidths = LEGEND.map(status => 15 + context.measureText(statusNames[status]).width)
  const legendGap = 18
  const legendWidth = legendWidths.reduce((total, width) => total + width, 0)
    + legendGap * (LEGEND.length - 1)
  const legendX = canvasWidth - CANVAS_PADDING - legendWidth

  context.font = `600 22px ${FONT_FAMILY}`
  context.fillStyle = '#243b39'
  context.textAlign = 'left'
  const titleSource = Array.from(cleanText(name) || '流程图').slice(0, 80).join('')
  const titleMaxWidth = Math.max(80, legendX - CANVAS_PADDING - 24)
  const title = fitText(context, titleSource, titleMaxWidth)
  if (title) context.fillText(title, CANVAS_PADDING, 30, titleMaxWidth)

  context.font = `500 13px ${FONT_FAMILY}`
  let itemX = legendX
  LEGEND.forEach((status, index) => {
    const style = STATUS_STYLES[status]
    context.beginPath()
    context.arc(itemX + 4.5, 30, 4.5, 0, Math.PI * 2)
    context.fillStyle = style.fill
    context.fill()
    context.strokeStyle = style.line
    context.lineWidth = 1.5
    context.stroke()
    context.fillStyle = '#56686b'
    context.fillText(statusNames[status], itemX + 15, 30)
    itemX += legendWidths[index]! + legendGap
  })

  context.beginPath()
  context.moveTo(CANVAS_PADDING, 54)
  context.lineTo(canvasWidth - CANVAS_PADDING, 54)
  context.strokeStyle = '#dce5e2'
  context.lineWidth = 1
  context.stroke()
}

function drawNode(context: CanvasRenderingContext2D, node: DiagramNode, status: NodeStatus) {
  const style = STATUS_STYLES[status]
  const centerX = node.x + node.width / 2
  const centerY = node.y + node.height / 2
  context.fillStyle = style.fill
  context.strokeStyle = style.line
  context.lineWidth = 2
  context.lineJoin = 'round'

  if (node.kind === 'userTask') {
    roundedRectPath(context, node.x, node.y, node.width, node.height, 8)
    context.fill()
    context.stroke()
    const text = nodeLabel(node)
    if (text) {
      context.fillStyle = style.color
      context.font = `500 13px ${FONT_FAMILY}`
      context.textAlign = 'center'
      context.fillText(text, centerX, centerY, Math.max(1, node.width - 16))
    }
    return
  }

  if (node.kind === 'exclusiveGateway' || node.kind === 'parallelGateway') {
    context.beginPath()
    context.moveTo(centerX, node.y)
    context.lineTo(node.x + node.width, centerY)
    context.lineTo(centerX, node.y + node.height)
    context.lineTo(node.x, centerY)
    context.closePath()
    context.fill()
    context.stroke()

    const half = Math.min(node.width, node.height) * 0.15
    context.beginPath()
    if (node.kind === 'exclusiveGateway') {
      context.moveTo(centerX - half, centerY - half)
      context.lineTo(centerX + half, centerY + half)
      context.moveTo(centerX + half, centerY - half)
      context.lineTo(centerX - half, centerY + half)
    } else {
      context.moveTo(centerX - half, centerY)
      context.lineTo(centerX + half, centerY)
      context.moveTo(centerX, centerY - half)
      context.lineTo(centerX, centerY + half)
    }
    context.strokeStyle = style.color
    context.lineWidth = 2.2
    context.stroke()
  } else {
    context.beginPath()
    context.ellipse(centerX, centerY, node.width / 2, node.height / 2, 0, 0, Math.PI * 2)
    context.fill()
    context.lineWidth = node.kind === 'endEvent' ? 4 : 2
    context.stroke()
  }

  const text = nodeLabel(node)
  if (text) {
    context.fillStyle = style.color
    context.font = `500 13px ${FONT_FAMILY}`
    context.textAlign = 'center'
    context.fillText(text, centerX, node.y + node.height + 18, 136)
  }
}

export async function exportDiagramPng(
  diagram: Diagram,
  statuses: ReadonlyMap<string, NodeStatus>,
): Promise<void> {
  if (typeof document === 'undefined') throw new Error('当前环境不支持导出流程图')
  if (!diagram.nodes.length) throw new Error('流程图没有可导出的节点')

  for (const node of diagram.nodes) {
    if (
      !Number.isFinite(node.x) || !Number.isFinite(node.y)
      || !Number.isFinite(node.width) || !Number.isFinite(node.height)
      || node.width <= 0 || node.height <= 0
    ) {
      throw new Error('流程图节点尺寸无效')
    }
  }

  const edges = diagramEdges(diagram)
  const { minX, minY, spanX, canvasWidth, canvasHeight, pixelWidth, pixelHeight } = diagramBounds(diagram, edges)
  let canvas: HTMLCanvasElement
  try {
    canvas = document.createElement('canvas')
    canvas.width = pixelWidth
    canvas.height = pixelHeight
  } catch {
    throw new Error('导出画布创建失败，流程图尺寸过大')
  }
  if (canvas.width !== pixelWidth || canvas.height !== pixelHeight) {
    throw new Error('导出画布创建失败，流程图尺寸过大')
  }
  const context = canvas.getContext('2d')
  if (!context) throw new Error('当前浏览器不支持导出流程图')

  context.scale(EXPORT_SCALE, EXPORT_SCALE)
  context.fillStyle = BACKGROUND
  context.fillRect(0, 0, canvasWidth, canvasHeight)
  context.textBaseline = 'middle'

  drawHeader(context, diagram.name, canvasWidth)
  const originX = (canvasWidth - spanX) / 2 - minX
  const originY = HEADER_HEIGHT - minY
  // 统一按整图内容绘制，不受当前画布平移和缩放影响
  context.save()
  context.translate(originX, originY)

  context.strokeStyle = '#87999a'
  context.lineWidth = 1.5
  context.lineJoin = 'round'
  context.lineCap = 'round'
  for (const edge of edges) {
    context.beginPath()
    context.moveTo(edge.points[0]!.x, edge.points[0]!.y)
    for (let index = 1; index < edge.points.length; index++) {
      context.lineTo(edge.points[index]!.x, edge.points[index]!.y)
    }
    context.stroke()
    drawArrow(context, edge.points)
  }

  context.font = `500 12px ${FONT_FAMILY}`
  context.textAlign = 'center'
  for (const edge of edges) {
    if (!edge.label.text) continue
    context.strokeStyle = BACKGROUND
    context.lineWidth = 5
    context.lineJoin = 'round'
    context.strokeText(edge.label.text, edge.label.x, edge.label.y)
    context.fillStyle = '#586867'
    context.fillText(edge.label.text, edge.label.x, edge.label.y)
  }

  for (const node of diagram.nodes) {
    drawNode(context, node, statuses.get(node.id) ?? 'idle')
  }
  context.restore()

  let blob: Blob
  try {
    blob = await new Promise<Blob>((resolve, reject) => {
      canvas.toBlob(file => {
        if (file) resolve(file)
        else reject(new Error('生成 PNG 图片失败'))
      }, 'image/png')
    })
  } catch {
    throw new Error('生成 PNG 图片失败')
  }
  downloadFile(blob, pngFilename(diagram.name))
}
