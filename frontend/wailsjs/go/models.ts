export namespace engine {
	
	export class ConfigValidationResult {
	    valid: boolean;
	    serviceCount: number;
	    chainCount: number;
	    hopCount: number;
	    warnings: string[];
	    errors: string[];
	
	    static createFrom(source: any = {}) {
	        return new ConfigValidationResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.valid = source["valid"];
	        this.serviceCount = source["serviceCount"];
	        this.chainCount = source["chainCount"];
	        this.hopCount = source["hopCount"];
	        this.warnings = source["warnings"];
	        this.errors = source["errors"];
	    }
	}
	export class ProtocolOptionItem {
	    value: string;
	    label: string;
	    group: string;
	    defaultPort?: number;
	    needsTls?: boolean;
	    needsTarget?: boolean;
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new ProtocolOptionItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.value = source["value"];
	        this.label = source["label"];
	        this.group = source["group"];
	        this.defaultPort = source["defaultPort"];
	        this.needsTls = source["needsTls"];
	        this.needsTarget = source["needsTarget"];
	        this.description = source["description"];
	    }
	}
	export class GostCapabilityCatalog {
	    handlers: ProtocolOptionItem[];
	    listeners: ProtocolOptionItem[];
	    connectors: ProtocolOptionItem[];
	    dialers: ProtocolOptionItem[];
	    ssCiphers: ProtocolOptionItem[];
	    utlsFingerprints: ProtocolOptionItem[];
	    strategies: ProtocolOptionItem[];
	
	    static createFrom(source: any = {}) {
	        return new GostCapabilityCatalog(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.handlers = this.convertValues(source["handlers"], ProtocolOptionItem);
	        this.listeners = this.convertValues(source["listeners"], ProtocolOptionItem);
	        this.connectors = this.convertValues(source["connectors"], ProtocolOptionItem);
	        this.dialers = this.convertValues(source["dialers"], ProtocolOptionItem);
	        this.ssCiphers = this.convertValues(source["ssCiphers"], ProtocolOptionItem);
	        this.utlsFingerprints = this.convertValues(source["utlsFingerprints"], ProtocolOptionItem);
	        this.strategies = this.convertValues(source["strategies"], ProtocolOptionItem);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class ProxyStatus {
	    running: boolean;
	    runMode: string;
	    pid: number;
	    chainId: number;
	    chainName: string;
	    socks5Listen: string;
	    httpListen: string;
	    apiListen: string;
	    metricsListen: string;
	    activeServiceCount: number;
	    startedAt: string;
	    uptimeSeconds: number;
	    uploadBytes: number;
	    downloadBytes: number;
	    uploadSpeed: number;
	    downloadSpeed: number;
	    totalConns: number;
	    currentConns: number;
	    lastError: string;
	    exitIp: string;
	    exitRegion: string;
	    latencyMs: number;
	    gostBinaryPath: string;
	    gostVersion: string;
	    serviceStats?: Record<string, models.ServiceRuntimeTelemetry>;
	    quotaStats?: Record<string, models.QuotaRuntimeStatus>;
	
	    static createFrom(source: any = {}) {
	        return new ProxyStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.running = source["running"];
	        this.runMode = source["runMode"];
	        this.pid = source["pid"];
	        this.chainId = source["chainId"];
	        this.chainName = source["chainName"];
	        this.socks5Listen = source["socks5Listen"];
	        this.httpListen = source["httpListen"];
	        this.apiListen = source["apiListen"];
	        this.metricsListen = source["metricsListen"];
	        this.activeServiceCount = source["activeServiceCount"];
	        this.startedAt = source["startedAt"];
	        this.uptimeSeconds = source["uptimeSeconds"];
	        this.uploadBytes = source["uploadBytes"];
	        this.downloadBytes = source["downloadBytes"];
	        this.uploadSpeed = source["uploadSpeed"];
	        this.downloadSpeed = source["downloadSpeed"];
	        this.totalConns = source["totalConns"];
	        this.currentConns = source["currentConns"];
	        this.lastError = source["lastError"];
	        this.exitIp = source["exitIp"];
	        this.exitRegion = source["exitRegion"];
	        this.latencyMs = source["latencyMs"];
	        this.gostBinaryPath = source["gostBinaryPath"];
	        this.gostVersion = source["gostVersion"];
	        this.serviceStats = this.convertValues(source["serviceStats"], models.ServiceRuntimeTelemetry, true);
	        this.quotaStats = this.convertValues(source["quotaStats"], models.QuotaRuntimeStatus, true);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace models {
	
	export class AppSettings {
	    gostPath: string;
	    gostExtraArgs: string;
	    socks5Host: string;
	    socks5Port: number;
	    enableSocks5: boolean;
	    httpHost: string;
	    httpPort: number;
	    enableHttp: boolean;
	    logLevel: string;
	    runMode: string;
	    autoClearSysProxy: boolean;
	    sysProxyBypass: string;
	    exposeApi: boolean;
	    customApiAddr: string;
	    exposeMetrics: boolean;
	    metricsAddr: string;
	    exposePprof: boolean;
	    pprofAddr: string;
	    autoStart: boolean;
	    minimizeToTray: boolean;
	    autoConnectDefault: boolean;
	    defaultChainId: number;
	    testUrl: string;
	    ipLookupUrl: string;
	    dnsServer: string;
	    dataDir: string;
	    appVersion: string;
	    gostVersion: string;
	
	    static createFrom(source: any = {}) {
	        return new AppSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.gostPath = source["gostPath"];
	        this.gostExtraArgs = source["gostExtraArgs"];
	        this.socks5Host = source["socks5Host"];
	        this.socks5Port = source["socks5Port"];
	        this.enableSocks5 = source["enableSocks5"];
	        this.httpHost = source["httpHost"];
	        this.httpPort = source["httpPort"];
	        this.enableHttp = source["enableHttp"];
	        this.logLevel = source["logLevel"];
	        this.runMode = source["runMode"];
	        this.autoClearSysProxy = source["autoClearSysProxy"];
	        this.sysProxyBypass = source["sysProxyBypass"];
	        this.exposeApi = source["exposeApi"];
	        this.customApiAddr = source["customApiAddr"];
	        this.exposeMetrics = source["exposeMetrics"];
	        this.metricsAddr = source["metricsAddr"];
	        this.exposePprof = source["exposePprof"];
	        this.pprofAddr = source["pprofAddr"];
	        this.autoStart = source["autoStart"];
	        this.minimizeToTray = source["minimizeToTray"];
	        this.autoConnectDefault = source["autoConnectDefault"];
	        this.defaultChainId = source["defaultChainId"];
	        this.testUrl = source["testUrl"];
	        this.ipLookupUrl = source["ipLookupUrl"];
	        this.dnsServer = source["dnsServer"];
	        this.dataDir = source["dataDir"];
	        this.appVersion = source["appVersion"];
	        this.gostVersion = source["gostVersion"];
	    }
	}
	export class BodyRewriteItem {
	    type: string;
	    match: string;
	    replacement: string;
	
	    static createFrom(source: any = {}) {
	        return new BodyRewriteItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.match = source["match"];
	        this.replacement = source["replacement"];
	    }
	}
	export class NodeDTO {
	    id: number;
	    name: string;
	    protocol: string;
	    connectorType: string;
	    dialerType: string;
	    sshMode: string;
	    host: string;
	    port: number;
	    network: string;
	    username: string;
	    cipher: string;
	    hasPassword: boolean;
	    hasPrivateKey: boolean;
	    hasPassphrase: boolean;
	    hostKey: string;
	    tlsServerName: string;
	    skipVerify: boolean;
	    tlsAlpn: string;
	    certId: number;
	    tlsCertFile: string;
	    tlsKeyFile: string;
	    tlsCaFile: string;
	    utlsFingerprint: string;
	    transportPath: string;
	    transportHost: string;
	    tunnelId: string;
	    bypass: string;
	    resolver: string;
	    hosts: string;
	    matcherRule: string;
	    matcherPriority: number;
	    probeJson: string;
	    httpRewriteJson: string;
	    extraMetadataJson: string;
	    remark: string;
	    // Go type: time
	    lastTestAt?: any;
	    testStatus: string;
	    testLatency: number;
	    testError: string;
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    updatedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new NodeDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.protocol = source["protocol"];
	        this.connectorType = source["connectorType"];
	        this.dialerType = source["dialerType"];
	        this.sshMode = source["sshMode"];
	        this.host = source["host"];
	        this.port = source["port"];
	        this.network = source["network"];
	        this.username = source["username"];
	        this.cipher = source["cipher"];
	        this.hasPassword = source["hasPassword"];
	        this.hasPrivateKey = source["hasPrivateKey"];
	        this.hasPassphrase = source["hasPassphrase"];
	        this.hostKey = source["hostKey"];
	        this.tlsServerName = source["tlsServerName"];
	        this.skipVerify = source["skipVerify"];
	        this.tlsAlpn = source["tlsAlpn"];
	        this.certId = source["certId"];
	        this.tlsCertFile = source["tlsCertFile"];
	        this.tlsKeyFile = source["tlsKeyFile"];
	        this.tlsCaFile = source["tlsCaFile"];
	        this.utlsFingerprint = source["utlsFingerprint"];
	        this.transportPath = source["transportPath"];
	        this.transportHost = source["transportHost"];
	        this.tunnelId = source["tunnelId"];
	        this.bypass = source["bypass"];
	        this.resolver = source["resolver"];
	        this.hosts = source["hosts"];
	        this.matcherRule = source["matcherRule"];
	        this.matcherPriority = source["matcherPriority"];
	        this.probeJson = source["probeJson"];
	        this.httpRewriteJson = source["httpRewriteJson"];
	        this.extraMetadataJson = source["extraMetadataJson"];
	        this.remark = source["remark"];
	        this.lastTestAt = this.convertValues(source["lastTestAt"], null);
	        this.testStatus = source["testStatus"];
	        this.testLatency = source["testLatency"];
	        this.testError = source["testError"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ChainHopDTO {
	    sortOrder: number;
	    nodeId: number;
	    node: NodeDTO;
	
	    static createFrom(source: any = {}) {
	        return new ChainHopDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sortOrder = source["sortOrder"];
	        this.nodeId = source["nodeId"];
	        this.node = this.convertValues(source["node"], NodeDTO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ConfigBackupInfo {
	    fileName: string;
	    filePath: string;
	    size: number;
	    // Go type: time
	    createdAt: any;
	
	    static createFrom(source: any = {}) {
	        return new ConfigBackupInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fileName = source["fileName"];
	        this.filePath = source["filePath"];
	        this.size = source["size"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class URLRewriteItem {
	    match: string;
	    replacement: string;
	
	    static createFrom(source: any = {}) {
	        return new URLRewriteItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.match = source["match"];
	        this.replacement = source["replacement"];
	    }
	}
	export class ForwardTargetItem {
	    name: string;
	    addr: string;
	    network: string;
	    bypass: string;
	    matcherRule: string;
	    matcherPriority: number;
	    httpHost: string;
	    requestHeaders?: Record<string, string>;
	    responseHeaders?: Record<string, string>;
	    urlRewrites?: URLRewriteItem[];
	    bodyRewrites?: BodyRewriteItem[];
	    failCodes: string;
	    tlsEnabled: boolean;
	    tlsServerName: string;
	    tlsSecure: boolean;
	    probeType: string;
	    probeAddr: string;
	    probeInterval: string;
	    probeTimeout: string;
	    probeHttpPath: string;
	
	    static createFrom(source: any = {}) {
	        return new ForwardTargetItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.addr = source["addr"];
	        this.network = source["network"];
	        this.bypass = source["bypass"];
	        this.matcherRule = source["matcherRule"];
	        this.matcherPriority = source["matcherPriority"];
	        this.httpHost = source["httpHost"];
	        this.requestHeaders = source["requestHeaders"];
	        this.responseHeaders = source["responseHeaders"];
	        this.urlRewrites = this.convertValues(source["urlRewrites"], URLRewriteItem);
	        this.bodyRewrites = this.convertValues(source["bodyRewrites"], BodyRewriteItem);
	        this.failCodes = source["failCodes"];
	        this.tlsEnabled = source["tlsEnabled"];
	        this.tlsServerName = source["tlsServerName"];
	        this.tlsSecure = source["tlsSecure"];
	        this.probeType = source["probeType"];
	        this.probeAddr = source["probeAddr"];
	        this.probeInterval = source["probeInterval"];
	        this.probeTimeout = source["probeTimeout"];
	        this.probeHttpPath = source["probeHttpPath"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class GenerateCertRequest {
	    name: string;
	    commonName: string;
	    organization: string;
	    dnsNames: string[];
	    ipAddresses: string[];
	    validDays: number;
	    isCa: boolean;
	    keyType: string;
	    remark: string;
	
	    static createFrom(source: any = {}) {
	        return new GenerateCertRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.commonName = source["commonName"];
	        this.organization = source["organization"];
	        this.dnsNames = source["dnsNames"];
	        this.ipAddresses = source["ipAddresses"];
	        this.validDays = source["validDays"];
	        this.isCa = source["isCa"];
	        this.keyType = source["keyType"];
	        this.remark = source["remark"];
	    }
	}
	export class ServiceRuntimeTelemetry {
	    state: string;
	    totalConns: number;
	    currentConns: number;
	    totalErrs: number;
	    inputBytes: number;
	    outputBytes: number;
	    uploadSpeed: number;
	    downloadSpeed: number;
	    stoppedByLimit: boolean;
	    lastEvent: string;
	
	    static createFrom(source: any = {}) {
	        return new ServiceRuntimeTelemetry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.state = source["state"];
	        this.totalConns = source["totalConns"];
	        this.currentConns = source["currentConns"];
	        this.totalErrs = source["totalErrs"];
	        this.inputBytes = source["inputBytes"];
	        this.outputBytes = source["outputBytes"];
	        this.uploadSpeed = source["uploadSpeed"];
	        this.downloadSpeed = source["downloadSpeed"];
	        this.stoppedByLimit = source["stoppedByLimit"];
	        this.lastEvent = source["lastEvent"];
	    }
	}
	export class GostServiceDTO {
	    id: number;
	    name: string;
	    category: string;
	    description: string;
	    enabled: boolean;
	    addr: string;
	    interface: string;
	    handlerType: string;
	    listenerType: string;
	    chainId: number;
	    chainName: string;
	    customChainName: string;
	    retries: number;
	    authUsername: string;
	    hasPassword: boolean;
	    ssCipher: string;
	    autherName: string;
	    tlsMode: string;
	    certId: number;
	    tlsCertFile: string;
	    tlsKeyFile: string;
	    tlsCaFile: string;
	    tlsServerName: string;
	    tlsAlpn: string;
	    enableStats: boolean;
	    enableUdp: boolean;
	    enableBind: boolean;
	    fileDir: string;
	    fileEnableUpload: boolean;
	    dnsUpstreams: string;
	    dnsTtl: string;
	    tunName: string;
	    tunNet: string;
	    tunMtu: number;
	    tunGateway: string;
	    tunRoutes: string;
	    tunDns: string;
	    tunnelEntrypoint: string;
	    tunnelIngress: string;
	    tunnelDirect: boolean;
	    transportPath: string;
	    transportHost: string;
	    forwardStrategy: string;
	    forwardMaxFails: number;
	    forwardFailTimeout: string;
	    forwardTargets: ForwardTargetItem[];
	    admission: string;
	    bypass: string;
	    resolver: string;
	    hosts: string;
	    limiter: string;
	    climiter: string;
	    rlimiter: string;
	    quotas: string;
	    recorderName: string;
	    recorderRecord: string;
	    cache: string;
	    observer: string;
	    handlerMetadataJson: string;
	    listenerMetadataJson: string;
	    serviceMetadataJson: string;
	    runtime?: ServiceRuntimeTelemetry;
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    updatedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new GostServiceDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.category = source["category"];
	        this.description = source["description"];
	        this.enabled = source["enabled"];
	        this.addr = source["addr"];
	        this.interface = source["interface"];
	        this.handlerType = source["handlerType"];
	        this.listenerType = source["listenerType"];
	        this.chainId = source["chainId"];
	        this.chainName = source["chainName"];
	        this.customChainName = source["customChainName"];
	        this.retries = source["retries"];
	        this.authUsername = source["authUsername"];
	        this.hasPassword = source["hasPassword"];
	        this.ssCipher = source["ssCipher"];
	        this.autherName = source["autherName"];
	        this.tlsMode = source["tlsMode"];
	        this.certId = source["certId"];
	        this.tlsCertFile = source["tlsCertFile"];
	        this.tlsKeyFile = source["tlsKeyFile"];
	        this.tlsCaFile = source["tlsCaFile"];
	        this.tlsServerName = source["tlsServerName"];
	        this.tlsAlpn = source["tlsAlpn"];
	        this.enableStats = source["enableStats"];
	        this.enableUdp = source["enableUdp"];
	        this.enableBind = source["enableBind"];
	        this.fileDir = source["fileDir"];
	        this.fileEnableUpload = source["fileEnableUpload"];
	        this.dnsUpstreams = source["dnsUpstreams"];
	        this.dnsTtl = source["dnsTtl"];
	        this.tunName = source["tunName"];
	        this.tunNet = source["tunNet"];
	        this.tunMtu = source["tunMtu"];
	        this.tunGateway = source["tunGateway"];
	        this.tunRoutes = source["tunRoutes"];
	        this.tunDns = source["tunDns"];
	        this.tunnelEntrypoint = source["tunnelEntrypoint"];
	        this.tunnelIngress = source["tunnelIngress"];
	        this.tunnelDirect = source["tunnelDirect"];
	        this.transportPath = source["transportPath"];
	        this.transportHost = source["transportHost"];
	        this.forwardStrategy = source["forwardStrategy"];
	        this.forwardMaxFails = source["forwardMaxFails"];
	        this.forwardFailTimeout = source["forwardFailTimeout"];
	        this.forwardTargets = this.convertValues(source["forwardTargets"], ForwardTargetItem);
	        this.admission = source["admission"];
	        this.bypass = source["bypass"];
	        this.resolver = source["resolver"];
	        this.hosts = source["hosts"];
	        this.limiter = source["limiter"];
	        this.climiter = source["climiter"];
	        this.rlimiter = source["rlimiter"];
	        this.quotas = source["quotas"];
	        this.recorderName = source["recorderName"];
	        this.recorderRecord = source["recorderRecord"];
	        this.cache = source["cache"];
	        this.observer = source["observer"];
	        this.handlerMetadataJson = source["handlerMetadataJson"];
	        this.listenerMetadataJson = source["listenerMetadataJson"];
	        this.serviceMetadataJson = source["serviceMetadataJson"];
	        this.runtime = this.convertValues(source["runtime"], ServiceRuntimeTelemetry);
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class GostServiceInput {
	    id: number;
	    name: string;
	    category: string;
	    description: string;
	    enabled: boolean;
	    addr: string;
	    interface: string;
	    handlerType: string;
	    listenerType: string;
	    chainId: number;
	    customChainName: string;
	    retries: number;
	    authUsername: string;
	    authPassword: string;
	    clearPassword: boolean;
	    ssCipher: string;
	    autherName: string;
	    tlsMode: string;
	    certId: number;
	    tlsCertFile: string;
	    tlsKeyFile: string;
	    tlsCaFile: string;
	    tlsServerName: string;
	    tlsAlpn: string;
	    enableStats: boolean;
	    enableUdp: boolean;
	    enableBind: boolean;
	    fileDir: string;
	    fileEnableUpload: boolean;
	    dnsUpstreams: string;
	    dnsTtl: string;
	    tunName: string;
	    tunNet: string;
	    tunMtu: number;
	    tunGateway: string;
	    tunRoutes: string;
	    tunDns: string;
	    tunnelEntrypoint: string;
	    tunnelIngress: string;
	    tunnelDirect: boolean;
	    transportPath: string;
	    transportHost: string;
	    forwardStrategy: string;
	    forwardMaxFails: number;
	    forwardFailTimeout: string;
	    forwardTargets: ForwardTargetItem[];
	    admission: string;
	    bypass: string;
	    resolver: string;
	    hosts: string;
	    limiter: string;
	    climiter: string;
	    rlimiter: string;
	    quotas: string;
	    recorderName: string;
	    recorderRecord: string;
	    cache: string;
	    observer: string;
	    handlerMetadataJson: string;
	    listenerMetadataJson: string;
	    serviceMetadataJson: string;
	
	    static createFrom(source: any = {}) {
	        return new GostServiceInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.category = source["category"];
	        this.description = source["description"];
	        this.enabled = source["enabled"];
	        this.addr = source["addr"];
	        this.interface = source["interface"];
	        this.handlerType = source["handlerType"];
	        this.listenerType = source["listenerType"];
	        this.chainId = source["chainId"];
	        this.customChainName = source["customChainName"];
	        this.retries = source["retries"];
	        this.authUsername = source["authUsername"];
	        this.authPassword = source["authPassword"];
	        this.clearPassword = source["clearPassword"];
	        this.ssCipher = source["ssCipher"];
	        this.autherName = source["autherName"];
	        this.tlsMode = source["tlsMode"];
	        this.certId = source["certId"];
	        this.tlsCertFile = source["tlsCertFile"];
	        this.tlsKeyFile = source["tlsKeyFile"];
	        this.tlsCaFile = source["tlsCaFile"];
	        this.tlsServerName = source["tlsServerName"];
	        this.tlsAlpn = source["tlsAlpn"];
	        this.enableStats = source["enableStats"];
	        this.enableUdp = source["enableUdp"];
	        this.enableBind = source["enableBind"];
	        this.fileDir = source["fileDir"];
	        this.fileEnableUpload = source["fileEnableUpload"];
	        this.dnsUpstreams = source["dnsUpstreams"];
	        this.dnsTtl = source["dnsTtl"];
	        this.tunName = source["tunName"];
	        this.tunNet = source["tunNet"];
	        this.tunMtu = source["tunMtu"];
	        this.tunGateway = source["tunGateway"];
	        this.tunRoutes = source["tunRoutes"];
	        this.tunDns = source["tunDns"];
	        this.tunnelEntrypoint = source["tunnelEntrypoint"];
	        this.tunnelIngress = source["tunnelIngress"];
	        this.tunnelDirect = source["tunnelDirect"];
	        this.transportPath = source["transportPath"];
	        this.transportHost = source["transportHost"];
	        this.forwardStrategy = source["forwardStrategy"];
	        this.forwardMaxFails = source["forwardMaxFails"];
	        this.forwardFailTimeout = source["forwardFailTimeout"];
	        this.forwardTargets = this.convertValues(source["forwardTargets"], ForwardTargetItem);
	        this.admission = source["admission"];
	        this.bypass = source["bypass"];
	        this.resolver = source["resolver"];
	        this.hosts = source["hosts"];
	        this.limiter = source["limiter"];
	        this.climiter = source["climiter"];
	        this.rlimiter = source["rlimiter"];
	        this.quotas = source["quotas"];
	        this.recorderName = source["recorderName"];
	        this.recorderRecord = source["recorderRecord"];
	        this.cache = source["cache"];
	        this.observer = source["observer"];
	        this.handlerMetadataJson = source["handlerMetadataJson"];
	        this.listenerMetadataJson = source["listenerMetadataJson"];
	        this.serviceMetadataJson = source["serviceMetadataJson"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class QuotaRuntimeStatus {
	    used: number;
	    limit: number;
	    active: boolean;
	    expired: boolean;
	    blocked: boolean;
	    direction: string;
	
	    static createFrom(source: any = {}) {
	        return new QuotaRuntimeStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.used = source["used"];
	        this.limit = source["limit"];
	        this.active = source["active"];
	        this.expired = source["expired"];
	        this.blocked = source["blocked"];
	        this.direction = source["direction"];
	    }
	}
	export class GovernanceDTO {
	    id: number;
	    kind: string;
	    name: string;
	    description: string;
	    enabled: boolean;
	    configJson: string;
	    quotaStatus?: QuotaRuntimeStatus;
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    updatedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new GovernanceDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.enabled = source["enabled"];
	        this.configJson = source["configJson"];
	        this.quotaStatus = this.convertValues(source["quotaStatus"], QuotaRuntimeStatus);
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class GovernanceInput {
	    id: number;
	    kind: string;
	    name: string;
	    description: string;
	    enabled: boolean;
	    configJson: string;
	
	    static createFrom(source: any = {}) {
	        return new GovernanceInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.enabled = source["enabled"];
	        this.configJson = source["configJson"];
	    }
	}
	export class HopGroupDefinition {
	    name: string;
	    nodeIds: number[];
	    strategy: string;
	    maxFails: number;
	    failTimeoutSec: number;
	    maxLatencyMs: number;
	    maxParallel: number;
	    bypass: string;
	    resolver: string;
	    hosts: string;
	    interface: string;
	
	    static createFrom(source: any = {}) {
	        return new HopGroupDefinition(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.nodeIds = source["nodeIds"];
	        this.strategy = source["strategy"];
	        this.maxFails = source["maxFails"];
	        this.failTimeoutSec = source["failTimeoutSec"];
	        this.maxLatencyMs = source["maxLatencyMs"];
	        this.maxParallel = source["maxParallel"];
	        this.bypass = source["bypass"];
	        this.resolver = source["resolver"];
	        this.hosts = source["hosts"];
	        this.interface = source["interface"];
	    }
	}
	export class ImportCertRequest {
	    name: string;
	    certPem: string;
	    keyPem: string;
	    remark: string;
	
	    static createFrom(source: any = {}) {
	        return new ImportCertRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.certPem = source["certPem"];
	        this.keyPem = source["keyPem"];
	        this.remark = source["remark"];
	    }
	}
	
	export class NodeInput {
	    id: number;
	    name: string;
	    protocol: string;
	    connectorType: string;
	    dialerType: string;
	    sshMode: string;
	    host: string;
	    port: number;
	    network: string;
	    username: string;
	    cipher: string;
	    password: string;
	    clearPassword: boolean;
	    privateKey: string;
	    clearPrivateKey: boolean;
	    passphrase: string;
	    clearPassphrase: boolean;
	    hostKey: string;
	    tlsServerName: string;
	    skipVerify: boolean;
	    tlsAlpn: string;
	    certId: number;
	    tlsCertFile: string;
	    tlsKeyFile: string;
	    tlsCaFile: string;
	    utlsFingerprint: string;
	    transportPath: string;
	    transportHost: string;
	    tunnelId: string;
	    bypass: string;
	    resolver: string;
	    hosts: string;
	    matcherRule: string;
	    matcherPriority: number;
	    probeJson: string;
	    httpRewriteJson: string;
	    extraMetadataJson: string;
	    remark: string;
	
	    static createFrom(source: any = {}) {
	        return new NodeInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.protocol = source["protocol"];
	        this.connectorType = source["connectorType"];
	        this.dialerType = source["dialerType"];
	        this.sshMode = source["sshMode"];
	        this.host = source["host"];
	        this.port = source["port"];
	        this.network = source["network"];
	        this.username = source["username"];
	        this.cipher = source["cipher"];
	        this.password = source["password"];
	        this.clearPassword = source["clearPassword"];
	        this.privateKey = source["privateKey"];
	        this.clearPrivateKey = source["clearPrivateKey"];
	        this.passphrase = source["passphrase"];
	        this.clearPassphrase = source["clearPassphrase"];
	        this.hostKey = source["hostKey"];
	        this.tlsServerName = source["tlsServerName"];
	        this.skipVerify = source["skipVerify"];
	        this.tlsAlpn = source["tlsAlpn"];
	        this.certId = source["certId"];
	        this.tlsCertFile = source["tlsCertFile"];
	        this.tlsKeyFile = source["tlsKeyFile"];
	        this.tlsCaFile = source["tlsCaFile"];
	        this.utlsFingerprint = source["utlsFingerprint"];
	        this.transportPath = source["transportPath"];
	        this.transportHost = source["transportHost"];
	        this.tunnelId = source["tunnelId"];
	        this.bypass = source["bypass"];
	        this.resolver = source["resolver"];
	        this.hosts = source["hosts"];
	        this.matcherRule = source["matcherRule"];
	        this.matcherPriority = source["matcherPriority"];
	        this.probeJson = source["probeJson"];
	        this.httpRewriteJson = source["httpRewriteJson"];
	        this.extraMetadataJson = source["extraMetadataJson"];
	        this.remark = source["remark"];
	    }
	}
	export class ProxyChainDTO {
	    id: number;
	    name: string;
	    description: string;
	    localProtocol: string;
	    localHost: string;
	    localPort: number;
	    httpHost: string;
	    httpPort: number;
	    enableSocks5: boolean;
	    enableHttp: boolean;
	    selectorStrategy: string;
	    maxFails: number;
	    failTimeoutSec: number;
	    maxLatencyMs: number;
	    hopGroups: HopGroupDefinition[];
	    bindAuther: string;
	    bindAdmission: string;
	    bindBypass: string;
	    bindResolver: string;
	    bindHosts: string;
	    bindLimiter: string;
	    interface: string;
	    isDefault: boolean;
	    enabled: boolean;
	    // Go type: time
	    lastTestAt?: any;
	    testStatus: string;
	    testLatency: number;
	    exitIp: string;
	    exitRegion: string;
	    nodeIds: number[];
	    hops: ChainHopDTO[];
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    updatedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new ProxyChainDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.localProtocol = source["localProtocol"];
	        this.localHost = source["localHost"];
	        this.localPort = source["localPort"];
	        this.httpHost = source["httpHost"];
	        this.httpPort = source["httpPort"];
	        this.enableSocks5 = source["enableSocks5"];
	        this.enableHttp = source["enableHttp"];
	        this.selectorStrategy = source["selectorStrategy"];
	        this.maxFails = source["maxFails"];
	        this.failTimeoutSec = source["failTimeoutSec"];
	        this.maxLatencyMs = source["maxLatencyMs"];
	        this.hopGroups = this.convertValues(source["hopGroups"], HopGroupDefinition);
	        this.bindAuther = source["bindAuther"];
	        this.bindAdmission = source["bindAdmission"];
	        this.bindBypass = source["bindBypass"];
	        this.bindResolver = source["bindResolver"];
	        this.bindHosts = source["bindHosts"];
	        this.bindLimiter = source["bindLimiter"];
	        this.interface = source["interface"];
	        this.isDefault = source["isDefault"];
	        this.enabled = source["enabled"];
	        this.lastTestAt = this.convertValues(source["lastTestAt"], null);
	        this.testStatus = source["testStatus"];
	        this.testLatency = source["testLatency"];
	        this.exitIp = source["exitIp"];
	        this.exitRegion = source["exitRegion"];
	        this.nodeIds = source["nodeIds"];
	        this.hops = this.convertValues(source["hops"], ChainHopDTO);
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ProxyChainInput {
	    id: number;
	    name: string;
	    description: string;
	    localProtocol: string;
	    localHost: string;
	    localPort: number;
	    httpHost: string;
	    httpPort: number;
	    enableSocks5: boolean;
	    enableHttp: boolean;
	    selectorStrategy: string;
	    maxFails: number;
	    failTimeoutSec: number;
	    maxLatencyMs: number;
	    hopGroups: HopGroupDefinition[];
	    bindAuther: string;
	    bindAdmission: string;
	    bindBypass: string;
	    bindResolver: string;
	    bindHosts: string;
	    bindLimiter: string;
	    interface: string;
	    isDefault: boolean;
	    nodeIds: number[];
	
	    static createFrom(source: any = {}) {
	        return new ProxyChainInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.localProtocol = source["localProtocol"];
	        this.localHost = source["localHost"];
	        this.localPort = source["localPort"];
	        this.httpHost = source["httpHost"];
	        this.httpPort = source["httpPort"];
	        this.enableSocks5 = source["enableSocks5"];
	        this.enableHttp = source["enableHttp"];
	        this.selectorStrategy = source["selectorStrategy"];
	        this.maxFails = source["maxFails"];
	        this.failTimeoutSec = source["failTimeoutSec"];
	        this.maxLatencyMs = source["maxLatencyMs"];
	        this.hopGroups = this.convertValues(source["hopGroups"], HopGroupDefinition);
	        this.bindAuther = source["bindAuther"];
	        this.bindAdmission = source["bindAdmission"];
	        this.bindBypass = source["bindBypass"];
	        this.bindResolver = source["bindResolver"];
	        this.bindHosts = source["bindHosts"];
	        this.bindLimiter = source["bindLimiter"];
	        this.interface = source["interface"];
	        this.isDefault = source["isDefault"];
	        this.nodeIds = source["nodeIds"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	export class TLSCertificate {
	    id: number;
	    name: string;
	    commonName: string;
	    sans: string;
	    isCa: boolean;
	    certFile: string;
	    keyFile: string;
	    fingerprint: string;
	    // Go type: time
	    notBefore: any;
	    // Go type: time
	    notAfter: any;
	    remark: string;
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    updatedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new TLSCertificate(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.commonName = source["commonName"];
	        this.sans = source["sans"];
	        this.isCa = source["isCa"];
	        this.certFile = source["certFile"];
	        this.keyFile = source["keyFile"];
	        this.fingerprint = source["fingerprint"];
	        this.notBefore = this.convertValues(source["notBefore"], null);
	        this.notAfter = this.convertValues(source["notAfter"], null);
	        this.remark = source["remark"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class TestHistory {
	    id: number;
	    targetType: string;
	    targetId: number;
	    targetName: string;
	    protocol: string;
	    status: string;
	    latencyMs: number;
	    tcpOk: boolean;
	    handshakeOk: boolean;
	    requestOk: boolean;
	    exitIp: string;
	    exitRegion: string;
	    detail: string;
	    errorMsg: string;
	    // Go type: time
	    testedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new TestHistory(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.targetType = source["targetType"];
	        this.targetId = source["targetId"];
	        this.targetName = source["targetName"];
	        this.protocol = source["protocol"];
	        this.status = source["status"];
	        this.latencyMs = source["latencyMs"];
	        this.tcpOk = source["tcpOk"];
	        this.handshakeOk = source["handshakeOk"];
	        this.requestOk = source["requestOk"];
	        this.exitIp = source["exitIp"];
	        this.exitRegion = source["exitRegion"];
	        this.detail = source["detail"];
	        this.errorMsg = source["errorMsg"];
	        this.testedAt = this.convertValues(source["testedAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace network {
	
	export class DetailedTestResult {
	    targetType: string;
	    targetId: number;
	    targetName: string;
	    protocol: string;
	    success: boolean;
	    tcpOk: boolean;
	    authOk: boolean;
	    handshakeOk: boolean;
	    requestOk: boolean;
	    latencyMs: number;
	    statusCode: number;
	    exitIp: string;
	    exitRegion: string;
	    resolvedIps: string;
	    detail: string;
	    errorMsg: string;
	    testedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new DetailedTestResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.targetType = source["targetType"];
	        this.targetId = source["targetId"];
	        this.targetName = source["targetName"];
	        this.protocol = source["protocol"];
	        this.success = source["success"];
	        this.tcpOk = source["tcpOk"];
	        this.authOk = source["authOk"];
	        this.handshakeOk = source["handshakeOk"];
	        this.requestOk = source["requestOk"];
	        this.latencyMs = source["latencyMs"];
	        this.statusCode = source["statusCode"];
	        this.exitIp = source["exitIp"];
	        this.exitRegion = source["exitRegion"];
	        this.resolvedIps = source["resolvedIps"];
	        this.detail = source["detail"];
	        this.errorMsg = source["errorMsg"];
	        this.testedAt = source["testedAt"];
	    }
	}
	export class ExitIPInfo {
	    ip: string;
	    country: string;
	    region: string;
	    city: string;
	    isp: string;
	    location: string;
	    sourceUrl: string;
	    latencyMs: number;
	
	    static createFrom(source: any = {}) {
	        return new ExitIPInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ip = source["ip"];
	        this.country = source["country"];
	        this.region = source["region"];
	        this.city = source["city"];
	        this.isp = source["isp"];
	        this.location = source["location"];
	        this.sourceUrl = source["sourceUrl"];
	        this.latencyMs = source["latencyMs"];
	    }
	}
	export class SystemProxyState {
	    enabled: boolean;
	    proxyServer: string;
	    bypassList: string;
	
	    static createFrom(source: any = {}) {
	        return new SystemProxyState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.proxyServer = source["proxyServer"];
	        this.bypassList = source["bypassList"];
	    }
	}

}

export namespace services {
	
	export class WorkspaceImportResult {
	    importedNodes: number;
	    importedChains: number;
	    importedServices: number;
	    importedGovernance: number;
	    primaryChain?: models.ProxyChainDTO;
	
	    static createFrom(source: any = {}) {
	        return new WorkspaceImportResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.importedNodes = source["importedNodes"];
	        this.importedChains = source["importedChains"];
	        this.importedServices = source["importedServices"];
	        this.importedGovernance = source["importedGovernance"];
	        this.primaryChain = this.convertValues(source["primaryChain"], models.ProxyChainDTO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace utils {
	
	export class LogEntry {
	    id: number;
	    timestamp: string;
	    level: string;
	    source: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new LogEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.timestamp = source["timestamp"];
	        this.level = source["level"];
	        this.source = source["source"];
	        this.message = source["message"];
	    }
	}

}

