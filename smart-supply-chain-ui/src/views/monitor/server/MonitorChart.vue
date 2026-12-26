<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { BarChart, GaugeChart } from 'echarts/charts'
import { GridComponent, TooltipComponent } from 'echarts/components'
import { init, use, type ECharts, type EChartsCoreOption } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'

use([BarChart, GaugeChart, GridComponent, TooltipComponent, CanvasRenderer])

const props = defineProps<{ option: EChartsCoreOption }>()
const container = ref<HTMLElement>()
let chart: ECharts | undefined
let observer: ResizeObserver | undefined

function draw() {
  chart?.setOption(props.option, { notMerge: true })
}

onMounted(() => {
  chart = init(container.value!)
  draw()
  observer = new ResizeObserver(() => chart?.resize())
  observer.observe(container.value!)
})
watch(() => props.option, draw)
onBeforeUnmount(() => {
  observer?.disconnect()
  chart?.dispose()
})
</script>

<template>
  <div ref="container" role="img" />
</template>
