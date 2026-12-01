<template>
  <div class="page-shell">
    <div class="page-header">
      <div class="page-title-group">
        <h1 class="page-title">系统设置 Settings</h1>
        <p class="page-subtitle">
          配置 GOST v3 工作台运行模式、Windows 系统代理绕过规则、REST API / Prometheus 指标服务、系统托盘与开机自启
        </p>
      </div>

      <div class="header-actions">
        <el-button type="danger" plain @click="handleQuitApp">退出程序</el-button>
        <el-button type="primary" :loading="saving" @click="saveAllSettings">
          保存系统设置
        </el-button>
      </div>
    </div>

    <div v-if="form" class="settings-grid">
      <!-- 1. GOST Engine & Mode -->
      <div class="surface-card">
        <div class="card-section-title">GOST v3 引擎与运行模式</div>

        <el-form label-position="top">
          <el-form-item label="GOST v3 可执行文件路径 (默认释放内置锁定版 gost.exe)">
            <div style="display: flex; gap: 8px; width: 100%">
              <el-input v-model="form.gostPath" class="mono" />
              <el-button @click="browseGostExe">浏览...</el-button>
            </div>
          </el-form-item>

          <div class="two-col">
            <el-form-item label="引擎协同模式">
              <el-select v-model="form.runMode" style="width: 100%">
                <el-option label="全功能工作台模式 (同时运行启用服务 + 代理链)" value="unified" />
                <el-option label="仅代理链独占模式" value="chain" />
              </el-select>
            </el-form-item>

            <el-form-item label="引擎日志等级">
              <el-select v-model="form.logLevel" style="width: 100%">
                <el-option label="INFO (标准运行日志)" value="info" />
                <el-option label="DEBUG (详细调试日志)" value="debug" />
                <el-option label="TRACE (底层追踪日志)" value="trace" />
                <el-option label="WARN (仅警告与错误)" value="warn" />
                <el-option label="ERROR (仅错误信息)" value="error" />
              </el-select>
            </el-form-item>
          </div>

          <el-form-item label="GOST 附加启动参数 (一般无需填写，所有功能均已图形化支持)">
            <el-input v-model="form.gostExtraArgs" class="mono" placeholder="留空即可" />
          </el-form-item>
        </el-form>
      </div>

      <!-- 2. Windows System Proxy & Default Listener -->
      <div class="surface-card">
        <div class="card-section-title">Windows 系统代理与默认端口</div>

        <div class="switch-row" style="margin-bottom: 12px">
          <div>
            <div class="sw-title">停止引擎或退出软件时自动恢复/清理系统代理</div>
            <div class="sw-sub">防止停止代理后浏览器因残留代理配置而无法上网</div>
          </div>
          <el-switch v-model="form.autoClearSysProxy" />
        </div>

        <el-form label-position="top">
          <el-form-item label="Windows 系统代理绕过列表 (分号分隔)">
            <el-input v-model="form.sysProxyBypass" class="mono" />
          </el-form-item>

          <div class="two-col">
            <el-form-item label="默认本地 SOCKS5 地址:端口">
              <div style="display: flex; gap: 6px">
                <el-input v-model="form.socks5Host" class="mono" />
                <el-input-number v-model="form.socks5Port" :min="1" :max="65535" />
              </div>
            </el-form-item>
            <el-form-item label="默认本地 HTTP 地址:端口">
              <div style="display: flex; gap: 6px">
                <el-input v-model="form.httpHost" class="mono" />
                <el-input-number v-model="form.httpPort" :min="1" :max="65535" />
              </div>
            </el-form-item>
          </div>
        </el-form>
      </div>

      <!-- 3. Startup, Tray & Observability Endpoints (API / Metrics / Pprof) -->
      <div class="surface-card">
        <div class="card-section-title">启动行为与 API / Metrics 监控端点</div>

        <div class="switch-list">
          <div class="switch-row">
            <div>
              <div class="sw-title">Windows 开机自动启动</div>
              <div class="sw-sub">登录系统后静默启动至系统托盘</div>
            </div>
            <el-switch v-model="form.autoStart" />
          </div>

          <div class="switch-row">
            <div>
              <div class="sw-title">关闭窗口时最小化到系统托盘</div>
              <div class="sw-sub">支持托盘右键快捷启停引擎与切换系统代理</div>
            </div>
            <el-switch v-model="form.minimizeToTray" />
          </div>

          <div class="switch-row">
            <div>
              <div class="sw-title">软件启动后自动运行服务与默认代理链</div>
              <div class="sw-sub">双击打开软件即自动进入工作状态</div>
            </div>
            <el-switch v-model="form.autoConnectDefault" />
          </div>

          <div class="switch-row">
            <div>
              <div class="sw-title">暴露 Prometheus Metrics 监控端点 (/metrics)</div>
              <div class="sw-sub">固定监听地址供 Grafana / Prometheus 采集</div>
            </div>
            <div style="display: flex; align-items: center; gap: 8px">
              <el-input v-if="form.exposeMetrics" v-model="form.metricsAddr" size="small" class="mono" style="width: 145px" />
              <el-switch v-model="form.exposeMetrics" />
            </div>
          </div>
        </div>
      </div>

      <!-- 4. Network Probe Endpoints & Storage About -->
      <div class="surface-card">
        <div class="card-section-title">网络探测与软件版本信息</div>

        <el-form label-position="top">
          <el-form-item label="连通性探测地址 (HTTP 204 / 200)">
            <el-input v-model="form.testUrl" class="mono" />
          </el-form-item>

          <el-form-item label="默认代理链选择">
            <el-select v-model="form.defaultChainId" style="width: 100%">
              <el-option :value="0" label="不指定默认代理链" />
              <el-option
                v-for="ch in store.chains"
                :key="ch.id"
                :label="`${ch.name} (${ch.hops.length}跳)`"
                :value="ch.id"
              />
            </el-select>
          </el-form-item>

          <el-form-item label="数据与证书存储目录 (%APPDATA%\\GOST-Manager)">
            <div style="display: flex; gap: 8px; width: 100%">
              <el-input :model-value="form.dataDir" readonly class="mono" />
              <el-button @click="BackendAPI.openDataDirectory()">打开目录</el-button>
            </div>
          </el-form-item>
        </el-form>

        <div class="about-box mono">
          <div>软件名称: GOST Studio (GOST v3 Full-Feature Visual Workbench)</div>
          <div>客户端版本: v{{ form.appVersion }} (Wails v2 + Vue 3 + SQLite + DPAPI)</div>
          <div>内置核心版本: {{ form.gostVersion }}</div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'

import { useAppStore } from '../stores/appStore'
import type { AppSettings } from '../types'
import { BackendAPI } from '../utils/api'

const store = useAppStore()
const saving = ref(false)
const form = ref<AppSettings | null>(null)

async function loadForm() {
  const s = await BackendAPI.getSettings()
  form.value = { ...s }
}

onMounted(loadForm)

async function browseGostExe() {
  if (!form.value) return
  const selected = await BackendAPI.selectGostExecutable()
  if (selected) {
    form.value.gostPath = selected
  }
}

async function saveAllSettings() {
  if (!form.value) return
  saving.value = true
  try {
    const updated = await BackendAPI.updateSettings(form.value)
    if (form.value.defaultChainId > 0) {
      await BackendAPI.setDefaultProxyChain(form.value.defaultChainId)
    }
    form.value = { ...updated }
    await Promise.all([store.refreshSettings(), store.refreshChains()])
    ElMessage.success('系统设置已保存生效')
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  } finally {
    saving.value = false
  }
}

async function handleQuitApp() {
  try {
    await ElMessageBox.confirm('退出后将自动停止当前运行的 GOST 引擎并清理临时凭据，确定退出吗？', '退出 GOST Studio', {
      type: 'warning',
    })
    await BackendAPI.quitApp()
  } catch {
    // cancelled
  }
}
</script>

<style scoped>
.header-actions {
  display: flex;
  gap: 10px;
}

.settings-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}

.two-col {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}

.switch-list {
  display: flex;
  flex-direction: column;
  gap: 11px;
}

.switch-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 9px 12px;
  border-radius: 9px;
  background: rgba(15, 23, 42, 0.55);
  border: 1px solid rgba(148, 163, 184, 0.12);
}

.sw-title {
  font-size: 13px;
  font-weight: 600;
  color: #f1f5f9;
}

.sw-sub {
  font-size: 11.5px;
  color: var(--text-secondary);
  margin-top: 2px;
}

.about-box {
  margin-top: 8px;
  padding: 10px 12px;
  border-radius: 8px;
  background: #0b1019;
  border: 1px solid #1f2a3d;
  font-size: 11.5px;
  color: #94a3b8;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
</style>
