<template>
  <div class="node-card" :class="node.testStatus">
    <div class="nc-top">
      <div class="nc-title-row">
        <span class="proto-badge" :class="`proto-${node.protocol}`">
          {{ formatProtocolLabel(node.protocol, node.connectorType, node.dialerType) }}
        </span>
        <span class="nc-name" :title="node.name">{{ node.name }}</span>
      </div>
      <div class="nc-latency mono" :class="latencyClass(node.testLatency, node.testStatus)">
        <template v-if="testing">测试中...</template>
        <template v-else-if="node.testStatus === 'success'">{{ node.testLatency }} ms</template>
        <template v-else-if="node.testStatus === 'failed'">不可用</template>
        <template v-else>未测试</template>
      </div>
    </div>

    <div class="nc-endpoint mono">{{ node.host }}:{{ node.port }}</div>

    <div class="nc-meta">
      <span v-if="node.cipher" class="cred-pill mono">{{ node.cipher }}</span>
      <span v-if="node.username" class="cred-pill">用户: {{ node.username }}</span>
      <span v-if="node.hasPassword" class="cred-pill secure">DPAPI 密码</span>
      <span v-if="node.hasPrivateKey" class="cred-pill secure">SSH 私钥</span>
      <span v-if="node.utlsFingerprint" class="cred-pill">uTLS: {{ node.utlsFingerprint }}</span>
      <span v-if="node.transportPath" class="cred-pill mono">{{ node.transportPath }}</span>
      <span v-if="node.protocol === 'ssh'" class="cred-pill">
        {{ node.sshMode === 'gost-ssh' ? 'GOST-SSH' : 'OpenSSH' }}
      </span>
    </div>

    <div v-if="node.testStatus === 'failed' && node.testError" class="nc-error" :title="node.testError">
      {{ node.testError }}
    </div>
    <div v-else-if="node.remark" class="nc-remark" :title="node.remark">
      {{ node.remark }}
    </div>

    <div class="nc-footer">
      <span class="nc-time">{{ formatDateTime(node.lastTestAt) }}</span>
      <div class="nc-actions">
        <el-button size="small" text type="primary" :loading="testing" @click="$emit('test', node)">
          测试
        </el-button>
        <el-button size="small" text @click="$emit('edit', node)">编辑</el-button>
        <el-button size="small" text @click="$emit('duplicate', node)">复制</el-button>
        <el-button size="small" text type="danger" @click="$emit('delete', node)">删除</el-button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { NodeDTO } from '../types'
import { formatDateTime, formatProtocolLabel, latencyClass } from '../utils/format'

defineProps<{
  node: NodeDTO
  testing?: boolean
}>()

defineEmits<{
  (e: 'test', node: NodeDTO): void
  (e: 'edit', node: NodeDTO): void
  (e: 'duplicate', node: NodeDTO): void
  (e: 'delete', node: NodeDTO): void
}>()
</script>

<style scoped>
.node-card {
  background: linear-gradient(180deg, rgba(23, 32, 48, 0.96) 0%, rgba(17, 24, 37, 0.98) 100%);
  border: 1px solid var(--border-subtle);
  border-radius: 13px;
  padding: 15px 16px;
  display: flex;
  flex-direction: column;
  gap: 9px;
  transition: all 0.16s ease;
}

.node-card:hover {
  border-color: rgba(59, 130, 246, 0.45);
  transform: translateY(-1px);
}

.node-card.success {
  border-left: 3px solid #10b981;
}

.node-card.failed {
  border-left: 3px solid #ef4444;
}

.nc-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.nc-title-row {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.nc-name {
  font-size: 14.5px;
  font-weight: 600;
  color: #f1f5f9;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.nc-latency {
  font-size: 12px;
  flex-shrink: 0;
}

.nc-endpoint {
  font-size: 13px;
  color: #94a3b8;
}

.nc-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.cred-pill {
  font-size: 11px;
  padding: 1px 7px;
  border-radius: 5px;
  background: rgba(148, 163, 184, 0.12);
  color: #cbd5e1;
}

.cred-pill.secure {
  background: rgba(16, 185, 129, 0.14);
  color: #6ee7b7;
}

.nc-error {
  font-size: 11.5px;
  color: #fca5a5;
  background: rgba(239, 68, 68, 0.1);
  border-radius: 6px;
  padding: 5px 8px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.nc-remark {
  font-size: 12px;
  color: var(--text-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.nc-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: auto;
  padding-top: 8px;
  border-top: 1px solid rgba(148, 163, 184, 0.1);
}

.nc-time {
  font-size: 11px;
  color: var(--text-muted);
}

.nc-actions {
  display: flex;
  align-items: center;
  gap: 2px;
}
</style>
