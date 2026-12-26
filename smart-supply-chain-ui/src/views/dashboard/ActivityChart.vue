<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { init, use, type ECharts } from 'echarts/core'
import { BarChart } from 'echarts/charts'
import { GridComponent, TooltipComponent } from 'echarts/components'
import { CanvasRenderer } from 'echarts/renderers'
import type { ActivitySeries } from './activity'

use([BarChart, GridComponent, TooltipComponent, CanvasRenderer])

const props = defineProps<{ days: Date[]; series: ActivitySeries[] }>()
const container = ref<HTMLElement>()
let chart: ECharts | undefined
let observer: ResizeObserver | undefined

function draw() {
  chart?.setOption({
    grid: { left: 36, top: 18, right: 12, bottom: 34 },
    tooltip: { trigger: 'axis', confine: true, axisPointer: { type: 'shadow' } },
    xAxis: {
      type: 'category',
      data: props.days.map(day => (day.getMonth() + 1) + '/' + day.getDate()),
      axisTick: { show: false },
      axisLine: { show: false },
      axisLabel: { color: '#617877', margin: 14, hideOverlap: true },
    },
    yAxis: {
      type: 'value', minInterval: 1, min: 0, splitNumber: 4,
      axisLabel: { color: '#617877' },
      splitLine: { lineStyle: { color: '#e4ecea', type: 'dashed' } },
    },
    series: props.series.map(item => ({
      name: item.name, type: 'bar', data: item.data, barMaxWidth: 22,
      itemStyle: { color: item.color, borderRadius: [4, 4, 0, 0] },
    })),
  }, { notMerge: true })
}

onMounted(() => {
  chart = init(container.value!)
  draw()
  observer = new ResizeObserver(() => chart?.resize())
  observer.observe(container.value!)
})
watch(() => props.series, draw)
onBeforeUnmount(() => {
  observer?.disconnect()
  chart?.dispose()
})
</script>

<template>
  <div ref="container" class="chart" role="img" :aria-label="series.map(item => item.name + ' ' + item.data.join(', ')).join(' / ')" />
</template>

<style scoped>
.chart { width: 100%; height: 260px; }
</style>
