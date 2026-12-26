<script setup lang="ts">
import { computed, defineAsyncComponent, onMounted, ref } from 'vue'
import { ArrowRight, CircleCheck, Clock, Files, Plus, Promotion, Refresh } from '@element-plus/icons-vue'
import { useRouter } from 'vue-router'
import { listDefinitions } from '../../api/form'
import { listFinishedTasks, listMyProcesses, listTodoTasks } from '../../api/workflow'
import { useUserStore } from '../../stores/user'
import type { FlowTask } from '../../types/workflow'
import { formatDateTime } from '../../utils/format'
import { locale } from '../../utils/locale'
import { countByDay, recentDays, type ActivitySeries } from './activity'

const ActivityChart = defineAsyncComponent(() => import('./ActivityChart.vue'))
const router = useRouter()
const userStore = useUserStore()
const loading = ref(false)
const refreshed = ref(new Date())
const period = ref(7)
const sampleSize = 50
const english = computed(() => locale.value === 'en')
const canStart = computed(() => router.hasRoute('FlowStart') && userStore.hasPermission('flowable:instance:start'))
const canView = computed(() => router.hasRoute('FlowDetail') && userStore.hasPermission('flowable:instance:query'))
const pending = ref<FlowTask[]>([])
const finished = ref<Array<string | null>>([])
const started = ref<Array<string | null>>([])

// 统计取接口总数，图表使用按办理或发起时间倒序的最近一页
const metrics = [
  {
    route: 'FlowTodo', permission: 'flowable:task:list', icon: Clock, color: '#bc631f',
    zh: '我的待办', en: 'Pending tasks',
    async load() {
      const page = await listTodoTasks({ pageNum: 1, pageSize: 5 })
      pending.value = page.rows ?? []
      return page.total
    },
  },
  {
    route: 'FlowFinished', permission: 'flowable:task:list', icon: CircleCheck, color: '#168372',
    zh: '我的已办', en: 'Completed tasks',
    async load() {
      const page = await listFinishedTasks({ pageNum: 1, pageSize: sampleSize })
      finished.value = (page.rows ?? []).map(task => task.finishTime)
      return page.total
    },
  },
  {
    route: 'FlowMyProcess', permission: 'flowable:instance:list', icon: Promotion, color: '#426eb5',
    zh: '我发起的', en: 'My requests',
    async load() {
      const page = await listMyProcesses({ pageNum: 1, pageSize: sampleSize })
      started.value = (page.rows ?? []).map(instance => instance.startTime)
      return page.total
    },
  },
  {
    route: 'FlowDefinition', permission: 'flowable:definition:list', icon: Files, color: '#8260a9',
    zh: '流程定义', en: 'Process definitions',
    async load() {
      return (await listDefinitions({ pageNum: 1, pageSize: 1 })).total
    },
  },
]
const cards = computed(() => metrics.filter(item => router.hasRoute(item.route) && userStore.hasPermission(item.permission)))
const totals = ref<Record<string, number>>({})
const days = computed(() => recentDays(period.value, refreshed.value))
const series = computed(() => {
  const lines: ActivitySeries[] = []
  if (totals.value.FlowFinished !== undefined) {
    lines.push({ name: english.value ? 'Tasks completed' : '办理任务', color: '#168372', data: countByDay(days.value, finished.value) })
  }
  if (totals.value.FlowMyProcess !== undefined) {
    lines.push({ name: english.value ? 'Requests started' : '发起流程', color: '#ee984b', data: countByDay(days.value, started.value) })
  }
  return lines
})
const limited = computed(() => (totals.value.FlowFinished ?? 0) > sampleSize || (totals.value.FlowMyProcess ?? 0) > sampleSize)
const failed = computed(() => !loading.value && cards.value.some(card => totals.value[card.route] === undefined))

async function refresh() {
  if (loading.value) return
  loading.value = true
  const visible = cards.value
  const results = await Promise.allSettled(visible.map(item => item.load()))
  const next: Record<string, number> = {}
  results.forEach((result, index) => {
    if (result.status === 'fulfilled') next[visible[index]!.route] = result.value
  })
  totals.value = next
  refreshed.value = new Date()
  loading.value = false
}

onMounted(refresh)
</script>

<template>
  <section v-if="userStore.profile" class="dashboard">
    <header>
      <h1>{{ english ? 'Workflow overview' : '流程概览' }}</h1>
      <el-button v-if="cards.length" :icon="Refresh" :loading="loading" @click="refresh">{{ english ? 'Refresh' : '刷新' }}</el-button>
      <el-button v-if="canStart" type="primary" :icon="Plus" @click="router.push({ name: 'FlowStart' })">
        {{ english ? 'Start process' : '发起流程' }}
      </el-button>
    </header>
    <el-alert v-if="failed" type="warning" show-icon :closable="false"
      :title="english ? 'Some metrics could not be loaded. Refresh to retry.' : '部分统计加载失败，请刷新重试。'" />
    <el-empty v-if="!cards.length" :description="english ? 'No workflow statistics available' : '暂无可查看的流程统计'" />
    <div v-else class="metrics">
      <router-link v-for="card in cards" :key="card.route" class="metric panel" :to="{ name: card.route }" :style="{ '--accent': card.color }">
        <el-icon class="symbol"><component :is="card.icon" /></el-icon>
        <div>
          <span>{{ english ? card.en : card.zh }}</span>
          <strong>{{ totals[card.route]?.toLocaleString(locale) ?? '—' }}</strong>
        </div>
        <el-icon><ArrowRight /></el-icon>
      </router-link>
    </div>
    <div class="panels">
      <section v-if="series.length" class="panel trend">
        <header>
          <h2>{{ english ? 'Activity' : '流程趋势' }}</h2>
          <el-radio-group v-model="period" size="small" :aria-label="english ? 'Time range' : '时间范围'">
            <el-radio-button v-for="n in [7, 30]" :key="n" :value="n">{{ english ? n + ' days' : '近 ' + n + ' 天' }}</el-radio-button>
          </el-radio-group>
        </header>
        <div class="legend">
          <span v-for="item in series" :key="item.name"><i :style="{ backgroundColor: item.color }" />{{ item.name }}</span>
          <small v-if="limited">{{ english ? 'Latest 50 records per series' : '各类别取最近 50 条记录' }}</small>
        </div>
        <ActivityChart :days="days" :series="series" />
      </section>
      <section v-if="totals.FlowTodo !== undefined" class="panel queue">
        <header>
          <h2>{{ english ? 'Latest tasks' : '最新待办' }}</h2>
          <router-link :to="{ name: 'FlowTodo' }">{{ english ? 'View all' : '查看全部' }}</router-link>
        </header>
        <el-empty v-if="!pending.length" :description="english ? 'No pending tasks' : '暂无待办任务'" :image-size="84" />
        <router-link v-for="task in pending" :key="task.taskId" class="task"
          :to="canView ? { name: 'FlowDetail', params: { instanceId: task.procInsId } } : { name: 'FlowTodo' }">
          <div>
            <strong>{{ task.taskName }}</strong>
            <span>{{ task.procDefName || task.procDefId }}</span>
          </div>
          <time>{{ formatDateTime(task.createTime).slice(5, 16) }}</time>
          <el-icon><ArrowRight /></el-icon>
        </router-link>
      </section>
    </div>
  </section>
</template>

<style scoped>
.dashboard { display: grid; gap: 20px; grid-template-columns: minmax(0, 1fr); container-type: inline-size; --el-color-primary: #13786b; }
header { display: flex; align-items: center; flex-wrap: wrap; gap: 10px; }
header .el-button { margin-left: 0; }
h1, h2 { margin: 0 auto 0 0; color: #1e3735; }
h1 { font-size: 22px; }
h2 { font-size: 16px; }
a { text-decoration: none; font-size: 14px; color: #13786b; }
.metrics { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(190px, 100%), 1fr)); gap: 16px; }
.panel { border: 1px solid #dce5e2; border-radius: 8px; background: white; padding: 20px; min-width: 0; }
.metric, .task { display: flex; align-items: center; gap: 14px; color: #617877; }
.metric:hover { border-color: var(--accent); }
.metric div, .task div { flex: 1; min-width: 0; }
.metric strong { display: block; margin-top: 6px; font-size: 28px; line-height: 1; color: #203e39; font-variant-numeric: tabular-nums; }
.symbol { flex-shrink: 0; width: 44px; height: 44px; border-radius: 12px; font-size: 23px; color: var(--accent); background: color-mix(in srgb, var(--accent) 10%, white); }
.panels { display: flex; flex-wrap: wrap; gap: 18px; }
.trend { flex: 2 1 440px; }
.queue { flex: 1 1 300px; }
.legend, .legend span { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; }
.legend { margin: 24px 0 8px; gap: 16px; font-size: 13px; color: #536965; }
.legend i { width: 10px; height: 10px; border-radius: 3px; }
.legend small { margin-left: auto; font-size: 12px; }
.task { padding: 14px 0; border-bottom: 1px solid #edf1ef; gap: 8px; }
.task:last-child { border-bottom: 0; padding-bottom: 0; }
.task strong, .task span { display: block; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.task strong { color: #233f3c; font-weight: 600; }
.task:hover strong { color: #13786b; }
.task span, time { font-size: 12px; }
.task span { margin-top: 5px; }
@container (width < 808px) {
  .metrics:has(> :nth-child(4)) { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
@media (max-width: 720px) {
  .dashboard, .panels, .metrics { gap: 12px; }
  .metrics { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .panel { padding: 14px; }
  .metric { display: block; overflow-wrap: anywhere; }
  .metric > .el-icon:last-child { display: none; }
  .symbol { width: 32px; height: 32px; font-size: 18px; margin-bottom: 10px; }
  .metric strong { font-size: 24px; }
  h1 { width: 100%; }
}
</style>
