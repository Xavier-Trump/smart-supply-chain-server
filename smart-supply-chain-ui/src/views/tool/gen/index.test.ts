import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createPinia } from 'pinia'
import ElementPlus, { ElButton, ElMessage } from 'element-plus'
import type { ApiResponse } from '../../../types/api'
import type { GenColumn, GenPreviewFile, GenSpec, GenTable } from '../../../api/gen'
import { useUserStore } from '../../../stores/user'
import { apiRequest } from '../../../utils/request'
import { downloadFile } from '../../../utils/download'
import GenPage from './index.vue'

vi.mock('../../../utils/request', () => ({ apiRequest: vi.fn() }))
vi.mock('../../../utils/download', () => ({ downloadFile: vi.fn() }))

enableAutoUnmount(afterEach)

const request = vi.mocked(apiRequest)

const tables: GenTable[] = [
  { tableName: 'sys_user', tableComment: '用户信息表' },
  { tableName: 'sys_role', tableComment: '角色信息表' },
]

const columns: GenColumn[] = [
  {
    columnName: 'id', goName: 'ID', jsonName: 'id', goType: 'int64',
    label: '用户 主键_1', primaryKey: true, nullable: false, editable: true, inList: true,
  },
  {
    columnName: 'name', goName: 'Name', jsonName: 'name', goType: 'string',
    label: '用户 名称_2', primaryKey: false, nullable: false, editable: false, inList: true,
  },
  {
    columnName: 'remark', goName: 'Remark', jsonName: 'remark', goType: 'string',
    label: '备注_3', primaryKey: false, nullable: true, editable: true, inList: false,
  },
]

function makeSpec(overrides: Partial<GenSpec> = {}): GenSpec {
  return {
    tableName: 'sys_user',
    moduleName: 'system',
    className: 'SysUser',
    title: '用户管理',
    columns,
    ...overrides,
  }
}

function apiResponse<T>(data: T): ApiResponse<T> {
  return { code: 200, msg: '', data }
}

function deferred<T>() {
  let resolve!: (value: T) => void
  let reject!: (reason?: unknown) => void
  const promise = new Promise<T>((res, rej) => {
    resolve = res
    reject = rej
  })
  return { promise, resolve, reject }
}

function mountPage(permissions: string[]) {
  const pinia = createPinia()
  useUserStore(pinia).profile = {
    user: { userId: 1, userName: 'tester', nickName: '测试用户' },
    roles: [],
    permissions,
  }
  return mount(GenPage, {
    global: { plugins: [pinia, ElementPlus] },
  })
}

function findButton(wrapper: VueWrapper, label: string) {
  return wrapper.findAllComponents(ElButton).find((item) => item.text().trim() === label)
}

function button(wrapper: VueWrapper, label: string) {
  const target = findButton(wrapper, label)
  if (!target) throw new Error(`找不到按钮：${label}`)
  return target
}

async function selectTable(wrapper: VueWrapper, tableName: string) {
  await wrapper.get(`[data-table-name="${tableName}"]`).trigger('click')
  await flushPromises()
}

beforeEach(() => {
  vi.stubGlobal('ResizeObserver', class {
    observe() {}
    unobserve() {}
    disconnect() {}
  })
  request.mockReset()
  vi.mocked(downloadFile).mockReset()
  vi.spyOn(ElMessage, 'warning').mockImplementation(() => undefined as never)
  vi.spyOn(ElMessage, 'success').mockImplementation(() => undefined as never)
})

afterEach(() => {
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
  request.mockReset()
  vi.mocked(downloadFile).mockReset()
})

describe('代码生成页面', () => {
  it('按权限分别控制查看、预览和下载', async () => {
    const noList = mountPage([])
    await flushPromises()
    expect(request).not.toHaveBeenCalled()
    expect(noList.text()).toContain('无代码生成查看权限')
    noList.unmount()

    request
      .mockResolvedValueOnce(apiResponse(tables))
      .mockResolvedValueOnce(apiResponse(makeSpec()))
    const previewOnly = mountPage(['tool:gen:list', 'tool:gen:preview'])
    await flushPromises()
    expect(request).toHaveBeenCalledTimes(1)
    await selectTable(previewOnly, 'sys_user')
    expect(findButton(previewOnly, '预览代码')).toBeTruthy()
    expect(findButton(previewOnly, '打包下载')).toBeUndefined()
    previewOnly.unmount()

    request.mockReset()
    request
      .mockResolvedValueOnce(apiResponse(tables))
      .mockResolvedValueOnce(apiResponse(makeSpec()))
    const downloadOnly = mountPage(['tool:gen:list', 'tool:gen:code'])
    await flushPromises()
    await selectTable(downloadOnly, 'sys_user')
    expect(findButton(downloadOnly, '预览代码')).toBeUndefined()
    expect(findButton(downloadOnly, '打包下载')).toBeTruthy()
  })

  it('完成查表、配置、预览文件树与内容、打包下载的完整流程', async () => {
    const filteredTables = [tables[0]!]
    const previewFiles: GenPreviewFile[] = [
      { path: 'internal/model/generated_erp.go', content: 'type SysUserInfo struct {}' },
      { path: 'smart-supply-chain-ui/src/api/business/erp.ts', content: 'export interface SysUserInfoItem {}' },
    ]
    const zip = new Blob(['zip-content'], { type: 'application/zip' })
    request
      .mockResolvedValueOnce(apiResponse(tables))
      .mockResolvedValueOnce(apiResponse(filteredTables))
      .mockResolvedValueOnce(apiResponse(makeSpec()))
      .mockResolvedValueOnce(apiResponse(previewFiles))
      .mockResolvedValueOnce(zip)

    const wrapper = mountPage(['tool:gen:list', 'tool:gen:preview', 'tool:gen:code'])
    await flushPromises()
    expect(request).toHaveBeenNthCalledWith(1, {
      method: 'get',
      url: '/tool/gen/tables',
      params: undefined,
    })
    expect(wrapper.text()).toContain('用户信息表')

    await wrapper.get('input[placeholder="输入表名筛选"]').setValue(' user ')
    await button(wrapper, '查询').trigger('click')
    await flushPromises()
    expect(request).toHaveBeenNthCalledWith(2, {
      method: 'get',
      url: '/tool/gen/tables',
      params: { tableName: 'user' },
    })

    await selectTable(wrapper, 'sys_user')
    expect(request).toHaveBeenNthCalledWith(3, {
      method: 'get',
      url: '/tool/gen/table/sys_user',
    })

    const primaryCheckbox = wrapper
      .get('[data-column-name="id"] [data-field="editable"] input')
      .element as HTMLInputElement
    expect(primaryCheckbox.disabled).toBe(true)
    expect(primaryCheckbox.checked).toBe(false)

    await wrapper.get('input[placeholder="例如：system"]').setValue('erp')
    await wrapper.get('input[placeholder="例如：UserInfo"]').setValue('SysUserInfo')
    await wrapper.get('input[placeholder="例如：用户信息"]').setValue('用户档案')
    const labelInputs = wrapper.findAll('input[placeholder="列展示名"]')
    await labelInputs[0]!.setValue('用户主键')
    await labelInputs[1]!.setValue('用户名称')
    await labelInputs[2]!.setValue('备注信息')
    await wrapper
      .get('[data-column-name="name"] [data-field="editable"] input')
      .setValue(true)
    await wrapper
      .get('[data-column-name="remark"] [data-field="in-list"] input')
      .setValue(true)

    const expectedPayload: GenSpec = {
      tableName: 'sys_user',
      moduleName: 'erp',
      className: 'SysUserInfo',
      title: '用户档案',
      columns: [
        {
          columnName: 'id', goName: 'ID', jsonName: 'id', goType: 'int64',
          label: '用户主键', primaryKey: true, nullable: false, editable: false, inList: true,
        },
        {
          columnName: 'name', goName: 'Name', jsonName: 'name', goType: 'string',
          label: '用户名称', primaryKey: false, nullable: false, editable: true, inList: true,
        },
        {
          columnName: 'remark', goName: 'Remark', jsonName: 'remark', goType: 'string',
          label: '备注信息', primaryKey: false, nullable: true, editable: true, inList: true,
        },
      ],
    }

    await button(wrapper, '预览代码').trigger('click')
    await flushPromises()
    expect(request).toHaveBeenNthCalledWith(4, {
      method: 'post',
      url: '/tool/gen/preview',
      data: expectedPayload,
    })
    expect(wrapper.text()).toContain('generated_erp.go')
    expect(wrapper.text()).toContain('erp.ts')
    expect(wrapper.get('.code-preview').text()).toBe('type SysUserInfo struct {}')

    const apiNode = wrapper.findAll('.el-tree-node__content')
      .find((node) => node.text().includes('erp.ts'))
    if (!apiNode) throw new Error('找不到接口文件节点')
    await apiNode.trigger('click')
    expect(wrapper.get('.code-preview').text()).toBe('export interface SysUserInfoItem {}')

    await button(wrapper, '打包下载').trigger('click')
    await flushPromises()
    expect(request).toHaveBeenNthCalledWith(5, {
      method: 'post',
      url: '/tool/gen/download',
      data: expectedPayload,
      responseType: 'blob',
    })
    expect(downloadFile).toHaveBeenCalledWith(zip, 'gen-erp-SysUserInfo.zip')
  })

  it('阻止不合法的模块、类名、标题、列展示名和最小列配置', async () => {
    request
      .mockResolvedValueOnce(apiResponse(tables))
      .mockResolvedValueOnce(apiResponse(makeSpec()))
    const wrapper = mountPage(['tool:gen:list', 'tool:gen:preview', 'tool:gen:code'])
    await flushPromises()
    await selectTable(wrapper, 'sys_user')

    await wrapper.get('input[placeholder="例如：system"]').setValue('1Bad')
    await wrapper.get('input[placeholder="例如：UserInfo"]').setValue('bad_name')
    await wrapper.get('input[placeholder="例如：用户信息"]').setValue('   ')
    await wrapper.findAll('input[placeholder="列展示名"]')[0]!.setValue('主键-1')
    await wrapper
      .get('[data-column-name="remark"] [data-field="editable"] input')
      .setValue(false)
    await wrapper
      .get('[data-column-name="id"] [data-field="in-list"] input')
      .setValue(false)
    await wrapper
      .get('[data-column-name="name"] [data-field="in-list"] input')
      .setValue(false)
    await flushPromises()

    const text = wrapper.text()
    expect(text).toContain('模块名须以小写字母开头')
    expect(text).toContain('类名须为英文大驼峰')
    expect(text).toContain('请输入业务标题')
    expect(text).toContain('展示名仅支持中文')
    expect(text).toContain('至少保留一列非主键字段可写')
    expect(text).toContain('至少保留一列在列表中展示')

    await button(wrapper, '预览代码').trigger('click')
    await flushPromises()
    await button(wrapper, '打包下载').trigger('click')
    await flushPromises()
    expect(request).toHaveBeenCalledTimes(2)
    expect(ElMessage.warning).toHaveBeenCalled()
  })

  it.each([
    ['多个主键', [
      columns[0]!,
      { ...columns[1]!, primaryKey: true },
      columns[2]!,
    ], '仅支持包含且仅包含一个主键的数据表'],
    ['非整数主键', [
      { ...columns[0]!, goType: 'string' },
      columns[1]!,
      columns[2]!,
    ], '仅支持整数自增单主键表'],
    ['可空主键', [
      { ...columns[0]!, nullable: true },
      columns[1]!,
      columns[2]!,
    ], '仅支持整数自增单主键表'],
  ] as const)('拒绝%s的数据表', async (_name, invalidColumns, message) => {
    request
      .mockResolvedValueOnce(apiResponse(tables))
      .mockResolvedValueOnce(apiResponse(makeSpec({ columns: [...invalidColumns] })))
    const wrapper = mountPage(['tool:gen:list', 'tool:gen:preview'])
    await flushPromises()
    await selectTable(wrapper, 'sys_user')

    expect(wrapper.text()).toContain(message)
    await button(wrapper, '预览代码').trigger('click')
    await flushPromises()
    expect(request).toHaveBeenCalledTimes(2)
  })

  it('配置修改后清空旧预览，并丢弃迟到的预览响应', async () => {
    const firstPreview = deferred<ApiResponse<GenPreviewFile[]>>()
    const secondPreview = deferred<ApiResponse<GenPreviewFile[]>>()
    request
      .mockResolvedValueOnce(apiResponse(tables))
      .mockResolvedValueOnce(apiResponse(makeSpec()))
      .mockImplementationOnce(() => firstPreview.promise as never)
      .mockImplementationOnce(() => secondPreview.promise as never)

    const wrapper = mountPage(['tool:gen:list', 'tool:gen:preview'])
    await flushPromises()
    await selectTable(wrapper, 'sys_user')

    await button(wrapper, '预览代码').trigger('click')
    await flushPromises()
    const titleInput = wrapper.get('input[placeholder="例如：用户信息"]')
    await titleInput.setValue('用户档案修订版')
    await flushPromises()

    await button(wrapper, '预览代码').trigger('click')
    await flushPromises()
    secondPreview.resolve(apiResponse([
      { path: 'NewFile.go', content: 'new-content' },
    ]))
    await flushPromises()
    expect(wrapper.get('.code-preview').text()).toBe('new-content')

    firstPreview.resolve(apiResponse([
      { path: 'OldFile.go', content: 'old-content' },
    ]))
    await flushPromises()
    expect(wrapper.text()).toContain('NewFile.go')
    expect(wrapper.text()).not.toContain('OldFile.go')

    await titleInput.setValue('用户档案第二版')
    await flushPromises()
    expect(wrapper.find('.code-preview').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('new-content')
  })

  it('快速切换数据表时忽略较早返回的配置请求', async () => {
    const firstSpec = deferred<ApiResponse<GenSpec>>()
    request
      .mockResolvedValueOnce(apiResponse(tables))
      .mockImplementationOnce(() => firstSpec.promise as never)
      .mockResolvedValueOnce(apiResponse(makeSpec({
        tableName: 'sys_role',
        moduleName: 'role',
        className: 'SysRole',
        title: '角色管理',
      })))

    const wrapper = mountPage(['tool:gen:list'])
    await flushPromises()
    await wrapper.get('[data-table-name="sys_user"]').trigger('click')
    await wrapper.get('[data-table-name="sys_role"]').trigger('click')
    await flushPromises()

    expect((wrapper.get('input[placeholder="例如：system"]').element as HTMLInputElement).value).toBe('role')
    firstSpec.resolve(apiResponse(makeSpec({
      tableName: 'sys_user',
      moduleName: 'user',
      className: 'SysUser',
      title: '用户管理',
    })))
    await flushPromises()
    expect((wrapper.get('input[placeholder="例如：system"]').element as HTMLInputElement).value).toBe('role')
    expect((wrapper.get('input[placeholder="例如：用户信息"]').element as HTMLInputElement).value).toBe('角色管理')
  })
})
