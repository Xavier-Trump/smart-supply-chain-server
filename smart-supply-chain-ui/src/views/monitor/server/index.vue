<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { Refresh } from '@element-plus/icons-vue'
import MonitorChart from './MonitorChart.vue'
import { getServerInfo } from '../../../api/monitor'
import type { ServerInfo } from '../../../types/monitor'
import { formatDateTime } from '../../../utils/format'

const server = ref<ServerInfo | null>(null)
const loading = ref(false)
const errorMessage = ref('')
const updatedAt = ref<Date | null>(null)

const updatedText = computed(() => updatedAt.value ? formatDateTime(updatedAt.value.toISOString()) : '')
const diskChartHeight = computed(() => Math.max(168, (server.value?.disks.length ?? 0) * 42 + 54))
const cpuChartLabel = computed(() =>
  `CPU 使用率 ${formatPercent(server.value?.cpu.usage ?? 0)}，${formatInteger(server.value?.cpu.cores ?? 0)} 个逻辑核心`,
)
const memoryChartLabel = computed(() => {
  const memory = server.value?.memory
  if (!memory) return '内存使用率 0%'
  return `内存使用率 ${formatPercent(memory.usage)}，已用 ${formatBytes(memory.used)}，总计 ${formatBytes(memory.total)}`
})
const diskChartLabel = computed(() => {
  const disks = server.value?.disks ?? []
  if (!disks.length) return '暂无磁盘信息'
  return disks.map((disk) => `${disk.path} 使用率 ${formatPercent(disk.usage)}`).join('，')
})

function clampPercent(value: number) {
  if (!Number.isFinite(value)) return 0
  return Math.min(100, Math.max(0, value))
}

function percentValue(value: number) {
  return Math.round(clampPercent(value) * 10) / 10
}

function formatPercent(value: number) {
  return `${percentValue(value)}%`
}

function usageColor(value: number) {
  const percent = clampPercent(value)
  if (percent >= 85) return '#c94d3f'
  if (percent >= 70) return '#d47a28'
  return '#13786b'
}

function formatInteger(value: number) {
  if (!Number.isFinite(value)) return '0'
  return Math.max(0, Math.round(value)).toLocaleString('zh-CN')
}

/** 容量统一按 1024 进制换算，保留至多两位小数 */
function formatBytes(value: number) {
  if (!Number.isFinite(value) || value <= 0) return '0 B'
  const units = ['B', 'KiB', 'MiB', 'GiB', 'TiB']
  const exponent = Math.min(Math.floor(Math.log(value) / Math.log(1024)), units.length - 1)
  const scaled = value / 1024 ** exponent
  const formatted = scaled.toLocaleString('zh-CN', {
    minimumFractionDigits: 0,
    maximumFractionDigits: exponent === 0 ? 0 : 2,
  })
  return `${formatted} ${units[exponent]}`
}

/** 将秒数压缩为易读的运行时长 */
function formatUptime(seconds: number) {
  const total = Number.isFinite(seconds) ? Math.max(0, Math.floor(seconds)) : 0
  const days = Math.floor(total / 86400)
  const hours = Math.floor((total % 86400) / 3600)
  const minutes = Math.floor((total % 3600) / 60)
  if (days > 0) return `${days} 天 ${hours} 小时`
  if (hours > 0) return `${hours} 小时 ${minutes} 分钟`
  if (minutes > 0) return `${minutes} 分钟`
  return `${total % 60} 秒`
}

function gaugeOption(value: number) {
  return {
    animationDuration: 450,
    series: [
      {
        type: 'gauge',
        min: 0,
        max: 100,
        startAngle: 210,
        endAngle: -30,
        center: ['50%', '54%'],
        radius: '88%',
        progress: {
          show: true,
          width: 10,
          roundCap: true,
          itemStyle: { color: usageColor(value) },
        },
        axisLine: {
          roundCap: true,
          lineStyle: { width: 10, color: [[1, '#e7efed']] },
        },
        axisTick: { show: false },
        splitLine: { show: false },
        axisLabel: { show: false },
        pointer: { show: false },
        anchor: { show: false },
        title: { show: false },
        detail: {
          valueAnimation: true,
          offsetCenter: [0, '0%'],
          formatter: '{value}%',
          color: '#203e39',
          fontSize: 26,
          fontWeight: 700,
        },
        data: [{ value: percentValue(value) }],
      },
    ],
  }
}

function diskOption(info: ServerInfo) {
  return {
    animationDuration: 450,
    grid: { left: 58, right: 42, top: 8, bottom: 28 },
    tooltip: { trigger: 'axis', confine: true, axisPointer: { type: 'shadow' } },
    xAxis: {
      type: 'value',
      min: 0,
      max: 100,
      interval: 25,
      axisTick: { show: false },
      axisLine: { show: false },
      axisLabel: { color: '#617877', fontSize: 11, hideOverlap: true, showMinLabel: true, showMaxLabel: true, formatter: '{value}%' },
      splitLine: { lineStyle: { color: '#e4ecea', type: 'dashed' } },
    },
    yAxis: {
      type: 'category',
      inverse: true,
      data: info.disks.map((disk) => disk.path),
      axisTick: { show: false },
      axisLine: { show: false },
      axisLabel: { color: '#405855', fontSize: 12, width: 48, overflow: 'truncate' },
    },
    series: [
      {
        name: '磁盘使用率',
        type: 'bar',
        barMaxWidth: 14,
        showBackground: true,
        backgroundStyle: { color: '#e8f0ed', borderRadius: [0, 4, 4, 0] },
        data: info.disks.map((disk) => ({
          value: percentValue(disk.usage),
          itemStyle: { color: usageColor(disk.usage), borderRadius: [0, 4, 4, 0] },
        })),
        label: { show: true, position: 'right', color: '#405855', fontSize: 11, formatter: '{c}%' },
      },
    ],
  }
}

async function load() {
  if (loading.value) return
  loading.value = true
  errorMessage.value = ''
  try {
    const response = await getServerInfo()
    if (!response.data) throw new Error('empty server info')
    server.value = response.data
    updatedAt.value = new Date()
  } catch {
    errorMessage.value = server.value
      ? '刷新失败，当前展示上一次成功采集的数据，请稍后重试。'
      : '无法获取服务器监控数据，请检查服务状态后重试。'
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <section class="page">
    <header class="page-header">
      <h1>资源概览</h1>
      <div class="header-actions">
        <span v-if="updatedText" class="updated-at">刷新于 <span class="date">{{ updatedText.slice(0, 10) }}&nbsp;</span>{{ updatedText.slice(11) }}</span>
        <el-button type="primary" :icon="Refresh" :loading="loading" @click="load">刷新</el-button>
      </div>
    </header>

    <div v-if="errorMessage && server" class="refresh-warning" role="alert" aria-live="polite">
      <span>{{ errorMessage }}</span>
      <el-button text type="primary" :loading="loading" @click="load">重试</el-button>
    </div>

    <el-result v-if="!server && errorMessage" icon="error" title="服务器监控加载失败" :sub-title="errorMessage">
      <template #extra>
        <el-button type="primary" :icon="Refresh" :loading="loading" @click="load">重试</el-button>
      </template>
    </el-result>

    <div v-else-if="!server" v-loading="true" class="loading-placeholder">
      <span>正在加载服务器监控数据…</span>
    </div>

    <template v-else>
      <div class="usage-grid">
        <article class="panel usage-panel">
          <div class="panel-heading">
            <div>
              <h2>CPU 使用率</h2>
              <p>{{ formatInteger(server.cpu.cores) }} 个逻辑核心</p>
            </div>
          </div>
          <MonitorChart :option="gaugeOption(server.cpu.usage)" class="gauge-chart" :aria-label="cpuChartLabel" />
        </article>

        <article class="panel usage-panel">
          <div class="panel-heading">
            <div>
              <h2>内存使用率</h2>
              <p>{{ formatBytes(server.memory.used) }} / {{ formatBytes(server.memory.total) }}</p>
            </div>
          </div>
          <MonitorChart :option="gaugeOption(server.memory.usage)" class="gauge-chart" :aria-label="memoryChartLabel" />
        </article>
      </div>

      <div class="lower-grid">
        <article class="panel disk-panel">
          <div class="panel-heading">
            <h2>磁盘使用情况</h2>
            <span class="count-chip">{{ server.disks.length }} 个挂载点</span>
          </div>

          <MonitorChart v-if="server.disks.length" :option="diskOption(server)" class="disk-chart" :style="{ height: diskChartHeight + 'px' }" :aria-label="diskChartLabel" />
          <el-empty v-else description="暂无磁盘信息" :image-size="72" />

          <ul v-if="server.disks.length" class="disk-list">
            <li v-for="disk in server.disks" :key="`${disk.path}:${disk.fsType}`">
              <div class="disk-name">
                <code>{{ disk.path || '-' }}</code>
                <span>{{ disk.fsType || '-' }}</span>
              </div>
              <div class="disk-capacity">{{ formatBytes(disk.used) }} / {{ formatBytes(disk.total) }}</div>
              <strong :style="{ color: usageColor(disk.usage) }">{{ formatPercent(disk.usage) }}</strong>
            </li>
          </ul>
        </article>

        <article class="panel runtime-panel">
          <div class="panel-heading">
            <h2>Go 运行信息</h2>
          </div>
          <dl class="runtime-grid">
            <div>
              <dt>Go 版本</dt>
              <dd>{{ server.runtime.version || '-' }}</dd>
            </div>
            <div>
              <dt>操作系统</dt>
              <dd>{{ server.runtime.os || '-' }}</dd>
            </div>
            <div>
              <dt>系统架构</dt>
              <dd>{{ server.runtime.arch || '-' }}</dd>
            </div>
            <div>
              <dt>协程数</dt>
              <dd>{{ formatInteger(server.runtime.goroutines) }}</dd>
            </div>
            <div>
              <dt>堆内存分配</dt>
              <dd>{{ formatBytes(server.runtime.heapAlloc) }}</dd>
            </div>
            <div>
              <dt>运行时长</dt>
              <dd>{{ formatUptime(server.runtime.uptime) }}</dd>
            </div>
          </dl>
        </article>
      </div>
    </template>
  </section>
</template>

<style scoped>
.page { display: grid; grid-template-columns: minmax(0, 1fr); gap: 14px; color: #243b39; }
.page-header { display: flex; align-items: center; justify-content: space-between; gap: 14px; flex-wrap: wrap; }
.page-header h1 { margin: 0; color: #1e3735; font-size: 20px; line-height: 1.3; }
.header-actions { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; }
.updated-at { color: #718782; font-size: 12px; font-variant-numeric: tabular-nums; }
.panel { min-width: 0; padding: 18px 20px; background: #fff; border: 1px solid #dce5e2; border-radius: 6px; }
.panel-heading { display: flex; align-items: flex-start; justify-content: space-between; gap: 12px; }
.panel-heading h2 { margin: 0; color: #1e3735; font-size: 15px; line-height: 1.4; }
.panel-heading p { margin: 3px 0 0; color: #68807c; font-size: 12px; }
.usage-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 14px; }
.gauge-chart { width: 100%; height: 166px; }
.lower-grid { display: grid; grid-template-columns: minmax(0, 1.45fr) minmax(280px, .85fr); gap: 14px; align-items: start; }
.count-chip { flex-shrink: 0; padding: 2px 8px; border-radius: 10px; background: #edf5f3; color: #42635e; font-size: 11px; }
.disk-chart { width: 100%; min-height: 168px; margin-top: 10px; }
.disk-list { list-style: none; margin: 6px 0 0; padding: 0; border-top: 1px solid #edf2f0; }
.disk-list li { display: grid; grid-template-columns: minmax(0, 1fr) auto 56px; align-items: center; gap: 12px; padding: 9px 0; border-bottom: 1px solid #edf2f0; font-size: 12px; }
.disk-list li:last-child { padding-bottom: 0; border-bottom: 0; }
.disk-name { display: flex; align-items: center; gap: 8px; min-width: 0; }
.disk-name code { min-width: 0; overflow: hidden; color: #2d4946; font: 600 12px ui-monospace, SFMono-Regular, Menlo, monospace; text-overflow: ellipsis; white-space: nowrap; }
.disk-name span { flex-shrink: 0; padding: 1px 6px; border-radius: 3px; background: #eef4f2; color: #5f7773; font-size: 11px; }
.disk-capacity { color: #617877; white-space: nowrap; font-variant-numeric: tabular-nums; }
.disk-list strong { text-align: right; font-variant-numeric: tabular-nums; }
.runtime-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px; margin: 14px 0 0; }
.runtime-grid div { min-width: 0; padding: 10px 12px; background: #f7faf9; border: 1px solid #e5eeeb; border-radius: 5px; }
.runtime-grid dt { margin-bottom: 4px; color: #68807c; font-size: 11px; }
.runtime-grid dd { margin: 0; overflow-wrap: anywhere; color: #203e39; font-size: 13px; font-weight: 600; font-variant-numeric: tabular-nums; }
.refresh-warning { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 9px 14px; border: 1px solid #f0d8b5; border-radius: 5px; background: #fdf7ec; color: #9b5c16; font-size: 13px; }
.loading-placeholder { display: grid; place-items: center; min-height: 280px; background: #fff; border: 1px solid #dce5e2; border-radius: 6px; color: #68807c; font-size: 13px; }
:deep(.el-result) { padding: 32px 16px; background: #fff; border: 1px solid #dce5e2; border-radius: 6px; }
@media (max-width: 960px) {
  .lower-grid { grid-template-columns: 1fr; }
}
@media (max-width: 560px) {
  .panel { padding: 14px; }
  .usage-grid { grid-template-columns: 1fr; }
  .gauge-chart { height: 154px; }
  .header-actions { width: 100%; justify-content: space-between; }
  .updated-at { font-size: 11px; }
  .updated-at .date { display: none; }
  .disk-list li { grid-template-columns: minmax(0, 1fr) auto; row-gap: 3px; }
  .disk-capacity { grid-column: 1 / 2; }
  .disk-list strong { grid-column: 2 / 3; grid-row: 2; }
  .runtime-grid { grid-template-columns: 1fr; }
}
</style>
