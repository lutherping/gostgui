<template>
  <div class="page-shell">
    <div class="page-header">
      <div class="page-title-group">
        <h1 class="page-title">网络测试 Network Test</h1>
        <p class="page-subtitle">
          提供单节点协议握手验证、多级代理链端到端连通性测试、延迟测量、出口 IP 查询、DNS 与 HTTP 请求诊断
        </p>
      </div>

      <el-button :icon="Refresh" @click="loadHistory">刷新历史</el-button>
    </div>

    <!-- Diagnostic Cards Grid -->
    <div class="test-cards-grid">
      <!-- 1. Single Node Test -->
      <div class="surface-card diag-card">
        <div class="card-section-title">1. 单节点协议与转发测试</div>
        <p class="diag-desc">验证 TCP 连通性、SOCKS5/HTTP/SSH 协议握手认证、SSH 转发权限与真实请求。</p>
        <div class="diag-controls">
          <el-select v-model="selectedNodeId" placeholder="选择待测节点" filterable style="flex: 1">
            <el-option
              v-for="n in store.nodes"
              :key="n.id"
              :label="`[${formatProtocolLabel(n.protocol)}] ${n.name} (${n.host}:${n.port})`"
              :value="n.id"
            />
          </el-select>
          <el-button type="primary" :loading="busy.node" @click="runSingleNodeDiag">
            执行测试
          </el-button>
        </div>
      </div>

      <!-- 2. Full Chain End-to-End Test -->
      <div class="surface-card diag-card">
        <div class="card-section-title">2. 代理链端到端测试</div>
        <p class="diag-desc">启动独立隔离测试通道，检验整条多级代理链能否完成端到端转发与出口访问。</p>
        <div class="diag-controls">
          <el-select v-model="selectedChainId" placeholder="选择待测代理链" style="flex: 1">
            <el-option
              v-for="c in store.chains"
              :key="c.id"
              :label="`${c.name} (${c.hops.length}跳)`"
              :value="c.id"
            />
          </el-select>
          <el-button type="primary" :loading="busy.chain" @click="runChainDiag">
            测试整链
          </el-button>
        </div>
      </div>

      <!-- 3. Latency & Exit IP -->
      <div class="surface-card diag-card">
        <div class="card-section-title">3. 延迟测量与出口 IP 查询</div>
        <p class="diag-desc">通过选定代理链测量真实端到端响应延迟，并访问可信服务获取出口 IP 与归属地。</p>
        <div class="diag-controls">
          <el-button :loading="busy.latency" @click="runLatencyDiag">测量代理延迟</el-button>
          <el-button type="success" :loading="busy.exitIp" @click="runExitIPDiag">
            查询出口 IP
          </el-button>
        </div>
      </div>

      <!-- 4. DNS & HTTP Custom Test -->
      <div class="surface-card diag-card">
        <div class="card-section-title">4. DNS 解析与 HTTP 目标测试</div>
        <p class="diag-desc">检测代理访问过程中的远端 SOCKS5h DNS 解析行为及指定网址 HTTP 响应状态。</p>
        <div class="diag-controls">
          <el-input v-model="dnsDomain" placeholder="测试域名，如 www.cloudflare.com" style="flex: 1" />
          <el-button :loading="busy.dns" @click="runDNSDiag">DNS 测试</el-button>
        </div>
        <div class="diag-controls" style="margin-top: 8px">
          <el-input v-model="httpUrl" placeholder="测试网址，如 https://www.baidu.com" style="flex: 1" />
          <el-button type="primary" plain :loading="busy.http" @click="runHTTPDiag">
            HTTP 测试
          </el-button>
        </div>
      </div>
    </div>

    <!-- Latest Diagnostic Result Spotlight -->
    <div v-if="latestResult" class="surface-card result-banner" :class="latestResult.success ? 'ok' : 'err'">
      <div class="rb-header">
        <div class="rb-title">
          <span class="status-dot" :class="latestResult.success ? 'running' : 'failed'"></span>
          <span>最新诊断结果：{{ latestResult.targetName }} ({{ latestResult.protocol }})</span>
        </div>
        <span class="mono rb-time">{{ latestResult.testedAt }}</span>
      </div>

      <div class="rb-stages">
        <el-tag :type="latestResult.tcpOk ? 'success' : 'danger'" size="small">
          TCP 连接: {{ latestResult.tcpOk ? '成功' : '失败' }}
        </el-tag>
        <el-tag :type="latestResult.handshakeOk ? 'success' : 'danger'" size="small">
          协议握手/认证: {{ latestResult.handshakeOk ? '通过' : '未通过' }}
        </el-tag>
        <el-tag :type="latestResult.requestOk ? 'success' : 'danger'" size="small">
          代理请求: {{ latestResult.requestOk ? '成功' : '失败' }}
        </el-tag>
        <span class="mono">响应时间: <b>{{ latestResult.latencyMs }} ms</b></span>
        <span v-if="latestResult.exitIp" class="mono">
          出口 IP: <b>{{ latestResult.exitIp }}</b> {{ latestResult.exitRegion ? `(${latestResult.exitRegion})` : '' }}
        </span>
      </div>

      <div class="rb-detail">
        {{ latestResult.success ? latestResult.detail : latestResult.errorMsg }}
      </div>
    </div>

    <!-- Test History Table -->
    <div class="surface-card history-card">
      <div class="card-section-title">
        <span>测试结果历史记录 ({{ historyList.length }})</span>
        <el-button size="small" type="danger" text @click="handleClearHistory">
          清空历史记录
        </el-button>
      </div>

      <el-table :data="historyList" style="width: 100%" max-height="310" size="small">
        <el-table-column prop="testedAt" label="测试时间" width="168">
          <template #default="{ row }">
            <span class="mono">{{ formatDateTime(row.testedAt) }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="targetType" label="类型" width="90">
          <template #default="{ row }">
            <el-tag size="small" effect="plain">{{ row.targetType.toUpperCase() }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="targetName" label="测试对象" min-width="150" show-overflow-tooltip />
        <el-table-column prop="protocol" label="协议/拓扑" min-width="150" show-overflow-tooltip />
        <el-table-column prop="status" label="状态" width="85">
          <template #default="{ row }">
            <el-tag :type="row.status === 'success' ? 'success' : 'danger'" size="small">
              {{ row.status === 'success' ? '成功' : '失败' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="latencyMs" label="响应延迟" width="95">
          <template #default="{ row }">
            <span class="mono">{{ row.latencyMs > 0 ? `${row.latencyMs} ms` : '--' }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="exitIp" label="出口 IP" width="145">
          <template #default="{ row }">
            <span class="mono">{{ row.exitIp || '--' }}</span>
          </template>
        </el-table-column>
        <el-table-column label="详情 / 错误原因" min-width="230" show-overflow-tooltip>
          <template #default="{ row }">
            <span :style="{ color: row.status === 'failed' ? '#fca5a5' : '#94a3b8' }">
              {{ row.status === 'failed' ? row.errorMsg : row.detail || row.exitRegion }}
            </span>
          </template>
        </el-table-column>
      </el-table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Refresh } from '@element-plus/icons-vue'

import { useAppStore } from '../stores/appStore'
import type { DetailedTestResult, TestHistoryRecord } from '../types'
import { BackendAPI } from '../utils/api'
import { formatDateTime, formatProtocolLabel } from '../utils/format'

const store = useAppStore()

const selectedNodeId = ref<number | undefined>(undefined)
const selectedChainId = ref<number | undefined>(undefined)
const dnsDomain = ref('www.cloudflare.com')
const httpUrl = ref('http://cp.cloudflare.com/generate_204')

const latestResult = ref<DetailedTestResult | null>(null)
const historyList = ref<TestHistoryRecord[]>([])

const busy = reactive({
  node: false,
  chain: false,
  latency: false,
  exitIp: false,
  dns: false,
  http: false,
})

async function loadHistory() {
  historyList.value = (await BackendAPI.getTestHistory(120)) || []
}

onMounted(() => {
  if (store.nodes.length > 0) selectedNodeId.value = store.nodes[0].id
  if (store.activeChain) selectedChainId.value = store.activeChain.id
  if (store.settings?.dnsServer) dnsDomain.value = store.settings.dnsServer
  if (store.settings?.testUrl) httpUrl.value = store.settings.testUrl
  loadHistory()
})

watch(
  () => store.nodes.length,
  () => {
    if (!selectedNodeId.value && store.nodes.length > 0) {
      selectedNodeId.value = store.nodes[0].id
    }
  }
)

watch(
  () => store.chains.length,
  () => {
    if (!selectedChainId.value && store.chains.length > 0) {
      selectedChainId.value = (store.activeChain || store.chains[0]).id
    }
  }
)

async function runSingleNodeDiag() {
  if (!selectedNodeId.value) {
    ElMessage.warning('请先选择一个节点')
    return
  }
  busy.node = true
  try {
    latestResult.value = await store.runNodeTest(selectedNodeId.value)
    await loadHistory()
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  } finally {
    busy.node = false
  }
}

async function runChainDiag() {
  if (!selectedChainId.value) {
    ElMessage.warning('请先选择一条代理链')
    return
  }
  busy.chain = true
  try {
    latestResult.value = await store.runChainTest(selectedChainId.value)
    await loadHistory()
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  } finally {
    busy.chain = false
  }
}

async function runLatencyDiag() {
  const cid = selectedChainId.value || store.activeChain?.id || 0
  busy.latency = true
  try {
    latestResult.value = await BackendAPI.testLatency(cid, httpUrl.value)
    await loadHistory()
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  } finally {
    busy.latency = false
  }
}

async function runExitIPDiag() {
  const cid = selectedChainId.value || store.activeChain?.id || 0
  busy.exitIp = true
  try {
    const info = await BackendAPI.getCurrentExitIP(cid)
    latestResult.value = {
      targetType: 'exit_ip',
      targetId: cid,
      targetName: '出口 IP 查询',
      protocol: 'SOCKS5h Lookup',
      success: true,
      tcpOk: true,
      authOk: true,
      handshakeOk: true,
      requestOk: true,
      latencyMs: info.latencyMs,
      statusCode: 200,
      exitIp: info.ip,
      exitRegion: info.location,
      resolvedIps: '',
      detail: `当前出口 IP: ${info.ip} (${info.location || '未知地区'}) · 数据源: ${info.sourceUrl}`,
      errorMsg: '',
      testedAt: new Date().toLocaleString(),
    }
    await loadHistory()
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
    await loadHistory()
  } finally {
    busy.exitIp = false
  }
}

async function runDNSDiag() {
  const cid = selectedChainId.value || store.activeChain?.id || 0
  busy.dns = true
  try {
    latestResult.value = await BackendAPI.testDNS(cid, dnsDomain.value)
    await loadHistory()
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  } finally {
    busy.dns = false
  }
}

async function runHTTPDiag() {
  const cid = selectedChainId.value || store.activeChain?.id || 0
  busy.http = true
  try {
    latestResult.value = await BackendAPI.testHTTP(cid, httpUrl.value)
    await loadHistory()
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  } finally {
    busy.http = false
  }
}

async function handleClearHistory() {
  await BackendAPI.clearTestHistory()
  historyList.value = []
  ElMessage.success('测试历史已清空')
}
</script>

<style scoped>
.test-cards-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}

.diag-card {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.diag-desc {
  margin: -6px 0 6px;
  font-size: 12.5px;
  color: var(--text-secondary);
}

.diag-controls {
  display: flex;
  align-items: center;
  gap: 8px;
}

.result-banner {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.result-banner.ok {
  border-left: 4px solid #10b981;
}

.result-banner.err {
  border-left: 4px solid #ef4444;
}

.rb-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.rb-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 700;
  font-size: 14.5px;
}

.rb-time {
  font-size: 12px;
  color: var(--text-muted);
}

.rb-stages {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
  font-size: 12.5px;
}

.rb-detail {
  font-size: 13px;
  color: #cbd5e1;
  background: rgba(15, 23, 42, 0.65);
  padding: 8px 12px;
  border-radius: 8px;
}
</style>
