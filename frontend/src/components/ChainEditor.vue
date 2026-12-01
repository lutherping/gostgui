<template>
  <div class="chain-editor">
    <!-- Top Add Hop Toolbar -->
    <div class="ce-toolbar">
      <div class="ce-hint">
        <span class="hint-badge">拖拽编排</span>
        <span>按住卡片左上角 <b>#序号 ⋮⋮</b> 自由拖拽调整多级跳板顺序，系统严格按此顺序逐跳转发</span>
      </div>
      <div class="ce-add-box">
        <el-select
          v-model="selectedNodeToAdd"
          placeholder="选择节点加入代理链末尾..."
          filterable
          style="width: 250px"
          size="default"
        >
          <el-option
            v-for="n in availableNodes"
            :key="n.id"
            :label="`[${formatProtocolLabel(n.protocol)}] ${n.name} (${n.host}:${n.port})`"
            :value="n.id"
          />
        </el-select>
        <el-button type="primary" :disabled="!selectedNodeToAdd" @click="appendNode">
          + 添加跳板节点
        </el-button>
      </div>
    </div>

    <!-- Horizontal Drag & Drop Hop Cards -->
    <div class="hop-lane-scroll">
      <div class="endpoint-pill local">
        <div class="ep-tag">LOCAL</div>
        <div class="ep-title">Windows 本机</div>
        <div class="ep-sub mono">{{ localSummary }}</div>
      </div>

      <div class="fixed-arrow">→</div>

      <div ref="sortableContainer" class="sortable-hops">
        <ChainNode
          v-for="(node, idx) in orderedNodes"
          :key="`${node.id}-${idx}`"
          :node="node"
          :index="idx"
          :is-last="idx === orderedNodes.length - 1"
          @test="$emit('test-node', $event)"
          @edit="$emit('edit-node', $event)"
          @remove="removeHop"
        />
      </div>

      <div v-if="orderedNodes.length === 0" class="empty-hops">
        请从右上方下拉框选择节点添加到代理链（例如：SOCKS5 → SSH → HTTP CONNECT）
      </div>

      <div class="fixed-arrow">→</div>

      <div class="endpoint-pill target">
        <div class="ep-tag">TARGET</div>
        <div class="ep-title">目标网站</div>
        <div class="ep-sub">{{ exitIp ? `出口: ${exitIp}` : 'Internet / 远端服务' }}</div>
      </div>
    </div>

    <!-- Interactive Vue Flow Topology Graph -->
    <div class="flow-canvas-box">
      <div class="flow-caption">
        <span>多级代理链实时拓扑图 (Vue Flow)</span>
        <span class="mono" style="font-size: 12px; color: #94a3b8">
          共 {{ orderedNodes.length }} 级代理跳板
        </span>
      </div>
      <div class="flow-stage">
        <VueFlow
          :nodes="flowNodes"
          :edges="flowEdges"
          :nodes-draggable="false"
          :nodes-connectable="false"
          :zoom-on-scroll="false"
          fit-view-on-init
        >
          <Background pattern-color="#243247" :gap="18" />
          <Controls :show-interactive="false" />
        </VueFlow>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import Sortable from 'sortablejs'
import { VueFlow, Position } from '@vue-flow/core'
import { Background } from '@vue-flow/background'
import { Controls } from '@vue-flow/controls'
import '@vue-flow/core/dist/style.css'
import '@vue-flow/core/dist/theme-default.css'
import '@vue-flow/controls/dist/style.css'

import type { NodeDTO } from '../types'
import { formatProtocolLabel, protocolTagColor } from '../utils/format'
import ChainNode from './ChainNode.vue'

const props = defineProps<{
  modelValue: number[]
  availableNodes: NodeDTO[]
  localSummary: string
  isRunning?: boolean
  exitIp?: string
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', ids: number[]): void
  (e: 'test-node', node: NodeDTO): void
  (e: 'edit-node', node: NodeDTO): void
}>()

const selectedNodeToAdd = ref<number | undefined>(undefined)
const sortableContainer = ref<HTMLElement | null>(null)
let sortableInstance: Sortable | null = null

const nodeMap = computed(() => {
  const m = new Map<number, NodeDTO>()
  for (const n of props.availableNodes) {
    m.set(n.id, n)
  }
  return m
})

const orderedNodes = computed<NodeDTO[]>(() => {
  const list: NodeDTO[] = []
  for (const id of props.modelValue) {
    const nd = nodeMap.value.get(id)
    if (nd) list.push(nd)
  }
  return list
})

function appendNode() {
  if (!selectedNodeToAdd.value) return
  emit('update:modelValue', [...props.modelValue, selectedNodeToAdd.value])
  selectedNodeToAdd.value = undefined
}

function removeHop(index: number) {
  const copy = [...props.modelValue]
  copy.splice(index, 1)
  emit('update:modelValue', copy)
}

function initSortable() {
  if (sortableInstance) {
    sortableInstance.destroy()
    sortableInstance = null
  }
  if (!sortableContainer.value) return
  sortableInstance = Sortable.create(sortableContainer.value, {
    animation: 180,
    handle: '.drag-handle',
    ghostClass: 'hop-drag-ghost',
    onEnd: (evt) => {
      if (evt.oldIndex === undefined || evt.newIndex === undefined || evt.oldIndex === evt.newIndex) {
        return
      }
      const updated = [...props.modelValue]
      const [moved] = updated.splice(evt.oldIndex, 1)
      updated.splice(evt.newIndex, 0, moved)
      emit('update:modelValue', updated)
    },
  })
}

onMounted(() => {
  nextTick(initSortable)
})

watch(
  () => props.modelValue.length,
  () => {
    nextTick(initSortable)
  }
)

onBeforeUnmount(() => {
  if (sortableInstance) {
    sortableInstance.destroy()
    sortableInstance = null
  }
})

// Build Vue Flow topology nodes & edges dynamically from strict user hop order
const flowNodes = computed(() => {
  const stepX = 235
  const y = 68
  const items: any[] = [
    {
      id: 'local-pc',
      position: { x: 20, y },
      sourcePosition: Position.Right,
      label: `💻 本地电脑\n${props.localSummary}`,
      style: {
        background: '#132238',
        color: '#e2e8f0',
        border: '1.5px solid #3b82f6',
        borderRadius: '10px',
        padding: '10px 12px',
        width: '175px',
        fontSize: '12px',
        fontWeight: '600',
        whiteSpace: 'pre-line',
      },
    },
  ]

  orderedNodes.value.forEach((nd, i) => {
    const color = protocolTagColor(nd.protocol)
    const latText = nd.testLatency > 0 ? ` · ${nd.testLatency}ms` : ''
    items.push({
      id: `hop-${i}`,
      position: { x: 20 + (i + 1) * stepX, y },
      sourcePosition: Position.Right,
      targetPosition: Position.Left,
      label: `#${i + 1} ${nd.name}\n[${formatProtocolLabel(nd.protocol)}${latText}]\n${nd.host}:${nd.port}`,
      style: {
        background: '#172033',
        color: '#f8fafc',
        border: `1.5px solid ${color}`,
        borderRadius: '10px',
        padding: '9px 12px',
        width: '185px',
        fontSize: '11.5px',
        fontWeight: '600',
        whiteSpace: 'pre-line',
      },
    })
  })

  items.push({
    id: 'target-web',
    position: { x: 20 + (orderedNodes.value.length + 1) * stepX, y },
    targetPosition: Position.Left,
    label: `🌐 目标网站\n${props.exitIp ? `出口 IP: ${props.exitIp}` : 'Internet Destination'}`,
    style: {
      background: '#122924',
      color: '#d1fae5',
      border: '1.5px solid #10b981',
      borderRadius: '10px',
      padding: '10px 12px',
      width: '175px',
      fontSize: '12px',
      fontWeight: '600',
      whiteSpace: 'pre-line',
    },
  })

  return items
})

const flowEdges = computed(() => {
  const edges: any[] = []
  const ids = ['local-pc', ...orderedNodes.value.map((_, i) => `hop-${i}`), 'target-web']
  for (let i = 0; i < ids.length - 1; i++) {
    edges.push({
      id: `e-${ids[i]}-${ids[i + 1]}`,
      source: ids[i],
      target: ids[i + 1],
      animated: true,
      style: {
        stroke: props.isRunning ? '#10b981' : '#3b82f6',
        strokeWidth: 2.2,
      },
    })
  }
  return edges
})
</script>

<style scoped>
.chain-editor {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.ce-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
}

.ce-hint {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12.5px;
  color: var(--text-secondary);
}

.hint-badge {
  background: rgba(99, 102, 241, 0.18);
  color: #a5b4fc;
  border: 1px solid rgba(99, 102, 241, 0.35);
  border-radius: 6px;
  padding: 2px 8px;
  font-size: 11.5px;
  font-weight: 600;
}

.ce-add-box {
  display: flex;
  align-items: center;
  gap: 8px;
}

.hop-lane-scroll {
  display: flex;
  align-items: center;
  gap: 6px;
  overflow-x: auto;
  padding: 14px;
  background: rgba(13, 18, 28, 0.72);
  border: 1px dashed rgba(148, 163, 184, 0.24);
  border-radius: 12px;
  min-height: 175px;
}

.sortable-hops {
  display: flex;
  align-items: center;
  gap: 4px;
}

.endpoint-pill {
  min-width: 146px;
  padding: 14px 14px;
  border-radius: 12px;
  display: flex;
  flex-direction: column;
  gap: 4px;
  flex-shrink: 0;
}

.endpoint-pill.local {
  background: rgba(59, 130, 246, 0.12);
  border: 1px solid rgba(59, 130, 246, 0.35);
}

.endpoint-pill.target {
  background: rgba(16, 185, 129, 0.12);
  border: 1px solid rgba(16, 185, 129, 0.35);
}

.ep-tag {
  font-size: 10px;
  font-weight: 700;
  letter-spacing: 0.8px;
  color: #94a3b8;
}

.ep-title {
  font-size: 14px;
  font-weight: 700;
  color: #f8fafc;
}

.ep-sub {
  font-size: 11.5px;
  color: #94a3b8;
}

.fixed-arrow {
  font-size: 18px;
  font-weight: 700;
  color: #60a5fa;
  padding: 0 4px;
  flex-shrink: 0;
}

.empty-hops {
  padding: 24px 28px;
  border-radius: 10px;
  background: rgba(30, 41, 59, 0.4);
  color: var(--text-secondary);
  font-size: 13px;
}

.hop-drag-ghost {
  opacity: 0.45;
}

.flow-canvas-box {
  background: #0e1420;
  border: 1px solid var(--border-subtle);
  border-radius: 12px;
  overflow: hidden;
}

.flow-caption {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 14px;
  background: rgba(24, 33, 49, 0.7);
  border-bottom: 1px solid var(--border-subtle);
  font-size: 12.5px;
  font-weight: 600;
  color: #cbd5e1;
}

.flow-stage {
  height: 205px;
  width: 100%;
}
</style>
