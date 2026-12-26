<script setup lang="ts">
import { computed } from 'vue'
import { Handle, Position } from '@vue-flow/core'
import type { DesignerNode } from './designer'

const props = withDefaults(defineProps<{
  kind: DesignerNode['kind']
  label: string
  selected?: boolean
  preview?: boolean
}>(), {
  selected: false,
  preview: false,
})

const isUserTask = computed(() => props.kind === 'userTask')
const isGateway = computed(() => props.kind === 'exclusiveGateway' || props.kind === 'parallelGateway')
const isEndEvent = computed(() => props.kind === 'endEvent')
const viewBox = computed(() => isGateway.value ? '0 0 52 52' : '0 0 48 48')
const showTarget = computed(() => props.kind !== 'startEvent')
const showSource = computed(() => props.kind !== 'endEvent')
</script>

<template>
  <div
    class="designer-node"
    :class="[
      `designer-node--${kind}`,
      { 'is-selected': selected, 'is-preview': preview },
    ]"
    :title="preview ? label : undefined"
    :aria-label="label"
  >
    <template v-if="isUserTask">
      <div class="task-card">
        <span class="task-icon" aria-hidden="true">
          <svg viewBox="0 0 24 24">
            <circle cx="12" cy="8" r="3.2" />
            <path d="M5.8 19c.5-3.3 2.8-5.1 6.2-5.1s5.7 1.8 6.2 5.1" />
          </svg>
        </span>
        <span v-if="!preview" class="task-label" :title="label">{{ label }}</span>
      </div>
    </template>

    <template v-else>
      <svg class="node-shape" :viewBox="viewBox" aria-hidden="true">
        <template v-if="isGateway">
          <path
            v-if="selected"
            class="selection-halo"
            d="M 26 1.2 L 50.8 26 L 26 50.8 L 1.2 26 Z"
          />
          <path
            class="gateway-shape"
            :class="kind === 'exclusiveGateway' ? 'is-exclusive' : 'is-parallel'"
            d="M 26 4 L 48 26 L 26 48 L 4 26 Z"
          />
          <path
            v-if="kind === 'exclusiveGateway'"
            class="gateway-symbol is-exclusive"
            d="M 19 19 L 33 33 M 33 19 L 19 33"
          />
          <path
            v-else
            class="gateway-symbol is-parallel"
            d="M 26 17 V 35 M 17 26 H 35"
          />
        </template>

        <template v-else>
          <circle v-if="selected" class="selection-halo" cx="24" cy="24" r="23" />
          <circle
            class="event-shape"
            :class="isEndEvent ? 'event-shape--end' : 'event-shape--start'"
            cx="24"
            cy="24"
            :r="isEndEvent ? 19 : 20.5"
          />
          <circle v-if="!isEndEvent" class="start-mark" cx="24" cy="24" r="4.4" />
        </template>
      </svg>
      <span v-if="!preview" class="node-label" :title="label">{{ label }}</span>
    </template>

    <template v-if="!preview">
      <Handle
        v-if="showTarget"
        id="target"
        class="node-handle node-handle--target"
        type="target"
        :position="Position.Left"
        :connectable="true"
      />
      <Handle
        v-if="showSource"
        id="source"
        class="node-handle node-handle--source"
        type="source"
        :position="Position.Right"
        :connectable="true"
      />
    </template>
  </div>
</template>

<style scoped>
.designer-node {
  position: relative;
  display: block;
  flex: 0 0 auto;
  box-sizing: border-box;
  color: #243b39;
  font-family: inherit;
  line-height: 1;
  user-select: none;
}

.designer-node--startEvent,
.designer-node--endEvent {
  width: 48px;
  height: 48px;
}

.designer-node--exclusiveGateway,
.designer-node--parallelGateway {
  width: 52px;
  height: 52px;
}

.designer-node--userTask {
  width: 152px;
  height: 64px;
}

.designer-node.is-preview {
  width: 26px;
  height: 26px;
}

.node-shape {
  display: block;
  width: 100%;
  height: 100%;
  overflow: visible;
}

.selection-halo {
  fill: none;
  stroke: #e47f32;
  stroke-width: 1.8;
  opacity: 0.95;
}

.event-shape--start {
  fill: #e8f6f2;
  stroke: #198271;
  stroke-width: 2.4;
}

.event-shape--end {
  fill: #fff2e8;
  stroke: #cf6d37;
  stroke-width: 4.8;
}

.start-mark {
  fill: #198271;
}

.gateway-shape {
  stroke-width: 2.4;
  stroke-linejoin: round;
}

.gateway-shape.is-exclusive {
  fill: #fff8eb;
  stroke: #b97820;
}

.gateway-shape.is-parallel {
  fill: #edf7f8;
  stroke: #2a7c89;
}

.gateway-symbol {
  fill: none;
  stroke-width: 3.4;
  stroke-linecap: round;
}

.gateway-symbol.is-exclusive {
  stroke: #a96717;
}

.gateway-symbol.is-parallel {
  stroke: #246f7b;
}

.node-label {
  position: absolute;
  top: calc(100% + 6px);
  left: 50%;
  display: block;
  max-width: 148px;
  overflow: hidden;
  color: #425957;
  font-size: 13px;
  font-weight: 500;
  line-height: 18px;
  text-align: center;
  text-overflow: ellipsis;
  white-space: nowrap;
  transform: translateX(-50%);
  pointer-events: none;
}

.designer-node.is-selected .node-label {
  color: #173e3a;
  font-weight: 600;
}

.task-card {
  position: relative;
  display: flex;
  align-items: center;
  gap: 11px;
  width: 100%;
  height: 100%;
  padding: 0 15px 0 14px;
  overflow: hidden;
  border: 1.5px solid #a9bfbc;
  border-radius: 12px;
  background: #fff;
  box-shadow: 0 2px 7px rgba(36, 59, 57, 0.08);
  transition: border-color 0.15s ease, box-shadow 0.15s ease;
}

.task-card::before {
  position: absolute;
  top: 12px;
  bottom: 12px;
  left: 0;
  width: 3px;
  border-radius: 0 3px 3px 0;
  background: #198271;
  content: '';
}

.designer-node.is-selected .task-card {
  border-color: #e47f32;
  box-shadow:
    0 0 0 3px rgba(228, 127, 50, 0.24),
    0 2px 7px rgba(36, 59, 57, 0.08);
}

.task-icon {
  display: grid;
  flex: 0 0 34px;
  width: 34px;
  height: 34px;
  place-items: center;
  border-radius: 10px;
  background: #e9f6f2;
  color: #198271;
}

.task-icon svg {
  width: 23px;
  height: 23px;
  fill: none;
  stroke: currentColor;
  stroke-linecap: round;
  stroke-linejoin: round;
  stroke-width: 1.8;
}

.task-label {
  display: block;
  flex: 1 1 auto;
  min-width: 0;
  overflow: hidden;
  color: #243b39;
  font-size: 13px;
  font-weight: 600;
  line-height: 20px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.designer-node.is-preview .task-card {
  justify-content: center;
  padding: 0;
  border-color: #198271;
  border-radius: 7px;
  background: #e9f6f2;
  box-shadow: none;
}

.designer-node.is-preview .task-card::before {
  display: none;
}

.designer-node.is-preview .task-icon {
  flex: 0 0 auto;
  width: auto;
  height: auto;
  border-radius: 0;
  background: transparent;
}

.designer-node.is-preview .task-icon svg {
  width: 17px;
  height: 17px;
}

.designer-node :deep(.vue-flow__handle.node-handle) {
  z-index: 4;
  width: 14px;
  height: 14px;
  min-width: 14px;
  min-height: 14px;
  border: 3px solid #198271;
  border-radius: 50%;
  background: #fff;
  box-shadow: 0 0 0 3px rgba(25, 130, 113, 0.13);
  opacity: 1;
  transition: border-color 0.15s ease, background-color 0.15s ease, box-shadow 0.15s ease;
}

.designer-node.is-selected :deep(.vue-flow__handle.node-handle) {
  border-color: #e47f32;
  box-shadow: 0 0 0 3px rgba(228, 127, 50, 0.2);
}

.designer-node :deep(.vue-flow__handle.node-handle:hover),
.designer-node :deep(.vue-flow__handle.node-handle.connecting),
.designer-node :deep(.vue-flow__handle.node-handle.vue-flow__handle-valid) {
  border-color: #e47f32;
  background: #fff2e5;
  box-shadow: 0 0 0 4px rgba(228, 127, 50, 0.22);
}
</style>
