/** 参数配置表单 */
export interface ConfigForm {
  configId?: number
  configName: string
  configKey: string
  configValue: string
  configType: string
  remark: string
}

/** 参数配置列表行 */
export interface SystemConfig extends ConfigForm {
  configId: number
  createTime?: string | null
}
