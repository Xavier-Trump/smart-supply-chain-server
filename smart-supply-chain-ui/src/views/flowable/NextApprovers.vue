<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import type { NextNode } from '../../types/workflow'
import ApproverSelect from './ApproverSelect.vue'

const props = defineProps<{ nodes: NextNode[] }>()
const values = ref<Record<string, string>>(Object.create(null))
watch(() => props.nodes, () => { values.value = Object.create(null) })

// 并行节点可能共用一个流程变量，同一个变量只提交一次
const fields = computed(() => {
  const result = new Map<string, { names: string[]; groups: boolean; multiple: boolean; invalid: boolean }>()
  for (const node of props.nodes) {
    if (node.dataType !== 'dynamic') continue
    const key = node.vars || 'approval'
    const name = node.nodeName || node.nodeKey
    const field = result.get(key)
    const groups = node.type === 'candidateGroups'
    const multiple = ['candidateUsers', 'candidateGroups', 'multiInstance'].includes(node.type)
    if (field) {
      field.names.push(name)
      field.invalid ||= field.groups !== groups
      field.multiple &&= multiple
    } else {
      const invalid = ['__proto__', 'prototype', 'constructor', 'INITIATOR', 'formJson'].includes(key)
      result.set(key, { names: [name], groups, multiple, invalid })
    }
  }
  return result
})

/** 校验选人结果，仅写入当前预览要求的变量 */
function getVariables(): Record<string, string> | null {
  const variables: Record<string, string> = {}
  for (const [key, field] of fields.value) {
    if (field.invalid) {
      ElMessage.error('流程定义中的审批人变量无效')
      return null
    }
    const ids = (values.value[key] || '').split(',').map(value => value.trim())
    if ((!field.multiple && ids.length !== 1) || ids.some(id => !/^[1-9][0-9]*$/.test(id))) {
      ElMessage.warning('请为“' + field.names.join('、') + '”选择' + (field.groups ? '候选角色' : '审批人'))
      return null
    }
    variables[key] = [...new Set(ids)].join(',')
  }
  return variables
}

defineExpose({ getVariables })
</script>

<template>
  <div class="next-nodes">
    <span v-if="!nodes.length">当前分支没有下一审批节点</span>
    <template v-for="node in nodes" :key="node.nodeKey">
      <div v-if="node.dataType !== 'dynamic'" class="node">
        <strong>{{ node.nodeName || node.nodeKey }}</strong>
        <span v-if="node.assignee">办理人编号 {{ node.assignee }}</span>
        <span v-else-if="node.candidates">候选人编号 {{ node.candidates }}</span>
        <span v-else>由流程定义分配</span>
      </div>
    </template>
    <div v-for="[key, field] in fields" :key="key" class="node">
      <strong>{{ field.names.join('、') }} · {{ field.groups ? '候选角色' : '审批人' }}</strong>
      <el-alert v-if="field.invalid" type="error" :closable="false" title="审批人变量冲突，请检查流程定义" />
      <ApproverSelect v-else v-model="values[key]" :groups="field.groups" :multiple="field.multiple" />
    </div>
  </div>
</template>

<style scoped>
.next-nodes { display: grid; gap: 14px; width: 100%; font-size: 14px; color: #526865; }
.node { display: grid; gap: 6px; }
.node strong { font-weight: 500; color: #243b39; }
</style>
