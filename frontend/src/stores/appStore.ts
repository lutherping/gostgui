import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { ElNotification } from 'element-plus'
import type {
  AppSettings,
  DetailedTestResult,
  GostCapabilityCatalog,
  GostServiceDTO,
  GovernanceDTO,
  LogEntry,
  NodeDTO,
  ProxyChainDTO,
  ProxyStatus,
  SystemProxyState,
  TLSCertificate,
} from '../types'
import { BackendAPI, onWailsEvent } from '../utils/api'

export interface TrafficPoint {
  time: string
  uploadSpeed: number
  downloadSpeed: number
}

const MAX_TRAFFIC_POINTS = 50
const MAX_LOGS_BUFFER = 1500

export const useAppStore = defineStore('app', () => {
  const catalog = ref<GostCapabilityCatalog>({
    handlers: [],
    listeners: [],
    connectors: [],
    dialers: [],
    ssCiphers: [],
    utlsFingerprints: [],
    strategies: [],
  })

  const nodes = ref<NodeDTO[]>([])
  const chains = ref<ProxyChainDTO[]>([])
  const services = ref<GostServiceDTO[]>([])
  const governance = ref<GovernanceDTO[]>([])
  const certificates = ref<TLSCertificate[]>([])
  const sysProxy = ref<SystemProxyState>({
    enabled: false,
    proxyServer: '',
    bypassList: '',
  })
  const settings = ref<AppSettings | null>(null)
  const logs = ref<LogEntry[]>([])
  const initialized = ref(false)
  const proxyBusy = ref(false)
  const sysProxyBusy = ref(false)
  const testingNodeIds = ref<Record<number, boolean>>({})
  const testingChainIds = ref<Record<number, boolean>>({})

  const proxyStatus = ref<ProxyStatus>({
    running: false,
    runMode: 'unified',
    pid: 0,
    chainId: 0,
    chainName: '',
    socks5Listen: '127.0.0.1:1080',
    httpListen: '127.0.0.1:8080',
    activeServiceCount: 0,
    startedAt: '',
    uptimeSeconds: 0,
    uploadBytes: 0,
    downloadBytes: 0,
    uploadSpeed: 0,
    downloadSpeed: 0,
    totalConns: 0,
    currentConns: 0,
    lastError: '',
    exitIp: '',
    exitRegion: '',
    latencyMs: 0,
    gostBinaryPath: '',
    gostVersion: '',
    serviceStats: {},
    quotaStats: {},
  })

  const trafficSeries = ref<TrafficPoint[]>([])

  const activeChain = computed(() => {
    if (proxyStatus.value.chainId) {
      const found = chains.value.find((c) => c.id === proxyStatus.value.chainId)
      if (found) return found
    }
    return chains.value.find((c) => c.isDefault) || chains.value[0] || null
  })

  function pushTrafficPoint(up: number, down: number) {
    const now = new Date()
    const pad = (n: number) => String(n).padStart(2, '0')
    const label = `${pad(now.getHours())}:${pad(now.getMinutes())}:${pad(now.getSeconds())}`
    trafficSeries.value.push({
      time: label,
      uploadSpeed: up,
      downloadSpeed: down,
    })
    if (trafficSeries.value.length > MAX_TRAFFIC_POINTS) {
      trafficSeries.value.shift()
    }
  }

  async function refreshCatalog() {
    const c = await BackendAPI.getGostCatalog()
    if (c) catalog.value = c
  }

  async function refreshNodes() {
    nodes.value = (await BackendAPI.getNodes()) || []
  }

  async function refreshChains() {
    chains.value = (await BackendAPI.getProxyChains()) || []
  }

  async function refreshServices() {
    services.value = (await BackendAPI.getGostServices()) || []
  }

  async function refreshGovernance() {
    governance.value = (await BackendAPI.getGovernanceList('')) || []
  }

  async function refreshCertificates() {
    certificates.value = (await BackendAPI.getCertificates()) || []
  }

  async function refreshSysProxy() {
    const sp = await BackendAPI.getSystemProxy()
    if (sp) sysProxy.value = sp
  }

  async function refreshStatus() {
    const st = await BackendAPI.getProxyStatus()
    if (st) {
      proxyStatus.value = st
    }
  }

  async function refreshSettings() {
    settings.value = await BackendAPI.getSettings()
  }

  async function refreshLogs() {
    logs.value = (await BackendAPI.getLogs('ALL', '', 600)) || []
  }

  async function refreshWorkspaceAll() {
    await Promise.allSettled([
      refreshNodes(),
      refreshChains(),
      refreshServices(),
      refreshGovernance(),
      refreshCertificates(),
      refreshStatus(),
      refreshSysProxy(),
    ])
  }

  async function initApp() {
    if (initialized.value) return
    initialized.value = true

    for (let i = 0; i < 20; i++) {
      pushTrafficPoint(0, 0)
    }

    onWailsEvent('gost:status', (st: ProxyStatus) => {
      if (!st) return
      proxyStatus.value = st
      pushTrafficPoint(st.uploadSpeed || 0, st.downloadSpeed || 0)
      // Sync live per-service telemetry onto services list without extra RPC
      if (st.serviceStats && services.value.length > 0) {
        for (const svc of services.value) {
          svc.runtime = st.serviceStats[svc.name] || undefined
        }
      }
      if (st.quotaStats && governance.value.length > 0) {
        for (const g of governance.value) {
          if (g.kind === 'quota') {
            g.quotaStatus = st.quotaStats[g.name] || undefined
          }
        }
      }
    })

    onWailsEvent('gost:started', (st: ProxyStatus) => {
      if (st) proxyStatus.value = st
      refreshChains()
      refreshServices()
    })

    onWailsEvent('gost:stopped', (st: ProxyStatus) => {
      if (st) proxyStatus.value = st
      pushTrafficPoint(0, 0)
      for (const svc of services.value) {
        svc.runtime = undefined
      }
      refreshChains()
      refreshSysProxy()
    })

    onWailsEvent('sysproxy:changed', (sp: SystemProxyState) => {
      if (sp) sysProxy.value = sp
    })

    onWailsEvent('gost:error', (payload: { message?: string }) => {
      if (payload?.message) {
        ElNotification({
          title: 'GOST 引擎异常',
          message: payload.message,
          type: 'error',
          duration: 5000,
        })
      }
    })

    onWailsEvent('gost:log', (entry: LogEntry) => {
      if (!entry) return
      logs.value.push(entry)
      if (logs.value.length > MAX_LOGS_BUFFER) {
        logs.value.splice(0, logs.value.length - MAX_LOGS_BUFFER)
      }
    })

    onWailsEvent('node:test', (_res: DetailedTestResult) => {
      refreshNodes()
    })

    onWailsEvent('chain:test', (_res: DetailedTestResult) => {
      refreshChains()
    })

    await Promise.allSettled([
      refreshCatalog(),
      refreshNodes(),
      refreshChains(),
      refreshServices(),
      refreshGovernance(),
      refreshCertificates(),
      refreshStatus(),
      refreshSysProxy(),
      refreshSettings(),
      refreshLogs(),
    ])
  }

  async function startProxy(chainId = 0) {
    proxyBusy.value = true
    try {
      const targetId = chainId || activeChain.value?.id || 0
      const st = await BackendAPI.startProxy(targetId)
      if (st) proxyStatus.value = st
      await Promise.all([refreshChains(), refreshServices()])
      return st
    } finally {
      proxyBusy.value = false
    }
  }

  async function startServicesOnly() {
    proxyBusy.value = true
    try {
      const st = await BackendAPI.startUnifiedServicesOnly()
      if (st) proxyStatus.value = st
      await Promise.all([refreshChains(), refreshServices()])
      return st
    } finally {
      proxyBusy.value = false
    }
  }

  async function hotReload() {
    proxyBusy.value = true
    try {
      const st = await BackendAPI.hotReloadWorkspace()
      if (st) proxyStatus.value = st
      await Promise.all([refreshChains(), refreshServices()])
      return st
    } finally {
      proxyBusy.value = false
    }
  }

  async function stopProxy() {
    proxyBusy.value = true
    try {
      await BackendAPI.stopProxy()
      await Promise.all([refreshStatus(), refreshChains(), refreshServices(), refreshSysProxy()])
    } finally {
      proxyBusy.value = false
    }
  }

  async function restartProxy(chainId = 0) {
    proxyBusy.value = true
    try {
      const st = await BackendAPI.restartProxy(chainId)
      if (st) proxyStatus.value = st
      await Promise.all([refreshChains(), refreshServices()])
      return st
    } finally {
      proxyBusy.value = false
    }
  }

  async function toggleSystemProxy(enable: boolean, customAddr = '') {
    sysProxyBusy.value = true
    try {
      const sp = await BackendAPI.setSystemProxy(enable, customAddr)
      if (sp) sysProxy.value = sp
      return sp
    } finally {
      sysProxyBusy.value = false
    }
  }

  async function runNodeTest(nodeId: number): Promise<DetailedTestResult> {
    testingNodeIds.value[nodeId] = true
    try {
      const res = await BackendAPI.testNode(nodeId)
      await refreshNodes()
      return res
    } finally {
      testingNodeIds.value[nodeId] = false
    }
  }

  async function runChainTest(chainId: number): Promise<DetailedTestResult> {
    testingChainIds.value[chainId] = true
    try {
      const res = await BackendAPI.testProxyChain(chainId)
      await refreshChains()
      return res
    } finally {
      testingChainIds.value[chainId] = false
    }
  }

  return {
    catalog,
    nodes,
    chains,
    services,
    governance,
    certificates,
    sysProxy,
    settings,
    logs,
    proxyStatus,
    proxyBusy,
    sysProxyBusy,
    trafficSeries,
    activeChain,
    testingNodeIds,
    testingChainIds,
    initApp,
    refreshCatalog,
    refreshNodes,
    refreshChains,
    refreshServices,
    refreshGovernance,
    refreshCertificates,
    refreshSysProxy,
    refreshStatus,
    refreshSettings,
    refreshLogs,
    refreshWorkspaceAll,
    startProxy,
    startServicesOnly,
    hotReload,
    stopProxy,
    restartProxy,
    toggleSystemProxy,
    runNodeTest,
    runChainTest,
  }
})
