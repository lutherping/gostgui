<template>
  <div class="chain-hop-wrapper">
    <div class="chain-node-card" :class="node.testStatus">
      <div class="cn-header">
        <div class="drag-handle" title="按住拖拽调整代理链跳板顺序">
          <span class="hop-index">#{{ index + 1 }}</span>
          <span class="drag-dots">⋮⋮</span>
        </div>
        <span class="proto-badge" :class="`proto-${node.protocol}`">
          {{ formatProtocolLabel(node.protocol) }}
        </span>
      </div>

      <div class="cn-name" :title="node.name">{{ node.name }}</div>
      <div class="cn-addr mono">{{ node.host }}:{{ node.port }}</div>

      <div class="cn-status-row">
        <span class="status-indicator">
          <span
            class="status-dot"
            :class="
              node.testStatus === 'success'
                ? 'running'
                : node.testStatus === 'failed'
                  ? 'failed'
                  : 'stopped'
            "
          ></span>
          <span>
            {{
              node.testStatus === 'success'
                ? '可用'
                : node.testStatus === 'failed'
                  ? '异常'
                  : '待测'
            }}
          </span>
        </span>
        <span class="mono" :class="latencyClass(node.testLatency, node.testStatus)">
          {{ node.testLatency > 0 ? `${node.testLatency} ms` : '--' }}
        </span>
      </div>

      <div class="cn-actions">
        <el-button size="small" text type="primary" @click="$emit('test', node)">测速</el-button>
        <el-button size="small" text @click="$emit('edit', node)">编辑</el-button>
        <el-button size="small" text type="danger" @click="$emit('remove', index)">移除</el-button>
      </div>
    </div>

    <div v-if="!isLast" class="hop-connector">
      <div class="connector-line"></div>
      <span class="connector-arrow">→</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { NodeDTO } from '../types'
import { formatProtocolLabel, latencyClass } from '../utils/format'

defineProps<{
  node: NodeDTO
  index: number
  isLast?: boolean
}>()

defineEmits<{
  (e: 'test', node: NodeDTO): void
  (e: 'edit', node: NodeDTO): void
  (e: 'remove', index: number): void
}>()
</script>

<style scoped>
.chain-hop-wrapper {
  display: inline-flex;
  align-items: center;
}

.chain-node-card {
  width: 215px;
  background: linear-gradient(180deg, #1a2436 0%, #131b29 100%);
  border: 1px solid #2a3952;
  border-radius: 12px;
  padding: 12px 14px;
  display: flex;
  flex-direction: column;
  gap: 7px;
  box-shadow: 0 6px 18px rgba(0, 0, 0, 0.25);
  transition: border-color 0.15s ease, transform 0.15s ease;
}

.chain-node-card:hover {
  border-color: #3b82f6;
}

.cn-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.drag-handle {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  cursor: grab;
  padding: 2px 7px;
  border-radius: 6px;
  background: rgba(59, 130, 246, 0.14);
  color: #93c5fd;
  font-size: 12px;
  font-weight: 700;
}

.drag-handle:active {
  cursor: grabbing;
}

.drag-dots {
  letter-spacing: -1px;
  opacity: 0.85;
}

.cn-name {
  font-size: 14px;
  font-weight: 600;
  color: #f8fafc;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.cn-addr {
  font-size: 12px;
  color: #94a3b8;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.cn-status-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 12px;
  color: #cbd5e1;
  padding-top: 4px;
}

.status-indicator {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.cn-actions {
  display: flex;
  justify-content: flex-end;
  gap: 2px;
  border-top: 1px solid rgba(148, 163, 184, 0.1);
  padding-top: 6px;
}

.hop-connector {
  display: flex;
  align-items: center;
  padding: 0 8px;
  color: #60a5fa;
}

.connector-line {
  width: 18px;
  height: 2px;
  background: linear-gradient(90deg, #3b82f6, #6366f1);
}

.connector-arrow {
  font-size: 16px;
  font-weight: 700;
  margin-left: -2px;
}
</style>
