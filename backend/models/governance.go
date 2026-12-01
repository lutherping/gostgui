package models

import "time"

// Governance resource kinds matching all GOST v3 top-level named registries.
const (
	GovKindAuther    = "auther"    // 账号认证器 (authers)
	GovKindAdmission = "admission" // IP准入黑白名单 (admissions)
	GovKindBypass    = "bypass"    // 分流/绕过规则 (bypasses)
	GovKindResolver  = "resolver"  // 自定义DNS解析器 (resolvers)
	GovKindHosts     = "hosts"     // 静态Hosts域名映射 (hosts)
	GovKindIngress   = "ingress"   // 域名反向路由网关 (ingresses)
	GovKindRouter    = "router"    // 子网网关路由表 (routers)
	GovKindLimiter   = "limiter"   // 带宽速率限制器 (limiters)
	GovKindCLimiter  = "climiter"  // 并发连接数限制器 (climiters)
	GovKindRLimiter  = "rlimiter"  // 请求频率限制器 (rlimiters)
	GovKindQuota     = "quota"     // 累计流量配额控制器 (quotas)
	GovKindRecorder  = "recorder"  // 流量审计记录器 (recorders)
	GovKindCache     = "cache"     // 缓存器 (caches)
	GovKindObserver  = "observer"  // 状态观测器插件 (observers)
	GovKindSD        = "sd"        // 服务发现插件 (sds)
	GovKindRewriter  = "rewriter"  // 内容重写插件 (rewriters)
	GovKindP2P       = "p2p"       // P2P隧道提供方 (p2ps)
	GovKindLogger    = "logger"    // 独立日志器 (loggers)
)

// GovernanceResource maps to the `governance_resources` SQLite table.
type GovernanceResource struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Kind        string    `gorm:"size:32;not null;uniqueIndex:idx_gov_kind_name" json:"kind"`
	Name        string    `gorm:"size:128;not null;uniqueIndex:idx_gov_kind_name" json:"name"`
	Description string    `gorm:"size:512" json:"description"`
	Enabled     bool      `gorm:"default:true;index" json:"enabled"`
	ConfigJSON  string    `gorm:"type:text;not null" json:"configJson"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func (GovernanceResource) TableName() string {
	return "governance_resources"
}

// QuotaRuntimeStatus represents live usage returned by GOST's `/config/quotas` API.
type QuotaRuntimeStatus struct {
	Used      uint64 `json:"used"`
	Limit     uint64 `json:"limit"`
	Active    bool   `json:"active"`
	Expired   bool   `json:"expired"`
	Blocked   bool   `json:"blocked"`
	Direction string `json:"direction"`
}

// GovernanceDTO is returned to the Vue frontend.
type GovernanceDTO struct {
	ID          uint                `json:"id"`
	Kind        string              `json:"kind"`
	Name        string              `json:"name"`
	Description string              `json:"description"`
	Enabled     bool                `json:"enabled"`
	ConfigJSON  string              `json:"configJson"`
	QuotaStatus *QuotaRuntimeStatus `json:"quotaStatus,omitempty"`
	CreatedAt   time.Time           `json:"createdAt"`
	UpdatedAt   time.Time           `json:"updatedAt"`
}

// GovernanceInput represents payload for CreateGovernance / UpdateGovernance.
type GovernanceInput struct {
	ID          uint   `json:"id"`
	Kind        string `json:"kind"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
	ConfigJSON  string `json:"configJson"`
}

// TLSCertificate maps to the `tls_certificates` SQLite table for 1-click TLS certificate management.
type TLSCertificate struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:128;not null;uniqueIndex" json:"name"`
	CommonName  string    `gorm:"size:255" json:"commonName"`
	SANs        string    `gorm:"size:512" json:"sans"`
	IsCA        bool      `gorm:"default:false" json:"isCa"`
	CertFile    string    `gorm:"size:512;not null" json:"certFile"`
	KeyFile     string    `gorm:"size:512;not null" json:"keyFile"`
	Fingerprint string    `gorm:"size:128" json:"fingerprint"`
	NotBefore   time.Time `json:"notBefore"`
	NotAfter    time.Time `json:"notAfter"`
	Remark      string    `gorm:"size:512" json:"remark"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func (TLSCertificate) TableName() string {
	return "tls_certificates"
}

// GenerateCertRequest is used by the frontend to 1-click generate a new self-signed certificate.
type GenerateCertRequest struct {
	Name         string   `json:"name"`
	CommonName   string   `json:"commonName"`
	Organization string   `json:"organization"`
	DNSNames     []string `json:"dnsNames"`
	IPAddresses  []string `json:"ipAddresses"`
	ValidDays    int      `json:"validDays"`
	IsCA         bool     `json:"isCa"`
	KeyType      string   `json:"keyType"` // ecdsa | rsa
	Remark       string   `json:"remark"`
}

// ImportCertRequest imports an existing PEM certificate & private key.
type ImportCertRequest struct {
	Name    string `json:"name"`
	CertPEM string `json:"certPem"`
	KeyPEM  string `json:"keyPem"`
	Remark  string `json:"remark"`
}
