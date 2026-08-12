/** 表单字段部件 */
export interface FormWidget {
  /** 字段 ID（同时作为流程变量名/表单数据键） */
  id: string
  /** 部件类型：input/textarea/number/select/date/radio/checkbox 为表单字段；html-text/card 为辅助部件 */
  type: string
  /** 部件配置项 */
  options: WidgetOptions
  /** 容器类部件（card）可嵌套子部件 */
  widgetList?: FormWidget[]
  /** 容器分类标记，容器为 'container' */
  category?: string
}

/** 部件配置项（宽松，未知键允许存在） */
export interface WidgetOptions {
  label?: string
  placeholder?: string
  disabled?: boolean
  hidden?: boolean
  required?: boolean
  defaultValue?: unknown
  rows?: number
  min?: number
  max?: number
  step?: number
  precision?: number
  controlsPosition?: string
  dateType?: string
  htmlContent?: string
  optionItems?: Array<{ label: string; value: string | number }>
  [key: string]: unknown
}

/** 表单顶层 JSON 定义 */
export interface FormSchema {
  widgetList: FormWidget[]
  formConfig?: Record<string, unknown>
}

/** 提交/回显的表单数据（字段 ID → 值） */
export type FormModel = Record<string, unknown>
