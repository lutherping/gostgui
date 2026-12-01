package models

import "time"

// Protocol constants supported by GOST Manager (quick presets + custom connector/dialer matrix).
const (
	ProtocolSOCKS5  = "socks5"
	ProtocolSOCKS4  = "socks4"
	ProtocolHTTP    = "http"
	ProtocolHTTPS   = "https" // HTTP CONNECT over TLS
	ProtocolHTTP2   = "http2"
	ProtocolSS      = "ss"    // Shadowsocks TCP
	ProtocolSSU     = "ssu"   // Shadowsocks UDP
	ProtocolRelay   = "relay" // GOST Relay
	ProtocolSSH     = "ssh"
	ProtocolSNI     = "sni"
	ProtocolTunnel  = "tunnel" // GOST Private Tunnel Connector
	ProtocolMASQUE  = "masque"
	ProtocolForward = "forward"
	ProtocolDirect  = "direct"
	ProtocolCustom  = "custom" // Explicit ConnectorType + DialerType combination
)

// SSHMode distinguishes standard OpenSSH (direct-tcpip) from GOST SSH tunnel service.
const (
	SSHModeOpenSSH = "sshd"     // Standard OpenSSH server with AllowTcpForwarding (connector=sshd, dialer=sshd)
	SSHModeGostSSH = "gost-ssh" // GOST v3 SSH tunnel listener (dialer=ssh)
)

// Node maps to the `nodes` SQLite table. Sensitive fields are DPAPI-encrypted at rest and never exposed in JSON.
type Node struct {
	ID                uint       `gorm:"primaryKey" json:"id"`
	Name              string     `gorm:"size:128;not null" json:"name"`
	Protocol          string     `gorm:"size:32;not null;index" json:"protocol"`
	ConnectorType     string     `gorm:"size:32" json:"connectorType"` // explicit GOST connector (socks5, ss, relay, http, sshd, tunnel, etc.)
	DialerType        string     `gorm:"size:32" json:"dialerType"`    // explicit GOST dialer (tcp, tls, mtls, utls, ws, wss, mws, mwss, grpc, quic, kcp, h2, h3, wt, ssh, sshd, pht, ohttp, otls, icmp, etc.)
	SSHMode           string     `gorm:"size:32;default:'sshd'" json:"sshMode"`
	Host              string     `gorm:"size:255;not null" json:"host"`
	Port              int        `gorm:"not null" json:"port"`
	Network           string     `gorm:"size:16;default:'tcp'" json:"network"`
	Username          string     `gorm:"size:128" json:"username"`
	Credential        string     `gorm:"type:text" json:"-"`
	Cipher            string     `gorm:"size:64" json:"cipher"` // Shadowsocks cipher (e.g. aes-256-gcm, chacha20-ietf-poly1305, 2022-blake3-aes-256-gcm)
	PrivateKey        string     `gorm:"type:text" json:"-"`
	Passphrase        string     `gorm:"type:text" json:"-"`
	HostKey           string     `gorm:"type:text" json:"hostKey"`
	TLSServerName     string     `gorm:"size:255" json:"tlsServerName"`
	SkipVerify        bool       `gorm:"default:true" json:"skipVerify"`
	TLSALPN           string     `gorm:"size:128" json:"tlsAlpn"`
	CertID            uint       `gorm:"default:0" json:"certId"`
	TLSCertFile       string     `gorm:"size:512" json:"tlsCertFile"`
	TLSKeyFile        string     `gorm:"size:512" json:"tlsKeyFile"`
	TLSCAFile         string     `gorm:"size:512" json:"tlsCaFile"`
	UTLSFingerprint   string     `gorm:"size:64" json:"utlsFingerprint"` // chrome, firefox, ios, safari, edge, randomized
	TransportPath     string     `gorm:"size:255" json:"transportPath"`  // WS / gRPC / HTTP2 / PHT path
	TransportHost     string     `gorm:"size:255" json:"transportHost"`  // WS / HTTP / gRPC Host/Authority
	TunnelID          string     `gorm:"size:128" json:"tunnelId"`       // UUID for tunnel connector
	Bypass            string     `gorm:"size:128" json:"bypass"`
	Resolver          string     `gorm:"size:128" json:"resolver"`
	Hosts             string     `gorm:"size:128" json:"hosts"`
	MatcherRule       string     `gorm:"size:512" json:"matcherRule"`
	MatcherPriority   int        `gorm:"default:0" json:"matcherPriority"`
	ProbeJSON         string     `gorm:"type:text" json:"probeJson"`
	HTTPRewriteJSON   string     `gorm:"type:text" json:"httpRewriteJson"`
	ExtraMetadataJSON string     `gorm:"type:text" json:"extraMetadataJson"`
	Remark            string     `gorm:"size:512" json:"remark"`
	LastTestAt        *time.Time `json:"lastTestAt"`
	TestStatus        string     `gorm:"size:32;default:'untested'" json:"testStatus"` // untested, success, failed
	TestLatency       int64      `gorm:"default:0" json:"testLatency"`                 // ms
	TestError         string     `gorm:"size:512" json:"testError"`
	CreatedAt         time.Time  `json:"createdAt"`
	UpdatedAt         time.Time  `json:"updatedAt"`
}

func (Node) TableName() string {
	return "nodes"
}

// NodeDTO is the safe view model exchanged with the Vue 3 frontend.
type NodeDTO struct {
	ID                uint       `json:"id"`
	Name              string     `json:"name"`
	Protocol          string     `json:"protocol"`
	ConnectorType     string     `json:"connectorType"`
	DialerType        string     `json:"dialerType"`
	SSHMode           string     `json:"sshMode"`
	Host              string     `json:"host"`
	Port              int        `json:"port"`
	Network           string     `json:"network"`
	Username          string     `json:"username"`
	Cipher            string     `json:"cipher"`
	HasPassword       bool       `json:"hasPassword"`
	HasPrivateKey     bool       `json:"hasPrivateKey"`
	HasPassphrase     bool       `json:"hasPassphrase"`
	HostKey           string     `json:"hostKey"`
	TLSServerName     string     `json:"tlsServerName"`
	SkipVerify        bool       `json:"skipVerify"`
	TLSALPN           string     `json:"tlsAlpn"`
	CertID            uint       `json:"certId"`
	TLSCertFile       string     `json:"tlsCertFile"`
	TLSKeyFile        string     `json:"tlsKeyFile"`
	TLSCAFile         string     `json:"tlsCaFile"`
	UTLSFingerprint   string     `json:"utlsFingerprint"`
	TransportPath     string     `json:"transportPath"`
	TransportHost     string     `json:"transportHost"`
	TunnelID          string     `json:"tunnelId"`
	Bypass            string     `json:"bypass"`
	Resolver          string     `json:"resolver"`
	Hosts             string     `json:"hosts"`
	MatcherRule       string     `json:"matcherRule"`
	MatcherPriority   int        `json:"matcherPriority"`
	ProbeJSON         string     `json:"probeJson"`
	HTTPRewriteJSON   string     `json:"httpRewriteJson"`
	ExtraMetadataJSON string     `json:"extraMetadataJson"`
	Remark            string     `json:"remark"`
	LastTestAt        *time.Time `json:"lastTestAt"`
	TestStatus        string     `json:"testStatus"`
	TestLatency       int64      `json:"testLatency"`
	TestError         string     `json:"testError"`
	CreatedAt         time.Time  `json:"createdAt"`
	UpdatedAt         time.Time  `json:"updatedAt"`
}

// NodeInput represents payload from AddNode / UpdateNode.
type NodeInput struct {
	ID                uint   `json:"id"`
	Name              string `json:"name"`
	Protocol          string `json:"protocol"`
	ConnectorType     string `json:"connectorType"`
	DialerType        string `json:"dialerType"`
	SSHMode           string `json:"sshMode"`
	Host              string `json:"host"`
	Port              int    `json:"port"`
	Network           string `json:"network"`
	Username          string `json:"username"`
	Cipher            string `json:"cipher"`
	Password          string `json:"password"`
	ClearPassword     bool   `json:"clearPassword"`
	PrivateKey        string `json:"privateKey"`
	ClearPrivateKey   bool   `json:"clearPrivateKey"`
	Passphrase        string `json:"passphrase"`
	ClearPassphrase   bool   `json:"clearPassphrase"`
	HostKey           string `json:"hostKey"`
	TLSServerName     string `json:"tlsServerName"`
	SkipVerify        bool   `json:"skipVerify"`
	TLSALPN           string `json:"tlsAlpn"`
	CertID            uint   `json:"certId"`
	TLSCertFile       string `json:"tlsCertFile"`
	TLSKeyFile        string `json:"tlsKeyFile"`
	TLSCAFile         string `json:"tlsCaFile"`
	UTLSFingerprint   string `json:"utlsFingerprint"`
	TransportPath     string `json:"transportPath"`
	TransportHost     string `json:"transportHost"`
	TunnelID          string `json:"tunnelId"`
	Bypass            string `json:"bypass"`
	Resolver          string `json:"resolver"`
	Hosts             string `json:"hosts"`
	MatcherRule       string `json:"matcherRule"`
	MatcherPriority   int    `json:"matcherPriority"`
	ProbeJSON         string `json:"probeJson"`
	HTTPRewriteJSON   string `json:"httpRewriteJson"`
	ExtraMetadataJSON string `json:"extraMetadataJson"`
	Remark            string `json:"remark"`
}

// ToDTO converts a database Node record to a safe NodeDTO without exposing encrypted or plaintext secrets.
func (n *Node) ToDTO() NodeDTO {
	sshMode := n.SSHMode
	if sshMode == "" {
		sshMode = SSHModeOpenSSH
	}
	testStatus := n.TestStatus
	if testStatus == "" {
		testStatus = "untested"
	}
	network := n.Network
	if network == "" {
		network = "tcp"
	}
	return NodeDTO{
		ID:                n.ID,
		Name:              n.Name,
		Protocol:          n.Protocol,
		ConnectorType:     n.ConnectorType,
		DialerType:        n.DialerType,
		SSHMode:           sshMode,
		Host:              n.Host,
		Port:              n.Port,
		Network:           network,
		Username:          n.Username,
		Cipher:            n.Cipher,
		HasPassword:       n.Credential != "",
		HasPrivateKey:     n.PrivateKey != "",
		HasPassphrase:     n.Passphrase != "",
		HostKey:           n.HostKey,
		TLSServerName:     n.TLSServerName,
		SkipVerify:        n.SkipVerify,
		TLSALPN:           n.TLSALPN,
		CertID:            n.CertID,
		TLSCertFile:       n.TLSCertFile,
		TLSKeyFile:        n.TLSKeyFile,
		TLSCAFile:         n.TLSCAFile,
		UTLSFingerprint:   n.UTLSFingerprint,
		TransportPath:     n.TransportPath,
		TransportHost:     n.TransportHost,
		TunnelID:          n.TunnelID,
		Bypass:            n.Bypass,
		Resolver:          n.Resolver,
		Hosts:             n.Hosts,
		MatcherRule:       n.MatcherRule,
		MatcherPriority:   n.MatcherPriority,
		ProbeJSON:         n.ProbeJSON,
		HTTPRewriteJSON:   n.HTTPRewriteJSON,
		ExtraMetadataJSON: n.ExtraMetadataJSON,
		Remark:            n.Remark,
		LastTestAt:        n.LastTestAt,
		TestStatus:        testStatus,
		TestLatency:       n.TestLatency,
		TestError:         n.TestError,
		CreatedAt:         n.CreatedAt,
		UpdatedAt:         n.UpdatedAt,
	}
}

// DecryptedNode holds decrypted credentials strictly in Go backend memory for config generation & testing.
type DecryptedNode struct {
	Node
	PlainPassword   string
	PlainPrivateKey string
	PlainPassphrase string
}
