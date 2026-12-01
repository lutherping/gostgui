import type {
  AppSettings,
  ConfigBackupInfo,
  ConfigValidationResult,
  DetailedTestResult,
  ExitIPInfo,
  GenerateCertRequest,
  GostCapabilityCatalog,
  GostServiceDTO,
  GostServiceInput,
  GovernanceDTO,
  GovernanceInput,
  ImportCertRequest,
  LogEntry,
  NodeDTO,
  NodeInput,
  ProxyChainDTO,
  ProxyChainInput,
  ProxyStatus,
  SystemProxyState,
  TLSCertificate,
  TestHistoryRecord,
  WorkspaceImportResult,
} from '../types'

type WailsAppBackend = Record<string, (...args: any[]) => Promise<any>>

function getBackend(): WailsAppBackend {
  const w = window as any
  if (w?.go?.main?.App) {
    return w.go.main.App as WailsAppBackend
  }
  throw new Error('Wails 后端绑定尚未加载，请在桌面客户端环境中运行')
}

async function call<T>(method: string, ...args: any[]): Promise<T> {
  const app = getBackend()
  if (typeof app[method] !== 'function') {
    throw new Error(`后端接口 ${method} 未定义`)
  }
  return (await app[method](...args)) as T
}

export const BackendAPI = {
  // Catalog & OS Helpers
  getGostCatalog: () => call<GostCapabilityCatalog>('GetGostCatalog'),
  generateUUID: () => call<string>('GenerateUUID'),
  selectDirectory: (title = '选择文件夹') => call<string>('SelectDirectory', title),
  getSystemProxy: () => call<SystemProxyState>('GetSystemProxy'),
  setSystemProxy: (enable: boolean, customAddr = '') =>
    call<SystemProxyState>('SetSystemProxy', enable, customAddr),

  // Nodes
  getNodes: () => call<NodeDTO[]>('GetNodes'),
  addNode: (input: NodeInput) => call<NodeDTO>('AddNode', input),
  updateNode: (input: NodeInput) => call<NodeDTO>('UpdateNode', input),
  importNodesFromLinks: (rawLinks: string) => call<NodeDTO[]>('ImportNodesFromLinks', rawLinks),
  duplicateNode: (id: number) => call<NodeDTO>('DuplicateNode', id),
  deleteNode: (id: number) => call<void>('DeleteNode', id),
  testNode: (id: number) => call<DetailedTestResult>('TestNode', id),
  testAllNodes: () => call<DetailedTestResult[]>('TestAllNodes'),

  // Proxy Chains
  getProxyChains: () => call<ProxyChainDTO[]>('GetProxyChains'),
  createProxyChain: (input: ProxyChainInput) => call<ProxyChainDTO>('CreateProxyChain', input),
  updateProxyChain: (input: ProxyChainInput) => call<ProxyChainDTO>('UpdateProxyChain', input),
  duplicateProxyChain: (id: number) => call<ProxyChainDTO>('DuplicateProxyChain', id),
  deleteProxyChain: (id: number) => call<void>('DeleteProxyChain', id),
  setDefaultProxyChain: (id: number) => call<void>('SetDefaultProxyChain', id),

  // GOST Services (-L Matrix)
  getGostServices: () => call<GostServiceDTO[]>('GetGostServices'),
  createGostService: (input: GostServiceInput) =>
    call<GostServiceDTO>('CreateGostService', input),
  updateGostService: (input: GostServiceInput) =>
    call<GostServiceDTO>('UpdateGostService', input),
  toggleGostService: (id: number, enabled: boolean) =>
    call<GostServiceDTO>('ToggleGostService', id, enabled),
  duplicateGostService: (id: number) => call<GostServiceDTO>('DuplicateGostService', id),
  deleteGostService: (id: number) => call<void>('DeleteGostService', id),

  // Governance & TLS Certificates
  getGovernanceList: (kind = '') => call<GovernanceDTO[]>('GetGovernanceList', kind),
  saveGovernance: (input: GovernanceInput) => call<GovernanceDTO>('SaveGovernance', input),
  toggleGovernance: (id: number, enabled: boolean) =>
    call<GovernanceDTO>('ToggleGovernance', id, enabled),
  deleteGovernance: (id: number) => call<void>('DeleteGovernance', id),
  resetQuotaCounter: (quotaName: string) => call<void>('ResetQuotaCounter', quotaName),
  getCertificates: () => call<TLSCertificate[]>('GetCertificates'),
  generateCertificate: (req: GenerateCertRequest) =>
    call<TLSCertificate>('GenerateCertificate', req),
  importCertificate: (req: ImportCertRequest) => call<TLSCertificate>('ImportCertificate', req),
  deleteCertificate: (id: number) => call<void>('DeleteCertificate', id),

  // Proxy Engine & Hot Reload
  startProxy: (chainId: number) => call<ProxyStatus>('StartProxy', chainId),
  startUnifiedServicesOnly: () => call<ProxyStatus>('StartUnifiedServicesOnly'),
  hotReloadWorkspace: () => call<ProxyStatus>('HotReloadWorkspace'),
  stopProxy: () => call<void>('StopProxy'),
  restartProxy: (chainId: number) => call<ProxyStatus>('RestartProxy', chainId),
  getProxyStatus: () => call<ProxyStatus>('GetProxyStatus'),
  checkLocalPort: (host: string, port: number) => call<void>('CheckLocalPort', host, port),

  // Configurations & CLI Converter
  generateConfig: (chainId: number, maskSensitive: boolean) =>
    call<string>('GenerateConfig', chainId, maskSensitive),
  generateFullWorkspaceYAML: (chainId: number, maskSensitive: boolean) =>
    call<string>('GenerateFullWorkspaceYAML', chainId, maskSensitive),
  generateEquivalentCLI: (chainId: number, includeServices: boolean, maskSensitive: boolean) =>
    call<string>('GenerateEquivalentCLI', chainId, includeServices, maskSensitive),
  convertCLIToYAML: (cliText: string) => call<string>('ConvertCLIToYAML', cliText),
  importCLICommand: (cliText: string, customLabel = '') =>
    call<WorkspaceImportResult>('ImportCLICommand', cliText, customLabel),
  importWorkspaceYAML: (yamlContent: string, customLabel = '') =>
    call<WorkspaceImportResult>('ImportWorkspaceYAML', yamlContent, customLabel),
  validateConfig: (yamlContent: string) =>
    call<ConfigValidationResult>('ValidateConfig', yamlContent),
  importConfig: (yamlContent: string, chainName: string) =>
    call<ProxyChainDTO>('ImportConfig', yamlContent, chainName),
  importConfigFromFile: () => call<ProxyChainDTO | null>('ImportConfigFromFile'),
  exportConfig: (chainId: number, maskSensitive: boolean) =>
    call<string>('ExportConfig', chainId, maskSensitive),
  createConfigBackup: () => call<ConfigBackupInfo>('CreateConfigBackup'),
  getConfigBackups: () => call<ConfigBackupInfo[]>('GetConfigBackups'),
  restoreConfigBackup: (fileName: string) => call<void>('RestoreConfigBackup', fileName),
  deleteConfigBackup: (fileName: string) => call<void>('DeleteConfigBackup', fileName),

  // Network Diagnostics
  testProxyChain: (chainId: number) => call<DetailedTestResult>('TestProxyChain', chainId),
  testLatency: (chainId: number, targetUrl: string) =>
    call<DetailedTestResult>('TestLatency', chainId, targetUrl),
  testDNS: (chainId: number, domain: string) =>
    call<DetailedTestResult>('TestDNS', chainId, domain),
  testHTTP: (chainId: number, targetUrl: string) =>
    call<DetailedTestResult>('TestHTTP', chainId, targetUrl),
  getCurrentExitIP: (chainId: number) => call<ExitIPInfo>('GetCurrentExitIP', chainId),
  getTestHistory: (limit = 100) => call<TestHistoryRecord[]>('GetTestHistory', limit),
  clearTestHistory: () => call<void>('ClearTestHistory'),

  // Logs
  getLogs: (level = 'ALL', keyword = '', limit = 500) =>
    call<LogEntry[]>('GetLogs', level, keyword, limit),
  clearLogs: () => call<void>('ClearLogs'),
  exportLogs: (level = 'ALL', keyword = '') => call<string>('ExportLogs', level, keyword),

  // Settings & System
  getSettings: () => call<AppSettings>('GetSettings'),
  updateSettings: (input: AppSettings) => call<AppSettings>('UpdateSettings', input),
  selectGostExecutable: () => call<string>('SelectGostExecutable'),
  openDataDirectory: () => call<void>('OpenDataDirectory'),
  quitApp: () => call<void>('QuitApp'),
}

export function onWailsEvent(eventName: string, callback: (data: any) => void): () => void {
  const w = window as any
  if (w?.runtime?.EventsOn) {
    return w.runtime.EventsOn(eventName, callback)
  }
  return () => {}
}
