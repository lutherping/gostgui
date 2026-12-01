package engine

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"

	"GOST-Manager/backend/models"
	"GOST-Manager/backend/security"

	"gopkg.in/yaml.v3"
)

const (
	MaskedPlaceholder = "********"
	MaskedKeyFile     = "<SSH_PRIVATE_KEY_PROTECTED>"
)

// GostV3Config mirrors the complete official GOST v3 (github.com/go-gost/x v0.28.1) YAML/JSON schema.
type GostV3Config struct {
	Services   []*GostServiceConfig `yaml:"services" json:"services"`
	Chains     []*GostChainConfig   `yaml:"chains,omitempty" json:"chains,omitempty"`
	Hops       []*GostHopConfig     `yaml:"hops,omitempty" json:"hops,omitempty"`
	Authers    []map[string]any     `yaml:"authers,omitempty" json:"authers,omitempty"`
	Admissions []map[string]any     `yaml:"admissions,omitempty" json:"admissions,omitempty"`
	Bypasses   []map[string]any     `yaml:"bypasses,omitempty" json:"bypasses,omitempty"`
	Resolvers  []map[string]any     `yaml:"resolvers,omitempty" json:"resolvers,omitempty"`
	Hosts      []map[string]any     `yaml:"hosts,omitempty" json:"hosts,omitempty"`
	Ingresses  []map[string]any     `yaml:"ingresses,omitempty" json:"ingresses,omitempty"`
	Routers    []map[string]any     `yaml:"routers,omitempty" json:"routers,omitempty"`
	SDs        []map[string]any     `yaml:"sds,omitempty" json:"sds,omitempty"`
	Recorders  []map[string]any     `yaml:"recorders,omitempty" json:"recorders,omitempty"`
	Rewriters  []map[string]any     `yaml:"rewriters,omitempty" json:"rewriters,omitempty"`
	P2Ps       []map[string]any     `yaml:"p2ps,omitempty" json:"p2ps,omitempty"`
	Caches     []map[string]any     `yaml:"caches,omitempty" json:"caches,omitempty"`
	Limiters   []map[string]any     `yaml:"limiters,omitempty" json:"limiters,omitempty"`
	CLimiters  []map[string]any     `yaml:"climiters,omitempty" json:"climiters,omitempty"`
	RLimiters  []map[string]any     `yaml:"rlimiters,omitempty" json:"rlimiters,omitempty"`
	Quotas     []map[string]any     `yaml:"quotas,omitempty" json:"quotas,omitempty"`
	Observers  []map[string]any     `yaml:"observers,omitempty" json:"observers,omitempty"`
	Loggers    []map[string]any     `yaml:"loggers,omitempty" json:"loggers,omitempty"`
	TLS        *GostTLSConfig       `yaml:"tls,omitempty" json:"tls,omitempty"`
	Log        *GostLogConfig       `yaml:"log,omitempty" json:"log,omitempty"`
	Profiling  *GostProfilingConfig `yaml:"profiling,omitempty" json:"profiling,omitempty"`
	API        *GostAPIConfig       `yaml:"api,omitempty" json:"api,omitempty"`
	Metrics    *GostMetricsConfig   `yaml:"metrics,omitempty" json:"metrics,omitempty"`
}

type GostLogConfig struct {
	Output string `yaml:"output,omitempty" json:"output,omitempty"`
	Level  string `yaml:"level,omitempty" json:"level,omitempty"`
	Format string `yaml:"format,omitempty" json:"format,omitempty"`
}

type GostProfilingConfig struct {
	Addr string `yaml:"addr" json:"addr"`
}

type GostMetricsConfig struct {
	Addr string          `yaml:"addr" json:"addr"`
	Path string          `yaml:"path,omitempty" json:"path,omitempty"`
	Auth *GostAuthConfig `yaml:"auth,omitempty" json:"auth,omitempty"`
}

type GostAPIConfig struct {
	Addr       string          `yaml:"addr" json:"addr"`
	PathPrefix string          `yaml:"pathPrefix,omitempty" json:"pathPrefix,omitempty"`
	AccessLog  bool            `yaml:"accesslog,omitempty" json:"accesslog,omitempty"`
	Auth       *GostAuthConfig `yaml:"auth,omitempty" json:"auth,omitempty"`
	Auther     string          `yaml:"auther,omitempty" json:"auther,omitempty"`
}

type GostAuthConfig struct {
	Username string `yaml:"username,omitempty" json:"username,omitempty"`
	Password string `yaml:"password,omitempty" json:"password,omitempty"`
}

type GostTLSOptions struct {
	MinVersion string   `yaml:"minVersion,omitempty" json:"minVersion,omitempty"`
	MaxVersion string   `yaml:"maxVersion,omitempty" json:"maxVersion,omitempty"`
	ALPN       []string `yaml:"alpn,omitempty" json:"alpn,omitempty"`
}

type GostTLSConfig struct {
	CertFile     string          `yaml:"certFile,omitempty" json:"certFile,omitempty"`
	KeyFile      string          `yaml:"keyFile,omitempty" json:"keyFile,omitempty"`
	CAFile       string          `yaml:"caFile,omitempty" json:"caFile,omitempty"`
	ServerName   string          `yaml:"serverName,omitempty" json:"serverName,omitempty"`
	Secure       bool            `yaml:"secure,omitempty" json:"secure,omitempty"`
	Validity     string          `yaml:"validity,omitempty" json:"validity,omitempty"`
	CommonName   string          `yaml:"commonName,omitempty" json:"commonName,omitempty"`
	Organization string          `yaml:"organization,omitempty" json:"organization,omitempty"`
	Options      *GostTLSOptions `yaml:"options,omitempty" json:"options,omitempty"`
}

type GostSelectorConfig struct {
	Strategy     string `yaml:"strategy" json:"strategy"`
	MaxFails     int    `yaml:"maxFails,omitempty" json:"maxFails,omitempty"`
	FailTimeout  string `yaml:"failTimeout,omitempty" json:"failTimeout,omitempty"`
	MaxLatency   string `yaml:"maxLatency,omitempty" json:"maxLatency,omitempty"`
	MaxParallel  int    `yaml:"maxParallel,omitempty" json:"maxParallel,omitempty"`
	ParallelMode string `yaml:"parallelMode,omitempty" json:"parallelMode,omitempty"`
}

type GostMatcherConfig struct {
	Rule     string `yaml:"rule,omitempty" json:"rule,omitempty"`
	Priority int    `yaml:"priority,omitempty" json:"priority,omitempty"`
}

type GostProbeConfig struct {
	Type           string            `yaml:"type" json:"type"`
	Addr           string            `yaml:"addr,omitempty" json:"addr,omitempty"`
	Interval       string            `yaml:"interval,omitempty" json:"interval,omitempty"`
	Timeout        string            `yaml:"timeout,omitempty" json:"timeout,omitempty"`
	HTTPPath       string            `yaml:"httpPath,omitempty" json:"httpPath,omitempty"`
	HTTPHost       string            `yaml:"httpHost,omitempty" json:"httpHost,omitempty"`
	HTTPHeaders    map[string]string `yaml:"httpHeaders,omitempty" json:"httpHeaders,omitempty"`
	ExpectedStatus int               `yaml:"expectedStatus,omitempty" json:"expectedStatus,omitempty"`
}

type GostHTTPURLRewrite struct {
	Match       string `yaml:"match" json:"match"`
	Replacement string `yaml:"replacement" json:"replacement"`
}

type GostHTTPBodyRewrite struct {
	Type        string `yaml:"type,omitempty" json:"type,omitempty"`
	Match       string `yaml:"match" json:"match"`
	Replacement string `yaml:"replacement" json:"replacement"`
}

type GostHTTPNodeConfig struct {
	Host                string                `yaml:"host,omitempty" json:"host,omitempty"`
	RequestHeader       map[string]string     `yaml:"requestHeader,omitempty" json:"requestHeader,omitempty"`
	ResponseHeader      map[string]string     `yaml:"responseHeader,omitempty" json:"responseHeader,omitempty"`
	RewriteURL          []GostHTTPURLRewrite  `yaml:"rewriteURL,omitempty" json:"rewriteURL,omitempty"`
	RewriteResponseBody []GostHTTPBodyRewrite `yaml:"rewriteResponseBody,omitempty" json:"rewriteResponseBody,omitempty"`
	FailCodes           string                `yaml:"failCodes,omitempty" json:"failCodes,omitempty"`
	Auth                *GostAuthConfig       `yaml:"auth,omitempty" json:"auth,omitempty"`
}

type GostForwardNodeConfig struct {
	Name     string              `yaml:"name,omitempty" json:"name,omitempty"`
	Addr     string              `yaml:"addr" json:"addr"`
	Network  string              `yaml:"network,omitempty" json:"network,omitempty"`
	Bypass   string              `yaml:"bypass,omitempty" json:"bypass,omitempty"`
	Matcher  *GostMatcherConfig  `yaml:"matcher,omitempty" json:"matcher,omitempty"`
	HTTP     *GostHTTPNodeConfig `yaml:"http,omitempty" json:"http,omitempty"`
	TLS      *GostTLSConfig      `yaml:"tls,omitempty" json:"tls,omitempty"`
	Probe    *GostProbeConfig    `yaml:"probe,omitempty" json:"probe,omitempty"`
	Metadata map[string]any      `yaml:"metadata,omitempty" json:"metadata,omitempty"`
}

type GostForwarderConfig struct {
	Hop      string                   `yaml:"hop,omitempty" json:"hop,omitempty"`
	Selector *GostSelectorConfig      `yaml:"selector,omitempty" json:"selector,omitempty"`
	Nodes    []*GostForwardNodeConfig `yaml:"nodes,omitempty" json:"nodes,omitempty"`
}

type GostRecorderRef struct {
	Name   string `yaml:"name" json:"name"`
	Record string `yaml:"record" json:"record"`
}

type GostServiceConfig struct {
	Name      string               `yaml:"name" json:"name"`
	Addr      string               `yaml:"addr,omitempty" json:"addr,omitempty"`
	Interface string               `yaml:"interface,omitempty" json:"interface,omitempty"`
	Admission string               `yaml:"admission,omitempty" json:"admission,omitempty"`
	Bypass    string               `yaml:"bypass,omitempty" json:"bypass,omitempty"`
	Resolver  string               `yaml:"resolver,omitempty" json:"resolver,omitempty"`
	Hosts     string               `yaml:"hosts,omitempty" json:"hosts,omitempty"`
	Limiter   string               `yaml:"limiter,omitempty" json:"limiter,omitempty"`
	CLimiter  string               `yaml:"climiter,omitempty" json:"climiter,omitempty"`
	RLimiter  string               `yaml:"rlimiter,omitempty" json:"rlimiter,omitempty"`
	Quotas    []string             `yaml:"quotas,omitempty" json:"quotas,omitempty"`
	Recorders []*GostRecorderRef   `yaml:"recorders,omitempty" json:"recorders,omitempty"`
	Cache     string               `yaml:"cache,omitempty" json:"cache,omitempty"`
	Observer  string               `yaml:"observer,omitempty" json:"observer,omitempty"`
	Metadata  map[string]any       `yaml:"metadata,omitempty" json:"metadata,omitempty"`
	Handler   *GostHandlerConfig   `yaml:"handler" json:"handler"`
	Listener  *GostListenerCfg     `yaml:"listener" json:"listener"`
	Forwarder *GostForwarderConfig `yaml:"forwarder,omitempty" json:"forwarder,omitempty"`
}

type GostHandlerConfig struct {
	Type     string          `yaml:"type" json:"type"`
	Chain    string          `yaml:"chain,omitempty" json:"chain,omitempty"`
	Retries  int             `yaml:"retries,omitempty" json:"retries,omitempty"`
	Auther   string          `yaml:"auther,omitempty" json:"auther,omitempty"`
	Auth     *GostAuthConfig `yaml:"auth,omitempty" json:"auth,omitempty"`
	TLS      *GostTLSConfig  `yaml:"tls,omitempty" json:"tls,omitempty"`
	Limiter  string          `yaml:"limiter,omitempty" json:"limiter,omitempty"`
	Observer string          `yaml:"observer,omitempty" json:"observer,omitempty"`
	Metadata map[string]any  `yaml:"metadata,omitempty" json:"metadata,omitempty"`
}

type GostListenerCfg struct {
	Type     string          `yaml:"type" json:"type"`
	Chain    string          `yaml:"chain,omitempty" json:"chain,omitempty"`
	Auther   string          `yaml:"auther,omitempty" json:"auther,omitempty"`
	Auth     *GostAuthConfig `yaml:"auth,omitempty" json:"auth,omitempty"`
	TLS      *GostTLSConfig  `yaml:"tls,omitempty" json:"tls,omitempty"`
	Metadata map[string]any  `yaml:"metadata,omitempty" json:"metadata,omitempty"`
}

type GostChainConfig struct {
	Name     string           `yaml:"name" json:"name"`
	Hops     []*GostHopConfig `yaml:"hops" json:"hops"`
	Metadata map[string]any   `yaml:"metadata,omitempty" json:"metadata,omitempty"`
}

type GostHopConfig struct {
	Name      string              `yaml:"name" json:"name"`
	Interface string              `yaml:"interface,omitempty" json:"interface,omitempty"`
	Selector  *GostSelectorConfig `yaml:"selector,omitempty" json:"selector,omitempty"`
	Bypass    string              `yaml:"bypass,omitempty" json:"bypass,omitempty"`
	Resolver  string              `yaml:"resolver,omitempty" json:"resolver,omitempty"`
	Hosts     string              `yaml:"hosts,omitempty" json:"hosts,omitempty"`
	Nodes     []*GostNodeConfig   `yaml:"nodes,omitempty" json:"nodes,omitempty"`
	Metadata  map[string]any      `yaml:"metadata,omitempty" json:"metadata,omitempty"`
}

type GostNodeConfig struct {
	Name      string               `yaml:"name" json:"name"`
	Addr      string               `yaml:"addr,omitempty" json:"addr,omitempty"`
	Network   string               `yaml:"network,omitempty" json:"network,omitempty"`
	Bypass    string               `yaml:"bypass,omitempty" json:"bypass,omitempty"`
	Resolver  string               `yaml:"resolver,omitempty" json:"resolver,omitempty"`
	Hosts     string               `yaml:"hosts,omitempty" json:"hosts,omitempty"`
	Matcher   *GostMatcherConfig   `yaml:"matcher,omitempty" json:"matcher,omitempty"`
	HTTP      *GostHTTPNodeConfig  `yaml:"http,omitempty" json:"http,omitempty"`
	TLS       *GostTLSConfig       `yaml:"tls,omitempty" json:"tls,omitempty"`
	Probe     *GostProbeConfig     `yaml:"probe,omitempty" json:"probe,omitempty"`
	Connector *GostConnectorConfig `yaml:"connector,omitempty" json:"connector,omitempty"`
	Dialer    *GostDialerConfig    `yaml:"dialer,omitempty" json:"dialer,omitempty"`
	Metadata  map[string]any       `yaml:"metadata,omitempty" json:"metadata,omitempty"`
}

type GostConnectorConfig struct {
	Type     string          `yaml:"type" json:"type"`
	Auth     *GostAuthConfig `yaml:"auth,omitempty" json:"auth,omitempty"`
	TLS      *GostTLSConfig  `yaml:"tls,omitempty" json:"tls,omitempty"`
	Metadata map[string]any  `yaml:"metadata,omitempty" json:"metadata,omitempty"`
}

type GostDialerConfig struct {
	Type     string          `yaml:"type" json:"type"`
	Auth     *GostAuthConfig `yaml:"auth,omitempty" json:"auth,omitempty"`
	TLS      *GostTLSConfig  `yaml:"tls,omitempty" json:"tls,omitempty"`
	Metadata map[string]any  `yaml:"metadata,omitempty" json:"metadata,omitempty"`
}

// GenerateOptions controls how a GOST v3 YAML configuration is generated.
type GenerateOptions struct {
	MaskSensitive      bool
	LogLevel           string
	APIAddr            string
	APIUser            string
	APIPassword        string
	MetricsAddr        string
	PprofAddr          string
	OverrideSocks5Addr string
	OverrideHTTPAddr   string
	DisableHTTP        bool
	DisableSocks5      bool
	SkipChainListeners bool // When chain is only referenced as outbound by custom Services
}

// ChainBundle groups a ProxyChain with its ordered decrypted nodes and a full decrypted node lookup map (for multi-node hop groups).
type ChainBundle struct {
	Chain        *models.ProxyChain
	OrderedNodes []*models.DecryptedNode
	NodePool     map[uint]*models.DecryptedNode
	ExposeLocal  bool
}

// UnifiedBuildInput holds all active workspace objects to compile into a single full-featured GOST v3 runtime config.
type UnifiedBuildInput struct {
	Chains     []ChainBundle
	Services   []*models.DecryptedGostService
	Governance []models.GovernanceResource
	CertMap    map[uint]models.TLSCertificate
	Options    GenerateOptions
}

// GenerateChainConfig builds a complete, validated GOST v3 configuration from an ordered list of decrypted nodes.
func GenerateChainConfig(chain *models.ProxyChain, orderedNodes []*models.DecryptedNode, opts GenerateOptions) (*GostV3Config, []string, error) {
	if chain == nil {
		return nil, nil, errors.New("proxy chain cannot be nil")
	}
	if len(orderedNodes) == 0 {
		return nil, nil, errors.New("代理链至少需要包含 1 个节点")
	}

	pool := make(map[uint]*models.DecryptedNode, len(orderedNodes))
	for _, dn := range orderedNodes {
		if dn != nil {
			pool[dn.ID] = dn
		}
	}

	return GenerateUnifiedWorkspaceConfig(UnifiedBuildInput{
		Chains: []ChainBundle{
			{
				Chain:        chain,
				OrderedNodes: orderedNodes,
				NodePool:     pool,
				ExposeLocal:  !opts.SkipChainListeners,
			},
		},
		Options: opts,
	})
}

// GenerateUnifiedWorkspaceConfig compiles multiple ProxyChains, custom GostServices, Governance rules, and TLS Certs into one standard GOST v3 config.
func GenerateUnifiedWorkspaceConfig(in UnifiedBuildInput) (*GostV3Config, []string, error) {
	opts := in.Options
	var createdKeyFiles []string

	logLevel := strings.ToLower(strings.TrimSpace(opts.LogLevel))
	if logLevel == "" {
		logLevel = "info"
	}

	var services []*GostServiceConfig
	var chains []*GostChainConfig
	var hops []*GostHopConfig

	chainIDToName := make(map[uint]string)
	usedHopNames := make(map[string]bool)

	// 1. Compile all referenced or active ProxyChains
	for cIdx, bundle := range in.Chains {
		ch := bundle.Chain
		if ch == nil {
			continue
		}
		chainName := fmt.Sprintf("chain-%d", ch.ID)
		if ch.ID == 0 {
			chainName = fmt.Sprintf("chain-ephemeral-%d", cIdx)
		}
		chainIDToName[ch.ID] = chainName

		var hopRefs []*GostHopConfig

		// Check if multi-node hop groups are defined
		var hopGroups []models.HopGroupDefinition
		if strings.TrimSpace(ch.HopGroupsJSON) != "" {
			_ = json.Unmarshal([]byte(ch.HopGroupsJSON), &hopGroups)
		}

		if len(hopGroups) > 0 && len(bundle.NodePool) > 0 {
			for gIdx, grp := range hopGroups {
				if len(grp.NodeIDs) == 0 {
					continue
				}
				hopName := fmt.Sprintf("c%d-hop-%d", ch.ID, gIdx+1)
				if ch.ID == 0 {
					hopName = fmt.Sprintf("hop-%d", gIdx+1)
				}
				var hopNodes []*GostNodeConfig
				for _, nid := range grp.NodeIDs {
					dn, ok := bundle.NodePool[nid]
					if !ok || dn == nil {
						continue
					}
					nodeCfg, kf, err := buildGostNodeConfig(gIdx+1, dn, in.CertMap, opts.MaskSensitive)
					if err != nil {
						return nil, createdKeyFiles, fmt.Errorf("构建第 %d 跳节点 [%s] 配置失败: %w", gIdx+1, dn.Name, err)
					}
					if kf != "" {
						createdKeyFiles = append(createdKeyFiles, kf)
					}
					hopNodes = append(hopNodes, nodeCfg)
				}
				if len(hopNodes) == 0 {
					continue
				}

				var sel *GostSelectorConfig
				strategy := strings.TrimSpace(grp.Strategy)
				if strategy == "" {
					strategy = ch.SelectorStrategy
				}
				if len(hopNodes) > 1 || (strategy != "" && strategy != "round") {
					if strategy == "" {
						strategy = "round"
					}
					maxFails := grp.MaxFails
					if maxFails <= 0 {
						maxFails = ch.MaxFails
					}
					if maxFails <= 0 {
						maxFails = 1
					}
					failTO := grp.FailTimeoutSec
					if failTO <= 0 {
						failTO = ch.FailTimeoutSec
					}
					if failTO <= 0 {
						failTO = 30
					}
					sel = &GostSelectorConfig{
						Strategy:    strategy,
						MaxFails:    maxFails,
						FailTimeout: fmt.Sprintf("%ds", failTO),
						MaxParallel: grp.MaxParallel,
					}
					if grp.MaxLatencyMs > 0 {
						sel.MaxLatency = fmt.Sprintf("%dms", grp.MaxLatencyMs)
					} else if ch.MaxLatencyMs > 0 {
						sel.MaxLatency = fmt.Sprintf("%dms", ch.MaxLatencyMs)
					}
				}

				hopDef := &GostHopConfig{
					Name:      hopName,
					Interface: strings.TrimSpace(grp.Interface),
					Selector:  sel,
					Bypass:    strings.TrimSpace(grp.Bypass),
					Resolver:  strings.TrimSpace(grp.Resolver),
					Hosts:     strings.TrimSpace(grp.Hosts),
					Nodes:     hopNodes,
				}
				if !usedHopNames[hopName] {
					usedHopNames[hopName] = true
					hops = append(hops, hopDef)
				}
				hopRefs = append(hopRefs, &GostHopConfig{Name: hopName})
			}
		} else {
			for idx, dn := range bundle.OrderedNodes {
				if dn == nil {
					continue
				}
				hopName := fmt.Sprintf("hop-%d", idx+1)
				if len(in.Chains) > 1 && ch.ID > 0 {
					hopName = fmt.Sprintf("c%d-hop-%d", ch.ID, idx+1)
				}
				nodeCfg, keyFile, err := buildGostNodeConfig(idx+1, dn, in.CertMap, opts.MaskSensitive)
				if err != nil {
					return nil, createdKeyFiles, fmt.Errorf("构建第 %d 跳节点 [%s] 配置失败: %w", idx+1, dn.Name, err)
				}
				if keyFile != "" {
					createdKeyFiles = append(createdKeyFiles, keyFile)
				}
				hops = append(hops, &GostHopConfig{
					Name:  hopName,
					Nodes: []*GostNodeConfig{nodeCfg},
				})
				hopRefs = append(hopRefs, &GostHopConfig{
					Name: hopName,
				})
			}
		}

		if len(hopRefs) > 0 {
			chains = append(chains, &GostChainConfig{
				Name: chainName,
				Hops: hopRefs,
			})
		}

		// Local listeners for this ProxyChain when ExposeLocal is true
		if bundle.ExposeLocal && strings.ToLower(ch.LocalProtocol) != "none" {
			enableSocks5 := ch.EnableSOCKS5 && !opts.DisableSocks5
			enableHTTP := ch.EnableHTTP && !opts.DisableHTTP
			if !enableSocks5 && !enableHTTP && opts.OverrideSocks5Addr == "" && opts.OverrideHTTPAddr == "" {
				enableSocks5 = true
			}

			svcSuffix := ""
			if len(in.Chains) > 1 && ch.ID > 0 {
				svcSuffix = fmt.Sprintf("-%d", ch.ID)
			}

			if enableSocks5 || opts.OverrideSocks5Addr != "" {
				socksAddr := opts.OverrideSocks5Addr
				if socksAddr == "" {
					host := strings.TrimSpace(ch.LocalHost)
					if host == "" {
						host = "127.0.0.1"
					}
					port := ch.LocalPort
					if port <= 0 {
						port = 1080
					}
					socksAddr = net.JoinHostPort(host, strconv.Itoa(port))
				}
				handlerType := "socks5"
				if strings.EqualFold(ch.LocalProtocol, "auto") {
					handlerType = "auto"
				}
				services = append(services, &GostServiceConfig{
					Name:      "local-socks5" + svcSuffix,
					Addr:      socksAddr,
					Interface: strings.TrimSpace(ch.Interface),
					Admission: strings.TrimSpace(ch.BindAdmission),
					Bypass:    strings.TrimSpace(ch.BindBypass),
					Resolver:  strings.TrimSpace(ch.BindResolver),
					Hosts:     strings.TrimSpace(ch.BindHosts),
					Limiter:   strings.TrimSpace(ch.BindLimiter),
					Metadata: map[string]any{
						"enableStats": true,
					},
					Handler: &GostHandlerConfig{
						Type:   handlerType,
						Chain:  chainName,
						Auther: strings.TrimSpace(ch.BindAuther),
						Metadata: map[string]any{
							"udp": true,
						},
					},
					Listener: &GostListenerCfg{
						Type: "tcp",
					},
				})
			}

			if (enableHTTP || opts.OverrideHTTPAddr != "") && !strings.EqualFold(ch.LocalProtocol, "auto") {
				httpAddr := opts.OverrideHTTPAddr
				if httpAddr == "" {
					host := strings.TrimSpace(ch.HTTPHost)
					if host == "" {
						host = "127.0.0.1"
					}
					port := ch.HTTPPort
					if port <= 0 {
						port = 8080
					}
					httpAddr = net.JoinHostPort(host, strconv.Itoa(port))
				}
				services = append(services, &GostServiceConfig{
					Name:      "local-http" + svcSuffix,
					Addr:      httpAddr,
					Interface: strings.TrimSpace(ch.Interface),
					Admission: strings.TrimSpace(ch.BindAdmission),
					Bypass:    strings.TrimSpace(ch.BindBypass),
					Resolver:  strings.TrimSpace(ch.BindResolver),
					Hosts:     strings.TrimSpace(ch.BindHosts),
					Limiter:   strings.TrimSpace(ch.BindLimiter),
					Metadata: map[string]any{
						"enableStats": true,
					},
					Handler: &GostHandlerConfig{
						Type:   "http",
						Chain:  chainName,
						Auther: strings.TrimSpace(ch.BindAuther),
					},
					Listener: &GostListenerCfg{
						Type: "tcp",
					},
				})
			}
		}
	}

	// 2. Compile all custom GostServices (-L services: proxy servers, port forwards, reverse tunnels, file server, DNS, TUN/TAP, etc.)
	for _, dsvc := range in.Services {
		if dsvc == nil {
			continue
		}
		gsvc, err := buildGostServiceConfig(dsvc, chainIDToName, in.CertMap, opts.MaskSensitive)
		if err != nil {
			return nil, createdKeyFiles, fmt.Errorf("构建服务 [%s] 配置失败: %w", dsvc.Name, err)
		}
		services = append(services, gsvc)
	}

	if len(services) == 0 {
		return nil, createdKeyFiles, errors.New("当前没有可运行的监听服务或代理链，请先启用至少一个服务或选择一条代理链")
	}

	cfg := &GostV3Config{
		Services: services,
		Chains:   chains,
		Hops:     hops,
		Log: &GostLogConfig{
			Output: "stdout",
			Level:  logLevel,
			Format: "json",
		},
	}

	// 3. Compile all enabled Governance Resources (Authers, Admissions, Bypasses, Resolvers, Hosts, Ingresses, Routers, Limiters, Quotas, Caches, Recorders, Plugins...)
	for _, gov := range in.Governance {
		if !gov.Enabled || strings.TrimSpace(gov.ConfigJSON) == "" {
			continue
		}
		var obj map[string]any
		if err := json.Unmarshal([]byte(gov.ConfigJSON), &obj); err != nil {
			continue
		}
		obj["name"] = gov.Name
		if opts.MaskSensitive {
			maskMapSecrets(obj)
		}
		switch strings.ToLower(strings.TrimSpace(gov.Kind)) {
		case models.GovKindAuther:
			cfg.Authers = append(cfg.Authers, obj)
		case models.GovKindAdmission:
			cfg.Admissions = append(cfg.Admissions, obj)
		case models.GovKindBypass:
			cfg.Bypasses = append(cfg.Bypasses, obj)
		case models.GovKindResolver:
			cfg.Resolvers = append(cfg.Resolvers, obj)
		case models.GovKindHosts:
			cfg.Hosts = append(cfg.Hosts, obj)
		case models.GovKindIngress:
			cfg.Ingresses = append(cfg.Ingresses, obj)
		case models.GovKindRouter:
			cfg.Routers = append(cfg.Routers, obj)
		case models.GovKindLimiter:
			cfg.Limiters = append(cfg.Limiters, obj)
		case models.GovKindCLimiter:
			cfg.CLimiters = append(cfg.CLimiters, obj)
		case models.GovKindRLimiter:
			cfg.RLimiters = append(cfg.RLimiters, obj)
		case models.GovKindQuota:
			cfg.Quotas = append(cfg.Quotas, obj)
		case models.GovKindRecorder:
			cfg.Recorders = append(cfg.Recorders, obj)
		case models.GovKindCache:
			cfg.Caches = append(cfg.Caches, obj)
		case models.GovKindObserver:
			cfg.Observers = append(cfg.Observers, obj)
		case models.GovKindSD:
			cfg.SDs = append(cfg.SDs, obj)
		case models.GovKindRewriter:
			cfg.Rewriters = append(cfg.Rewriters, obj)
		case models.GovKindP2P:
			cfg.P2Ps = append(cfg.P2Ps, obj)
		case models.GovKindLogger:
			cfg.Loggers = append(cfg.Loggers, obj)
		}
	}

	if opts.APIAddr != "" {
		apiCfg := &GostAPIConfig{
			Addr:      opts.APIAddr,
			AccessLog: false,
		}
		if opts.APIUser != "" {
			pwd := opts.APIPassword
			if opts.MaskSensitive && pwd != "" {
				pwd = MaskedPlaceholder
			}
			apiCfg.Auth = &GostAuthConfig{
				Username: opts.APIUser,
				Password: pwd,
			}
		}
		cfg.API = apiCfg
	}

	if strings.TrimSpace(opts.MetricsAddr) != "" {
		cfg.Metrics = &GostMetricsConfig{
			Addr: strings.TrimSpace(opts.MetricsAddr),
			Path: "/metrics",
		}
	}
	if strings.TrimSpace(opts.PprofAddr) != "" {
		cfg.Profiling = &GostProfilingConfig{
			Addr: strings.TrimSpace(opts.PprofAddr),
		}
	}

	return cfg, createdKeyFiles, nil
}

func buildGostServiceConfig(dsvc *models.DecryptedGostService, chainIDToName map[uint]string, certMap map[uint]models.TLSCertificate, maskSensitive bool) (*GostServiceConfig, error) {
	name := strings.TrimSpace(dsvc.Name)
	if name == "" {
		name = fmt.Sprintf("svc-%d", dsvc.ID)
	}
	handlerType := strings.ToLower(strings.TrimSpace(dsvc.HandlerType))
	if handlerType == "" {
		handlerType = "auto"
	}
	listenerType := strings.ToLower(strings.TrimSpace(dsvc.ListenerType))
	if listenerType == "" {
		listenerType = "tcp"
	}

	addr := strings.TrimSpace(dsvc.Addr)
	if addr == "" {
		switch handlerType {
		case "tun", "tungo", "tap", "router":
			addr = ":0"
		default:
			addr = ":1080"
		}
	}

	// Resolve bound chain name
	chainRef := strings.TrimSpace(dsvc.CustomChainName)
	if dsvc.ChainID > 0 {
		if cname, ok := chainIDToName[dsvc.ChainID]; ok {
			chainRef = cname
		} else {
			chainRef = fmt.Sprintf("chain-%d", dsvc.ChainID)
		}
	}

	// Auth config
	var authCfg *GostAuthConfig
	pwd := dsvc.PlainPassword
	if maskSensitive && pwd != "" {
		pwd = MaskedPlaceholder
	}
	if handlerType == "ss" || handlerType == "ssu" {
		cipher := strings.TrimSpace(dsvc.SSCipher)
		if cipher == "" {
			cipher = strings.TrimSpace(dsvc.AuthUsername)
		}
		if cipher == "" {
			cipher = "aes-256-gcm"
		}
		authCfg = &GostAuthConfig{
			Username: cipher,
			Password: pwd,
		}
	} else if strings.TrimSpace(dsvc.AuthUsername) != "" || pwd != "" {
		authCfg = &GostAuthConfig{
			Username: strings.TrimSpace(dsvc.AuthUsername),
			Password: pwd,
		}
	}

	// TLS config for listener/handler
	var tlsCfg *GostTLSConfig
	tlsMode := strings.ToLower(strings.TrimSpace(dsvc.TLSMode))
	if tlsMode == "cert_id" && dsvc.CertID > 0 && certMap != nil {
		if cert, ok := certMap[dsvc.CertID]; ok {
			tlsCfg = &GostTLSConfig{
				CertFile:   cert.CertFile,
				KeyFile:    cert.KeyFile,
				ServerName: strings.TrimSpace(dsvc.TLSServerName),
			}
		}
	} else if tlsMode == "custom" && strings.TrimSpace(dsvc.TLSCertFile) != "" {
		tlsCfg = &GostTLSConfig{
			CertFile:   strings.TrimSpace(dsvc.TLSCertFile),
			KeyFile:    strings.TrimSpace(dsvc.TLSKeyFile),
			CAFile:     strings.TrimSpace(dsvc.TLSCAFile),
			ServerName: strings.TrimSpace(dsvc.TLSServerName),
		}
	} else if tlsMode == "auto" {
		tlsCfg = &GostTLSConfig{
			CommonName: strings.TrimSpace(dsvc.TLSServerName),
			Validity:   "8760h",
		}
	}
	if tlsCfg != nil && strings.TrimSpace(dsvc.TLSALPN) != "" {
		var alpns []string
		for _, p := range strings.Split(dsvc.TLSALPN, ",") {
			if p = strings.TrimSpace(p); p != "" {
				alpns = append(alpns, p)
			}
		}
		if len(alpns) > 0 {
			tlsCfg.Options = &GostTLSOptions{ALPN: alpns}
		}
	}

	svcMeta := parseJSONMetadata(dsvc.ServiceMetadataJSON)
	if dsvc.EnableStats {
		svcMeta["enableStats"] = true
	}

	handlerMeta := parseJSONMetadata(dsvc.HandlerMetadataJSON)
	listenerMeta := parseJSONMetadata(dsvc.ListenerMetadataJSON)

	// Populate rich visual helper fields into GOST metadata
	switch handlerType {
	case "socks5", "auto":
		if dsvc.EnableUDP {
			handlerMeta["udp"] = true
		}
		if dsvc.EnableBind {
			handlerMeta["bind"] = true
		}
	case "relay":
		if dsvc.EnableBind {
			handlerMeta["bind"] = true
		}
	case "file":
		if strings.TrimSpace(dsvc.FileDir) != "" {
			handlerMeta["file.dir"] = strings.TrimSpace(dsvc.FileDir)
		}
		if dsvc.FileEnableUpload {
			handlerMeta["file.put"] = true
		}
	case "dns":
		if strings.TrimSpace(dsvc.DNSUpstreams) != "" {
			handlerMeta["dns"] = strings.TrimSpace(dsvc.DNSUpstreams)
		}
		if strings.TrimSpace(dsvc.DNSTTL) != "" {
			handlerMeta["ttl"] = strings.TrimSpace(dsvc.DNSTTL)
		}
	case "tunnel":
		if strings.TrimSpace(dsvc.TunnelEntrypoint) != "" {
			handlerMeta["entrypoint"] = strings.TrimSpace(dsvc.TunnelEntrypoint)
		}
		if strings.TrimSpace(dsvc.TunnelIngress) != "" {
			handlerMeta["ingress"] = strings.TrimSpace(dsvc.TunnelIngress)
		}
		handlerMeta["tunnel.direct"] = dsvc.TunnelDirect
	}

	switch listenerType {
	case "ws", "wss", "mws", "mwss":
		if strings.TrimSpace(dsvc.TransportPath) != "" {
			listenerMeta["path"] = strings.TrimSpace(dsvc.TransportPath)
		}
		if strings.TrimSpace(dsvc.TransportHost) != "" {
			listenerMeta["host"] = strings.TrimSpace(dsvc.TransportHost)
		}
	case "grpc", "h2", "h2c", "http2", "pht", "wt":
		if strings.TrimSpace(dsvc.TransportPath) != "" {
			listenerMeta["path"] = strings.TrimSpace(dsvc.TransportPath)
		}
	case "tun", "tungo", "tap":
		if strings.TrimSpace(dsvc.TunName) != "" {
			listenerMeta["name"] = strings.TrimSpace(dsvc.TunName)
		}
		if strings.TrimSpace(dsvc.TunNet) != "" {
			listenerMeta["net"] = strings.TrimSpace(dsvc.TunNet)
		}
		if dsvc.TunMTU > 0 {
			listenerMeta["mtu"] = dsvc.TunMTU
		}
		if strings.TrimSpace(dsvc.TunGateway) != "" {
			listenerMeta["gw"] = strings.TrimSpace(dsvc.TunGateway)
		}
		if strings.TrimSpace(dsvc.TunRoutes) != "" {
			listenerMeta["routes"] = strings.TrimSpace(dsvc.TunRoutes)
		}
		if strings.TrimSpace(dsvc.TunDNS) != "" {
			listenerMeta["dns"] = strings.TrimSpace(dsvc.TunDNS)
		}
	}

	// For rtcp / rudp / runix: the chain belongs on Listener so GOST binds the port on the remote node!
	handlerChain := chainRef
	listenerChain := ""
	if listenerType == "rtcp" || listenerType == "rudp" || listenerType == "runix" {
		listenerChain = chainRef
		handlerChain = ""
	}

	// Forwarder targets (for tcp, udp, rtcp, rudp, http reverse proxy, sni, serial, etc.)
	var forwarder *GostForwarderConfig
	if strings.TrimSpace(dsvc.ForwardTargetsJSON) != "" {
		var targets []models.ForwardTargetItem
		if err := json.Unmarshal([]byte(dsvc.ForwardTargetsJSON), &targets); err == nil && len(targets) > 0 {
			var fNodes []*GostForwardNodeConfig
			for idx, t := range targets {
				tAddr := strings.TrimSpace(t.Addr)
				if tAddr == "" {
					continue
				}
				tName := strings.TrimSpace(t.Name)
				if tName == "" {
					tName = fmt.Sprintf("target-%d", idx+1)
				}
				fn := &GostForwardNodeConfig{
					Name:    tName,
					Addr:    tAddr,
					Network: strings.TrimSpace(t.Network),
					Bypass:  strings.TrimSpace(t.Bypass),
				}
				if strings.TrimSpace(t.MatcherRule) != "" {
					fn.Matcher = &GostMatcherConfig{
						Rule:     strings.TrimSpace(t.MatcherRule),
						Priority: t.MatcherPriority,
					}
				}
				if t.HTTPHost != "" || len(t.RequestHeaders) > 0 || len(t.ResponseHeaders) > 0 || len(t.URLRewrites) > 0 || len(t.BodyRewrites) > 0 || t.FailCodes != "" {
					httpCfg := &GostHTTPNodeConfig{
						Host:           strings.TrimSpace(t.HTTPHost),
						RequestHeader:  t.RequestHeaders,
						ResponseHeader: t.ResponseHeaders,
						FailCodes:      strings.TrimSpace(t.FailCodes),
					}
					for _, rw := range t.URLRewrites {
						if rw.Match != "" {
							httpCfg.RewriteURL = append(httpCfg.RewriteURL, GostHTTPURLRewrite{
								Match:       rw.Match,
								Replacement: rw.Replacement,
							})
						}
					}
					for _, brw := range t.BodyRewrites {
						if brw.Match != "" {
							httpCfg.RewriteResponseBody = append(httpCfg.RewriteResponseBody, GostHTTPBodyRewrite{
								Type:        brw.Type,
								Match:       brw.Match,
								Replacement: brw.Replacement,
							})
						}
					}
					fn.HTTP = httpCfg
				}
				if t.TLSEnabled {
					fn.TLS = &GostTLSConfig{
						ServerName: strings.TrimSpace(t.TLSServerName),
						Secure:     t.TLSSecure,
					}
				}
				if strings.TrimSpace(t.ProbeType) != "" {
					interval := strings.TrimSpace(t.ProbeInterval)
					if interval == "" {
						interval = "10s"
					}
					timeout := strings.TrimSpace(t.ProbeTimeout)
					if timeout == "" {
						timeout = "3s"
					}
					fn.Probe = &GostProbeConfig{
						Type:     strings.TrimSpace(t.ProbeType),
						Addr:     strings.TrimSpace(t.ProbeAddr),
						Interval: interval,
						Timeout:  timeout,
						HTTPPath: strings.TrimSpace(t.ProbeHTTPPath),
					}
				}
				fNodes = append(fNodes, fn)
			}

			if len(fNodes) > 0 {
				var sel *GostSelectorConfig
				strat := strings.TrimSpace(dsvc.ForwardStrategy)
				if len(fNodes) > 1 || (strat != "" && strat != "round") {
					if strat == "" {
						strat = "round"
					}
					maxFails := dsvc.ForwardMaxFails
					if maxFails <= 0 {
						maxFails = 1
					}
					failTO := strings.TrimSpace(dsvc.ForwardFailTimeout)
					if failTO == "" {
						failTO = "30s"
					}
					sel = &GostSelectorConfig{
						Strategy:    strat,
						MaxFails:    maxFails,
						FailTimeout: failTO,
					}
				}
				forwarder = &GostForwarderConfig{
					Selector: sel,
					Nodes:    fNodes,
				}
			}
		}
	}

	var quotas []string
	for _, q := range strings.Split(dsvc.Quotas, ",") {
		if q = strings.TrimSpace(q); q != "" {
			quotas = append(quotas, q)
		}
	}

	var recorders []*GostRecorderRef
	if strings.TrimSpace(dsvc.RecorderName) != "" {
		recType := strings.TrimSpace(dsvc.RecorderRecord)
		if recType == "" {
			recType = "recorder.service.request"
		}
		recorders = append(recorders, &GostRecorderRef{
			Name:   strings.TrimSpace(dsvc.RecorderName),
			Record: recType,
		})
	}

	if len(handlerMeta) == 0 {
		handlerMeta = nil
	}
	if len(listenerMeta) == 0 {
		listenerMeta = nil
	}
	if len(svcMeta) == 0 {
		svcMeta = nil
	}

	return &GostServiceConfig{
		Name:      name,
		Addr:      addr,
		Interface: strings.TrimSpace(dsvc.Interface),
		Admission: strings.TrimSpace(dsvc.Admission),
		Bypass:    strings.TrimSpace(dsvc.Bypass),
		Resolver:  strings.TrimSpace(dsvc.Resolver),
		Hosts:     strings.TrimSpace(dsvc.Hosts),
		Limiter:   strings.TrimSpace(dsvc.Limiter),
		CLimiter:  strings.TrimSpace(dsvc.CLimiter),
		RLimiter:  strings.TrimSpace(dsvc.RLimiter),
		Quotas:    quotas,
		Recorders: recorders,
		Cache:     strings.TrimSpace(dsvc.Cache),
		Observer:  strings.TrimSpace(dsvc.Observer),
		Metadata:  svcMeta,
		Handler: &GostHandlerConfig{
			Type:     handlerType,
			Chain:    handlerChain,
			Retries:  dsvc.Retries,
			Auther:   strings.TrimSpace(dsvc.AutherName),
			Auth:     authCfg,
			TLS:      tlsCfg,
			Metadata: handlerMeta,
		},
		Listener: &GostListenerCfg{
			Type:     listenerType,
			Chain:    listenerChain,
			TLS:      tlsCfg,
			Metadata: listenerMeta,
		},
		Forwarder: forwarder,
	}, nil
}

func buildGostNodeConfig(hopIndex int, dn *models.DecryptedNode, certMap map[uint]models.TLSCertificate, maskSensitive bool) (*GostNodeConfig, string, error) {
	host := strings.TrimSpace(dn.Host)
	if host == "" {
		return nil, "", errors.New("节点地址不能为空")
	}
	if dn.Port <= 0 || dn.Port > 65535 {
		return nil, "", fmt.Errorf("无效端口号: %d", dn.Port)
	}

	addr := net.JoinHostPort(host, strconv.Itoa(dn.Port))
	safeName := sanitizeIdentifier(fmt.Sprintf("hop%d-node%d-%s", hopIndex, dn.ID, dn.Name))

	proto := strings.ToLower(strings.TrimSpace(dn.Protocol))
	pwd := dn.PlainPassword
	if maskSensitive && pwd != "" {
		pwd = MaskedPlaceholder
	}

	// Determine connector & dialer types from either explicit selection or high-level Protocol preset
	connType := strings.ToLower(strings.TrimSpace(dn.ConnectorType))
	dialType := strings.ToLower(strings.TrimSpace(dn.DialerType))

	switch proto {
	case models.ProtocolSOCKS5, "socks":
		if connType == "" {
			connType = "socks5"
		}
		if dialType == "" {
			dialType = "tcp"
		}
	case models.ProtocolSOCKS4:
		if connType == "" {
			connType = "socks4"
		}
		if dialType == "" {
			dialType = "tcp"
		}
	case models.ProtocolHTTP, "http_connect", "http-connect":
		if connType == "" {
			connType = "http"
		}
		if dialType == "" {
			dialType = "tcp"
		}
	case models.ProtocolHTTPS, "https_connect", "https-connect":
		if connType == "" {
			connType = "http"
		}
		if dialType == "" {
			dialType = "tls"
		}
	case models.ProtocolHTTP2:
		if connType == "" {
			connType = "http2"
		}
		if dialType == "" {
			dialType = "http2"
		}
	case models.ProtocolSS:
		if connType == "" {
			connType = "ss"
		}
		if dialType == "" {
			dialType = "tcp"
		}
	case models.ProtocolSSU:
		if connType == "" {
			connType = "ssu"
		}
		if dialType == "" {
			dialType = "udp"
		}
	case models.ProtocolRelay:
		if connType == "" {
			connType = "relay"
		}
		if dialType == "" {
			dialType = "tls"
		}
	case models.ProtocolSNI:
		if connType == "" {
			connType = "sni"
		}
		if dialType == "" {
			dialType = "tcp"
		}
	case models.ProtocolTunnel:
		if connType == "" {
			connType = "tunnel"
		}
		if dialType == "" {
			dialType = "tls"
		}
	case models.ProtocolMASQUE:
		if connType == "" {
			connType = "masque"
		}
		if dialType == "" {
			dialType = "masque"
		}
	case models.ProtocolForward:
		if connType == "" {
			connType = "forward"
		}
		if dialType == "" {
			dialType = "tcp"
		}
	case models.ProtocolDirect:
		if connType == "" {
			connType = "direct"
		}
		if dialType == "" {
			dialType = "direct"
		}
	case models.ProtocolSSH, "sshd":
		if strings.EqualFold(dn.SSHMode, models.SSHModeGostSSH) {
			if connType == "" {
				connType = "socks5"
			}
			dialType = "ssh"
		} else {
			connType = "sshd"
			dialType = "sshd"
		}
	case models.ProtocolCustom:
		if connType == "" {
			connType = "socks5"
		}
		if dialType == "" {
			dialType = "tcp"
		}
	default:
		if connType == "" {
			return nil, "", fmt.Errorf("不支持的节点协议类型: %s", dn.Protocol)
		}
		if dialType == "" {
			dialType = "tcp"
		}
	}

	connMeta := map[string]any{}
	dialMeta := map[string]any{}
	extraMeta := parseJSONMetadata(dn.ExtraMetadataJSON)
	for k, v := range extraMeta {
		dialMeta[k] = v
	}

	var connAuth *GostAuthConfig
	var dialAuth *GostAuthConfig
	var createdKeyPath string

	// Handle SSH / SSHD credentials & keys
	if dialType == "sshd" || dialType == "ssh" || connType == "sshd" {
		if strings.TrimSpace(dn.Username) == "" {
			return nil, "", errors.New("SSH 节点必须填写用户名")
		}
		if dn.PlainPassword == "" && strings.TrimSpace(dn.PlainPrivateKey) == "" {
			return nil, "", errors.New("SSH 节点必须配置密码或 SSH 私钥")
		}
		dialMeta["handshakeTimeout"] = "12s"
		dialMeta["keepalive"] = true
		dialMeta["keepalive.interval"] = "30s"
		dialMeta["keepalive.timeout"] = "10s"
		dialMeta["keepalive.retries"] = 3

		if hk := strings.TrimSpace(dn.HostKey); hk != "" {
			dialMeta["hostKey"] = hk
			dialMeta["insecureSkipHostKeyVerify"] = false
		} else {
			dialMeta["insecureSkipHostKeyVerify"] = true
		}

		if strings.TrimSpace(dn.PlainPrivateKey) != "" {
			if maskSensitive {
				dialMeta["privateKeyFile"] = MaskedKeyFile
			} else {
				kp, err := security.WriteRuntimePrivateKey(dn.ID, dn.PlainPrivateKey)
				if err != nil {
					return nil, "", err
				}
				createdKeyPath = kp
				dialMeta["privateKeyFile"] = kp
			}
			if dn.PlainPassphrase != "" {
				if maskSensitive {
					dialMeta["passphrase"] = MaskedPlaceholder
				} else {
					dialMeta["passphrase"] = dn.PlainPassphrase
				}
			}
		}

		dialAuth = &GostAuthConfig{
			Username: strings.TrimSpace(dn.Username),
			Password: pwd,
		}
		if connType == "socks5" {
			connMeta["notls"] = true
			connMeta["timeout"] = "10s"
		}
	} else if connType == "ss" || connType == "ssu" {
		cipher := strings.TrimSpace(dn.Cipher)
		if cipher == "" {
			cipher = strings.TrimSpace(dn.Username)
		}
		if cipher == "" {
			cipher = "aes-256-gcm"
		}
		connAuth = &GostAuthConfig{
			Username: cipher,
			Password: pwd,
		}
	} else {
		if strings.TrimSpace(dn.Username) != "" || pwd != "" {
			connAuth = &GostAuthConfig{
				Username: strings.TrimSpace(dn.Username),
				Password: pwd,
			}
		}
		if connType == "socks5" {
			connMeta["notls"] = true
			connMeta["timeout"] = "10s"
		} else if connType == "http" {
			connMeta["timeout"] = "10s"
		} else if connType == "tunnel" {
			if strings.TrimSpace(dn.TunnelID) != "" {
				connMeta["tunnel.id"] = strings.TrimSpace(dn.TunnelID)
			}
		}
	}

	// Transport-specific dialer metadata (WS, WSS, gRPC, uTLS, HTTP2, PHT, WT, etc.)
	switch dialType {
	case "ws", "wss", "mws", "mwss":
		if strings.TrimSpace(dn.TransportPath) != "" {
			dialMeta["ws.path"] = strings.TrimSpace(dn.TransportPath)
		}
		if strings.TrimSpace(dn.TransportHost) != "" {
			dialMeta["ws.host"] = strings.TrimSpace(dn.TransportHost)
		}
	case "grpc":
		if strings.TrimSpace(dn.TransportPath) != "" {
			dialMeta["grpc.path"] = strings.TrimSpace(dn.TransportPath)
		}
		if strings.TrimSpace(dn.TransportHost) != "" {
			dialMeta["grpc.authority"] = strings.TrimSpace(dn.TransportHost)
		}
	case "h2", "h2c", "http2", "pht", "wt":
		if strings.TrimSpace(dn.TransportPath) != "" {
			dialMeta["path"] = strings.TrimSpace(dn.TransportPath)
		}
		if strings.TrimSpace(dn.TransportHost) != "" {
			dialMeta["host"] = strings.TrimSpace(dn.TransportHost)
		}
	case "utls":
		fp := strings.TrimSpace(dn.UTLSFingerprint)
		if fp == "" {
			fp = "chrome"
		}
		dialMeta["fingerprint"] = fp
	}

	// Dialer TLS config for TLS-based transports
	var dialTLS *GostTLSConfig
	if isTLSDialer(dialType) || dn.CertID > 0 || strings.TrimSpace(dn.TLSCertFile) != "" {
		sni := strings.TrimSpace(dn.TLSServerName)
		if sni == "" {
			sni = host
		}
		dialTLS = &GostTLSConfig{
			ServerName: sni,
			Secure:     !dn.SkipVerify,
			CAFile:     strings.TrimSpace(dn.TLSCAFile),
		}
		if dn.CertID > 0 && certMap != nil {
			if cert, ok := certMap[dn.CertID]; ok {
				dialTLS.CertFile = cert.CertFile
				dialTLS.KeyFile = cert.KeyFile
			}
		} else if strings.TrimSpace(dn.TLSCertFile) != "" {
			dialTLS.CertFile = strings.TrimSpace(dn.TLSCertFile)
			dialTLS.KeyFile = strings.TrimSpace(dn.TLSKeyFile)
		}
		if strings.TrimSpace(dn.TLSALPN) != "" {
			var alpns []string
			for _, p := range strings.Split(dn.TLSALPN, ",") {
				if p = strings.TrimSpace(p); p != "" {
					alpns = append(alpns, p)
				}
			}
			if len(alpns) > 0 {
				dialTLS.Options = &GostTLSOptions{ALPN: alpns}
			}
		}
	}

	if len(connMeta) == 0 {
		connMeta = nil
	}
	if len(dialMeta) == 0 {
		dialMeta = nil
	}

	nodeCfg := &GostNodeConfig{
		Name:     safeName,
		Addr:     addr,
		Bypass:   strings.TrimSpace(dn.Bypass),
		Resolver: strings.TrimSpace(dn.Resolver),
		Hosts:    strings.TrimSpace(dn.Hosts),
		Connector: &GostConnectorConfig{
			Type:     connType,
			Auth:     connAuth,
			Metadata: connMeta,
		},
		Dialer: &GostDialerConfig{
			Type:     dialType,
			Auth:     dialAuth,
			TLS:      dialTLS,
			Metadata: dialMeta,
		},
	}

	if strings.TrimSpace(dn.Network) != "" && !strings.EqualFold(dn.Network, "tcp") {
		nodeCfg.Network = strings.TrimSpace(dn.Network)
	}
	if strings.TrimSpace(dn.MatcherRule) != "" {
		nodeCfg.Matcher = &GostMatcherConfig{
			Rule:     strings.TrimSpace(dn.MatcherRule),
			Priority: dn.MatcherPriority,
		}
	}
	if strings.TrimSpace(dn.ProbeJSON) != "" {
		var p GostProbeConfig
		if err := json.Unmarshal([]byte(dn.ProbeJSON), &p); err == nil && p.Type != "" {
			nodeCfg.Probe = &p
		}
	}

	return nodeCfg, createdKeyPath, nil
}

func isTLSDialer(dialType string) bool {
	switch dialType {
	case "tls", "mtls", "utls", "wss", "mwss", "h2", "http2", "h3", "http3", "wt", "quic", "dtls", "masque", "otls":
		return true
	default:
		return false
	}
}

func parseJSONMetadata(raw string) map[string]any {
	out := make(map[string]any)
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return out
	}
	_ = json.Unmarshal([]byte(raw), &out)
	return out
}

func maskMapSecrets(m map[string]any) {
	for k, v := range m {
		lower := strings.ToLower(k)
		if lower == "password" || lower == "token" || lower == "passphrase" {
			if s, ok := v.(string); ok && s != "" {
				m[k] = MaskedPlaceholder
			}
			continue
		}
		switch sub := v.(type) {
		case map[string]any:
			maskMapSecrets(sub)
		case []any:
			for _, item := range sub {
				if subMap, ok := item.(map[string]any); ok {
					maskMapSecrets(subMap)
				}
			}
		}
	}
}

// RenderYAML serializes a GostV3Config struct into clean, human-readable GOST v3 YAML.
func RenderYAML(cfg *GostV3Config) (string, error) {
	if cfg == nil {
		return "", errors.New("nil config")
	}
	var sb strings.Builder
	sb.WriteString("# Generated by GOST Manager Studio (GOST v3 Full-Feature Compatible)\n")
	enc := yaml.NewEncoder(&sb)
	enc.SetIndent(2)
	if err := enc.Encode(cfg); err != nil {
		return "", fmt.Errorf("encode YAML failed: %w", err)
	}
	_ = enc.Close()
	return sb.String(), nil
}

// RenderEquivalentCLI produces an equivalent human-readable `gost -L ... -F ...` command preview for learning & quick sharing.
func RenderEquivalentCLI(cfg *GostV3Config) string {
	if cfg == nil {
		return ""
	}
	var parts []string
	parts = append(parts, "gost")

	hopByName := make(map[string]*GostHopConfig)
	for _, h := range cfg.Hops {
		if h != nil {
			hopByName[h.Name] = h
		}
	}

	for _, svc := range cfg.Services {
		if svc == nil || svc.Handler == nil {
			continue
		}
		hType := svc.Handler.Type
		lType := "tcp"
		if svc.Listener != nil && svc.Listener.Type != "" {
			lType = svc.Listener.Type
		}
		scheme := hType
		if lType != "" && lType != "tcp" && lType != hType {
			scheme = hType + "+" + lType
		}
		authPart := ""
		if svc.Handler.Auth != nil && (svc.Handler.Auth.Username != "" || svc.Handler.Auth.Password != "") {
			authPart = fmt.Sprintf("%s:%s@", svc.Handler.Auth.Username, svc.Handler.Auth.Password)
		}
		targetPart := ""
		if svc.Forwarder != nil && len(svc.Forwarder.Nodes) > 0 {
			var addrs []string
			for _, fn := range svc.Forwarder.Nodes {
				if fn != nil && fn.Addr != "" {
					addrs = append(addrs, fn.Addr)
				}
			}
			if len(addrs) > 0 {
				targetPart = "/" + strings.Join(addrs, ",")
			}
		}
		var queries []string
		if hType == "file" {
			if dir, ok := svc.Handler.Metadata["file.dir"].(string); ok && dir != "" {
				queries = append(queries, "path="+dir)
			}
		}
		if hType == "dns" {
			if d, ok := svc.Handler.Metadata["dns"].(string); ok && d != "" {
				queries = append(queries, "dns="+d)
			}
		}
		if lType == "tun" || lType == "tungo" {
			if n, ok := svc.Listener.Metadata["net"].(string); ok && n != "" {
				queries = append(queries, "net="+n)
			}
		}
		qStr := ""
		if len(queries) > 0 {
			qStr = "?" + strings.Join(queries, "&")
		}
		parts = append(parts, fmt.Sprintf(`-L "%s://%s%s%s%s"`, scheme, authPart, svc.Addr, targetPart, qStr))
	}

	if len(cfg.Chains) > 0 && cfg.Chains[0] != nil {
		for _, hr := range cfg.Chains[0].Hops {
			if hr == nil {
				continue
			}
			hop := hr
			if len(hop.Nodes) == 0 {
				if resolved, ok := hopByName[hr.Name]; ok {
					hop = resolved
				}
			}
			if hop == nil || len(hop.Nodes) == 0 || hop.Nodes[0] == nil {
				continue
			}
			n := hop.Nodes[0]
			cType := "socks5"
			if n.Connector != nil && n.Connector.Type != "" {
				cType = n.Connector.Type
			}
			dType := "tcp"
			if n.Dialer != nil && n.Dialer.Type != "" {
				dType = n.Dialer.Type
			}
			scheme := cType
			if dType != "" && dType != "tcp" && dType != cType {
				scheme = cType + "+" + dType
			}
			authPart := ""
			if n.Connector != nil && n.Connector.Auth != nil && (n.Connector.Auth.Username != "" || n.Connector.Auth.Password != "") {
				authPart = fmt.Sprintf("%s:%s@", n.Connector.Auth.Username, n.Connector.Auth.Password)
			} else if n.Dialer != nil && n.Dialer.Auth != nil && (n.Dialer.Auth.Username != "" || n.Dialer.Auth.Password != "") {
				authPart = fmt.Sprintf("%s:%s@", n.Dialer.Auth.Username, n.Dialer.Auth.Password)
			}
			parts = append(parts, fmt.Sprintf(`-F "%s://%s%s"`, scheme, authPart, n.Addr))
		}
	}

	return strings.Join(parts, " ")
}

// ConfigValidationResult reports structural & semantic validation results for a GOST v3 YAML document.
type ConfigValidationResult struct {
	Valid        bool     `json:"valid"`
	ServiceCount int      `json:"serviceCount"`
	ChainCount   int      `json:"chainCount"`
	HopCount     int      `json:"hopCount"`
	Warnings     []string `json:"warnings"`
	Errors       []string `json:"errors"`
}

// ValidateYAMLConfig checks YAML syntax and GOST v3 structural rules (services, chains, top-level & inline hops).
func ValidateYAMLConfig(yamlContent string) ConfigValidationResult {
	res := ConfigValidationResult{
		Warnings: []string{},
		Errors:   []string{},
	}
	yamlContent = strings.TrimSpace(yamlContent)
	if yamlContent == "" {
		res.Errors = append(res.Errors, "YAML 配置内容为空")
		return res
	}

	var rawMap map[string]any
	if err := yaml.Unmarshal([]byte(yamlContent), &rawMap); err != nil {
		res.Errors = append(res.Errors, fmt.Sprintf("YAML 语法解析错误: %v", err))
		return res
	}

	var parsed GostV3Config
	if err := yaml.Unmarshal([]byte(yamlContent), &parsed); err != nil {
		res.Errors = append(res.Errors, fmt.Sprintf("GOST v3 结构不匹配: %v", err))
		return res
	}

	res.ServiceCount = len(parsed.Services)
	res.ChainCount = len(parsed.Chains)
	res.HopCount = len(parsed.Hops)

	if len(parsed.Services) == 0 {
		res.Errors = append(res.Errors, "缺少 services 定义：至少需要配置一个监听服务")
	}

	hopMap := make(map[string]*GostHopConfig)
	for _, h := range parsed.Hops {
		if h == nil || strings.TrimSpace(h.Name) == "" {
			res.Errors = append(res.Errors, "存在未命名的 hop 配置")
			continue
		}
		hopMap[h.Name] = h
		validateHopNodes(h, &res)
	}

	chainMap := make(map[string]bool)
	for _, c := range parsed.Chains {
		if c == nil || strings.TrimSpace(c.Name) == "" {
			res.Errors = append(res.Errors, "存在未命名的 chain 配置")
			continue
		}
		chainMap[c.Name] = true
		if len(c.Hops) == 0 {
			res.Warnings = append(res.Warnings, fmt.Sprintf("代理链 [%s] 未包含任何 hop", c.Name))
		}
		for _, hr := range c.Hops {
			if hr == nil {
				continue
			}
			// Support inline hops (e.g. produced by `gost -O yaml`) as well as top-level hop references
			if len(hr.Nodes) > 0 {
				res.HopCount++
				validateHopNodes(hr, &res)
			} else if hr.Name != "" {
				if _, ok := hopMap[hr.Name]; !ok {
					res.Errors = append(res.Errors, fmt.Sprintf("代理链 [%s] 引用了不存在的 hop [%s]", c.Name, hr.Name))
				}
			}
		}
	}

	for _, s := range parsed.Services {
		if s == nil {
			continue
		}
		hType := ""
		if s.Handler != nil {
			hType = strings.ToLower(s.Handler.Type)
		}
		if s.Addr == "" && hType != "tun" && hType != "tungo" && hType != "tap" && hType != "router" {
			res.Errors = append(res.Errors, fmt.Sprintf("服务 [%s] 缺少监听地址 addr", s.Name))
		} else if s.Addr != "" && hType != "serial" && hType != "unix" && hType != "tun" && hType != "tungo" && hType != "tap" {
			if _, _, err := net.SplitHostPort(s.Addr); err != nil {
				res.Errors = append(res.Errors, fmt.Sprintf("服务 [%s] 监听地址格式非法 (%s)", s.Name, s.Addr))
			}
		}
		if s.Handler != nil && s.Handler.Chain != "" && !chainMap[s.Handler.Chain] {
			res.Errors = append(res.Errors, fmt.Sprintf("服务 [%s] 引用了未定义的 chain [%s]", s.Name, s.Handler.Chain))
		}
		if s.Listener != nil && s.Listener.Chain != "" && !chainMap[s.Listener.Chain] {
			res.Errors = append(res.Errors, fmt.Sprintf("服务 [%s] 监听器引用了未定义的 chain [%s]", s.Name, s.Listener.Chain))
		}
	}

	res.Valid = len(res.Errors) == 0
	return res
}

func validateHopNodes(h *GostHopConfig, res *ConfigValidationResult) {
	if len(h.Nodes) == 0 {
		res.Errors = append(res.Errors, fmt.Sprintf("Hop [%s] 未包含任何代理节点 (nodes)", h.Name))
		return
	}
	for _, n := range h.Nodes {
		if n == nil {
			continue
		}
		cType := ""
		if n.Connector != nil {
			cType = strings.ToLower(n.Connector.Type)
		}
		if cType != "direct" && cType != "virtual" && cType != "router" && cType != "serial" && cType != "unix" {
			if _, _, err := net.SplitHostPort(n.Addr); err != nil {
				res.Errors = append(res.Errors, fmt.Sprintf("节点 [%s] 地址格式非法 (%s): 需为 host:port", n.Name, n.Addr))
			}
		}
	}
}

func sanitizeIdentifier(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_':
			b.WriteRune(r)
		default:
			b.WriteRune('-')
		}
	}
	res := strings.Trim(b.String(), "-")
	if res == "" {
		return "node"
	}
	return res
}
