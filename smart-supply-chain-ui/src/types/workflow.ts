/** 流程任务列表项 */
export interface FlowTask {
  taskId: string
  taskDefKey: string
  taskName: string
  procDefId: string
  procDefName: string
  procDefVersion: number
  procInsId: string
  deployId: string
  createTime: string | null
  finishTime: string | null
  duration: string
  startUserId: string
  startUserName: string
  startDeptName: string
  assigneeId: number
  assigneeName: string
  assigneeDeptName: string
}

/** 流程实例 */
export interface ProcessInstance {
  id: string
  procDefId: string
  businessKey: string
  startUserId: number
  startTime: string | null
  endTime: string | null
  status: number
  deleteReason: string
}

/** 流程流转记录 */
export interface FlowRecord {
  taskId: string
  taskName: string
  activityId: string
  activityType: string
  typeName: string
  assigneeId: number
  assigneeName: string
  deptName: string
  createTime: string | null
  finishTime: string | null
  duration: string
  comment: {
    type: string
    comment: string
  } | null
}

/** 下一节点或可退回节点 */
export interface NextNode {
  nodeKey: string
  nodeName: string
  type: string
  dataType: string
  vars: string
  assignee: string
  candidates: string
}

/** 任务详情 */
export interface TaskDetail {
  id: string
  procInstId: string
  taskDefKey: string
  name: string
  assignee: string
  owner: string
  delegationState: number
  candidates: string
  formKey: string
  status: number
  createTime: string | null
  endTime: string | null
}
