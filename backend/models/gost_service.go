package models

import "time"

// Service categories for intuitive UI grouping.
const (
	ServiceCategoryProxyServer   = "proxy_server"   // 代理服务端 (Auto, SOCKS5, SOCKS4, HTTP, HTTP2, HTTP3, SS, SSU, Relay, SNI, SSHD, MASQUE)
	ServiceCategoryPortForward   = "port_forward"   // 端口转发与反向代理 (TCP, UDP, HTTP Reverse Proxy, Load Balance)
	ServiceCategoryReverseTunnel = "reverse_tunnel" // 内网穿透与远程映射 (RTCP, RUDP, Tunnel Entrypoint)
	ServiceCategoryLocalUtility  = "local_utility"  // 网络工具与透明代理 (File Server/WebDAV, DNS Server, TUN/TAP, Router, Serial, API, Metrics)
)

// ForwardTargetItem represents a single target backend inside a Service's Forwarder.
type ForwardTargetItem struct {
	Name            string            `json:"name"`
	Addr            string            `json:"addr"`
	Network         string            `json:"network"` // tcp, udp
	Bypass          string            `json:"bypass"`
	MatcherRule     string            `json:"matcherRule"`
	MatcherPriority int               `json:"matcherPriority"`
	HTTPHost        string            `json:"httpHost"`
	RequestHeaders  map[string]string `json:"requestHeaders,omitempty"`
	ResponseHeaders map[string]string `json:"responseHeaders,omitempty"`
	URLRewrites     []URLRewriteItem  `json:"urlRewrites,omitempty"`
	BodyRewrites    []BodyRewriteItem `json:"bodyRewrites,omitempty"`
	FailCodes       string            `json:"failCodes"` // e.g. "429,5xx"
	TLSEnabled      bool              `json:"tlsEnabled"`
	TLSServerName   string            `json:"tlsServerName"`
	TLSSecure       bool              `json:"tlsSecure"`
	ProbeType       string            `json:"probeType"` // "", "tcp", "http", "ping"
	ProbeAddr       string            `json:"probeAddr"`
	ProbeInterval   string            `json:"probeInterval"` // e.g. "10s"
	ProbeTimeout    string            `json:"probeTimeout"`  // e.g. "3s"
	ProbeHTTPPath   string            `json:"probeHttpPath"` // e.g. "/health"
}

type URLRewriteItem struct {
	Match       string `json:"match"`
	Replacement string `json:"replacement"`
}

type BodyRewriteItem struct {
	Type        string `json:"type"` // e.g. "text/html"
	Match       string `json:"match"`
	Replacement string `json:"replacement"`
}

// GostServiceItem maps to the `gost_services` SQLite table, representing any GOST v3 `-L` Service.
type GostServiceItem struct {
	ID                   uint      `gorm:"primaryKey" json:"id"`
	Name                 string    `gorm:"size:128;not null;uniqueIndex" json:"name"`
	Category             string    `gorm:"size:64;default:'proxy_server';index" json:"category"`
	Description          string    `gorm:"size:512" json:"description"`
	Enabled              bool      `gorm:"default:true;index" json:"enabled"`
	Addr                 string    `gorm:"size:255;not null" json:"addr"` // e.g. ":1080", "127.0.0.1:8080", "0.0.0.0:8388"
	Interface            string    `gorm:"size:128" json:"interface"`
	HandlerType          string    `gorm:"size:64;not null" json:"handlerType"`
	ListenerType         string    `gorm:"size:64;not null" json:"listenerType"`
	ChainID              uint      `gorm:"default:0" json:"chainId"` // 0 = direct / no chain, >0 = bind to saved ProxyChain
	CustomChainName      string    `gorm:"size:128" json:"customChainName"`
	Retries              int       `gorm:"default:0" json:"retries"`
	AuthUsername         string    `gorm:"size:128" json:"authUsername"`
	AuthCredential       string    `gorm:"type:text" json:"-"`          // DPAPI encrypted password
	SSCipher             string    `gorm:"size:64" json:"ssCipher"`     // For ss / ssu handler
	AutherName           string    `gorm:"size:128" json:"autherName"`  // Named auther reference
	TLSMode              string    `gorm:"size:32;default:'none'" json:"tlsMode"` // none, auto, cert_id, custom
	CertID               uint      `gorm:"default:0" json:"certId"`
	TLSCertFile          string    `gorm:"size:512" json:"tlsCertFile"`
	TLSKeyFile           string    `gorm:"size:512" json:"tlsKeyFile"`
	TLSCAFile            string    `gorm:"size:512" json:"tlsCaFile"`
	TLSServerName        string    `gorm:"size:255" json:"tlsServerName"`
	TLSALPN              string    `gorm:"size:128" json:"tlsAlpn"`
	EnableStats          bool      `gorm:"default:true" json:"enableStats"`
	EnableUDP            bool      `gorm:"default:true" json:"enableUdp"`
	EnableBind           bool      `gorm:"default:false" json:"enableBind"`
	FileDir              string    `gorm:"size:512" json:"fileDir"`     // For file handler
	FileEnableUpload     bool      `gorm:"default:false" json:"fileEnableUpload"`
	DNSUpstreams         string    `gorm:"size:512" json:"dnsUpstreams"` // Comma-separated upstream DNS (e.g. https://1.1.1.1/dns-query,tls://8.8.8.8:853)
	DNSTTL               string    `gorm:"size:64" json:"dnsTtl"`
	TunName              string    `gorm:"size:128" json:"tunName"`
	TunNet               string    `gorm:"size:255" json:"tunNet"`    // e.g. 10.0.85.1/24
	TunMTU               int       `gorm:"default:1420" json:"tunMtu"`
	TunGateway           string    `gorm:"size:128" json:"tunGateway"`
	TunRoutes            string    `gorm:"type:text" json:"tunRoutes"` // Comma-separated CIDRs
	TunDNS               string    `gorm:"size:255" json:"tunDns"`
	TunnelEntrypoint     string    `gorm:"size:255" json:"tunnelEntrypoint"` // For tunnel handler e.g. :8080
	TunnelIngress        string    `gorm:"size:128" json:"tunnelIngress"`
	TunnelDirect         bool      `gorm:"default:true" json:"tunnelDirect"`
	TransportPath        string    `gorm:"size:255" json:"transportPath"` // WS / gRPC / HTTP2 / PHT path
	TransportHost        string    `gorm:"size:255" json:"transportHost"`
	ForwardStrategy      string    `gorm:"size:32;default:'round'" json:"forwardStrategy"`
	ForwardMaxFails      int       `gorm:"default:1" json:"forwardMaxFails"`
	ForwardFailTimeout   string    `gorm:"size:32;default:'30s'" json:"forwardFailTimeout"`
	ForwardTargetsJSON   string    `gorm:"type:text" json:"forwardTargetsJson"`
	Admission            string    `gorm:"size:128" json:"admission"`
	Bypass               string    `gorm:"size:128" json:"bypass"`
	Resolver             string    `gorm:"size:128" json:"resolver"`
	Hosts                string    `gorm:"size:128" json:"hosts"`
	Limiter              string    `gorm:"size:128" json:"limiter"`
	CLimiter             string    `gorm:"size:128" json:"climiter"`
	RLimiter             string    `gorm:"size:128" json:"rlimiter"`
	Quotas               string    `gorm:"size:255" json:"quotas"` // Comma-separated quota names
	RecorderName         string    `gorm:"size:128" json:"recorderName"`
	RecorderRecord       string    `gorm:"size:128" json:"recorderRecord"` // e.g. recorder.service.request
	Cache                string    `gorm:"size:128" json:"cache"`
	Observer             string    `gorm:"size:128" json:"observer"`
	HandlerMetadataJSON  string    `gorm:"type:text" json:"handlerMetadataJson"`
	ListenerMetadataJSON string    `gorm:"type:text" json:"listenerMetadataJson"`
	ServiceMetadataJSON  string    `gorm:"type:text" json:"serviceMetadataJson"`
	CreatedAt            time.Time `json:"createdAt"`
	UpdatedAt            time.Time `json:"updatedAt"`
}

func (GostServiceItem) TableName() string {
	return "gost_services"
}

// ServiceRuntimeTelemetry carries real-time status & traffic stats per GOST service from GOST's live API.
type ServiceRuntimeTelemetry struct {
	State          string `json:"state"` // running, ready, closed, failed, stopped
	TotalConns     uint64 `json:"totalConns"`
	CurrentConns   uint64 `json:"currentConns"`
	TotalErrs      uint64 `json:"totalErrs"`
	InputBytes     uint64 `json:"inputBytes"`
	OutputBytes    uint64 `json:"outputBytes"`
	UploadSpeed    uint64 `json:"uploadSpeed"`
	DownloadSpeed  uint64 `json:"downloadSpeed"`
	StoppedByLimit bool   `json:"stoppedByLimit"`
	LastEvent      string `json:"lastEvent"`
}

// GostServiceDTO is the safe view model returned to the Vue frontend.
type GostServiceDTO struct {
	ID                   uint                     `json:"id"`
	Name                 string                   `json:"name"`
	Category             string                   `json:"category"`
	Description          string                   `json:"description"`
	Enabled              bool                     `json:"enabled"`
	Addr                 string                   `json:"addr"`
	Interface            string                   `json:"interface"`
	HandlerType          string                   `json:"handlerType"`
	ListenerType         string                   `json:"listenerType"`
	ChainID              uint                     `json:"chainId"`
	ChainName            string                   `json:"chainName"`
	CustomChainName      string                   `json:"customChainName"`
	Retries              int                      `json:"retries"`
	AuthUsername         string                   `json:"authUsername"`
	HasPassword          bool                     `json:"hasPassword"`
	SSCipher             string                   `json:"ssCipher"`
	AutherName           string                   `json:"autherName"`
	TLSMode              string                   `json:"tlsMode"`
	CertID               uint                     `json:"certId"`
	TLSCertFile          string                   `json:"tlsCertFile"`
	TLSKeyFile           string                   `json:"tlsKeyFile"`
	TLSCAFile            string                   `json:"tlsCaFile"`
	TLSServerName        string                   `json:"tlsServerName"`
	TLSALPN              string                   `json:"tlsAlpn"`
	EnableStats          bool                     `json:"enableStats"`
	EnableUDP            bool                     `json:"enableUdp"`
	EnableBind           bool                     `json:"enableBind"`
	FileDir              string                   `json:"fileDir"`
	FileEnableUpload     bool                     `json:"fileEnableUpload"`
	DNSUpstreams         string                   `json:"dnsUpstreams"`
	DNSTTL               string                   `json:"dnsTtl"`
	TunName              string                   `json:"tunName"`
	TunNet               string                   `json:"tunNet"`
	TunMTU               int                      `json:"tunMtu"`
	TunGateway           string                   `json:"tunGateway"`
	TunRoutes            string                   `json:"tunRoutes"`
	TunDNS               string                   `json:"tunDns"`
	TunnelEntrypoint     string                   `json:"tunnelEntrypoint"`
	TunnelIngress        string                   `json:"tunnelIngress"`
	TunnelDirect         bool                     `json:"tunnelDirect"`
	TransportPath        string                   `json:"transportPath"`
	TransportHost        string                   `json:"transportHost"`
	ForwardStrategy      string                   `json:"forwardStrategy"`
	ForwardMaxFails      int                      `json:"forwardMaxFails"`
	ForwardFailTimeout   string                   `json:"forwardFailTimeout"`
	ForwardTargets       []ForwardTargetItem      `json:"forwardTargets"`
	Admission            string                   `json:"admission"`
	Bypass               string                   `json:"bypass"`
	Resolver             string                   `json:"resolver"`
	Hosts                string                   `json:"hosts"`
	Limiter              string                   `json:"limiter"`
	CLimiter             string                   `json:"climiter"`
	RLimiter             string                   `json:"rlimiter"`
	Quotas               string                   `json:"quotas"`
	RecorderName         string                   `json:"recorderName"`
	RecorderRecord       string                   `json:"recorderRecord"`
	Cache                string                   `json:"cache"`
	Observer             string                   `json:"observer"`
	HandlerMetadataJSON  string                   `json:"handlerMetadataJson"`
	ListenerMetadataJSON string                   `json:"listenerMetadataJson"`
	ServiceMetadataJSON  string                   `json:"serviceMetadataJson"`
	Runtime              *ServiceRuntimeTelemetry `json:"runtime,omitempty"`
	CreatedAt            time.Time                `json:"createdAt"`
	UpdatedAt            time.Time                `json:"updatedAt"`
}

// GostServiceInput represents payload from CreateGostService / UpdateGostService.
type GostServiceInput struct {
	ID                   uint                `json:"id"`
	Name                 string              `json:"name"`
	Category             string              `json:"category"`
	Description          string              `json:"description"`
	Enabled              bool                `json:"enabled"`
	Addr                 string              `json:"addr"`
	Interface            string              `json:"interface"`
	HandlerType          string              `json:"handlerType"`
	ListenerType         string              `json:"listenerType"`
	ChainID              uint                `json:"chainId"`
	CustomChainName      string              `json:"customChainName"`
	Retries              int                 `json:"retries"`
	AuthUsername         string              `json:"authUsername"`
	AuthPassword         string              `json:"authPassword"`
	ClearPassword        bool                `json:"clearPassword"`
	SSCipher             string              `json:"ssCipher"`
	AutherName           string              `json:"autherName"`
	TLSMode              string              `json:"tlsMode"`
	CertID               uint                `json:"certId"`
	TLSCertFile          string              `json:"tlsCertFile"`
	TLSKeyFile           string              `json:"tlsKeyFile"`
	TLSCAFile            string              `json:"tlsCaFile"`
	TLSServerName        string              `json:"tlsServerName"`
	TLSALPN              string              `json:"tlsAlpn"`
	EnableStats          bool                `json:"enableStats"`
	EnableUDP            bool                `json:"enableUdp"`
	EnableBind           bool                `json:"enableBind"`
	FileDir              string              `json:"fileDir"`
	FileEnableUpload     bool                `json:"fileEnableUpload"`
	DNSUpstreams         string              `json:"dnsUpstreams"`
	DNSTTL               string              `json:"dnsTtl"`
	TunName              string              `json:"tunName"`
	TunNet               string              `json:"tunNet"`
	TunMTU               int                 `json:"tunMtu"`
	TunGateway           string              `json:"tunGateway"`
	TunRoutes            string              `json:"tunRoutes"`
	TunDNS               string              `json:"tunDns"`
	TunnelEntrypoint     string              `json:"tunnelEntrypoint"`
	TunnelIngress        string              `json:"tunnelIngress"`
	TunnelDirect         bool                `json:"tunnelDirect"`
	TransportPath        string              `json:"transportPath"`
	TransportHost        string              `json:"transportHost"`
	ForwardStrategy      string              `json:"forwardStrategy"`
	ForwardMaxFails      int                 `json:"forwardMaxFails"`
	ForwardFailTimeout   string              `json:"forwardFailTimeout"`
	ForwardTargets       []ForwardTargetItem `json:"forwardTargets"`
	Admission            string              `json:"admission"`
	Bypass               string              `json:"bypass"`
	Resolver             string              `json:"resolver"`
	Hosts                string              `json:"hosts"`
	Limiter              string              `json:"limiter"`
	CLimiter             string              `json:"climiter"`
	RLimiter             string              `json:"rlimiter"`
	Quotas               string              `json:"quotas"`
	RecorderName         string              `json:"recorderName"`
	RecorderRecord       string              `json:"recorderRecord"`
	Cache                string              `json:"cache"`
	Observer             string              `json:"observer"`
	HandlerMetadataJSON  string              `json:"handlerMetadataJson"`
	ListenerMetadataJSON string              `json:"listenerMetadataJson"`
	ServiceMetadataJSON  string              `json:"serviceMetadataJson"`
}

// DecryptedGostService holds decrypted credentials in memory for config rendering.
type DecryptedGostService struct {
	GostServiceItem
	PlainPassword string
}
