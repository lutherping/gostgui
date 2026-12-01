<template>
  <div class="page-shell">
    <div class="page-header">
      <div class="page-title-group">
        <h1 class="page-title">服务与端口转发矩阵 Services</h1>
        <p class="page-subtitle">
          可视化管理 GOST 全部 27 种处理器 × 36 种传输监听器：代理服务端、TCP/UDP 转发、HTTP 反代、内网穿透、文件共享、DNS 与虚拟网卡
        </p>
      </div>

      <div class="header-actions">
        <el-button @click="$router.push('/wizards')">⚡ 一键场景向导</el-button>
        <el-button
          v-if="!store.proxyStatus.running"
          type="success"
          :loading="store.proxyBusy"
          :icon="VideoPlay"
          @click="handleStartServices"
        >
          启动全部已启用服务
        </el-button>
        <el-button
          v-else
          type="warning"
          plain
          :loading="store.proxyBusy"
          :icon="RefreshRight"
          @click="handleHotReload"
        >
          热重载生效 ({{ store.proxyStatus.activeServiceCount || 0 }} 运行中)
        </el-button>
        <el-button type="primary" :icon="Plus" @click="openCreateDialog">
          + 新建自定义服务
        </el-button>
      </div>
    </div>

    <!-- Filter Bar -->
    <div class="surface-card filter-bar">
      <el-radio-group v-model="categoryFilter" size="default">
        <el-radio-button value="all">全部服务 ({{ store.services.length }})</el-radio-button>
        <el-radio-button value="proxy_server">代理服务端</el-radio-button>
        <el-radio-button value="port_forward">端口转发 / 反代</el-radio-button>
        <el-radio-button value="reverse_tunnel">内网穿透 / 隧道</el-radio-button>
        <el-radio-button value="local_utility">文件 / DNS / 透明网卡</el-radio-button>
      </el-radio-group>

      <el-input
        v-model="keyword"
        placeholder="搜索服务名、端口、协议或目标地址..."
        clearable
        style="width: 260px"
      />
    </div>

    <!-- Services Grid -->
    <div v-if="filteredServices.length === 0" class="surface-card empty-box">
      <el-empty description="当前分类下暂无服务，点击右上角「+ 新建自定义服务」或使用「⚡ 一键场景向导」快速创建">
        <el-button type="primary" @click="$router.push('/wizards')">打开一键场景向导</el-button>
      </el-empty>
    </div>

    <div v-else class="svc-grid">
      <div
        v-for="svc in filteredServices"
        :key="svc.id"
        class="surface-card svc-card"
        :class="{ running: isSvcLive(svc), disabled: !svc.enabled }"
      >
        <div class="sc-header">
          <div class="sc-title-row">
            <span class="status-dot" :class="isSvcLive(svc) ? 'running' : svc.enabled ? 'stopped' : 'stopped'"></span>
            <span class="sc-name">{{ svc.name }}</span>
            <el-tag v-if="svc.runtime?.stoppedByLimit" type="danger" size="small">流量配额已达上限</el-tag>
          </div>
          <el-switch
            :model-value="svc.enabled"
            size="small"
            @change="handleToggle(svc, Boolean($event))"
          />
        </div>

        <div class="sc-badges">
          <span class="proto-badge proto-socks5">
            {{ svc.handlerType.toUpperCase() }} + {{ svc.listenerType.toUpperCase() }}
          </span>
          <span class="addr-pill mono">{{ svc.addr }}</span>
          <span v-if="svc.tlsMode !== 'none'" class="tls-pill">🔒 TLS</span>
          <span v-if="svc.authUsername || svc.hasPassword || svc.autherName" class="auth-pill">🔑 认证保护</span>
        </div>

        <div class="sc-detail">
          <div v-if="svc.forwardTargets?.length" class="detail-line">
            <span class="dl-label">转发目标：</span>
            <span class="mono dl-val">
              {{ svc.forwardTargets.map((t) => t.addr).join(', ') }}
              <em v-if="svc.forwardTargets.length > 1">({{ svc.forwardStrategy }})</em>
            </span>
          </div>
          <div v-if="svc.fileDir" class="detail-line">
            <span class="dl-label">共享目录：</span>
            <span class="mono dl-val">{{ svc.fileDir }}</span>
          </div>
          <div v-if="svc.dnsUpstreams" class="detail-line">
            <span class="dl-label">上游 DNS：</span>
            <span class="mono dl-val">{{ svc.dnsUpstreams }}</span>
          </div>
          <div v-if="svc.tunNet && ['tun', 'tungo', 'tap'].includes(svc.handlerType)" class="detail-line">
            <span class="dl-label">虚拟网段：</span>
            <span class="mono dl-val">{{ svc.tunNet }} (MTU {{ svc.tunMtu }})</span>
          </div>
          <div v-if="svc.chainId > 0" class="detail-line">
            <span class="dl-label">绑定链路：</span>
            <span class="dl-val link-highlight">{{ svc.chainName || `Chain #${svc.chainId}` }}</span>
          </div>
          <div v-if="svc.description" class="sc-desc">{{ svc.description }}</div>
        </div>

        <!-- Live Telemetry Strip -->
        <div class="sc-telemetry mono">
          <template v-if="svc.runtime">
            <span>状态: <b class="ok-txt">{{ svc.runtime.state || 'running' }}</b></span>
            <span>并发: {{ svc.runtime.currentConns }} / 总计 {{ svc.runtime.totalConns }}</span>
            <span>↑ {{ formatBytes(svc.runtime.inputBytes) }} ↓ {{ formatBytes(svc.runtime.outputBytes) }}</span>
          </template>
          <template v-else>
            <span class="muted-txt">{{ svc.enabled ? '待启动引擎后运行' : '已禁用 (不随引擎启动)' }}</span>
          </template>
        </div>

        <div class="sc-footer">
          <div class="gov-tags">
            <el-tag v-if="svc.bypass" size="small" effect="plain">分流: {{ svc.bypass }}</el-tag>
            <el-tag v-if="svc.admission" size="small" effect="plain">准入: {{ svc.admission }}</el-tag>
            <el-tag v-if="svc.limiter" size="small" effect="plain">限速: {{ svc.limiter }}</el-tag>
            <el-tag v-if="svc.quotas" size="small" effect="plain">配额: {{ svc.quotas }}</el-tag>
          </div>
          <div class="sc-actions">
            <el-button size="small" link type="primary" @click="copyListenAddr(svc)">复制地址</el-button>
            <el-button size="small" link type="primary" @click="openEditDialog(svc)">编辑</el-button>
            <el-button size="small" link @click="handleDuplicate(svc)">复制</el-button>
            <el-button size="small" link type="danger" @click="handleDelete(svc)">删除</el-button>
          </div>
        </div>
      </div>
    </div>

    <ServiceFormDialog
      v-model:visible="dialogVisible"
      :editing-service="editingService"
      @saved="store.refreshServices()"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, VideoPlay, RefreshRight } from '@element-plus/icons-vue'

import ServiceFormDialog from '../components/ServiceFormDialog.vue'
import { useAppStore } from '../stores/appStore'
import type { GostServiceDTO } from '../types'
import { BackendAPI } from '../utils/api'
import { formatBytes } from '../utils/format'

const store = useAppStore()
const categoryFilter = ref('all')
const keyword = ref('')
const dialogVisible = ref(false)
const editingService = ref<GostServiceDTO | null>(null)

const filteredServices = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  return store.services.filter((s) => {
    if (categoryFilter.value !== 'all' && s.category !== categoryFilter.value) {
      return false
    }
    if (!kw) return true
    return (
      s.name.toLowerCase().includes(kw) ||
      s.addr.toLowerCase().includes(kw) ||
      s.handlerType.toLowerCase().includes(kw) ||
      s.listenerType.toLowerCase().includes(kw) ||
      s.description.toLowerCase().includes(kw) ||
      s.forwardTargets?.some((t) => t.addr.toLowerCase().includes(kw))
    )
  })
})

function isSvcLive(svc: GostServiceDTO) {
  return store.proxyStatus.running && Boolean(svc.runtime)
}

function openCreateDialog() {
  editingService.value = null
  dialogVisible.value = true
}

function openEditDialog(svc: GostServiceDTO) {
  editingService.value = svc
  dialogVisible.value = true
}

async function handleToggle(svc: GostServiceDTO, enabled: boolean) {
  try {
    await BackendAPI.toggleGostService(svc.id, enabled)
    await store.refreshServices()
    ElMessage.success(
      store.proxyStatus.running
        ? `服务 [${svc.name}] 已${enabled ? '启用并热重载生效' : '停用并热卸载'}`
        : `服务 [${svc.name}] 已设为${enabled ? '启用' : '禁用'}`
    )
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  }
}

async function handleStartServices() {
  try {
    await store.startProxy(0)
    ElMessage.success('GOST 引擎已启动并加载所有已启用服务')
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  }
}

async function handleHotReload() {
  try {
    await store.hotReload()
    ElMessage.success('GOST 引擎已完成在线零停机热重载')
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  }
}

async function handleDuplicate(svc: GostServiceDTO) {
  try {
    await BackendAPI.duplicateGostService(svc.id)
    await store.refreshServices()
    ElMessage.success(`已复制服务 [${svc.name}]`)
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  }
}

async function handleDelete(svc: GostServiceDTO) {
  try {
    await ElMessageBox.confirm(`确认删除服务「${svc.name}」吗？`, '删除确认', { type: 'warning' })
    await BackendAPI.deleteGostService(svc.id)
    await store.refreshServices()
    ElMessage.success('服务已删除')
  } catch (err: any) {
    if (err !== 'cancel') ElMessage.error(String(err?.message || err))
  }
}

async function copyListenAddr(svc: GostServiceDTO) {
  const addr = svc.addr.startsWith(':') ? `127.0.0.1${svc.addr}` : svc.addr
  await navigator.clipboard.writeText(addr)
  ElMessage.success(`已复制监听地址: ${addr}`)
}
</script>

<style scoped>
.header-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.filter-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
  padding: 12px 16px;
}

.empty-box {
  padding: 36px 20px;
}

.svc-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(390px, 1fr));
  gap: 14px;
}

.svc-card {
  display: flex;
  flex-direction: column;
  gap: 10px;
  transition: all 0.18s ease;
}

.svc-card.running {
  border-color: rgba(16, 185, 129, 0.42);
}

.svc-card.disabled {
  opacity: 0.72;
}

.sc-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.sc-title-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.sc-name {
  font-size: 15px;
  font-weight: 700;
  color: #f8fafc;
}

.sc-badges {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 7px;
}

.addr-pill {
  background: rgba(15, 23, 42, 0.8);
  border: 1px solid var(--border-subtle);
  color: #e2e8f0;
  padding: 2px 8px;
  border-radius: 6px;
  font-size: 12px;
}

.tls-pill,
.auth-pill {
  font-size: 11px;
  padding: 2px 7px;
  border-radius: 6px;
  background: rgba(16, 185, 129, 0.14);
  color: #6ee7b7;
}

.auth-pill {
  background: rgba(245, 158, 11, 0.14);
  color: #fcd34d;
}

.sc-detail {
  display: flex;
  flex-direction: column;
  gap: 4px;
  font-size: 12.5px;
}

.detail-line {
  display: flex;
  gap: 6px;
  color: #cbd5e1;
}

.dl-label {
  color: var(--text-muted);
  flex-shrink: 0;
}

.dl-val {
  word-break: break-all;
}

.link-highlight {
  color: #93c5fd;
  font-weight: 600;
}

.sc-desc {
  color: var(--text-secondary);
  font-size: 12px;
}

.sc-telemetry {
  display: flex;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
  background: #0d131f;
  border: 1px solid #1e293b;
  border-radius: 8px;
  padding: 7px 10px;
  font-size: 11.5px;
  color: #94a3b8;
}

.ok-txt {
  color: #34d399;
}

.muted-txt {
  color: #64748b;
}

.sc-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding-top: 6px;
  border-top: 1px solid rgba(148, 163, 184, 0.1);
}

.gov-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
}

.sc-actions {
  display: flex;
  align-items: center;
  gap: 4px;
  margin-left: auto;
}
</style>
