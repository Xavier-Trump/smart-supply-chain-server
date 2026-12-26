import { onMounted, reactive, ref, shallowRef, useTemplateRef } from 'vue'
import { ElMessage, ElMessageBox, type TableInstance } from 'element-plus'
import { getDictDataByType } from '../../api/dict'
import type { LogApi } from '../../api/monitor'
import { downloadFile } from '../../utils/download'

/** 登录日志和操作日志共用分页、排序、批量操作 */
export function useLogTable<T>(title: string, api: LogApi<T>, getId: (row: T) => number, filters: Record<string, string>) {
  const table = useTemplateRef<TableInstance>('table')
  const statusLabels = reactive<Record<string, string>>({ '0': '成功', '1': '失败' })
  const loading = ref(false)
  const rows = shallowRef<T[]>([])
  const selection = shallowRef<T[]>([])
  const total = ref(0)
  const page = reactive({ pageNum: 1, pageSize: 10 })
  const dateRange = ref<string[]>([])
  const sort = reactive({ orderByColumn: '', isAsc: '' })
  const initialFilters = { ...filters }
  let requestId = 0

  /** 列表和导出复用相同筛选条件，结束日期包含当天 */
  function queryParams() {
    const [begin, end] = dateRange.value || []
    return {
      ...filters,
      ...sort,
      'params[beginTime]': begin ? `${begin} 00:00:00` : undefined,
      'params[endTime]': end ? `${end} 23:59:59` : undefined,
    }
  }

  async function load() {
    const id = ++requestId
    loading.value = true
    try {
      const response = await api.list({ ...queryParams(), ...page })
      // 快速切换筛选条件时只保留最后一次查询结果
      if (id !== requestId) return
      selection.value = []
      rows.value = response.rows || []
      total.value = response.total
    } finally {
      if (id === requestId) loading.value = false
    }
  }

  function search() {
    // 切回首页时分页组件会触发查询，避免重复请求
    if (page.pageNum === 1) return load()
    page.pageNum = 1
  }

  function resetSearch() {
    Object.assign(filters, initialFilters)
    dateRange.value = []
    table.value?.clearSort()
    sort.orderByColumn = ''
    sort.isAsc = ''
    search()
  }

  function handleSortChange({ prop, order }: { prop: string; order: string | null }) {
    sort.orderByColumn = order ? prop : ''
    sort.isAsc = order || ''
    search()
  }

  function handleSelectionChange(selected: T[]) {
    selection.value = selected
  }

  async function remove() {
    const ids = selection.value.map(getId)
    if (!ids.length) return
    const confirmed = await ElMessageBox.confirm(`确认删除选中的 ${ids.length} 条${title}吗？`, '批量删除', { type: 'warning' }).catch(() => false)
    if (!confirmed) return
    await api.remove(ids)
    ElMessage.success('删除成功')
    const lastPage = Math.max(1, Math.ceil((total.value - ids.length) / page.pageSize))
    if (page.pageNum > lastPage) page.pageNum = lastPage
    else await load()
  }

  async function clean() {
    const message = `确认清空全部${title}吗？这将同时删除未匹配当前筛选条件的记录，且无法恢复。`
    const confirmed = await ElMessageBox.confirm(message, `清空${title}`, { type: 'warning', confirmButtonText: '清空全部' }).catch(() => false)
    if (!confirmed) return
    await api.clean()
    ElMessage.success('清空成功')
    search()
  }

  async function handleExport() {
    const blob = await api.export(queryParams())
    downloadFile(blob, `${title}.xlsx`)
  }

  onMounted(load)
  onMounted(async () => {
    const { data } = await getDictDataByType('sys_common_status')
    for (const item of data || []) {
      statusLabels[item.dictValue] = item.dictLabel
    }
  })

  return {
    statusLabels, loading, rows, total, page, selection, dateRange,
    load, search, resetSearch, handleSortChange, handleSelectionChange, remove, clean, handleExport,
  }
}
