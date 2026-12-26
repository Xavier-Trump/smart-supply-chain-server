<script setup lang="ts">
import type { FlowRecord } from '../../../../types/workflow'
import { formatDateTime } from '../../../../utils/format'

const props = defineProps<{ records: FlowRecord[]; status: number }>()
const actionNames: Record<string, string> = { '2': '退回', '3': '驳回', '4': '委派', '5': '转办', '6': '终止' }

function actionName(row: FlowRecord) {
  if (!row.finishTime) return props.status === 1 ? '办理中' : '已终止'
  return actionNames[row.comment?.type || ''] || '已办理'
}
</script>

<template>
  <el-timeline>
    <el-timeline-item
      v-for="row in records" :key="row.taskId"
      :type="!row.finishTime && status === 1 ? 'primary' : 'info'"
      :timestamp="formatDateTime(row.finishTime || row.createTime)" placement="top"
    >
      <div class="record">
        <strong>{{ row.taskName || row.activityId }}</strong>
        <el-tag size="small" :type="row.finishTime ? 'info' : 'primary'">{{ actionName(row) }}</el-tag>
        <span>{{ row.assigneeName || row.assigneeId || '未指定办理人' }}</span>
        <span v-if="row.deptName">{{ row.deptName }}</span>
        <span v-if="row.duration">耗时 {{ row.duration }}</span>
      </div>
      <p v-if="row.comment?.comment">{{ row.comment.comment }}</p>
    </el-timeline-item>
  </el-timeline>
</template>

<style scoped>
.record { display: flex; align-items: center; flex-wrap: wrap; gap: 12px; overflow-wrap: anywhere; }
.record span { color: #606266; }
.el-timeline { padding-left: 6px; }
p { white-space: pre-wrap; overflow-wrap: anywhere; margin: 8px 0 0; line-height: 1.6; }
</style>
