<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { Delete, Refresh, Search } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  clearCacheAll,
  clearCacheKey,
  clearCacheName,
  getCacheKeys,
  getCacheNames,
  getCacheValue,
  type CacheName,
  type CacheValue,
} from '../../../api/cache'
import { useUserStore } from '../../../stores/user'

const userStore = useUserStore()
const canView = computed(() => userStore.hasPermission('monitor:cache:list'))
// 单个键、分类及全部业务缓存清理均受同一删除权限约束
const canRemove = computed(() => userStore.hasPermission('monitor:cache:remove'))

const names = ref<CacheName[]>([])
const selectedName = ref('')
const keys = ref<string[]>([])
const selectedKey = ref('')
const currentValue = ref<CacheValue | null>(null)
const keyFilter = ref('')

const namesLoading = ref(false)
const keysLoading = ref(false)
const valueLoading = ref(false)
const refreshLoading = ref(false)
const clearing = ref('')

let unmounted = false
let namesRequestId = 0
let keysRequestId = 0
let valueRequestId = 0

const filteredKeys = computed(() => {
  const keyword = keyFilter.value.trim().toLowerCase()
  if (!keyword) return keys.value
  return keys.value.filter((key) => key.toLowerCase().includes(keyword))
})
const valuePresentation = computed(() => {
  const raw = currentValue.value?.cacheValue ?? ''
  if (!raw.trim()) return { kind: 'text' as const, text: raw }
  try {
    const parsed: unknown = JSON.parse(raw)
    return { kind: 'json' as const, text: JSON.stringify(parsed, null, 2) ?? raw }
  } catch {
    return { kind: 'text' as const, text: raw }
  }
})

function cacheTypeLabel(cacheName: string) {
  if (cacheName.startsWith('sys_dict:')) return '字典缓存'
  if (cacheName.startsWith('sys_config:')) return '参数缓存'
  return '业务缓存'
}

function invalidateValue() {
  valueRequestId += 1
  valueLoading.value = false
  selectedKey.value = ''
  currentValue.value = null
}

function resetKeyAndValue() {
  keysRequestId += 1
  invalidateValue()
  keysLoading.value = false
  keys.value = []
  keyFilter.value = ''
}

async function loadNames() {
  const id = ++namesRequestId
  namesLoading.value = true
  try {
    const response = await getCacheNames()
    if (unmounted || id !== namesRequestId) return false
    names.value = response.data ?? []
    return true
  } catch {
    // 请求拦截器已提示错误，保留当前页面数据以便刷新重试
    return false
  } finally {
    if (!unmounted && id === namesRequestId) namesLoading.value = false
  }
}

async function loadValue(cacheName: string, cacheKey: string) {
  const id = ++valueRequestId
  selectedKey.value = cacheKey
  currentValue.value = null
  valueLoading.value = true
  try {
    const response = await getCacheValue(cacheName, cacheKey)
    if (unmounted || id !== valueRequestId || selectedName.value !== cacheName || selectedKey.value !== cacheKey) return
    currentValue.value = response.data ?? null
  } catch {
    if (!unmounted && id === valueRequestId && selectedName.value === cacheName && selectedKey.value === cacheKey) {
      currentValue.value = null
    }
  } finally {
    if (!unmounted && id === valueRequestId) valueLoading.value = false
  }
}

async function loadKeys(cacheName: string, preferredKey = '') {
  const id = ++keysRequestId
  invalidateValue()
  keysLoading.value = true
  try {
    const response = await getCacheKeys(cacheName)
    if (unmounted || id !== keysRequestId || selectedName.value !== cacheName) return
    const nextKeys = response.data ?? []
    keys.value = nextKeys
    keysLoading.value = false
    const nextKey = preferredKey && nextKeys.includes(preferredKey) ? preferredKey : (nextKeys[0] ?? '')
    if (nextKey) void loadValue(cacheName, nextKey)
  } catch {
    if (!unmounted && id === keysRequestId && selectedName.value === cacheName) {
      keys.value = []
    }
  } finally {
    if (!unmounted && id === keysRequestId) keysLoading.value = false
  }
}

async function refreshAll() {
  if (!canView.value || refreshLoading.value) return
  refreshLoading.value = true
  const preferredName = selectedName.value
  const preferredKey = selectedKey.value
  try {
    const loaded = await loadNames()
    if (!loaded) return
    if (!names.value.length) {
      selectedName.value = ''
      resetKeyAndValue()
      return
    }
    const nextName = names.value.some((item) => item.cacheName === preferredName)
      ? preferredName
      : names.value[0]!.cacheName
    if (nextName !== preferredName) keyFilter.value = ''
    selectedName.value = nextName
    await loadKeys(nextName, preferredKey)
  } finally {
    if (!unmounted) refreshLoading.value = false
  }
}

async function selectCacheName(cacheName: string) {
  if (!canView.value || clearing.value || refreshLoading.value || cacheName === selectedName.value) return
  selectedName.value = cacheName
  keys.value = []
  keyFilter.value = ''
  await loadKeys(cacheName)
}

async function selectCacheKey(cacheKey: string) {
  if (!selectedName.value || clearing.value || refreshLoading.value) return
  if (cacheKey === selectedKey.value && (valueLoading.value || currentValue.value !== null)) return
  await loadValue(selectedName.value, cacheKey)
}

async function removeCacheKey(cacheKey: string) {
  if (!canRemove.value || !selectedName.value || clearing.value || refreshLoading.value || keysLoading.value) return
  clearing.value = `key:${cacheKey}`
  try {
    const confirmed = await ElMessageBox.confirm(
      `确认清理缓存键“${cacheKey}”吗？仅删除该字典或参数缓存，其他 Redis 数据不受影响。`,
      '清理缓存键',
      { type: 'warning', confirmButtonText: '清理', cancelButtonText: '取消' },
    ).catch(() => false)
    if (!confirmed) return
    await clearCacheKey(cacheKey)
    ElMessage.success('缓存键已清理')
    const preferredKey = selectedKey.value === cacheKey ? '' : selectedKey.value
    await loadKeys(selectedName.value, preferredKey)
  } catch {
    // 请求拦截器已提示错误，保留已有列表与值便于重试
  } finally {
    clearing.value = ''
  }
}

async function removeCurrentType() {
  const cacheName = selectedName.value
  if (!canRemove.value || !cacheName || clearing.value || refreshLoading.value || keysLoading.value) return
  clearing.value = 'name'
  try {
    const label = names.value.find((item) => item.cacheName === cacheName)?.remark || cacheTypeLabel(cacheName)
    const confirmed = await ElMessageBox.confirm(
      `确认清理“${label}”（${cacheName}）下的全部缓存键吗？仅影响该字典或参数分类，其他 Redis 数据不受影响。`,
      '清理当前分类',
      { type: 'warning', confirmButtonText: '清理分类', cancelButtonText: '取消' },
    ).catch(() => false)
    if (!confirmed) return
    await clearCacheName(cacheName)
    ElMessage.success('当前分类缓存已清理')
    keyFilter.value = ''
    await loadKeys(cacheName)
  } catch {
    // 请求拦截器已提示错误
  } finally {
    clearing.value = ''
  }
}

async function removeAllBusinessCaches() {
  if (!canRemove.value || clearing.value || refreshLoading.value || keysLoading.value) return
  clearing.value = 'all'
  try {
    const confirmed = await ElMessageBox.confirm(
      '确认清理全部字典与系统参数业务缓存吗？将清理 sys_dict: 与 sys_config: 下的缓存键，其他 Redis 数据不受影响。',
      '清理全部业务缓存',
      { type: 'warning', confirmButtonText: '清理全部', cancelButtonText: '取消' },
    ).catch(() => false)
    if (!confirmed) return
    await clearCacheAll()
    ElMessage.success('字典与参数业务缓存已清理')
    resetKeyAndValue()
    await refreshAll()
  } catch {
    // 请求拦截器已提示错误
  } finally {
    clearing.value = ''
  }
}

onMounted(() => {
  if (canView.value) void refreshAll()
})

onBeforeUnmount(() => {
  unmounted = true
  namesRequestId += 1
  keysRequestId += 1
  valueRequestId += 1
})
</script>

<template>
  <section class="page">
    <header class="page-header">
      <div>
        <h1>业务缓存</h1>
        <p>管理数据字典（sys_dict:）和系统参数（sys_config:）</p>
      </div>
      <div v-if="canView" class="header-actions">
        <el-button
          :icon="Refresh"
          :loading="refreshLoading"
          :disabled="Boolean(clearing) || keysLoading || valueLoading"
          @click="refreshAll"
        >
          刷新
        </el-button>
        <el-button
          v-if="canRemove"
          type="danger"
          plain
          :icon="Delete"
          :loading="clearing === 'all'"
          :disabled="Boolean(clearing) || refreshLoading || keysLoading"
          @click="removeAllBusinessCaches"
        >
          清理全部业务缓存
        </el-button>
      </div>
    </header>

    <el-result
      v-if="!canView"
      icon="warning"
      title="无缓存查看权限"
      sub-title="当前账号缺少 monitor:cache:list 权限，无法查看缓存数据。"
    />

    <template v-else>
      <div class="workspace">
        <section class="panel keys-panel">
          <div class="panel-header">
            <h2>缓存键</h2>
            <el-button
              v-if="canRemove"
              text
              type="danger"
              :icon="Delete"
              :loading="clearing === 'name'"
              :disabled="!selectedName || !keys.length || Boolean(clearing) || refreshLoading || keysLoading"
              @click="removeCurrentType"
            >
              清理当前分类
            </el-button>
          </div>

          <div class="key-controls">
            <el-select
              class="type-select"
              :model-value="selectedName"
              placeholder="选择缓存类型"
              :disabled="namesLoading || refreshLoading || Boolean(clearing)"
              @change="selectCacheName"
            >
              <el-option
                v-for="item in names"
                :key="item.cacheName"
                :label="item.remark || cacheTypeLabel(item.cacheName)"
                :value="item.cacheName"
              />
            </el-select>
            <el-input
              v-model="keyFilter"
              clearable
              :prefix-icon="Search"
              placeholder="筛选完整键名"
              :disabled="!selectedName"
            />
          </div>

          <div class="list-summary">
            <span>
              共 {{ keys.length }} 个键
              <template v-if="keyFilter.trim()">，匹配 {{ filteredKeys.length }} 个</template>
            </span>
            <span v-if="selectedName" class="type-prefix">{{ selectedName }}</span>
          </div>

          <div v-loading="namesLoading || keysLoading" class="key-container">
            <ul v-if="filteredKeys.length" class="key-list">
              <li v-for="key in filteredKeys" :key="key" class="key-item" :class="{ active: selectedKey === key }">
                <button
                  class="key-select"
                  type="button"
                  :disabled="Boolean(clearing) || refreshLoading || keysLoading"
                  :title="key"
                  @click="selectCacheKey(key)"
                >
                  <code>{{ key }}</code>
                </button>
                <el-button
                  v-if="canRemove"
                  text
                  type="danger"
                  size="small"
                  :loading="clearing === 'key:' + key"
                  :disabled="Boolean(clearing) || refreshLoading || keysLoading"
                  @click="removeCacheKey(key)"
                >
                  清理
                </el-button>
              </li>
            </ul>
            <el-empty
              v-else-if="!namesLoading && !keysLoading"
              :image-size="72"
              :description="keys.length ? '没有匹配的缓存键' : (selectedName ? '当前分类暂无缓存键' : '暂无缓存类型')"
            />
          </div>
        </section>

        <section class="panel value-panel">
          <div class="panel-header">
            <h2>缓存值</h2>
            <el-tag
              v-if="currentValue"
              :type="valuePresentation.kind === 'json' ? 'success' : 'info'"
              size="small"
              effect="plain"
            >
              {{ valuePresentation.kind === 'json' ? 'JSON' : '文本' }}
            </el-tag>
          </div>

          <div v-if="currentValue" class="value-meta">
            <span><em>类型</em><code>{{ currentValue.cacheName }}</code></span>
            <span><em>完整键</em><code>{{ currentValue.cacheKey }}</code></span>
          </div>

          <div v-loading="valueLoading" class="value-body">
            <template v-if="currentValue">
              <pre
                v-if="currentValue.cacheValue !== ''"
                class="value-pre"
                :class="{ text: valuePresentation.kind === 'text' }"
              >{{ valuePresentation.text }}</pre>
              <el-empty v-else description="缓存值为空字符串" :image-size="64" />
            </template>
            <el-empty
              v-else-if="!valueLoading"
              :image-size="64"
              :description="selectedKey ? '无法读取缓存值' : '选择缓存键查看值'"
            />
          </div>
        </section>
      </div>
    </template>
  </section>
</template>

<style scoped>
.page { display: grid; grid-template-columns: minmax(0, 1fr); gap: 14px; color: #243b39; }
.page-header { display: flex; align-items: flex-end; justify-content: space-between; gap: 14px; flex-wrap: wrap; padding: 18px 20px; background: #fff; border: 1px solid #dce5e2; border-radius: 6px; }
.page-header h1 { margin: 0; color: #1e3735; font-size: 20px; line-height: 1.3; }
.page-header p { margin: 4px 0 0; color: #68807c; font-size: 13px; }
.header-actions { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
.header-actions .el-button { margin-left: 0; }
.workspace { display: grid; grid-template-columns: minmax(332px, .95fr) minmax(0, 1.55fr); gap: 14px; align-items: start; }
.panel { min-width: 0; padding: 18px 20px; background: #fff; border: 1px solid #dce5e2; border-radius: 6px; }
.panel-header { display: flex; align-items: flex-start; justify-content: space-between; gap: 10px; margin-bottom: 12px; }
.keys-panel .panel-header { align-items: center; }
.panel-header h2 { margin: 0; color: #1e3735; font-size: 15px; line-height: 1.4; }
.panel-header .el-button { margin-left: 0; }
.key-controls { display: grid; grid-template-columns: minmax(150px, .85fr) minmax(140px, 1.15fr); gap: 10px; }
.type-select { width: 100%; }
.list-summary { display: flex; justify-content: space-between; gap: 10px; margin: 10px 0 6px; color: #718782; font-size: 12px; }
.type-prefix { min-width: 0; overflow: hidden; color: #42635e; font-family: ui-monospace, SFMono-Regular, Menlo, monospace; text-overflow: ellipsis; white-space: nowrap; }
.key-container { position: relative; min-height: 280px; max-height: 460px; overflow: auto; background: #fbfdfc; border: 1px solid #e5eeeb; border-radius: 6px; }
.key-list { margin: 0; padding: 0; list-style: none; }
.key-item { display: grid; grid-template-columns: minmax(0, 1fr) auto; align-items: center; gap: 6px; padding-right: 8px; border-bottom: 1px solid #e8f0ed; }
.key-item:last-child { border-bottom: 0; }
.key-item.active { background: #eaf5f2; box-shadow: inset 3px 0 0 #13786b; }
.key-select { min-width: 0; padding: 10px 12px; border: 0; background: transparent; color: #2d4946; text-align: left; cursor: pointer; }
.key-select:disabled { color: #8a9b98; cursor: not-allowed; }
.key-select code { display: block; font: 500 12px/1.45 ui-monospace, SFMono-Regular, Menlo, monospace; overflow-wrap: anywhere; }
.key-item.active .key-select code { color: #0f5e55; font-weight: 600; }
.key-item .el-button { margin-left: 0; }
.value-panel { min-width: 0; }
.value-meta { display: grid; gap: 7px; margin: 0 0 12px; padding: 10px 12px; background: #f7faf9; border: 1px solid #e5eeeb; border-radius: 5px; font-size: 12px; }
.value-meta span { display: flex; gap: 8px; min-width: 0; }
.value-meta em { flex: 0 0 auto; color: #718782; font-style: normal; }
.value-meta code { min-width: 0; color: #2d4946; font-family: ui-monospace, SFMono-Regular, Menlo, monospace; overflow-wrap: anywhere; }
.value-body { position: relative; min-height: 280px; }
.value-pre { max-height: 560px; margin: 0; padding: 14px; overflow: auto; color: #243b39; background: #f6faf8; border: 1px solid #e1ebe8; border-radius: 6px; font: 12px/1.65 ui-monospace, SFMono-Regular, Menlo, monospace; white-space: pre-wrap; overflow-wrap: anywhere; tab-size: 2; }
.value-pre.text { font-family: inherit; font-size: 13px; line-height: 1.7; }
:deep(.el-result) { padding: 32px 16px; background: #fff; border: 1px solid #dce5e2; border-radius: 6px; }
@media (max-width: 960px) {
  .workspace { grid-template-columns: minmax(0, 1fr); }
  .key-container { max-height: 330px; }
  .value-body { min-height: 220px; }
}
@media (max-width: 560px) {
  .page-header, .panel { padding: 14px; }
  .header-actions { width: 100%; }
  .key-controls { grid-template-columns: minmax(0, 1fr); }
  .panel-header { flex-wrap: wrap; }
  .type-prefix { display: none; }
  .key-container { min-height: 220px; }
  .value-meta { padding: 9px 10px; }
}
</style>
