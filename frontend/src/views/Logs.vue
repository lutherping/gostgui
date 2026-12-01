<template>
  <div class="page-shell">
    <div class="page-header">
      <div class="page-title-group">
        <h1 class="page-title">运行日志 Logs</h1>
        <p class="page-subtitle">
          实时捕获 GOST v3 引擎输出与管理器事件日志（密码、SSH 私钥等敏感凭据已自动脱敏过滤）
        </p>
      </div>

      <div class="log-controls">
        <el-button
          :type="autoScroll ? 'primary' : 'default'"
          plain
          @click="autoScroll = !autoScroll"
        >
          {{ autoScroll ? '自动滚动: 开启' : '已暂停滚动' }}
        </el-button>
        <el-button :icon="Download" @click="handleExportLogs">导出日志</el-button>
        <el-button type="danger" plain :icon="Delete" @click="handleClearLogs">
          清空当前显示
        </el-button>
      </div>
    </div>

    <!-- Filter Bar -->
    <div class="surface-card log-filter-bar">
      <el-radio-group v-model="levelFilter" size="default">
        <el-radio-button value="ALL">全部级别</el-radio-button>
        <el-radio-button value="INFO">INFO</el-radio-button>
        <el-radio-button value="WARN">WARN</el-radio-button>
        <el-radio-button value="ERROR">ERROR</el-radio-button>
        <el-radio-button value="DEBUG">DEBUG</el-radio-button>
      </el-radio-group>

      <el-input
        v-model="keyword"
        placeholder="按关键词检索日志内容..."
        clearable
        :prefix-icon="Search"
        style="width: 280px"
      />
    </div>

    <!-- Real-time Terminal View -->
    <div ref="terminalRef" class="surface-card terminal-box mono">
      <div v-if="filteredLogs.length === 0" class="empty-logs">
        当前筛选条件下暂无日志记录
      </div>

      <div v-for="entry in filteredLogs" :key="entry.id" class="term-row">
        <span class="t-time">{{ entry.timestamp }}</span>
        <span class="t-src">[{{ entry.source }}]</span>
        <span class="t-lvl" :class="`lvl-${entry.level.toLowerCase()}`">{{ entry.level }}</span>
        <span class="t-msg">{{ entry.message }}</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Search, Delete, Download } from '@element-plus/icons-vue'

import { useAppStore } from '../stores/appStore'
import { BackendAPI } from '../utils/api'

const store = useAppStore()

const levelFilter = ref('ALL')
const keyword = ref('')
const autoScroll = ref(true)
const terminalRef = ref<HTMLElement | null>(null)

const filteredLogs = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  return store.logs.filter((item) => {
    if (levelFilter.value !== 'ALL' && item.level !== levelFilter.value) {
      return false
    }
    if (!kw) return true
    return (
      item.message.toLowerCase().includes(kw) ||
      item.source.toLowerCase().includes(kw)
    )
  })
})

function scrollToBottom() {
  if (!autoScroll.value || !terminalRef.value) return
  terminalRef.value.scrollTop = terminalRef.value.scrollHeight
}

watch(
  () => filteredLogs.value.length,
  () => {
    nextTick(scrollToBottom)
  }
)

onMounted(() => {
  nextTick(scrollToBottom)
})

async function handleClearLogs() {
  await BackendAPI.clearLogs()
  store.logs = []
  ElMessage.success('已清空当前日志显示')
}

async function handleExportLogs() {
  try {
    const saved = await BackendAPI.exportLogs(levelFilter.value, keyword.value)
    if (saved) {
      ElMessage.success(`日志已导出至: ${saved}`)
    }
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  }
}
</script>

<style scoped>
.log-controls {
  display: flex;
  gap: 8px;
}

.log-filter-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
  padding: 12px 18px;
  flex-shrink: 0;
}

.terminal-box {
  flex: 1;
  background: #080c14 !important;
  border: 1px solid #1e293b;
  overflow-y: auto;
  padding: 14px 16px;
  display: flex;
  flex-direction: column;
  gap: 5px;
  font-size: 12.5px;
}

.empty-logs {
  color: var(--text-muted);
  text-align: center;
  padding: 40px 0;
}

.term-row {
  display: flex;
  align-items: baseline;
  gap: 10px;
  line-height: 1.5;
}

.t-time {
  color: #64748b;
  flex-shrink: 0;
}

.t-src {
  color: #94a3b8;
  width: 78px;
  flex-shrink: 0;
}

.t-lvl {
  font-weight: 700;
  width: 52px;
  flex-shrink: 0;
}

.lvl-info {
  color: #38bdf8;
}
.lvl-warn {
  color: #fbbf24;
}
.lvl-error {
  color: #f87171;
}
.lvl-debug {
  color: #c084fc;
}

.t-msg {
  color: #e2e8f0;
  word-break: break-all;
}
</style>
