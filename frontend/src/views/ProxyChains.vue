<template>
  <div class="page-shell">
    <div class="page-header">
      <div class="page-title-group">
        <h1 class="page-title">代理链与负载均衡 Proxy Chains</h1>
        <p class="page-subtitle">
          支持多协议级联跳板拖拽编排（SOCKS5 → SSH → Relay → SS）及单跳多节点负载均衡/主备容灾，可一键绑定分流与限速规则
        </p>
      </div>

      <div class="header-actions">
        <el-button type="primary" :icon="Plus" @click="startCreateNewChain">
          + 新建代理链
        </el-button>
      </div>
    </div>

    <div class="chains-workspace">
      <!-- Left Saved Chains List -->
      <div class="surface-card chain-sidebar">
        <div class="card-section-title">
          <span>已保存代理链 ({{ store.chains.length }})</span>
        </div>

        <div v-if="store.chains.length === 0" class="empty-chain-list">
          点击右上角「+ 新建代理链」开始编排
        </div>

        <div class="chain-list">
          <div
            v-for="ch in store.chains"
            :key="ch.id"
            class="chain-item"
            :class="{ selected: form.id === ch.id, running: ch.enabled }"
            @click="selectChain(ch)"
          >
            <div class="ci-top">
              <span class="ci-name">{{ ch.name }}</span>
              <div class="ci-badges">
                <span v-if="ch.enabled" class="badge-running">运行中</span>
                <span v-if="ch.isDefault" class="badge-default">默认</span>
              </div>
            </div>

            <div class="ci-hops">
              <template v-if="ch.hopGroups?.length">
                {{ ch.hopGroups.length }} 跳负载组 ({{ ch.selectorStrategy }})
              </template>
              <template v-else>
                {{ ch.hops.length }} 跳 ·
                {{ ch.hops.map((h) => formatProtocolLabel(h.node.protocol)).join(' → ') || '未配置节点' }}
              </template>
            </div>

            <div class="ci-meta mono">
              <span v-if="ch.localProtocol === 'none'">仅作为上游引用</span>
              <span v-else>SOCKS5 {{ ch.localHost }}:{{ ch.localPort }}</span>
              <span v-if="ch.testLatency > 0" class="latency-good">{{ ch.testLatency }}ms</span>
            </div>

            <div class="ci-actions" @click.stop>
              <el-button
                v-if="!ch.enabled"
                size="small"
                type="success"
                link
                @click="handleToggleRun(ch, true)"
              >
                启用
              </el-button>
              <el-button
                v-else
                size="small"
                type="warning"
                link
                @click="handleToggleRun(ch, false)"
              >
                停用
              </el-button>
              <el-button v-if="!ch.isDefault" size="small" link @click="handleSetDefault(ch)">
                设为默认
              </el-button>
              <el-button size="small" link type="primary" @click="handleTestChain(ch.id)">
                测试
              </el-button>
              <el-button size="small" link @click="handleDuplicateChain(ch.id)">复制</el-button>
              <el-button size="small" link type="danger" @click="handleDeleteChain(ch)">
                删除
              </el-button>
            </div>
          </div>
        </div>
      </div>

      <!-- Right Visual Chain Editor -->
      <div class="surface-card chain-detail">
        <div class="detail-header">
          <div class="dh-title">
            {{ form.id ? `编辑代理链 — ${form.name}` : '新建多级代理链' }}
          </div>
          <div class="dh-btns">
            <el-radio-group v-model="hopMode" size="small">
              <el-radio-button value="single">单节点逐跳拖拽</el-radio-button>
              <el-radio-button value="group">多节点负载均衡跳点组</el-radio-button>
            </el-radio-group>
            <el-button
              v-if="form.id"
              :loading="Boolean(store.testingChainIds[form.id])"
              @click="handleTestChain(form.id)"
            >
              端到端测试
            </el-button>
            <el-button type="primary" :loading="saving" @click="saveChain">
              保存代理链
            </el-button>
          </div>
        </div>

        <!-- Basic Info & Local Listeners -->
        <div class="chain-meta-grid">
          <el-form-item label="代理链名称 *">
            <el-input v-model="form.name" placeholder="例如：香港Relay → 日本SSH → 美国SS" />
          </el-form-item>

          <el-form-item label="本地入站监听方式">
            <el-select v-model="form.localProtocol" style="width: 100%" @change="onLocalProtoChange">
              <el-option label="同时开启 SOCKS5 + HTTP 双端口监听" value="both" />
              <el-option label="Auto 智能多协议同端口 (SOCKS5+HTTP合一)" value="auto" />
              <el-option label="仅开启本地 SOCKS5" value="socks5" />
              <el-option label="仅开启本地 HTTP" value="http" />
              <el-option label="不开启默认端口 (仅作为「服务与转发」的上游链路)" value="none" />
            </el-select>
          </el-form-item>

          <div v-if="form.localProtocol !== 'none'" class="listener-row">
            <div v-if="form.enableSocks5 || form.localProtocol === 'auto'" class="listener-group">
              <span class="lg-tag">{{ form.localProtocol === 'auto' ? 'Auto 全协议' : 'SOCKS5' }}</span>
              <el-input v-model="form.localHost" style="width: 118px" placeholder="127.0.0.1" />
              <span>:</span>
              <el-input-number v-model="form.localPort" :min="1" :max="65535" style="width: 118px" />
              <el-button size="small" @click="checkPort(form.localHost, form.localPort)">
                检测端口
              </el-button>
            </div>

            <div v-if="form.enableHttp && form.localProtocol !== 'auto'" class="listener-group">
              <span class="lg-tag">HTTP</span>
              <el-input v-model="form.httpHost" style="width: 118px" placeholder="127.0.0.1" />
              <span>:</span>
              <el-input-number v-model="form.httpPort" :min="1" :max="65535" style="width: 118px" />
              <el-button size="small" @click="checkPort(form.httpHost, form.httpPort)">
                检测端口
              </el-button>
            </div>

            <el-checkbox v-model="form.isDefault">设为默认代理链</el-checkbox>
          </div>

          <!-- Governance Bindings Row -->
          <div class="gov-bind-row">
            <el-select v-model="form.bindBypass" clearable size="small" placeholder="绑定分流绕过 (Bypass)">
              <el-option
                v-for="g in store.governance.filter((x) => x.kind === 'bypass')"
                :key="g.name"
                :label="`分流: ${g.name}`"
                :value="g.name"
              />
            </el-select>
            <el-select v-model="form.bindResolver" clearable size="small" placeholder="绑定 DNS 解析器">
              <el-option
                v-for="g in store.governance.filter((x) => x.kind === 'resolver')"
                :key="g.name"
                :label="`DNS: ${g.name}`"
                :value="g.name"
              />
            </el-select>
            <el-select v-model="form.bindHosts" clearable size="small" placeholder="绑定静态 Hosts">
              <el-option
                v-for="g in store.governance.filter((x) => x.kind === 'hosts')"
                :key="g.name"
                :label="`Hosts: ${g.name}`"
                :value="g.name"
              />
            </el-select>
            <el-select v-model="form.bindAuther" clearable size="small" placeholder="本地监听认证器">
              <el-option
                v-for="g in store.governance.filter((x) => x.kind === 'auther')"
                :key="g.name"
                :label="`认证: ${g.name}`"
                :value="g.name"
              />
            </el-select>
            <el-select v-model="form.bindLimiter" clearable size="small" placeholder="带宽限速器">
              <el-option
                v-for="g in store.governance.filter((x) => x.kind === 'limiter')"
                :key="g.name"
                :label="`限速: ${g.name}`"
                :value="g.name"
              />
            </el-select>
          </div>
        </div>

        <!-- Mode A: Classic Drag & Drop + Vue Flow Editor -->
        <ChainEditor
          v-if="hopMode === 'single'"
          v-model="form.nodeIds"
          :available-nodes="store.nodes"
          :local-summary="localListenerSummary"
          :is-running="Boolean(form.id && store.proxyStatus.running && store.proxyStatus.chainId === form.id)"
          :exit-ip="currentEditingExitIp"
          @test-node="handleTestHopNode"
          @edit-node="openHopNodeEditor"
        />

        <!-- Mode B: Multi-Node Load-Balanced Hop Groups Editor -->
        <div v-else class="hop-groups-editor">
          <div class="hge-top">
            <span class="hge-tip">
              每一跳可同时添加多个候选节点，自动执行<b>轮询均衡、主备故障自动切换或并发竞速</b>！
            </span>
            <el-button type="primary" size="small" @click="addHopGroup">+ 新增一跳负载组</el-button>
          </div>

          <div v-for="(grp, gIdx) in hopGroups" :key="gIdx" class="hop-group-card">
            <div class="hgc-head">
              <span class="mono hgc-seq">第 {{ gIdx + 1 }} 跳 (Hop #{{ gIdx + 1 }})</span>
              <el-select v-model="grp.strategy" size="small" style="width: 240px">
                <el-option
                  v-for="s in store.catalog.strategies"
                  :key="s.value"
                  :label="s.label"
                  :value="s.value"
                />
              </el-select>
              <span style="font-size: 12px; color: #94a3b8">最大失败切换:</span>
              <el-input-number v-model="grp.maxFails" size="small" :min="1" :max="10" style="width: 95px" />
              <el-button type="danger" link size="small" style="margin-left: auto" @click="hopGroups.splice(gIdx, 1)">
                删除此跳
              </el-button>
            </div>

            <el-select
              v-model="grp.nodeIds"
              multiple
              filterable
              placeholder="点击选择加入此跳的多个代理节点..."
              style="width: 100%"
            >
              <el-option
                v-for="n in store.nodes"
                :key="n.id"
                :label="`[${formatProtocolLabel(n.protocol)}] ${n.name} (${n.host}:${n.port})`"
                :value="n.id"
              />
            </el-select>
          </div>
        </div>
      </div>
    </div>

    <NodeFormDialog
      v-model:visible="nodeDialogVisible"
      :editing-node="editingNode"
      @saved="store.refreshNodes()"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'

import ChainEditor from '../components/ChainEditor.vue'
import NodeFormDialog from '../components/NodeFormDialog.vue'
import { useAppStore } from '../stores/appStore'
import type { HopGroupDefinition, NodeDTO, ProxyChainDTO, ProxyChainInput } from '../types'
import { BackendAPI } from '../utils/api'
import { formatProtocolLabel } from '../utils/format'

const store = useAppStore()
const saving = ref(false)
const hopMode = ref<'single' | 'group'>('single')
const hopGroups = ref<HopGroupDefinition[]>([])
const nodeDialogVisible = ref(false)
const editingNode = ref<NodeDTO | null>(null)

const form = reactive<ProxyChainInput>({
  id: undefined,
  name: '',
  description: '',
  localProtocol: 'both',
  localHost: '127.0.0.1',
  localPort: 1080,
  httpHost: '127.0.0.1',
  httpPort: 8080,
  enableSocks5: true,
  enableHttp: true,
  selectorStrategy: 'round',
  maxFails: 1,
  failTimeoutSec: 30,
  bindAuther: '',
  bindAdmission: '',
  bindBypass: '',
  bindResolver: '',
  bindHosts: '',
  bindLimiter: '',
  isDefault: false,
  nodeIds: [],
})

const localListenerSummary = computed(() => {
  if (form.localProtocol === 'none') return '仅上游引用'
  if (form.localProtocol === 'auto') return `AUTO ${form.localHost}:${form.localPort}`
  const parts: string[] = []
  if (form.enableSocks5) parts.push(`S5 ${form.localHost}:${form.localPort}`)
  if (form.enableHttp) parts.push(`HTTP ${form.httpHost}:${form.httpPort}`)
  return parts.join(' | ') || '未开启监听'
})

const currentEditingExitIp = computed(() => {
  if (!form.id) return ''
  const found = store.chains.find((c) => c.id === form.id)
  return found?.exitIp || ''
})

function onLocalProtoChange(v: string) {
  if (v === 'both') {
    form.enableSocks5 = true
    form.enableHttp = true
  } else if (v === 'socks5' || v === 'auto') {
    form.enableSocks5 = true
    form.enableHttp = false
  } else if (v === 'http') {
    form.enableSocks5 = false
    form.enableHttp = true
  } else if (v === 'none') {
    form.enableSocks5 = false
    form.enableHttp = false
  }
}

function addHopGroup() {
  hopGroups.value.push({
    name: `hop-${hopGroups.value.length + 1}`,
    nodeIds: [],
    strategy: 'fifo',
    maxFails: 1,
    failTimeoutSec: 30,
  })
}

function startCreateNewChain() {
  form.id = undefined
  form.name = ''
  form.description = ''
  form.localProtocol = 'both'
  form.localHost = store.settings?.socks5Host || '127.0.0.1'
  form.localPort = store.settings?.socks5Port || 1080
  form.httpHost = store.settings?.httpHost || '127.0.0.1'
  form.httpPort = store.settings?.httpPort || 8080
  form.enableSocks5 = true
  form.enableHttp = true
  form.bindAuther = ''
  form.bindBypass = ''
  form.bindResolver = ''
  form.bindHosts = ''
  form.bindLimiter = ''
  form.isDefault = store.chains.length === 0
  form.nodeIds = []
  hopMode.value = 'single'
  hopGroups.value = []
}

function selectChain(ch: ProxyChainDTO) {
  form.id = ch.id
  form.name = ch.name
  form.description = ch.description
  form.localProtocol = ch.localProtocol || 'both'
  form.localHost = ch.localHost
  form.localPort = ch.localPort
  form.httpHost = ch.httpHost
  form.httpPort = ch.httpPort
  form.enableSocks5 = ch.enableSocks5
  form.enableHttp = ch.enableHttp
  form.selectorStrategy = ch.selectorStrategy || 'round'
  form.bindAuther = ch.bindAuther || ''
  form.bindBypass = ch.bindBypass || ''
  form.bindResolver = ch.bindResolver || ''
  form.bindHosts = ch.bindHosts || ''
  form.bindLimiter = ch.bindLimiter || ''
  form.isDefault = ch.isDefault
  form.nodeIds = [...ch.nodeIds]
  if (ch.hopGroups && ch.hopGroups.length > 0) {
    hopMode.value = 'group'
    hopGroups.value = JSON.parse(JSON.stringify(ch.hopGroups))
  } else {
    hopMode.value = 'single'
    hopGroups.value = []
  }
}

onMounted(() => {
  if (store.chains.length > 0) {
    selectChain(store.activeChain || store.chains[0])
  } else {
    startCreateNewChain()
  }
})

watch(
  () => store.chains.length,
  (len) => {
    if (len > 0 && !form.id && !form.name) {
      selectChain(store.chains[0])
    }
  }
)

async function saveChain() {
  if (!form.name.trim()) {
    ElMessage.warning('请输入代理链名称')
    return
  }

  let finalNodeIds = [...form.nodeIds]
  let finalGroups: HopGroupDefinition[] = []

  if (hopMode.value === 'group') {
    finalGroups = hopGroups.value.filter((g) => g.nodeIds.length > 0)
    if (finalGroups.length === 0) {
      ElMessage.warning('请至少在一个跳点组中添加节点')
      return
    }
    finalNodeIds = finalGroups.map((g) => g.nodeIds[0])
  } else if (finalNodeIds.length === 0) {
    ElMessage.warning('请至少向代理链添加 1 个节点')
    return
  }

  saving.value = true
  try {
    const payload: ProxyChainInput = {
      ...form,
      hopGroups: finalGroups,
      nodeIds: finalNodeIds,
    }
    const saved = form.id
      ? await BackendAPI.updateProxyChain(payload)
      : await BackendAPI.createProxyChain(payload)
    await store.refreshChains()
    selectChain(saved)
    ElMessage.success('代理链与负载策略已保存')
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  } finally {
    saving.value = false
  }
}

async function handleToggleRun(ch: ProxyChainDTO, enable: boolean) {
  try {
    if (enable) {
      await store.startProxy(ch.id)
      ElMessage.success(`已启用代理链 [${ch.name}]`)
    } else {
      await store.stopProxy()
      ElMessage.info(`已停用代理链 [${ch.name}]`)
    }
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  }
}

async function handleSetDefault(ch: ProxyChainDTO) {
  try {
    await BackendAPI.setDefaultProxyChain(ch.id)
    await Promise.all([store.refreshChains(), store.refreshSettings()])
    ElMessage.success(`已将 [${ch.name}] 设为默认代理链`)
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  }
}

async function handleDuplicateChain(id: number) {
  try {
    const dup = await BackendAPI.duplicateProxyChain(id)
    await store.refreshChains()
    selectChain(dup)
    ElMessage.success('已复制代理链')
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  }
}

async function handleDeleteChain(ch: ProxyChainDTO) {
  try {
    await ElMessageBox.confirm(`确定要删除代理链「${ch.name}」吗？`, '删除代理链', {
      type: 'warning',
    })
    await BackendAPI.deleteProxyChain(ch.id)
    await store.refreshChains()
    if (form.id === ch.id) {
      if (store.chains.length > 0) selectChain(store.chains[0])
      else startCreateNewChain()
    }
    ElMessage.success('代理链已删除')
  } catch (err: any) {
    if (err !== 'cancel') {
      ElMessage.error(String(err?.message || err))
    }
  }
}

async function handleTestChain(chainId: number) {
  try {
    const res = await store.runChainTest(chainId)
    if (res.success) {
      ElMessage.success(
        `端到端测试通过！延迟 ${res.latencyMs} ms${res.exitIp ? ` · 出口 IP: ${res.exitIp}` : ''}`
      )
    } else {
      ElMessage.error(res.errorMsg || '代理链端到端测试失败')
    }
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  }
}

async function checkPort(host: string, port: number) {
  try {
    await BackendAPI.checkLocalPort(host, port)
    ElMessage.success(`本地地址 ${host}:${port} 空闲可用`)
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  }
}

async function handleTestHopNode(node: NodeDTO) {
  try {
    const res = await store.runNodeTest(node.id)
    if (res.success) {
      ElMessage.success(`节点 [${node.name}] 可用 (${res.latencyMs} ms)`)
    } else {
      ElMessage.error(res.errorMsg || '节点不可用')
    }
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  }
}

function openHopNodeEditor(node: NodeDTO) {
  editingNode.value = node
  nodeDialogVisible.value = true
}
</script>

<style scoped>
.chains-workspace {
  display: grid;
  grid-template-columns: 290px minmax(0, 1fr);
  gap: 16px;
  align-items: start;
}

.chain-sidebar {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.empty-chain-list {
  font-size: 13px;
  color: var(--text-muted);
  padding: 20px 0;
  text-align: center;
}

.chain-list {
  display: flex;
  flex-direction: column;
  gap: 9px;
}

.chain-item {
  padding: 12px 13px;
  border-radius: 10px;
  background: rgba(15, 23, 42, 0.68);
  border: 1px solid var(--border-subtle);
  cursor: pointer;
  display: flex;
  flex-direction: column;
  gap: 6px;
  transition: all 0.15s ease;
}

.chain-item:hover {
  border-color: rgba(59, 130, 246, 0.45);
}

.chain-item.selected {
  border-color: #3b82f6;
  background: rgba(59, 130, 246, 0.1);
}

.chain-item.running {
  border-left: 3px solid #10b981;
}

.ci-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
}

.ci-name {
  font-weight: 600;
  font-size: 13.5px;
  color: #f8fafc;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.ci-badges {
  display: flex;
  gap: 5px;
  flex-shrink: 0;
}

.badge-running {
  font-size: 10.5px;
  padding: 1px 6px;
  border-radius: 4px;
  background: rgba(16, 185, 129, 0.2);
  color: #6ee7b7;
}

.badge-default {
  font-size: 10.5px;
  padding: 1px 6px;
  border-radius: 4px;
  background: rgba(245, 158, 11, 0.2);
  color: #fcd34d;
}

.ci-hops {
  font-size: 11.5px;
  color: var(--text-secondary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.ci-meta {
  display: flex;
  justify-content: space-between;
  font-size: 11.5px;
  color: var(--text-muted);
}

.ci-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  padding-top: 5px;
  border-top: 1px solid rgba(148, 163, 184, 0.1);
}

.chain-detail {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.detail-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px;
  padding-bottom: 10px;
  border-bottom: 1px solid rgba(148, 163, 184, 0.12);
}

.dh-title {
  font-size: 16px;
  font-weight: 700;
  color: #f8fafc;
}

.dh-btns {
  display: flex;
  align-items: center;
  gap: 8px;
}

.chain-meta-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px 14px;
}

.listener-row {
  grid-column: 1 / -1;
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 14px;
  padding: 10px 12px;
  border-radius: 10px;
  background: rgba(15, 23, 42, 0.55);
  border: 1px solid rgba(148, 163, 184, 0.14);
}

.listener-group {
  display: flex;
  align-items: center;
  gap: 7px;
}

.lg-tag {
  font-size: 12px;
  font-weight: 700;
  color: #93c5fd;
}

.gov-bind-row {
  grid-column: 1 / -1;
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 8px;
}

.hop-groups-editor {
  display: flex;
  flex-direction: column;
  gap: 10px;
  background: rgba(13, 18, 28, 0.72);
  border: 1px dashed rgba(148, 163, 184, 0.25);
  border-radius: 12px;
  padding: 14px;
}

.hge-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.hge-tip {
  font-size: 12.5px;
  color: var(--text-secondary);
}

.hop-group-card {
  background: rgba(23, 32, 48, 0.9);
  border: 1px solid var(--border-subtle);
  border-radius: 10px;
  padding: 12px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.hgc-head {
  display: flex;
  align-items: center;
  gap: 10px;
}

.hgc-seq {
  color: #60a5fa;
  font-weight: 700;
}
</style>
