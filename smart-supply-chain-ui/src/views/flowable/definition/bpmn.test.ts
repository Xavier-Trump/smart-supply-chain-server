import { describe, expect, it } from 'vitest'
import { parseBpmn, serializeBpmn } from './bpmn'
import { useDesigner, type Assignment, type DesignerEdge, type DesignerNode, type Draft } from './designer'
import { validateDraft } from './validation'

const BPMN_NS = 'http://www.omg.org/spec/BPMN/20100524/MODEL'
const FLOWABLE_NS = 'http://flowable.org/bpmn'
const BPMNDI_NS = 'http://www.omg.org/spec/BPMN/20100524/DI'
const DC_NS = 'http://www.omg.org/spec/DD/20100524/DC'
const DI_NS = 'http://www.omg.org/spec/DD/20100524/DI'
const XSI_NS = 'http://www.w3.org/2001/XMLSchema-instance'

function bpmn(process: string, diagram = '') {
  return `<?xml version="1.0" encoding="UTF-8"?>
<definitions xmlns="${BPMN_NS}" xmlns:flowable="${FLOWABLE_NS}"
  xmlns:bpmndi="${BPMNDI_NS}" xmlns:dc="${DC_NS}" xmlns:di="${DI_NS}">
  ${process}
  ${diagram}
</definitions>`
}

function processXml(content: string, id = 'testProcess', name = '测试流程') {
  return `<process id="${id}" name="${name}">${content}</process>`
}

function workflow(id: string, kind: DesignerNode['kind'], assignment?: Assignment): DesignerNode {
  return { id, kind, label: id, x: 0, y: 0, assignment }
}

function flow(id: string, source: string, target: string, condition = ''): DesignerEdge {
  return { id, source, target, label: '', condition }
}

function draft(nodes: DesignerNode[], edges: DesignerEdge[]): Draft {
  return { key: 'validation', name: '校验流程', nodes, edges }
}

function xmlDocument(xml: string) {
  const document = new DOMParser().parseFromString(xml, 'application/xml')
  expect(Array.from(document.getElementsByTagNameNS('*', 'parsererror'))).toHaveLength(0)
  return document
}

function elements(root: Document | Element, localName: string) {
  return Array.from(root.getElementsByTagNameNS('*', localName))
}

function attribute(element: Element, localName: string) {
  return Array.from(element.attributes).find(item => item.localName === localName)?.value
}

const fixedAdmin: Assignment = { userType: 'assignee', mode: 'fixed', value: 'admin' }

describe('BPMN XML 双向转换', () => {
  it('保留五种节点和连线的原始顺序', () => {
    const xml = bpmn(processXml(`
      <startEvent id="start" name="开始" />
      <exclusiveGateway id="route" name="判断" />
      <userTask id="review" name="复核"
        flowable:assignee="admin" flowable:userType="assignee" flowable:dataType="fixed" />
      <parallelGateway id="fork" name="并行" />
      <endEvent id="end" name="结束" />
      <sequenceFlow id="f1" sourceRef="start" targetRef="route" />
      <sequenceFlow id="f2" sourceRef="route" targetRef="review" />
      <sequenceFlow id="f3" sourceRef="review" targetRef="fork" />
      <sequenceFlow id="f4" sourceRef="fork" targetRef="end" />
    `, 'ordered', '顺序流程'))

    const parsed = parseBpmn(xml)
    const expectedNodes = [
      ['start', 'startEvent', '开始'],
      ['route', 'exclusiveGateway', '判断'],
      ['review', 'userTask', '复核'],
      ['fork', 'parallelGateway', '并行'],
      ['end', 'endEvent', '结束'],
    ]
    const expectedEdges = [
      ['f1', 'start', 'route'],
      ['f2', 'route', 'review'],
      ['f3', 'review', 'fork'],
      ['f4', 'fork', 'end'],
    ]

    expect(parsed.key).toBe('ordered')
    expect(parsed.name).toBe('顺序流程')
    expect(parsed.nodes.map(({ id, kind, label }) => [id, kind, label])).toEqual(expectedNodes)
    expect(parsed.edges.map(({ id, source, target }) => [id, source, target])).toEqual(expectedEdges)

    const roundTrip = parseBpmn(serializeBpmn(parsed))
    expect(roundTrip.nodes.map(({ id, kind, label }) => [id, kind, label])).toEqual(expectedNodes)
    expect(roundTrip.edges.map(({ id, source, target }) => [id, source, target])).toEqual(expectedEdges)
  })

  it('正确转义并还原名称、条件和特殊字符', () => {
    const xml = bpmn(processXml(`
      <startEvent id="start" name="发起 &amp; 准备" />
      <userTask id="review" name="初审 &lt;A&gt; &amp; &quot;B&quot;"
        flowable:assignee="admin" flowable:userType="assignee" flowable:dataType="fixed" />
      <endEvent id="end" name="结束 &gt; 完成" />
      <sequenceFlow id="f1" sourceRef="start" targetRef="review"
        name="提交 &amp; 审核 &quot;资料&quot;" />
      <sequenceFlow id="f2" sourceRef="review" targetRef="end"
        name="通过 &gt; 3 &amp; &quot;继续&quot;">
        <conditionExpression>\${amount &gt;= 100 &amp;&amp; note &lt; 200}</conditionExpression>
      </sequenceFlow>
    `, 'escaped', '采购 &amp; &lt;审批&gt; &quot;一期&quot;'))

    const parsed = parseBpmn(xml)
    expect(parsed.name).toBe('采购 & <审批> "一期"')
    expect(parsed.nodes.find(node => node.id === 'review')?.label).toBe('初审 <A> & "B"')
    expect(parsed.edges.find(edge => edge.id === 'f1')).toMatchObject({
      label: '提交 & 审核 "资料"',
    })
    expect(parsed.edges.find(edge => edge.id === 'f2')).toMatchObject({
      label: '通过 > 3 & "继续"',
      condition: '${amount >= 100 && note < 200}',
    })

    parsed.name = '设计 <一> & "二"'
    parsed.nodes.find(node => node.id === 'review')!.label = '复核 <B> & "终审"'
    const changed = parsed.edges.find(edge => edge.id === 'f2')!
    changed.label = '批准 & <完成>'
    changed.condition = '${score > 80 && memo != "驳回"}'

    const serialized = serializeBpmn(parsed)
    xmlDocument(serialized)
    const roundTrip = parseBpmn(serialized)
    expect(roundTrip.name).toBe('设计 <一> & "二"')
    expect(roundTrip.nodes.find(node => node.id === 'review')?.label).toBe('复核 <B> & "终审"')
    expect(roundTrip.edges.find(edge => edge.id === 'f2')).toMatchObject({
      label: '批准 & <完成>',
      condition: '${score > 80 && memo != "驳回"}',
    })
  })

  it('读取 DI 负坐标并在序列化后保留节点位置和完整 DI', () => {
    const xml = bpmn(
      processXml(`
        <startEvent id="start" name="开始" />
        <userTask id="review" name="复核"
          flowable:assignee="admin" flowable:userType="assignee" flowable:dataType="fixed" />
        <endEvent id="end" name="结束" />
        <sequenceFlow id="f1" sourceRef="start" targetRef="review" />
        <sequenceFlow id="f2" sourceRef="review" targetRef="end" />
      `, 'positioned', '负坐标流程'),
      `<bpmndi:BPMNDiagram id="diagram">
        <bpmndi:BPMNPlane id="plane" bpmnElement="positioned">
          <bpmndi:BPMNShape id="shape_start" bpmnElement="start">
            <dc:Bounds x="-220" y="-90" width="48" height="48" />
          </bpmndi:BPMNShape>
          <bpmndi:BPMNShape id="shape_review" bpmnElement="review">
            <dc:Bounds x="-60" y="-40" width="152" height="64" />
          </bpmndi:BPMNShape>
          <bpmndi:BPMNShape id="shape_end" bpmnElement="end">
            <dc:Bounds x="210" y="15" width="48" height="48" />
          </bpmndi:BPMNShape>
          <bpmndi:BPMNEdge id="edge_f1" bpmnElement="f1">
            <di:waypoint x="-172" y="-66" />
            <di:waypoint x="-60" y="-8" />
          </bpmndi:BPMNEdge>
          <bpmndi:BPMNEdge id="edge_f2" bpmnElement="f2">
            <di:waypoint x="92" y="-8" />
            <di:waypoint x="210" y="39" />
          </bpmndi:BPMNEdge>
        </bpmndi:BPMNPlane>
      </bpmndi:BPMNDiagram>`,
    )

    const parsed = parseBpmn(xml)
    expect(parsed.nodes.map(({ id, x, y }) => [id, x, y])).toEqual([
      ['start', -220, -90],
      ['review', -60, -40],
      ['end', 210, 15],
    ])

    const serialized = serializeBpmn(parsed)
    const document = xmlDocument(serialized)
    const shapes = new Map(
      elements(document, 'BPMNShape').map(shape => [
        attribute(shape, 'bpmnElement'),
        elements(shape, 'Bounds')[0],
      ]),
    )
    expect(shapes.size).toBe(3)
    expect(shapes.get('start')).toBeDefined()
    expect(attribute(shapes.get('start')!, 'x')).toBe('-220')
    expect(attribute(shapes.get('review')!, 'y')).toBe('-40')
    expect(elements(document, 'BPMNEdge')).toHaveLength(2)
    expect(elements(document, 'waypoint').length).toBeGreaterThanOrEqual(4)
    expect(parseBpmn(serialized).nodes.map(({ id, x, y }) => [id, x, y])).toEqual(
      parsed.nodes.map(({ id, x, y }) => [id, x, y]),
    )
  })

  it('兼容自定义命名空间前缀', () => {
    const xml = `<?xml version="1.0" encoding="UTF-8"?>
<bpmn2:definitions xmlns:bpmn2="${BPMN_NS}" xmlns:flow="${FLOWABLE_NS}"
  xmlns:viz="${BPMNDI_NS}" xmlns:geom="${DC_NS}" xmlns:way="${DI_NS}">
  <bpmn2:process id="prefixed" name="自定义前缀">
    <bpmn2:startEvent id="s" name="开始" />
    <bpmn2:userTask id="t" name="审批"
      flow:assignee="u-1" flow:userType="assignee" flow:dataType="fixed" />
    <bpmn2:endEvent id="e" name="结束" />
    <bpmn2:sequenceFlow id="a" sourceRef="s" targetRef="t" />
    <bpmn2:sequenceFlow id="b" sourceRef="t" targetRef="e">
      <bpmn2:conditionExpression>\${ok}</bpmn2:conditionExpression>
    </bpmn2:sequenceFlow>
  </bpmn2:process>
  <viz:BPMNDiagram id="d">
    <viz:BPMNPlane id="p" bpmnElement="prefixed">
      <viz:BPMNShape id="ss" bpmnElement="s">
        <geom:Bounds x="12" y="34" width="48" height="48" />
      </viz:BPMNShape>
      <viz:BPMNShape id="st" bpmnElement="t">
        <geom:Bounds x="100" y="26" width="152" height="64" />
      </viz:BPMNShape>
      <viz:BPMNShape id="se" bpmnElement="e">
        <geom:Bounds x="320" y="34" width="48" height="48" />
      </viz:BPMNShape>
      <viz:BPMNEdge id="ea" bpmnElement="a">
        <way:waypoint x="60" y="58" />
        <way:waypoint x="100" y="58" />
      </viz:BPMNEdge>
      <viz:BPMNEdge id="eb" bpmnElement="b">
        <way:waypoint x="252" y="58" />
        <way:waypoint x="320" y="58" />
      </viz:BPMNEdge>
    </viz:BPMNPlane>
  </viz:BPMNDiagram>
</bpmn2:definitions>`

    const parsed = parseBpmn(xml)
    expect(parsed.key).toBe('prefixed')
    expect(parsed.nodes.map(({ id, kind, x, y }) => [id, kind, x, y])).toEqual([
      ['s', 'startEvent', 12, 34],
      ['t', 'userTask', 100, 26],
      ['e', 'endEvent', 320, 34],
    ])
    expect(parsed.nodes[1]?.assignment).toEqual({
      userType: 'assignee',
      mode: 'fixed',
      value: 'u-1',
    })
    expect(parsed.edges[1]?.condition).toBe('${ok}')
  })

  it('为无 DI 的旧 XML 生成可用坐标并补全 DI', () => {
    const xml = bpmn(processXml(`
      <startEvent id="legacy_start" name="开始" />
      <userTask id="legacy_task" name="审批"
        flowable:assignee="legacyUser" flowable:userType="assignee" flowable:dataType="fixed" />
      <endEvent id="legacy_end" name="结束" />
      <sequenceFlow id="legacy_1" sourceRef="legacy_start" targetRef="legacy_task" />
      <sequenceFlow id="legacy_2" sourceRef="legacy_task" targetRef="legacy_end" />
    `, 'legacy', '旧版流程'))

    const parsed = parseBpmn(xml)
    expect(parsed.nodes).toHaveLength(3)
    expect(parsed.nodes.every(node => Number.isFinite(node.x) && Number.isFinite(node.y))).toBe(true)
    expect(new Set(parsed.nodes.map(node => `${node.x},${node.y}`)).size).toBe(3)

    const serialized = serializeBpmn(parsed)
    const document = xmlDocument(serialized)
    expect(elements(document, 'BPMNShape')).toHaveLength(3)
    expect(elements(document, 'BPMNEdge')).toHaveLength(2)
    expect(parseBpmn(serialized).nodes.map(node => node.id)).toEqual([
      'legacy_start',
      'legacy_task',
      'legacy_end',
    ])
  })

  it('保留审批模式、旧 formKey、会签和扩展配置', () => {
    const xml = bpmn(processXml(`
      <startEvent id="start" name="开始" />
      <userTask id="task_fixed" name="固定审批"
        flowable:assignee="admin" flowable:userType="assignee" flowable:dataType="fixed" />
      <userTask id="task_dynamic" name="动态审批"
        flowable:userType="assignee" flowable:dataType="dynamic" />
      <userTask id="task_users" name="候选人审批"
        flowable:candidateUsers="101,102" flowable:userType="candidateUsers" flowable:dataType="fixed" />
      <userTask id="task_groups" name="候选组表达式"
        flowable:candidateGroups="\${groupExpr}"
        flowable:userType="candidateGroups" flowable:dataType="expression" />
      <userTask id="task_countersign" name="旧会签"
        flowable:assignee="\${approver}" flowable:userType="assignee" flowable:dataType="fixed"
        flowable:formKey="42">
        <extensionElements>
          <flowable:executionListener event="start" expression="\${auditStart}" />
        </extensionElements>
        <multiInstanceLoopCharacteristics isSequential="false"
          flowable:collection="\${approvers}" flowable:elementVariable="approver">
          <completionCondition>\${nrOfCompletedInstances &gt;= 2}</completionCondition>
        </multiInstanceLoopCharacteristics>
      </userTask>
      <endEvent id="end" name="结束" />
      <sequenceFlow id="f1" sourceRef="start" targetRef="task_fixed" />
      <sequenceFlow id="f2" sourceRef="task_fixed" targetRef="task_dynamic" />
      <sequenceFlow id="f3" sourceRef="task_dynamic" targetRef="task_users" />
      <sequenceFlow id="f4" sourceRef="task_users" targetRef="task_groups" />
      <sequenceFlow id="f5" sourceRef="task_groups" targetRef="task_countersign" />
      <sequenceFlow id="f6" sourceRef="task_countersign" targetRef="end" />
    `, 'legacyModes', '旧配置流程'))

    const parsed = parseBpmn(xml)
    const tasks = new Map(
      parsed.nodes
        .filter(node => node.kind === 'userTask')
        .map(node => [node.id, node]),
    )
    expect(tasks.get('task_fixed')?.assignment).toEqual({
      userType: 'assignee',
      mode: 'fixed',
      value: 'admin',
    })
    expect(tasks.get('task_dynamic')?.assignment).toEqual({
      userType: 'assignee',
      mode: 'dynamic',
      value: '',
    })
    expect(tasks.get('task_users')?.assignment).toEqual({
      userType: 'candidateUsers',
      mode: 'fixed',
      value: '101,102',
    })
    expect(tasks.get('task_groups')?.assignment).toEqual({
      userType: 'candidateGroups',
      mode: 'expression',
      value: '${groupExpr}',
    })
    expect(tasks.get('task_countersign')?.multiInstance).toBe(true)
    expect(tasks.get('task_fixed')?.multiInstance).not.toBe(true)

    const countersign = tasks.get('task_countersign')!
    countersign.label = '旧会签（已编辑）'
    const serialized = serializeBpmn(parsed)
    const document = xmlDocument(serialized)
    const output = elements(document, 'userTask').find(item => attribute(item, 'id') === 'task_countersign')!
    expect(attribute(output, 'name')).toBe('旧会签（已编辑）')
    expect(attribute(output, 'formKey')).toBe('42')

    const loop = elements(output, 'multiInstanceLoopCharacteristics')[0]
    expect(loop).toBeDefined()
    expect(attribute(loop!, 'isSequential')).toBe('false')
    expect(attribute(loop!, 'collection')).toBe('${approvers}')
    expect(attribute(loop!, 'elementVariable')).toBe('approver')
    expect(elements(loop!, 'completionCondition')[0]?.textContent?.trim()).toBe(
      '${nrOfCompletedInstances >= 2}',
    )

    const listener = elements(output, 'executionListener')[0]
    expect(listener).toBeDefined()
    expect(attribute(listener!, 'event')).toBe('start')
    expect(attribute(listener!, 'expression')).toBe('${auditStart}')

    const roundTrip = parseBpmn(serialized)
    expect(roundTrip.nodes.find(node => node.id === 'task_groups')?.assignment).toEqual({
      userType: 'candidateGroups',
      mode: 'expression',
      value: '${groupExpr}',
    })
    expect(roundTrip.nodes.find(node => node.id === 'task_countersign')?.multiInstance).toBe(true)
  })

  it('纯新建草稿生成完整 BPMN 且重复保存保持稳定', () => {
    const designer = useDesigner()
    designer.changeKey('newApproval')
    designer.rename('新建审批流程')
    designer.add('startEvent', { x: -120, y: 20 })
    designer.add('userTask', { x: 40, y: 20 })
    designer.assign({ userType: 'candidateUsers', mode: 'fixed', value: 'u-1,u-2' })
    designer.add('userTask', { x: 240, y: 20 })
    designer.assign({ userType: 'assignee', mode: 'dynamic', value: '' })
    designer.add('userTask', { x: 440, y: 20 })
    designer.assign({ userType: 'candidateGroups', mode: 'expression', value: '${groupExpression}' })
    designer.add('endEvent', { x: 660, y: 20 })
    const [start, fixed, dynamic, expression, end] = designer.draft.value.nodes

    designer.connect(start!.id, fixed!.id)
    designer.connect(fixed!.id, dynamic!.id)
    designer.condition('${approved}')
    designer.rename('审批通过')
    designer.connect(dynamic!.id, expression!.id)
    designer.connect(expression!.id, end!.id)

    const serialized = serializeBpmn(designer.draft.value)
    const document = xmlDocument(serialized)
    const root = document.documentElement
    expect(root.localName).toBe('definitions')
    expect(root.namespaceURI).toBe(BPMN_NS)
    expect(root.getAttribute('xmlns')).toBe(BPMN_NS)
    for (const [prefix, namespace] of [
      ['flowable', FLOWABLE_NS],
      ['bpmndi', BPMNDI_NS],
      ['dc', DC_NS],
      ['di', DI_NS],
      ['xsi', XSI_NS],
    ]) {
      expect(root.getAttribute('xmlns:' + prefix)).toBe(namespace)
    }

    const processElement = elements(root, 'process')[0]!
    expect(attribute(processElement, 'id')).toBe('newApproval')
    expect(attribute(processElement, 'name')).toBe('新建审批流程')
    expect(attribute(processElement, 'isExecutable')).toBe('true')

    const tasks = elements(root, 'userTask')
    const fixedXml = tasks.find(task => attribute(task, 'id') === fixed!.id)!
    expect(attribute(fixedXml, 'userType')).toBe('candidateUsers')
    expect(attribute(fixedXml, 'dataType')).toBe('fixed')
    expect(attribute(fixedXml, 'candidateUsers')).toBe('u-1,u-2')
    const dynamicXml = tasks.find(task => attribute(task, 'id') === dynamic!.id)!
    expect(attribute(dynamicXml, 'userType')).toBe('assignee')
    expect(attribute(dynamicXml, 'dataType')).toBe('dynamic')
    expect(attribute(dynamicXml, 'assignee')).toBeUndefined()
    const expressionXml = tasks.find(task => attribute(task, 'id') === expression!.id)!
    expect(attribute(expressionXml, 'userType')).toBe('candidateGroups')
    expect(attribute(expressionXml, 'dataType')).toBe('fixed')
    expect(attribute(expressionXml, 'candidateGroups')).toBe('${groupExpression}')

    const flows = elements(root, 'sequenceFlow')
    expect(flows).toHaveLength(4)
    const conditional = flows.find(line => attribute(line, 'sourceRef') === fixed!.id)!
    expect(attribute(conditional, 'targetRef')).toBe(dynamic!.id)
    expect(attribute(conditional, 'name')).toBe('审批通过')
    expect(elements(conditional, 'conditionExpression')[0]?.textContent).toBe('${approved}')

    const shapes = elements(root, 'BPMNShape')
    const diEdges = elements(root, 'BPMNEdge')
    expect(shapes).toHaveLength(5)
    expect(diEdges).toHaveLength(4)
    const startBounds = elements(
      shapes.find(shape => attribute(shape, 'bpmnElement') === start!.id)!,
      'Bounds',
    )[0]!
    expect([attribute(startBounds, 'x'), attribute(startBounds, 'y')]).toEqual(['-120', '20'])
    expect(diEdges.every(line => elements(line, 'waypoint').length >= 2)).toBe(true)

    const parsed = parseBpmn(serialized)
    expect(parsed.nodes.map(({ id, kind, x, y }) => [id, kind, x, y])).toEqual(
      designer.draft.value.nodes.map(({ id, kind, x, y }) => [id, kind, x, y]),
    )
    expect(parsed.nodes.find(node => node.id === fixed!.id)?.assignment).toEqual({
      userType: 'candidateUsers',
      mode: 'fixed',
      value: 'u-1,u-2',
    })
    expect(parsed.nodes.find(node => node.id === dynamic!.id)?.assignment).toEqual({
      userType: 'assignee',
      mode: 'dynamic',
      value: '',
    })
    expect(parsed.nodes.find(node => node.id === expression!.id)?.assignment).toEqual({
      userType: 'candidateGroups',
      mode: 'expression',
      value: '${groupExpression}',
    })
    expect(parsed.edges).toEqual(designer.draft.value.edges)

    const stable = serializeBpmn(parsed)
    expect(stable).toBe(serialized)
    expect(serializeBpmn(parseBpmn(stable))).toBe(stable)
  })

  it('加载旧流程后新增不复用编号且删除同步清理连线与 DI', () => {
    const xml = bpmn(
      processXml(`
        <startEvent id="start" name="开始" />
        <userTask id="userTask_1" name="一级审批"
          flowable:assignee="admin" flowable:userType="assignee" flowable:dataType="fixed" />
        <userTask id="userTask_2" name="二级审批"
          flowable:assignee="admin" flowable:userType="assignee" flowable:dataType="fixed" />
        <endEvent id="end" name="结束" />
        <sequenceFlow id="flow_1" sourceRef="start" targetRef="userTask_1" />
        <sequenceFlow id="flow_2" sourceRef="userTask_1" targetRef="userTask_2" />
        <sequenceFlow id="flow_3" sourceRef="userTask_2" targetRef="end" />
      `, 'loadedLegacy', '旧流程'),
      `<bpmndi:BPMNDiagram id="diagram">
        <bpmndi:BPMNPlane id="plane" bpmnElement="loadedLegacy">
          <bpmndi:BPMNShape id="shape_start" bpmnElement="start">
            <dc:Bounds x="0" y="0" width="48" height="48" />
          </bpmndi:BPMNShape>
          <bpmndi:BPMNShape id="shape_task1" bpmnElement="userTask_1">
            <dc:Bounds x="160" y="0" width="152" height="64" />
          </bpmndi:BPMNShape>
          <bpmndi:BPMNShape id="shape_task2" bpmnElement="userTask_2">
            <dc:Bounds x="360" y="0" width="152" height="64" />
          </bpmndi:BPMNShape>
          <bpmndi:BPMNShape id="shape_end" bpmnElement="end">
            <dc:Bounds x="560" y="0" width="48" height="48" />
          </bpmndi:BPMNShape>
          <bpmndi:BPMNEdge id="diag_flow1" bpmnElement="flow_1">
            <di:waypoint x="48" y="24" />
            <di:waypoint x="160" y="32" />
          </bpmndi:BPMNEdge>
          <bpmndi:BPMNEdge id="diag_flow2" bpmnElement="flow_2">
            <di:waypoint x="312" y="32" />
            <di:waypoint x="360" y="32" />
          </bpmndi:BPMNEdge>
          <bpmndi:BPMNEdge id="diag_flow3" bpmnElement="flow_3">
            <di:waypoint x="512" y="32" />
            <di:waypoint x="560" y="24" />
          </bpmndi:BPMNEdge>
        </bpmndi:BPMNPlane>
      </bpmndi:BPMNDiagram>`,
    )
    const initial = parseBpmn(xml)
    const originalIds = new Set([...initial.nodes, ...initial.edges].map(item => item.id))
    const designer = useDesigner(initial)

    designer.select('userTask_1')
    designer.remove()
    expect(designer.draft.value.nodes.map(node => node.id)).toEqual(['start', 'userTask_2', 'end'])
    expect(designer.draft.value.edges.map(edge => edge.id)).toEqual(['flow_3'])

    designer.add('userTask', { x: 240, y: 160 })
    const added = designer.node.value!
    designer.assign({ userType: 'assignee', mode: 'fixed', value: 'admin' })
    designer.connect('start', added.id)
    const addedFlow = designer.edge.value!
    expect(originalIds.has(added.id)).toBe(false)
    expect(originalIds.has(addedFlow.id)).toBe(false)

    const document = xmlDocument(serializeBpmn(designer.draft.value))
    const processElement = elements(document, 'process')[0]!
    const nodeIds = Array.from(processElement.children)
      .filter(item => ['startEvent', 'userTask', 'endEvent'].includes(item.localName))
      .map(item => attribute(item, 'id'))
    const flowIds = elements(document, 'sequenceFlow').map(item => attribute(item, 'id'))
    expect(new Set(nodeIds)).toEqual(new Set(['start', 'userTask_2', 'end', added.id]))
    expect(new Set(flowIds)).toEqual(new Set(['flow_3', addedFlow.id]))

    const diRefs = [...elements(document, 'BPMNShape'), ...elements(document, 'BPMNEdge')]
      .map(item => attribute(item, 'bpmnElement'))
    expect(elements(document, 'BPMNShape')).toHaveLength(4)
    expect(elements(document, 'BPMNEdge')).toHaveLength(2)
    expect(diRefs).not.toContain('userTask_1')
    expect(diRefs).not.toContain('flow_1')
    expect(diRefs).not.toContain('flow_2')
    expect(new Set(diRefs)).toEqual(new Set([...nodeIds, ...flowIds]))
  })

  it('清除旧并行网关条件时保留其他无编号连线的扩展信息', () => {
    const xml = bpmn(processXml(`
      <startEvent id="start" /><parallelGateway id="fork" /><endEvent id="end" />
      <sequenceFlow sourceRef="start" targetRef="fork" />
      <sequenceFlow sourceRef="fork" targetRef="end">
        <extensionElements><flowable:executionListener event="take" /></extensionElements>
        <conditionExpression>amount &gt; 0</conditionExpression>
      </sequenceFlow>
    `))
    const designer = useDesigner(parseBpmn(xml))
    const [first, second] = designer.draft.value.edges
    expect(validateDraft(designer.draft.value)).toMatchObject([{ id: second!.id }])
    designer.select(second!.id)
    designer.condition('')
    expect(validateDraft(designer.draft.value)).toEqual([])
    designer.select(first!.id)
    designer.remove()
    designer.connect('start', 'fork')
    const doc = xmlDocument(serializeBpmn(designer.draft.value))
    const retained = elements(doc, 'sequenceFlow').find(item => item.id === second!.id)!
    expect(elements(retained, 'executionListener')).toHaveLength(1)
    expect(elements(retained, 'conditionExpression')).toHaveLength(0)
  })

  it.each([
    ['损坏的 XML', bpmn('<process id="broken"></process')],
    ['含 DTD', `<!DOCTYPE definitions [<!ENTITY test "blocked">]>${bpmn(processXml('', 'dtd'))}`],
    ['缺少 process', bpmn('')],
    ['多个 process', bpmn(`${processXml('', 'first')}${processXml('', 'second')}`)],
    [
      '未知任务类型',
      bpmn(processXml(`
        <startEvent id="start" />
        <scriptTask id="script" name="脚本" />
        <endEvent id="end" />
      `, 'unknown')),
    ],
  ])('拒绝%s', (_, xml) => {
    expect(() => parseBpmn(xml)).toThrow()
  })
})

describe('BPMN 图校验', () => {
  it('报告缺少端点、孤立节点和未配置审批人的问题', () => {
    expect(validateDraft(draft([], []))).not.toEqual([])

    const missingApprover: Assignment = { userType: 'assignee', mode: 'fixed', value: '' }
    const invalid = draft(
      [
        workflow('start', 'startEvent'),
        workflow('review', 'userTask', missingApprover),
        workflow('end', 'endEvent'),
        workflow('orphan', 'exclusiveGateway'),
      ],
      [flow('f1', 'start', 'review'), flow('f2', 'review', 'end')],
    )
    const issues = validateDraft(invalid)
    expect(issues.length).toBeGreaterThan(0)
    expect(issues.every(issue => issue.message.trim().length > 0)).toBe(true)
    expect(issues.some(issue => issue.id === 'review')).toBe(true)
    expect(issues.some(issue => issue.id === 'orphan')).toBe(true)
  })

  it('接受具有完整审批配置的有效分支', () => {
    const valid = draft(
      [
        workflow('start', 'startEvent'),
        workflow('route', 'exclusiveGateway'),
        workflow('approve', 'userTask', fixedAdmin),
        workflow('reject', 'userTask', fixedAdmin),
        workflow('end', 'endEvent'),
      ],
      [
        flow('f1', 'start', 'route'),
        flow('f2', 'route', 'approve', '${approved}'),
        flow('f3', 'route', 'reject', '${!approved}'),
        flow('f4', 'approve', 'end'),
        flow('f5', 'reject', 'end'),
      ],
    )
    expect(validateDraft(valid)).toEqual([])
  })

  it('接受带出口的审批回退环而不误报', () => {
    const withExitCycle = draft(
      [
        workflow('start', 'startEvent'),
        workflow('review', 'userTask', fixedAdmin),
        workflow('route', 'exclusiveGateway'),
        workflow('revise', 'userTask', fixedAdmin),
        workflow('end', 'endEvent'),
      ],
      [
        flow('f1', 'start', 'review'),
        flow('f2', 'review', 'route'),
        flow('f3', 'route', 'revise', '${needRevision}'),
        flow('f4', 'revise', 'review'),
        flow('f5', 'route', 'end', '${!needRevision}'),
      ],
    )
    expect(validateDraft(withExitCycle)).toEqual([])
  })
})
