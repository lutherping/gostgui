export type ProtocolType =
  | 'socks5'
  | 'socks4'
  | 'http'
  | 'https'
  | 'http2'
  | 'ss'
  | 'ssu'
  | 'relay'
  | 'ssh'
  | 'sni'
  | 'tunnel'
  | 'masque'
  | 'forward'
  | 'direct'
  | 'custom'

export interface ProtocolOptionItem {
  value: string
  label: string
  group: string
  defaultPort?: number
  needsTls?: boolean
  needsTarget?: boolean
  description: string
}

export interface GostCapabilityCatalog {
  handlers: ProtocolOptionItem[]
  listeners: ProtocolOptionItem[]
  connectors: ProtocolOptionItem[]
  dialers: ProtocolOptionItem[]
  ssCiphers: ProtocolOptionItem[]
  utlsFingerprints: ProtocolOptionItem[]
  strategies: ProtocolOptionItem[]
}

export interface NodeDTO {
  id: number
  name: string
  protocol: ProtocolType | string
  connectorType: string
  dialerType: string
  sshMode: 'sshd' | 'gost-ssh' | string
  host: string
  port: number
  network: string
  username: string
  cipher: string
  hasPassword: boolean
  hasPrivateKey: boolean
  hasPassphrase: boolean
  hostKey: string
  tlsServerName: string
  skipVerify: boolean
  tlsAlpn: string
  certId: number
  tlsCertFile: string
  tlsKeyFile: string
  tlsCaFile: string
  utlsFingerprint: string
  transportPath: string
  transportHost: string
  tunnelId: string
  bypass: string
  resolver: string
  hosts: string
  matcherRule: string
  matcherPriority: number
  probeJson: string
  httpRewriteJson: string
  extraMetadataJson: string
  remark: string
  lastTestAt?: string | null
  testStatus: 'untested' | 'success' | 'failed' | string
  testLatency: number
  testError: string
  createdAt: string
  updatedAt: string
}

export interface NodeInput {
  id?: number
  name: string
  protocol: string
  connectorType?: string
  dialerType?: string
  sshMode: string
  host: string
  port: number
  network?: string
  username: string
  cipher?: string
  password: string
  clearPassword?: boolean
  privateKey: string
  clearPrivateKey?: boolean
  passphrase: string
  clearPassphrase?: boolean
  hostKey: string
  tlsServerName: string
  skipVerify: boolean
  tlsAlpn?: string
  certId?: number
  tlsCertFile?: string
  tlsKeyFile?: string
  tlsCaFile?: string
  utlsFingerprint?: string
  transportPath?: string
  transportHost?: string
  tunnelId?: string
  bypass?: string
  resolver?: string
  hosts?: string
  matcherRule?: string
  matcherPriority?: number
  probeJson?: string
  httpRewriteJson?: string
  extraMetadataJson?: string
  remark: string
}

export interface HopGroupDefinition {
  name: string
  nodeIds: number[]
  strategy: string
  maxFails: number
  failTimeoutSec: number
  maxLatencyMs?: number
  maxParallel?: number
  bypass?: string
  resolver?: string
  hosts?: string
  interface?: string
}

export interface ChainHopDTO {
  sortOrder: number
  nodeId: number
  node: NodeDTO
}

export interface ProxyChainDTO {
  id: number
  name: string
  description: string
  localProtocol: 'both' | 'socks5' | 'http' | 'auto' | 'none' | string
  localHost: string
  localPort: number
  httpHost: string
  httpPort: number
  enableSocks5: boolean
  enableHttp: boolean
  selectorStrategy: string
  maxFails: number
  failTimeoutSec: number
  maxLatencyMs: number
  hopGroups?: HopGroupDefinition[]
  bindAuther: string
  bindAdmission: string
  bindBypass: string
  bindResolver: string
  bindHosts: string
  bindLimiter: string
  interface: string
  isDefault: boolean
  enabled: boolean
  lastTestAt?: string | null
  testStatus: 'untested' | 'success' | 'failed' | string
  testLatency: number
  exitIp: string
  exitRegion: string
  nodeIds: number[]
  hops: ChainHopDTO[]
  createdAt: string
  updatedAt: string
}

export interface ProxyChainInput {
  id?: number
  name: string
  description: string
  localProtocol: string
  localHost: string
  localPort: number
  httpHost: string
  httpPort: number
  enableSocks5: boolean
  enableHttp: boolean
  selectorStrategy?: string
  maxFails?: number
  failTimeoutSec?: number
  maxLatencyMs?: number
  hopGroups?: HopGroupDefinition[]
  bindAuther?: string
  bindAdmission?: string
  bindBypass?: string
  bindResolver?: string
  bindHosts?: string
  bindLimiter?: string
  interface?: string
  isDefault: boolean
  nodeIds: number[]
}

export interface URLRewriteItem {
  match: string
  replacement: string
}

export interface BodyRewriteItem {
  type: string
  match: string
  replacement: string
}

export interface ForwardTargetItem {
  name: string
  addr: string
  network: string
  bypass?: string
  matcherRule?: string
  matcherPriority?: number
  httpHost?: string
  requestHeaders?: Record<string, string>
  responseHeaders?: Record<string, string>
  urlRewrites?: URLRewriteItem[]
  bodyRewrites?: BodyRewriteItem[]
  failCodes?: string
  tlsEnabled?: boolean
  tlsServerName?: string
  tlsSecure?: boolean
  probeType?: string
  probeAddr?: string
  probeInterval?: string
  probeTimeout?: string
  probeHttpPath?: string
}

export interface ServiceRuntimeTelemetry {
  state: string
  totalConns: number
  currentConns: number
  totalErrs: number
  inputBytes: number
  outputBytes: number
  uploadSpeed: number
  downloadSpeed: number
  stoppedByLimit: boolean
  lastEvent: string
}

export interface GostServiceDTO {
  id: number
  name: string
  category: string
  description: string
  enabled: boolean
  addr: string
  interface: string
  handlerType: string
  listenerType: string
  chainId: number
  chainName: string
  customChainName: string
  retries: number
  authUsername: string
  hasPassword: boolean
  ssCipher: string
  autherName: string
  tlsMode: string
  certId: number
  tlsCertFile: string
  tlsKeyFile: string
  tlsCaFile: string
  tlsServerName: string
  tlsAlpn: string
  enableStats: boolean
  enableUdp: boolean
  enableBind: boolean
  fileDir: string
  fileEnableUpload: boolean
  dnsUpstreams: string
  dnsTtl: string
  tunName: string
  tunNet: string
  tunMtu: number
  tunGateway: string
  tunRoutes: string
  tunDns: string
  tunnelEntrypoint: string
  tunnelIngress: string
  tunnelDirect: boolean
  transportPath: string
  transportHost: string
  forwardStrategy: string
  forwardMaxFails: number
  forwardFailTimeout: string
  forwardTargets: ForwardTargetItem[]
  admission: string
  bypass: string
  resolver: string
  hosts: string
  limiter: string
  climiter: string
  rlimiter: string
  quotas: string
  recorderName: string
  recorderRecord: string
  cache: string
  observer: string
  handlerMetadataJson: string
  listenerMetadataJson: string
  serviceMetadataJson: string
  runtime?: ServiceRuntimeTelemetry
  createdAt: string
  updatedAt: string
}

export interface GostServiceInput {
  id?: number
  name: string
  category: string
  description: string
  enabled: boolean
  addr: string
  interface?: string
  handlerType: string
  listenerType: string
  chainId: number
  customChainName?: string
  retries?: number
  authUsername?: string
  authPassword?: string
  clearPassword?: boolean
  ssCipher?: string
  autherName?: string
  tlsMode?: string
  certId?: number
  tlsCertFile?: string
  tlsKeyFile?: string
  tlsCaFile?: string
  tlsServerName?: string
  tlsAlpn?: string
  enableStats: boolean
  enableUdp: boolean
  enableBind: boolean
  fileDir?: string
  fileEnableUpload?: boolean
  dnsUpstreams?: string
  dnsTtl?: string
  tunName?: string
  tunNet?: string
  tunMtu?: number
  tunGateway?: string
  tunRoutes?: string
  tunDns?: string
  tunnelEntrypoint?: string
  tunnelIngress?: string
  tunnelDirect?: boolean
  transportPath?: string
  transportHost?: string
  forwardStrategy?: string
  forwardMaxFails?: number
  forwardFailTimeout?: string
  forwardTargets: ForwardTargetItem[]
  admission?: string
  bypass?: string
  resolver?: string
  hosts?: string
  limiter?: string
  climiter?: string
  rlimiter?: string
  quotas?: string
  recorderName?: string
  recorderRecord?: string
  cache?: string
  observer?: string
  handlerMetadataJson?: string
  listenerMetadataJson?: string
  serviceMetadataJson?: string
}

export interface QuotaRuntimeStatus {
  used: number
  limit: number
  active: boolean
  expired: boolean
  blocked: boolean
  direction: string
}

export interface GovernanceDTO {
  id: number
  kind: string
  name: string
  description: string
  enabled: boolean
  configJson: string
  quotaStatus?: QuotaRuntimeStatus
  createdAt: string
  updatedAt: string
}

export interface GovernanceInput {
  id?: number
  kind: string
  name: string
  description: string
  enabled: boolean
  configJson: string
}

export interface TLSCertificate {
  id: number
  name: string
  commonName: string
  sans: string
  isCa: boolean
  certFile: string
  keyFile: string
  fingerprint: string
  notBefore: string
  notAfter: string
  remark: string
  createdAt: string
}

export interface GenerateCertRequest {
  name: string
  commonName: string
  organization: string
  dnsNames: string[]
  ipAddresses: string[]
  validDays: number
  isCa: boolean
  keyType: string
  remark: string
}

export interface ImportCertRequest {
  name: string
  certPem: string
  keyPem: string
  remark: string
}

export interface SystemProxyState {
  enabled: boolean
  proxyServer: string
  bypassList: string
}

export interface WorkspaceImportResult {
  importedNodes: number
  importedChains: number
  importedServices: number
  importedGovernance: number
  primaryChain?: ProxyChainDTO
}

export interface ProxyStatus {
  running: boolean
  runMode?: string
  pid: number
  chainId: number
  chainName: string
  socks5Listen: string
  httpListen: string
  apiListen?: string
  metricsListen?: string
  activeServiceCount?: number
  startedAt: string
  uptimeSeconds: number
  uploadBytes: number
  downloadBytes: number
  uploadSpeed: number
  downloadSpeed: number
  totalConns: number
  currentConns: number
  lastError: string
  exitIp: string
  exitRegion: string
  latencyMs: number
  gostBinaryPath: string
  gostVersion: string
  serviceStats?: Record<string, ServiceRuntimeTelemetry>
  quotaStats?: Record<string, QuotaRuntimeStatus>
}

export interface DetailedTestResult {
  targetType: string
  targetId: number
  targetName: string
  protocol: string
  success: boolean
  tcpOk: boolean
  authOk: boolean
  handshakeOk: boolean
  requestOk: boolean
  latencyMs: number
  statusCode: number
  exitIp: string
  exitRegion: string
  resolvedIps: string
  detail: string
  errorMsg: string
  testedAt: string
}

export interface ExitIPInfo {
  ip: string
  country: string
  region: string
  city: string
  isp: string
  location: string
  sourceUrl: string
  latencyMs: number
}

export interface TestHistoryRecord {
  id: number
  targetType: string
  targetId: number
  targetName: string
  protocol: string
  status: string
  latencyMs: number
  tcpOk: boolean
  handshakeOk: boolean
  requestOk: boolean
  exitIp: string
  exitRegion: string
  detail: string
  errorMsg: string
  testedAt: string
}

export interface LogEntry {
  id: number
  timestamp: string
  level: 'INFO' | 'WARN' | 'ERROR' | 'DEBUG' | string
  source: 'manager' | 'gost' | string
  message: string
}

export interface ConfigValidationResult {
  valid: boolean
  serviceCount: number
  chainCount: number
  hopCount: number
  warnings: string[]
  errors: string[]
}

export interface ConfigBackupInfo {
  fileName: string
  filePath: string
  size: number
  createdAt: string
}

export interface AppSettings {
  gostPath: string
  gostExtraArgs: string
  socks5Host: string
  socks5Port: number
  enableSocks5: boolean
  httpHost: string
  httpPort: number
  enableHttp: boolean
  logLevel: string
  runMode: string
  autoClearSysProxy: boolean
  sysProxyBypass: string
  exposeApi: boolean
  customApiAddr: string
  exposeMetrics: boolean
  metricsAddr: string
  exposePprof: boolean
  pprofAddr: string
  autoStart: boolean
  minimizeToTray: boolean
  autoConnectDefault: boolean
  defaultChainId: number
  testUrl: string
  ipLookupUrl: string
  dnsServer: string
  dataDir: string
  appVersion: string
  gostVersion: string
}
