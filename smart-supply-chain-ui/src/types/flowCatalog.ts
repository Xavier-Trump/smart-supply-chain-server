/** 流程表达式表单 */
export interface FlowExpressionForm {
  id?: number
  name: string
  expression: string
  dataType: string
  status: number
  remark: string
}

/** 流程表达式列表行 */
export interface FlowExpression extends Omit<FlowExpressionForm, 'id' | 'remark'> {
  id: number
  remark?: string | null
  createTime?: string | null
  updateTime?: string | null
  createBy?: string | number | null
  updateBy?: string | number | null
}

/** 流程表达式查询条件 */
export interface FlowExpressionQuery {
  pageNum: number
  pageSize: number
  name: string
  expression: string
  status: number | ''
}

/** 流程监听表单 */
export interface FlowListenerForm {
  id?: number
  name: string
  type: string
  eventType: string
  valueType: string
  value: string
  status: number
  remark: string
}

/** 流程监听列表行 */
export interface FlowListener extends Omit<FlowListenerForm, 'id' | 'remark'> {
  id: number
  remark?: string | null
  createTime?: string | null
  updateTime?: string | null
  createBy?: string | number | null
  updateBy?: string | number | null
}

/** 流程监听查询条件 */
export interface FlowListenerQuery {
  pageNum: number
  pageSize: number
  name: string
  type: string
  eventType: string
  valueType: string
  value: string
  status: number | ''
}
