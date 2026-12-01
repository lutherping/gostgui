<template>
  <aside class="sidebar">
    <div class="brand">
      <div class="brand-logo">
        <span class="logo-ring"></span>
        <span class="logo-dot"></span>
      </div>
      <div class="brand-meta">
        <div class="brand-title">GOST Studio</div>
        <div class="brand-ver">GOST v3 · 全功能可视化</div>
      </div>
    </div>

    <nav class="nav-list">
      <router-link
        v-for="item in navItems"
        :key="item.path"
        :to="item.path"
        class="nav-item"
        :class="{ active: route.path === item.path, highlight: item.highlight && route.path !== item.path }"
      >
        <el-icon class="nav-icon"><component :is="item.icon" /></el-icon>
        <span class="nav-label">{{ item.label }}</span>
        <span v-if="item.badge !== undefined" class="nav-badge">{{ item.badge }}</span>
      </router-link>
    </nav>

    <div class="engine-box" :class="{ active: store.proxyStatus.running }">
      <div class="engine-top">
        <div class="engine-state">
          <span class="status-dot" :class="store.proxyStatus.running ? 'running' : 'stopped'"></span>
          <span class="state-text">
            {{ store.proxyStatus.running ? `引擎运行中 (${store.proxyStatus.activeServiceCount || 1}服务)` : '引擎已停止' }}
          </span>
        </div>
        <el-switch
          :model-value="store.proxyStatus.running"
          :loading="store.proxyBusy"
          size="small"
          @change="handleQuickToggle"
        />
      </div>

      <div class="engine-chain">
        {{ store.proxyStatus.chainName || store.activeChain?.name || `${store.services.filter((s) => s.enabled).length} 个已启用服务` }}
      </div>

      <div class="sysproxy-row">
        <span class="sysproxy-label">Windows 系统代理</span>
        <el-switch
          :model-value="store.sysProxy.enabled"
          :loading="store.sysProxyBusy"
          size="small"
          @change="handleSysProxyToggle"
        />
      </div>

      <div class="engine-speeds mono">
        <span>↑ {{ formatSpeed(store.proxyStatus.uploadSpeed) }}</span>
        <span>↓ {{ formatSpeed(store.proxyStatus.downloadSpeed) }}</span>
      </div>
    </div>
  </aside>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import {
  Odometer,
  MagicStick,
  Operation,
  Cpu,
  Share,
  SetUp,
  Compass,
  DocumentCopy,
  Tickets,
  Setting,
} from '@element-plus/icons-vue'
import { useAppStore } from '../stores/appStore'
import { formatSpeed } from '../utils/format'

const route = useRoute()
const store = useAppStore()

const navItems = computed(() => [
  { path: '/dashboard', label: '仪表盘 Dashboard', icon: Odometer },
  { path: '/wizards', label: '一键向导 Wizards', icon: MagicStick, highlight: true },
  { path: '/services', label: '服务与转发 Services', icon: Operation, badge: store.services.length },
  { path: '/nodes', label: '节点管理 Nodes', icon: Cpu, badge: store.nodes.length },
  { path: '/chains', label: '代理链与负载 Chains', icon: Share, badge: store.chains.length },
  {
    path: '/governance',
    label: '分流与治理 Rules',
    icon: SetUp,
    badge: store.governance.length + store.certificates.length,
  },
  { path: '/network-test', label: '网络测试 Network', icon: Compass },
  { path: '/configurations', label: '配置与互转 Configs', icon: DocumentCopy },
  { path: '/logs', label: '运行日志 Logs', icon: Tickets },
  { path: '/settings', label: '系统设置 Settings', icon: Setting },
])

async function handleQuickToggle(val: string | number | boolean) {
  try {
    if (val) {
      await store.startProxy(0)
      ElMessage.success('GOST 全功能引擎已启动')
    } else {
      await store.stopProxy()
      ElMessage.info('GOST 引擎已停止')
    }
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  }
}

async function handleSysProxyToggle(val: string | number | boolean) {
  try {
    const enable = Boolean(val)
    if (enable && !store.proxyStatus.running) {
      await store.startProxy(0)
    }
    const st = await store.toggleSystemProxy(enable)
    if (enable) {
      ElMessage.success(`已接管 Windows 系统代理 (${st.proxyServer})`)
    } else {
      ElMessage.info('已关闭 Windows 系统代理')
    }
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  }
}
</script>

<style scoped>
.sidebar {
  width: 242px;
  height: 100%;
  background: var(--bg-sidebar);
  border-right: 1px solid var(--border-subtle);
  display: flex;
  flex-direction: column;
  padding: 16px 13px;
  flex-shrink: 0;
}

.brand {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 4px 10px 14px;
  border-bottom: 1px solid rgba(148, 163, 184, 0.1);
  margin-bottom: 10px;
}

.brand-logo {
  width: 36px;
  height: 36px;
  border-radius: 10px;
  background: linear-gradient(135deg, #3b82f6 0%, #6366f1 100%);
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: 0 4px 14px rgba(59, 130, 246, 0.35);
}

.logo-ring {
  width: 18px;
  height: 18px;
  border: 2.5px solid rgba(255, 255, 255, 0.92);
  border-radius: 50%;
  border-left-color: transparent;
}

.logo-dot {
  position: absolute;
  width: 6px;
  height: 6px;
  background: #ffffff;
  border-radius: 50%;
  right: 8px;
}

.brand-title {
  font-size: 16px;
  font-weight: 700;
  color: #f8fafc;
  letter-spacing: 0.3px;
}

.brand-ver {
  font-size: 11px;
  color: var(--text-muted);
  margin-top: 2px;
}

.nav-list {
  display: flex;
  flex-direction: column;
  gap: 3px;
  flex: 1;
  overflow-y: auto;
}

.nav-item {
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 8.5px 11px;
  border-radius: 9px;
  text-decoration: none;
  color: var(--text-secondary);
  font-size: 13px;
  font-weight: 500;
  transition: all 0.16s ease;
}

.nav-item:hover {
  background: rgba(59, 130, 246, 0.09);
  color: #e2e8f0;
}

.nav-item.highlight {
  color: #a5b4fc;
}

.nav-item.active {
  background: linear-gradient(90deg, rgba(59, 130, 246, 0.22) 0%, rgba(99, 102, 241, 0.12) 100%);
  color: #60a5fa;
  border: 1px solid rgba(59, 130, 246, 0.32);
  font-weight: 600;
}

.nav-icon {
  font-size: 16px;
}

.nav-label {
  flex: 1;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.nav-badge {
  background: rgba(148, 163, 184, 0.16);
  color: #cbd5e1;
  font-size: 11px;
  padding: 1px 7px;
  border-radius: 10px;
  font-family: 'Consolas', monospace;
}

.engine-box {
  background: rgba(21, 29, 43, 0.92);
  border: 1px solid var(--border-subtle);
  border-radius: 12px;
  padding: 11px 12px;
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin-top: 8px;
  transition: border-color 0.2s ease;
}

.engine-box.active {
  border-color: rgba(16, 185, 129, 0.42);
  background: linear-gradient(180deg, rgba(16, 185, 129, 0.08) 0%, rgba(21, 29, 43, 0.95) 100%);
}

.engine-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.engine-state {
  display: flex;
  align-items: center;
  gap: 7px;
}

.state-text {
  font-size: 12px;
  font-weight: 600;
  color: #e2e8f0;
}

.engine-chain {
  font-size: 11.5px;
  color: var(--text-secondary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.sysproxy-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding-top: 4px;
  border-top: 1px solid rgba(148, 163, 184, 0.1);
}

.sysproxy-label {
  font-size: 11.5px;
  color: #cbd5e1;
}

.engine-speeds {
  display: flex;
  justify-content: space-between;
  font-size: 11px;
  color: #94a3b8;
  padding-top: 4px;
  border-top: 1px solid rgba(148, 163, 184, 0.1);
}
</style>
