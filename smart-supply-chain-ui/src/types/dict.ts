/** 字典类型 */
export interface DictType {
  dictId: number
  dictName: string
  dictType: string
  status: string
  remark?: string | null
  createTime?: string | null
}

/** 字典数据 */
export interface DictData {
  dictCode: number
  dictSort: number
  dictLabel: string
  dictValue: string
  dictType: string
  cssClass?: string | null
  listClass?: string | null
  isDefault: string
  status: string
  remark?: string | null
  createTime?: string | null
}

/** 新增时不传主键，修改时携带原记录的主键 */
export type DictTypeForm = Omit<DictType, 'dictId' | 'createTime'> & { dictId?: number }
export type DictDataForm = Omit<DictData, 'dictCode' | 'createTime'> & { dictCode?: number }
