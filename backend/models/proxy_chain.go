package models

import "time"

// HopGroupDefinition allows a single hop in a proxy chain to contain MULTIPLE nodes with load-balancing / failover selector.
type HopGroupDefinition struct {
	Name           string `json:"name"`
	NodeIDs        []uint `json:"nodeIds"`
	Strategy       string `json:"strategy"`       // round, rand, fifo, hash, least, parallel
	MaxFails       int    `json:"maxFails"`       // default 1
	FailTimeoutSec int    `json:"failTimeoutSec"` // default 30
	MaxLatencyMs   int    `json:"maxLatencyMs"`   // optional
	MaxParallel    int    `json:"maxParallel"`    // for parallel strategy
	Bypass         string `json:"bypass"`
	Resolver       string `json:"resolver"`
	Hosts          string `json:"hosts"`
	Interface      string `json:"interface"`
}

// ProxyChain maps to the `proxy_chains` SQLite table.
type ProxyChain struct {
	ID               uint       `gorm:"primaryKey" json:"id"`
	Name             string     `gorm:"size:128;not null" json:"name"`
	Description      string     `gorm:"size:512" json:"description"`
	LocalProtocol    string     `gorm:"size:32;default:'both'" json:"localProtocol"` // both, socks5, http, auto, none
	LocalHost        string     `gorm:"size:64;default:'127.0.0.1'" json:"localHost"`
	LocalPort        int        `gorm:"default:1080" json:"localPort"`
	HTTPHost         string     `gorm:"size:64;default:'127.0.0.1'" json:"httpHost"`
	HTTPPort         int        `gorm:"default:8080" json:"httpPort"`
	EnableSOCKS5     bool       `gorm:"default:true" json:"enableSocks5"`
	EnableHTTP       bool       `gorm:"default:true" json:"enableHttp"`
	SelectorStrategy string     `gorm:"size:32;default:'round'" json:"selectorStrategy"`
	MaxFails         int        `gorm:"default:1" json:"maxFails"`
	FailTimeoutSec   int        `gorm:"default:30" json:"failTimeoutSec"`
	MaxLatencyMs     int        `gorm:"default:0" json:"maxLatencyMs"`
	HopGroupsJSON    string     `gorm:"type:text" json:"hopGroupsJson"` // Optional multi-node hop groups JSON
	BindAuther       string     `gorm:"size:128" json:"bindAuther"`
	BindAdmission    string     `gorm:"size:128" json:"bindAdmission"`
	BindBypass       string     `gorm:"size:128" json:"bindBypass"`
	BindResolver     string     `gorm:"size:128" json:"bindResolver"`
	BindHosts        string     `gorm:"size:128" json:"bindHosts"`
	BindLimiter      string     `gorm:"size:128" json:"bindLimiter"`
	Interface        string     `gorm:"size:128" json:"interface"`
	IsDefault        bool       `gorm:"default:false" json:"isDefault"`
	Enabled          bool       `gorm:"default:false" json:"enabled"`
	LastTestAt       *time.Time `json:"lastTestAt"`
	TestStatus       string     `gorm:"size:32;default:'untested'" json:"testStatus"`
	TestLatency      int64      `gorm:"default:0" json:"testLatency"`
	ExitIP           string     `gorm:"size:128" json:"exitIp"`
	ExitRegion       string     `gorm:"size:128" json:"exitRegion"`
	CreatedAt        time.Time  `json:"createdAt"`
	UpdatedAt        time.Time  `json:"updatedAt"`
}

func (ProxyChain) TableName() string {
	return "proxy_chains"
}

// ProxyChainNode maps to the `proxy_chain_nodes` SQLite association table, preserving exact hop order via SortOrder.
type ProxyChainNode struct {
	ID        uint `gorm:"primaryKey" json:"id"`
	ChainID   uint `gorm:"not null;index:idx_chain_order" json:"chainId"`
	NodeID    uint `gorm:"not null;index" json:"nodeId"`
	SortOrder int  `gorm:"not null;index:idx_chain_order" json:"sortOrder"`
}

func (ProxyChainNode) TableName() string {
	return "proxy_chain_nodes"
}

// ChainHopDTO represents an ordered hop inside a ProxyChainDTO.
type ChainHopDTO struct {
	SortOrder int     `json:"sortOrder"`
	NodeID    uint    `json:"nodeId"`
	Node      NodeDTO `json:"node"`
}

// ProxyChainDTO is the complete chain representation returned to the frontend.
type ProxyChainDTO struct {
	ID               uint                 `json:"id"`
	Name             string               `json:"name"`
	Description      string               `json:"description"`
	LocalProtocol    string               `json:"localProtocol"`
	LocalHost        string               `json:"localHost"`
	LocalPort        int                  `json:"localPort"`
	HTTPHost         string               `json:"httpHost"`
	HTTPPort         int                  `json:"httpPort"`
	EnableSOCKS5     bool                 `json:"enableSocks5"`
	EnableHTTP       bool                 `json:"enableHttp"`
	SelectorStrategy string               `json:"selectorStrategy"`
	MaxFails         int                  `json:"maxFails"`
	FailTimeoutSec   int                  `json:"failTimeoutSec"`
	MaxLatencyMs     int                  `json:"maxLatencyMs"`
	HopGroups        []HopGroupDefinition `json:"hopGroups"`
	BindAuther       string               `json:"bindAuther"`
	BindAdmission    string               `json:"bindAdmission"`
	BindBypass       string               `json:"bindBypass"`
	BindResolver     string               `json:"bindResolver"`
	BindHosts        string               `json:"bindHosts"`
	BindLimiter      string               `json:"bindLimiter"`
	Interface        string               `json:"interface"`
	IsDefault        bool                 `json:"isDefault"`
	Enabled          bool                 `json:"enabled"`
	LastTestAt       *time.Time           `json:"lastTestAt"`
	TestStatus       string               `json:"testStatus"`
	TestLatency      int64                `json:"testLatency"`
	ExitIP           string               `json:"exitIp"`
	ExitRegion       string               `json:"exitRegion"`
	NodeIDs          []uint               `json:"nodeIds"`
	Hops             []ChainHopDTO        `json:"hops"`
	CreatedAt        time.Time            `json:"createdAt"`
	UpdatedAt        time.Time            `json:"updatedAt"`
}

// ProxyChainInput represents payload from CreateProxyChain / UpdateProxyChain.
type ProxyChainInput struct {
	ID               uint                 `json:"id"`
	Name             string               `json:"name"`
	Description      string               `json:"description"`
	LocalProtocol    string               `json:"localProtocol"`
	LocalHost        string               `json:"localHost"`
	LocalPort        int                  `json:"localPort"`
	HTTPHost         string               `json:"httpHost"`
	HTTPPort         int                  `json:"httpPort"`
	EnableSOCKS5     bool                 `json:"enableSocks5"`
	EnableHTTP       bool                 `json:"enableHttp"`
	SelectorStrategy string               `json:"selectorStrategy"`
	MaxFails         int                  `json:"maxFails"`
	FailTimeoutSec   int                  `json:"failTimeoutSec"`
	MaxLatencyMs     int                  `json:"maxLatencyMs"`
	HopGroups        []HopGroupDefinition `json:"hopGroups"`
	BindAuther       string               `json:"bindAuther"`
	BindAdmission    string               `json:"bindAdmission"`
	BindBypass       string               `json:"bindBypass"`
	BindResolver     string               `json:"bindResolver"`
	BindHosts        string               `json:"bindHosts"`
	BindLimiter      string               `json:"bindLimiter"`
	Interface        string               `json:"interface"`
	IsDefault        bool                 `json:"isDefault"`
	NodeIDs          []uint               `json:"nodeIds"` // Strictly ordered hop node IDs
}
