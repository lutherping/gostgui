package models

import "time"

// SettingItem maps to the `settings` key-value SQLite table.
type SettingItem struct {
	Key       string    `gorm:"primaryKey;size:128" json:"key"`
	Value     string    `gorm:"type:text" json:"value"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (SettingItem) TableName() string {
	return "settings"
}

// AppSettings is the structured global settings object exposed to the frontend.
type AppSettings struct {
	GostPath           string `json:"gostPath"`
	GostExtraArgs      string `json:"gostExtraArgs"`
	Socks5Host         string `json:"socks5Host"`
	Socks5Port         int    `json:"socks5Port"`
	EnableSocks5       bool   `json:"enableSocks5"`
	HttpHost           string `json:"httpHost"`
	HttpPort           int    `json:"httpPort"`
	EnableHttp         bool   `json:"enableHttp"`
	LogLevel           string `json:"logLevel"` // info, debug, warn, error, trace
	RunMode            string `json:"runMode"`  // unified (all enabled services + active chain) | chain (only active chain)
	AutoClearSysProxy  bool   `json:"autoClearSysProxy"`
	SysProxyBypass     string `json:"sysProxyBypass"`
	ExposeAPI          bool   `json:"exposeApi"`
	CustomAPIAddr      string `json:"customApiAddr"`
	ExposeMetrics      bool   `json:"exposeMetrics"`
	MetricsAddr        string `json:"metricsAddr"`
	ExposePprof        bool   `json:"exposePprof"`
	PprofAddr          string `json:"pprofAddr"`
	AutoStart          bool   `json:"autoStart"`
	MinimizeToTray     bool   `json:"minimizeToTray"`
	AutoConnectDefault bool   `json:"autoConnectDefault"`
	DefaultChainID     uint   `json:"defaultChainId"`
	TestURL            string `json:"testUrl"`
	IPLookupURL        string `json:"ipLookupUrl"`
	DNSServer          string `json:"dnsServer"`
	DataDir            string `json:"dataDir"`
	AppVersion         string `json:"appVersion"`
	GostVersion        string `json:"gostVersion"`
}

// TestHistory maps to the `test_history` SQLite table, storing node and chain test diagnostics.
type TestHistory struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	TargetType  string    `gorm:"size:32;index" json:"targetType"` // node, chain, dns, http, exit_ip, service
	TargetID    uint      `gorm:"index" json:"targetId"`
	TargetName  string    `gorm:"size:160" json:"targetName"`
	Protocol    string    `gorm:"size:64" json:"protocol"`
	Status      string    `gorm:"size:32" json:"status"` // success, failed
	LatencyMs   int64     `json:"latencyMs"`
	TCPOK       bool      `json:"tcpOk"`
	HandshakeOK bool      `json:"handshakeOk"`
	RequestOK   bool      `json:"requestOk"`
	ExitIP      string    `gorm:"size:128" json:"exitIp"`
	ExitRegion  string    `gorm:"size:128" json:"exitRegion"`
	Detail      string    `gorm:"size:512" json:"detail"`
	ErrorMsg    string    `gorm:"size:1024" json:"errorMsg"`
	TestedAt    time.Time `gorm:"index" json:"testedAt"`
}

func (TestHistory) TableName() string {
	return "test_history"
}

// ConfigBackupInfo describes a saved YAML/Snapshot configuration backup file.
type ConfigBackupInfo struct {
	FileName  string    `json:"fileName"`
	FilePath  string    `json:"filePath"`
	Size      int64     `json:"size"`
	CreatedAt time.Time `json:"createdAt"`
}
