<template>
  <div class="page-shell">
    <!-- Top Header & Quick Actions -->
    <div class="page-header">
      <div class="page-title-group">
        <h1 class="page-title">仪表盘 Dashboard</h1>
        <p class="page-subtitle">
          GOST v3 全功能可视化工作台 ·
          <span class="mono">{{ store.proxyStatus.gostVersion || 'GOST v3 Embedded' }}</span>
        </p>
      </div>

      <div class="quick-actions">
        <el-select
          v-model="selectedChainId"
          clearable
          placeholder="选择主代理链 (可选)"
          style="width: 195px"
        >
          <el-option :value="0" label="仅运行已启用的自定义服务" />
          <el-option
            v-for="ch in store.chains"
            :key="ch.id"
            :label="`${ch.name} (${ch.hops.length}跳)`"
            :value="ch.id"
          />
        </el-select>

        <el-button
          v-if="!store.proxyStatus.running"
          type="success"
          :loading="store.proxyBusy"
          :icon="VideoPlay"
          @click="onStart"
        >
          启动引擎
        </el-button>
        <el-button
          v-else
          type="danger"
          :loading="store.proxyBusy"
          :icon="VideoPause"
          @click="onStop"
        >
          停止引擎
        </el-button>

        <el-button
          v-if="store.proxyStatus.running"
          type="warning"
          plain
          :loading="store.proxyBusy"
          :icon="RefreshRight"
          @click="onHotReload"
        >
          在线热重载
        </el-button>

        <el-button
          :type="store.sysProxy.enabled ? 'primary' : 'default'"
          :loading="store.sysProxyBusy"
          @click="onToggleSysProxy"
        >
          {{ store.sysProxy.enabled ? '✓ 已开启系统代理' : '开启系统代理' }}
        </el-button>

        <el-button :loading="checkingIP" :icon="Location" @click="onLookupExitIP">
          查出口 IP
        </el-button>
      </div>
    </div>

    <!-- Top Metric Grid -->
    <div class="stats-grid">
      <StatusCard
        label="GOST 引擎与活跃服务"
        :value="
          store.proxyStatus.running
            ? `运行中 (${store.proxyStatus.activeServiceCount || 1} 服务)`
            : '已停止 Stopped'
        "
        :subtext="
          store.proxyStatus.running
            ? `PID: ${store.proxyStatus.pid} · 运行时长 ${formatDuration(liveUptime)}`
            : '支持代理、端口转发、内网穿透、文件共享与 DNS 一键运行'
        "
        :accent="store.proxyStatus.running ? 'emerald' : 'blue'"
      />

      <StatusCard
        label="Windows 系统全局代理"
        :value="store.sysProxy.enabled ? store.sysProxy.proxyServer : '未接管 (直连)'"
        :subtext="
          store.sysProxy.enabled
            ? '浏览器与桌面应用流量已自动接管至 GOST'
            : '点击右上角「开启系统代理」一键接管浏览器流量'
        "
        :accent="store.sysProxy.enabled ? 'emerald' : 'purple'"
        mono
      />

      <StatusCard
        label="本地主监听端口"
        :value="listenPrimaryDisplay"
        :subtext="listenSecondaryDisplay"
        accent="blue"
        mono
      />

      <StatusCard
        label="当前出口 IP & 地区"
        :value="store.proxyStatus.exitIp || currentChainObj?.exitIp || '未检测'"
        :subtext="store.proxyStatus.exitRegion || currentChainObj?.exitRegion || '点击「查出口 IP」实时探测'"
        accent="emerald"
        mono
      />

      <StatusCard
        label="网络延迟 / 实时连接"
        :value="displayLatency"
        :subtext="`活跃并发: ${store.proxyStatus.currentConns} · 累计连接: ${store.proxyStatus.totalConns}`"
        accent="amber"
        mono
      />

      <StatusCard
        label="工作台全量资产"
        :value="`${store.services.length} 服务 / ${store.nodes.length} 节点 / ${store.chains.length} 链`"
        :subtext="`治理规则 ${store.governance.length} 项 · 累计 ↑ ${formatBytes(store.proxyStatus.uploadBytes)} ↓ ${formatBytes(store.proxyStatus.downloadBytes)}`"
        accent="blue"
      />
    </div>

    <!-- Middle Row: ECharts Live Traffic + Live Running Services Monitor -->
    <div class="dashboard-mid">
      <div class="surface-card chart-panel">
        <div class="card-section-title">
          <span>实时流量速率监控 (Upload / Download)</span>
          <div class="speed-pills mono">
            <span class="up-pill">↑ {{ formatSpeed(store.proxyStatus.uploadSpeed) }}</span>
            <span class="down-pill">↓ {{ formatSpeed(store.proxyStatus.downloadSpeed) }}</span>
          </div>
        </div>
        <div ref="chartEl" class="traffic-chart"></div>
      </div>

      <div class="surface-card chain-overview-panel">
        <div class="card-section-title">
          <span>实时运行服务监控 ({{ liveServiceEntries.length }})</span>
          <div>
            <el-button link type="primary" @click="router.push('/wizards')">一键向导</el-button>
            <el-button link type="primary" @click="router.push('/services')">管理服务 →</el-button>
          </div>
        </div>

        <div v-if="liveServiceEntries.length > 0" class="mini-hop-list">
          <div v-for="[name, stat] in liveServiceEntries" :key="name" class="mini-hop-item">
            <span class="status-dot running"></span>
            <span class="mh-name mono">{{ name }}</span>
            <span class="mh-addr mono">
              并发 {{ stat.currentConns }} · ↑{{ formatBytes(stat.inputBytes) }} ↓{{ formatBytes(stat.outputBytes) }}
            </span>
          </div>
        </div>
        <div v-else-if="currentChainObj && currentChainObj.hops.length > 0" class="mini-hop-list">
          <div v-for="(hop, i) in currentChainObj.hops" :key="i" class="mini-hop-item">
            <span class="mh-seq">#{{ i + 1 }}</span>
            <span class="proto-badge" :class="`proto-${hop.node.protocol}`">
              {{ formatProtocolLabel(hop.node.protocol) }}
            </span>
            <span class="mh-name">{{ hop.node.name }}</span>
            <span class="mh-addr mono">{{ hop.node.host }}:{{ hop.node.port }}</span>
          </div>
        </div>
        <el-empty v-else description="点击「一键向导」即可免命令创建代理、端口转发、内网穿透或文件共享" :image-size="64">
          <el-button size="small" type="primary" @click="router.push('/wizards')">打开一键场景向导</el-button>
        </el-empty>
      </div>
    </div>

    <!-- Bottom Row: Recent Logs -->
    <div class="surface-card recent-logs-panel">
      <div class="card-section-title">
        <span>最近运行日志</span>
        <el-button link type="primary" @click="router.push('/logs')">查看完整日志 →</el-button>
      </div>
      <div class="log-mini-box mono">
        <div v-if="recentLogs.length === 0" class="empty-log-hint">暂无运行日志</div>
        <div v-for="item in recentLogs" :key="item.id" class="log-line">
          <span class="log-ts">{{ item.timestamp }}</span>
          <span class="log-lv" :class="`lv-${item.level.toLowerCase()}`">{{ item.level }}</span>
          <span class="log-msg">{{ item.message }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { VideoPlay, VideoPause, RefreshRight, Location } from '@element-plus/icons-vue'
import * as echarts from 'echarts'

import StatusCard from '../components/StatusCard.vue'
import { useAppStore } from '../stores/appStore'
import { BackendAPI } from '../utils/api'
import { formatBytes, formatDuration, formatProtocolLabel, formatSpeed } from '../utils/format'

const store = useAppStore()
const router = useRouter()

const selectedChainId = ref<number | undefined>(undefined)
const checkingIP = ref(false)
const liveUptime = ref(0)

const chartEl = ref<HTMLElement | null>(null)
let chartInstance: echarts.ECharts | null = null
let uptimeTimer: ReturnType<typeof setInterval> | null = null

const liveServiceEntries = computed(() => {
  if (!store.proxyStatus.running || !store.proxyStatus.serviceStats) return []
  return Object.entries(store.proxyStatus.serviceStats)
})

const currentChainObj = computed(() => {
  if (store.proxyStatus.running && store.proxyStatus.chainId) {
    return store.chains.find((c) => c.id === store.proxyStatus.chainId) || store.activeChain
  }
  if (selectedChainId.value) {
    return store.chains.find((c) => c.id === selectedChainId.value) || store.activeChain
  }
  return store.activeChain
})

const listenPrimaryDisplay = computed(() => {
  if (store.proxyStatus.running && store.proxyStatus.socks5Listen) {
    return `SOCKS5 ${store.proxyStatus.socks5Listen}`
  }
  const ch = currentChainObj.value
  if (ch && ch.enableSocks5) return `SOCKS5 ${ch.localHost}:${ch.localPort}`
  const firstSvc = store.services.find((s) => s.enabled)
  if (firstSvc) return `${firstSvc.handlerType.toUpperCase()} ${firstSvc.addr}`
  return `SOCKS5 ${store.settings?.socks5Host || '127.0.0.1'}:${store.settings?.socks5Port || 1080}`
})

const listenSecondaryDisplay = computed(() => {
  if (store.proxyStatus.running && store.proxyStatus.httpListen) {
    return `HTTP ${store.proxyStatus.httpListen}`
  }
  const ch = currentChainObj.value
  if (ch && ch.enableHttp) return `HTTP ${ch.httpHost}:${ch.httpPort}`
  return `已启用自定义服务: ${store.services.filter((s) => s.enabled).length} 个`
})

const displayLatency = computed(() => {
  const ms = store.proxyStatus.latencyMs || currentChainObj.value?.testLatency || 0
  return ms > 0 ? `${ms} ms` : '在线就绪'
})

const recentLogs = computed(() => store.logs.slice(-8).reverse())

watch(
  () => [store.activeChain?.id, store.proxyStatus.chainId],
  () => {
    if (store.proxyStatus.running && store.proxyStatus.chainId) {
      selectedChainId.value = store.proxyStatus.chainId
    } else if (selectedChainId.value === undefined && store.activeChain) {
      selectedChainId.value = store.activeChain.id
    }
  },
  { immediate: true }
)

async function onStart() {
  try {
    if (selectedChainId.value === 0) {
      await store.startServicesOnly()
    } else {
      const cid = selectedChainId.value ?? store.activeChain?.id ?? 0
      await store.startProxy(cid)
    }
    ElMessage.success('GOST 引擎已启动')
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  }
}

async function onStop() {
  try {
    await store.stopProxy()
    ElMessage.info('GOST 引擎已停止')
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  }
}

async function onHotReload() {
  try {
    await store.hotReload()
    ElMessage.success('已完成在线热重载')
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  }
}

async function onToggleSysProxy() {
  try {
    const next = !store.sysProxy.enabled
    if (next && !store.proxyStatus.running) {
      await store.startProxy(selectedChainId.value || 0)
    }
    const sp = await store.toggleSystemProxy(next)
    if (next) {
      ElMessage.success(`已开启 Windows 系统代理 (${sp.proxyServer})`)
    } else {
      ElMessage.info('已关闭 Windows 系统代理')
    }
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  }
}

async function onLookupExitIP() {
  const cid = currentChainObj.value?.id || 0
  checkingIP.value = true
  try {
    const info = await BackendAPI.getCurrentExitIP(cid)
    await Promise.all([store.refreshStatus(), store.refreshChains()])
    ElMessage.success(`当前出口 IP: ${info.ip} (${info.location || '未知地区'})`)
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  } finally {
    checkingIP.value = false
  }
}

function initChart() {
  if (!chartEl.value) return
  chartInstance = echarts.init(chartEl.value)
  updateChart()
}

function updateChart() {
  if (!chartInstance) return
  const times = store.trafficSeries.map((p) => p.time)
  const upKB = store.trafficSeries.map((p) => Number((p.uploadSpeed / 1024).toFixed(2)))
  const downKB = store.trafficSeries.map((p) => Number((p.downloadSpeed / 1024).toFixed(2)))

  chartInstance.setOption({
    backgroundColor: 'transparent',
    tooltip: {
      trigger: 'axis',
      backgroundColor: '#192233',
      borderColor: '#2a3952',
      textStyle: { color: '#f1f5f9', fontSize: 12 },
    },
    grid: { left: 46, right: 16, top: 18, bottom: 24 },
    xAxis: {
      type: 'category',
      boundaryGap: false,
      data: times,
      axisLine: { lineStyle: { color: '#263348' } },
      axisLabel: { color: '#64748b', fontSize: 10 },
    },
    yAxis: {
      type: 'value',
      name: 'KB/s',
      nameTextStyle: { color: '#64748b', fontSize: 10 },
      splitLine: { lineStyle: { color: 'rgba(148,163,184,0.08)' } },
      axisLabel: { color: '#64748b', fontSize: 10 },
    },
    series: [
      {
        name: '上传速率 (KB/s)',
        type: 'line',
        smooth: true,
        showSymbol: false,
        data: upKB,
        lineStyle: { width: 2, color: '#3b82f6' },
        areaStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: 'rgba(59,130,246,0.32)' },
            { offset: 1, color: 'rgba(59,130,246,0.01)' },
          ]),
        },
      },
      {
        name: '下载速率 (KB/s)',
        type: 'line',
        smooth: true,
        showSymbol: false,
        data: downKB,
        lineStyle: { width: 2, color: '#10b981' },
        areaStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: 'rgba(16,185,129,0.32)' },
            { offset: 1, color: 'rgba(16,185,129,0.01)' },
          ]),
        },
      },
    ],
  })
}

watch(
  () => store.trafficSeries.length,
  () => updateChart()
)
watch(
  () => store.proxyStatus.uptimeSeconds,
  (v) => {
    liveUptime.value = v || 0
  },
  { immediate: true }
)

const handleResize = () => chartInstance?.resize()

onMounted(() => {
  nextTick(initChart)
  window.addEventListener('resize', handleResize)
  uptimeTimer = setInterval(() => {
    if (store.proxyStatus.running) {
      liveUptime.value += 1
    } else {
      liveUptime.value = 0
    }
    updateChart()
  }, 1000)
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', handleResize)
  if (uptimeTimer) clearInterval(uptimeTimer)
  chartInstance?.dispose()
})
</script>

<style scoped>
.quick-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 13px;
}

.dashboard-mid {
  display: grid;
  grid-template-columns: 1.45fr 1fr;
  gap: 14px;
}

.traffic-chart {
  width: 100%;
  height: 215px;
}

.speed-pills {
  display: flex;
  gap: 12px;
  font-size: 12px;
}

.up-pill {
  color: #60a5fa;
}

.down-pill {
  color: #34d399;
}

.mini-hop-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-height: 215px;
  overflow-y: auto;
}

.mini-hop-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 7px 10px;
  border-radius: 8px;
  background: rgba(15, 23, 42, 0.65);
  border: 1px solid rgba(148, 163, 184, 0.12);
  font-size: 12px;
}

.mh-seq {
  color: #60a5fa;
  font-weight: 700;
}

.mh-name {
  font-weight: 600;
  color: #f1f5f9;
}

.mh-addr {
  margin-left: auto;
  font-size: 11px;
  color: #94a3b8;
}

.log-mini-box {
  background: #0b1019;
  border: 1px solid #1f2a3d;
  border-radius: 9px;
  padding: 10px 12px;
  max-height: 155px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 5px;
  font-size: 12px;
}

.empty-log-hint {
  color: var(--text-muted);
  padding: 8px 0;
}

.log-line {
  display: flex;
  align-items: baseline;
  gap: 10px;
  line-height: 1.45;
}

.log-ts {
  color: #64748b;
  flex-shrink: 0;
}

.log-lv {
  font-weight: 700;
  width: 46px;
  flex-shrink: 0;
}

.lv-info {
  color: #60a5fa;
}
.lv-warn {
  color: #fbbf24;
}
.lv-error {
  color: #f87171;
}
.lv-debug {
  color: #a78bfa;
}

.log-msg {
  color: #cbd5e1;
  word-break: break-all;
}
</style>
