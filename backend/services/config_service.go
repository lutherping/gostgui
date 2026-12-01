package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"GOST-Manager/backend/database"
	"GOST-Manager/backend/engine"
	"GOST-Manager/backend/models"
	"GOST-Manager/backend/utils"

	"gopkg.in/yaml.v3"
)

// WorkspaceImportResult summarizes objects imported from a GOST CLI command or YAML configuration.
type WorkspaceImportResult struct {
	ImportedNodes      int                  `json:"importedNodes"`
	ImportedChains     int                  `json:"importedChains"`
	ImportedServices   int                  `json:"importedServices"`
	ImportedGovernance int                  `json:"importedGovernance"`
	PrimaryChain       *models.ProxyChainDTO `json:"primaryChain,omitempty"`
}

// ConfigService manages GOST v3 YAML/CLI generation, full-workspace import/export, validation, and snapshot backup/restore.
type ConfigService struct {
	nodeSvc     *NodeService
	chainSvc    *ChainService
	settingsSvc *SettingsService
	svcMgr      *GostServiceManager
	govSvc      *GovernanceService
}

func NewConfigService(nodeSvc *NodeService, chainSvc *ChainService, settingsSvc *SettingsService) *ConfigService {
	return &ConfigService{
		nodeSvc:     nodeSvc,
		chainSvc:    chainSvc,
		settingsSvc: settingsSvc,
		svcMgr:      NewGostServiceManager(),
		govSvc:      NewGovernanceService(),
	}
}

// BuildUnifiedInput constructs the UnifiedBuildInput combining active chain(s), enabled services, governance rules, and TLS certs.
func (s *ConfigService) BuildUnifiedInput(primaryChainID uint, includeServices bool, maskSensitive bool) (engine.UnifiedBuildInput, *models.ProxyChain, error) {
	var out engine.UnifiedBuildInput
	settings, _ := s.settingsSvc.GetSettings()
	logLevel := "info"
	if settings != nil && settings.LogLevel != "" {
		logLevel = settings.LogLevel
	}
	out.Options = engine.GenerateOptions{
		MaskSensitive: maskSensitive,
		LogLevel:      logLevel,
	}

	allNodePool, _ := s.nodeSvc.GetAllDecryptedNodesMap()
	certMap, _ := s.govSvc.GetCertificateMap()
	govList, _ := s.govSvc.GetEnabledGovernanceModels()
	out.CertMap = certMap
	out.Governance = govList

	addedChainIDs := make(map[uint]bool)
	var primaryChain *models.ProxyChain

	if primaryChainID > 0 {
		ch, orderedNodes, err := s.chainSvc.GetChainWithDecryptedNodes(primaryChainID)
		if err != nil {
			return out, nil, err
		}
		primaryChain = ch
		addedChainIDs[ch.ID] = true
		out.Chains = append(out.Chains, engine.ChainBundle{
			Chain:        ch,
			OrderedNodes: orderedNodes,
			NodePool:     allNodePool,
			ExposeLocal:  true,
		})
	}

	if includeServices {
		enabledSvcs, err := s.svcMgr.GetEnabledDecryptedServices()
		if err != nil {
			return out, primaryChain, err
		}
		out.Services = enabledSvcs

		// Ensure any ProxyChains referenced by custom services are also compiled (without duplicating local listeners unless primary)
		for _, dsvc := range enabledSvcs {
			if dsvc.ChainID > 0 && !addedChainIDs[dsvc.ChainID] {
				if ch, orderedNodes, cerr := s.chainSvc.GetChainWithDecryptedNodes(dsvc.ChainID); cerr == nil {
					addedChainIDs[ch.ID] = true
					out.Chains = append(out.Chains, engine.ChainBundle{
						Chain:        ch,
						OrderedNodes: orderedNodes,
						NodePool:     allNodePool,
						ExposeLocal:  false,
					})
				}
			}
		}
	}

	return out, primaryChain, nil
}

// GenerateConfig renders the GOST v3 YAML configuration for a saved proxy chain.
func (s *ConfigService) GenerateConfig(chainID uint, maskSensitive bool) (string, error) {
	in, _, err := s.BuildUnifiedInput(chainID, false, maskSensitive)
	if err != nil {
		return "", err
	}
	cfg, keyFiles, err := engine.GenerateUnifiedWorkspaceConfig(in)
	for _, kf := range keyFiles {
		_ = os.Remove(kf)
	}
	if err != nil {
		return "", err
	}
	return engine.RenderYAML(cfg)
}

// GenerateFullWorkspaceYAML renders the unified GOST v3 YAML configuration for all enabled services + active chain + governance.
func (s *ConfigService) GenerateFullWorkspaceYAML(chainID uint, maskSensitive bool) (string, error) {
	in, _, err := s.BuildUnifiedInput(chainID, true, maskSensitive)
	if err != nil {
		return "", err
	}
	cfg, keyFiles, err := engine.GenerateUnifiedWorkspaceConfig(in)
	for _, kf := range keyFiles {
		_ = os.Remove(kf)
	}
	if err != nil {
		return "", err
	}
	return engine.RenderYAML(cfg)
}

// GenerateEquivalentCLICommand renders the equivalent `gost -L ... -F ...` command string for viewing or learning.
func (s *ConfigService) GenerateEquivalentCLICommand(chainID uint, includeServices bool, maskSensitive bool) (string, error) {
	in, _, err := s.BuildUnifiedInput(chainID, includeServices, maskSensitive)
	if err != nil {
		return "", err
	}
	cfg, keyFiles, err := engine.GenerateUnifiedWorkspaceConfig(in)
	for _, kf := range keyFiles {
		_ = os.Remove(kf)
	}
	if err != nil {
		return "", err
	}
	return engine.RenderEquivalentCLI(cfg), nil
}

// ValidateConfig validates GOST v3 YAML syntax and hop/chain/service references.
func (s *ConfigService) ValidateConfig(yamlContent string) engine.ConfigValidationResult {
	return engine.ValidateYAMLConfig(yamlContent)
}

// ExportConfig writes the generated GOST v3 YAML configuration to a file path.
func (s *ConfigService) ExportConfig(chainID uint, filePath string, maskSensitive bool) error {
	var yamlContent string
	var err error
	if chainID == 0 {
		yamlContent, err = s.GenerateFullWorkspaceYAML(0, maskSensitive)
	} else {
		yamlContent, err = s.GenerateConfig(chainID, maskSensitive)
	}
	if err != nil {
		return err
	}
	if strings.TrimSpace(filePath) == "" {
		return errors.New("导出路径不能为空")
	}
	if err := os.WriteFile(filePath, []byte(yamlContent), 0600); err != nil {
		return fmt.Errorf("写入配置文件失败: %w", err)
	}
	modeDesc := "已脱敏"
	if !maskSensitive {
		modeDesc = "包含凭据"
	}
	utils.GetLogger().Infof("已导出 GOST v3 配置文件 (%s): %s", modeDesc, filePath)
	return nil
}

// ImportWorkspaceConfig imports a full GOST v3 YAML document (Services, Chains, Hops/Nodes, and Governance components) into SQLite.
func (s *ConfigService) ImportWorkspaceConfig(yamlContent string, customLabel string) (*WorkspaceImportResult, error) {
	validation := engine.ValidateYAMLConfig(yamlContent)
	if !validation.Valid {
		return nil, fmt.Errorf("导入配置校验未通过: %s", strings.Join(validation.Errors, "; "))
	}

	var parsed engine.GostV3Config
	if err := yaml.Unmarshal([]byte(yamlContent), &parsed); err != nil {
		return nil, fmt.Errorf("解析 YAML 失败: %w", err)
	}

	res := &WorkspaceImportResult{}

	// 1. Import Governance Resources if present
	importGovSlice := func(kind string, items []map[string]any) {
		for _, m := range items {
			name, _ := m["name"].(string)
			name = strings.TrimSpace(name)
			if name == "" {
				continue
			}
			cp := make(map[string]any, len(m))
			for k, v := range m {
				if k != "name" {
					cp[k] = v
				}
			}
			b, err := json.Marshal(cp)
			if err != nil {
				continue
			}
			if _, serr := s.govSvc.SaveGovernance(models.GovernanceInput{
				Kind:        kind,
				Name:        name,
				Description: "从 YAML / CLI 导入",
				Enabled:     true,
				ConfigJSON:  string(b),
			}); serr == nil {
				res.ImportedGovernance++
			}
		}
	}
	importGovSlice(models.GovKindAuther, parsed.Authers)
	importGovSlice(models.GovKindAdmission, parsed.Admissions)
	importGovSlice(models.GovKindBypass, parsed.Bypasses)
	importGovSlice(models.GovKindResolver, parsed.Resolvers)
	importGovSlice(models.GovKindHosts, parsed.Hosts)
	importGovSlice(models.GovKindIngress, parsed.Ingresses)
	importGovSlice(models.GovKindRouter, parsed.Routers)
	importGovSlice(models.GovKindLimiter, parsed.Limiters)
	importGovSlice(models.GovKindCLimiter, parsed.CLimiters)
	importGovSlice(models.GovKindRLimiter, parsed.RLimiters)
	importGovSlice(models.GovKindQuota, parsed.Quotas)
	importGovSlice(models.GovKindRecorder, parsed.Recorders)
	importGovSlice(models.GovKindCache, parsed.Caches)

	// 2. Import Chains & Hops (supporting both top-level `hops:` and inline `chains[].hops[].nodes:`)
	hopMap := make(map[string]*engine.GostHopConfig)
	for _, h := range parsed.Hops {
		if h != nil {
			hopMap[h.Name] = h
		}
	}

	chainNameToDBID := make(map[string]uint)

	importGostNode := func(gn *engine.GostNodeConfig, seq int) (uint, error) {
		if gn == nil {
			return 0, errors.New("nil node")
		}
		host, portStr, err := net.SplitHostPort(gn.Addr)
		if err != nil {
			return 0, err
		}
		port, _ := strconv.Atoi(portStr)
		if port <= 0 {
			return 0, errors.New("invalid port")
		}

		proto := models.ProtocolSOCKS5
		sshMode := models.SSHModeOpenSSH
		var connType, dialType, username, password, cipher, privKey, passphrase, hostKey, sni, path, thost, utlsFP, tunnelID string
		skipVerify := true

		if gn.Connector != nil {
			connType = strings.ToLower(gn.Connector.Type)
			if gn.Connector.Auth != nil {
				username = gn.Connector.Auth.Username
				if gn.Connector.Auth.Password != engine.MaskedPlaceholder {
					password = gn.Connector.Auth.Password
				}
			}
			if gn.Connector.Metadata != nil {
				if tid, ok := gn.Connector.Metadata["tunnel.id"].(string); ok {
					tunnelID = tid
				}
			}
		}
		if gn.Dialer != nil {
			dialType = strings.ToLower(gn.Dialer.Type)
			if gn.Dialer.Auth != nil {
				if gn.Dialer.Auth.Username != "" {
					username = gn.Dialer.Auth.Username
				}
				if gn.Dialer.Auth.Password != "" && gn.Dialer.Auth.Password != engine.MaskedPlaceholder {
					password = gn.Dialer.Auth.Password
				}
			}
			if gn.Dialer.TLS != nil {
				sni = gn.Dialer.TLS.ServerName
				skipVerify = !gn.Dialer.TLS.Secure
			}
			if gn.Dialer.Metadata != nil {
				if hk, ok := gn.Dialer.Metadata["hostKey"].(string); ok {
					hostKey = hk
				}
				if pp, ok := gn.Dialer.Metadata["passphrase"].(string); ok && pp != engine.MaskedPlaceholder {
					passphrase = pp
				}
				if kf, ok := gn.Dialer.Metadata["privateKeyFile"].(string); ok && kf != "" && kf != engine.MaskedKeyFile {
					if data, rerr := os.ReadFile(kf); rerr == nil {
						privKey = string(data)
					}
				}
				if p, ok := gn.Dialer.Metadata["ws.path"].(string); ok && p != "" {
					path = p
				} else if p, ok := gn.Dialer.Metadata["path"].(string); ok && p != "" {
					path = p
				} else if p, ok := gn.Dialer.Metadata["grpc.path"].(string); ok && p != "" {
					path = p
				}
				if h, ok := gn.Dialer.Metadata["ws.host"].(string); ok && h != "" {
					thost = h
				} else if h, ok := gn.Dialer.Metadata["grpc.authority"].(string); ok && h != "" {
					thost = h
				}
				if fp, ok := gn.Dialer.Metadata["fingerprint"].(string); ok {
					utlsFP = fp
				}
			}
		}

		switch {
		case connType == "sshd" || dialType == "sshd":
			proto = models.ProtocolSSH
			sshMode = models.SSHModeOpenSSH
		case dialType == "ssh":
			proto = models.ProtocolSSH
			sshMode = models.SSHModeGostSSH
		case connType == "ss":
			proto = models.ProtocolSS
			cipher = username
			username = ""
		case connType == "ssu":
			proto = models.ProtocolSSU
			cipher = username
			username = ""
		case connType == "relay":
			proto = models.ProtocolRelay
		case connType == "tunnel":
			proto = models.ProtocolTunnel
		case connType == "socks4":
			proto = models.ProtocolSOCKS4
		case connType == "http2":
			proto = models.ProtocolHTTP2
		case connType == "http" && dialType == "tls":
			proto = models.ProtocolHTTPS
		case connType == "http" && (dialType == "" || dialType == "tcp"):
			proto = models.ProtocolHTTP
		case connType == "socks5" && (dialType == "" || dialType == "tcp"):
			proto = models.ProtocolSOCKS5
		default:
			proto = models.ProtocolCustom
		}

		remark := "从配置/命令行导入"
		if proto == models.ProtocolSSH && password == "" && privKey == "" {
			password = "CHANGE_ME"
			remark = "从脱敏配置导入，请补充真实 SSH 密码或私钥"
			if username == "" {
				username = "root"
			}
		}

		nodeName := strings.TrimSpace(gn.Name)
		if nodeName == "" {
			nodeName = fmt.Sprintf("导入节点-%d", seq)
		}

		dto, err := s.nodeSvc.AddNode(models.NodeInput{
			Name:            nodeName,
			Protocol:        proto,
			ConnectorType:   connType,
			DialerType:      dialType,
			SSHMode:         sshMode,
			Host:            host,
			Port:            port,
			Username:        username,
			Cipher:          cipher,
			Password:        password,
			PrivateKey:      privKey,
			Passphrase:      passphrase,
			HostKey:         hostKey,
			TLSServerName:   sni,
			SkipVerify:      skipVerify,
			UTLSFingerprint: utlsFP,
			TransportPath:   path,
			TransportHost:   thost,
			TunnelID:        tunnelID,
			Bypass:          gn.Bypass,
			Resolver:        gn.Resolver,
			Hosts:           gn.Hosts,
			Remark:          remark,
		})
		if err != nil {
			return 0, err
		}
		res.ImportedNodes++
		return dto.ID, nil
	}

	// Process chains
	for cIdx, gc := range parsed.Chains {
		if gc == nil {
			continue
		}
		var primaryNodeIDs []uint
		var hopGroups []models.HopGroupDefinition
		hasMultiNodeHop := false

		for hIdx, hr := range gc.Hops {
			if hr == nil {
				continue
			}
			hop := hr
			if len(hop.Nodes) == 0 && hr.Name != "" {
				if resolved, ok := hopMap[hr.Name]; ok {
					hop = resolved
				}
			}
			if hop == nil || len(hop.Nodes) == 0 {
				continue
			}

			var grpNodeIDs []uint
			for nIdx, gn := range hop.Nodes {
				nid, nerr := importGostNode(gn, (hIdx+1)*10+nIdx+1)
				if nerr == nil && nid > 0 {
					grpNodeIDs = append(grpNodeIDs, nid)
				}
			}
			if len(grpNodeIDs) > 0 {
				primaryNodeIDs = append(primaryNodeIDs, grpNodeIDs[0])
				if len(grpNodeIDs) > 1 {
					hasMultiNodeHop = true
				}
				strat := "round"
				maxFails := 1
				if hop.Selector != nil {
					if hop.Selector.Strategy != "" {
						strat = hop.Selector.Strategy
					}
					if hop.Selector.MaxFails > 0 {
						maxFails = hop.Selector.MaxFails
					}
				}
				hopGroups = append(hopGroups, models.HopGroupDefinition{
					Name:           hop.Name,
					NodeIDs:        grpNodeIDs,
					Strategy:       strat,
					MaxFails:       maxFails,
					FailTimeoutSec: 30,
					Bypass:         hop.Bypass,
					Resolver:       hop.Resolver,
					Hosts:          hop.Hosts,
					Interface:      hop.Interface,
				})
			}
		}

		if len(primaryNodeIDs) > 0 {
			cName := strings.TrimSpace(customLabel)
			if cName == "" || cIdx > 0 {
				cName = fmt.Sprintf("导入链-%s-%s", gc.Name, time.Now().Format("150405"))
			}

			localHost := "127.0.0.1"
			localPort := 1080
			httpHost := "127.0.0.1"
			httpPort := 8080
			enableSocks5 := false
			enableHTTP := false

			for _, svc := range parsed.Services {
				if svc == nil || svc.Handler == nil || svc.Handler.Chain != gc.Name || svc.Forwarder != nil {
					continue
				}
				h, pStr, err := net.SplitHostPort(svc.Addr)
				p, _ := strconv.Atoi(pStr)
				if err != nil || p <= 0 {
					continue
				}
				if h == "" {
					h = "127.0.0.1"
				}
				switch strings.ToLower(svc.Handler.Type) {
				case "socks5", "socks", "auto":
					localHost, localPort, enableSocks5 = h, p, true
				case "http":
					httpHost, httpPort, enableHTTP = h, p, true
				}
			}
			localProto := "both"
			if !enableSocks5 && !enableHTTP {
				enableSocks5 = true
				localProto = "socks5"
			}

			var passGroups []models.HopGroupDefinition
			if hasMultiNodeHop {
				passGroups = hopGroups
			}

			chDTO, cerr := s.chainSvc.CreateProxyChain(models.ProxyChainInput{
				Name:          cName,
				Description:   fmt.Sprintf("于 %s 导入", time.Now().Format("2006-01-02 15:04")),
				LocalProtocol: localProto,
				LocalHost:     localHost,
				LocalPort:     localPort,
				HTTPHost:      httpHost,
				HTTPPort:      httpPort,
				EnableSOCKS5:  enableSocks5,
				EnableHTTP:    enableHTTP,
				HopGroups:     passGroups,
				NodeIDs:       primaryNodeIDs,
			})
			if cerr == nil && chDTO != nil {
				chainNameToDBID[gc.Name] = chDTO.ID
				res.ImportedChains++
				if res.PrimaryChain == nil {
					res.PrimaryChain = chDTO
				}
			}
		}
	}

	// If top-level Hops existed without Chains, import them as a chain too
	if len(parsed.Chains) == 0 && len(parsed.Hops) > 0 {
		var nodeIDs []uint
		for idx, h := range parsed.Hops {
			if h != nil && len(h.Nodes) > 0 {
				if nid, err := importGostNode(h.Nodes[0], idx+1); err == nil && nid > 0 {
					nodeIDs = append(nodeIDs, nid)
				}
			}
		}
		if len(nodeIDs) > 0 {
			cName := strings.TrimSpace(customLabel)
			if cName == "" {
				cName = fmt.Sprintf("导入代理链-%s", time.Now().Format("0102-150405"))
			}
			if chDTO, cerr := s.chainSvc.CreateProxyChain(models.ProxyChainInput{
				Name:         cName,
				Description:  "从 YAML Hops 导入",
				LocalHost:    "127.0.0.1",
				LocalPort:    1080,
				HTTPHost:     "127.0.0.1",
				HTTPPort:     8080,
				EnableSOCKS5: true,
				EnableHTTP:   true,
				NodeIDs:      nodeIDs,
			}); cerr == nil {
				res.ImportedChains++
				res.PrimaryChain = chDTO
			}
		}
	}

	// 3. Import custom Services (port forwards, reverse tunnels, SS/Relay servers, File/DNS/TUN services, etc.)
	for sIdx, gsvc := range parsed.Services {
		if gsvc == nil || gsvc.Handler == nil {
			continue
		}
		// Skip auto-generated local-socks5 / local-http if already captured on an imported chain without forwarder
		if (gsvc.Name == "local-socks5" || gsvc.Name == "local-http") && gsvc.Forwarder == nil && res.ImportedChains > 0 {
			continue
		}

		hType := strings.ToLower(gsvc.Handler.Type)
		lType := "tcp"
		if gsvc.Listener != nil && gsvc.Listener.Type != "" {
			lType = strings.ToLower(gsvc.Listener.Type)
		}

		var boundChainID uint
		cRef := gsvc.Handler.Chain
		if cRef == "" && gsvc.Listener != nil {
			cRef = gsvc.Listener.Chain
		}
		if cRef != "" {
			boundChainID = chainNameToDBID[cRef]
		}

		var authUser, authPass, ssCipher string
		if gsvc.Handler.Auth != nil {
			if hType == "ss" || hType == "ssu" {
				ssCipher = gsvc.Handler.Auth.Username
			} else {
				authUser = gsvc.Handler.Auth.Username
			}
			if gsvc.Handler.Auth.Password != engine.MaskedPlaceholder {
				authPass = gsvc.Handler.Auth.Password
			}
		}

		var targets []models.ForwardTargetItem
		fwdStrategy := "round"
		if gsvc.Forwarder != nil {
			if gsvc.Forwarder.Selector != nil && gsvc.Forwarder.Selector.Strategy != "" {
				fwdStrategy = gsvc.Forwarder.Selector.Strategy
			}
			for _, fn := range gsvc.Forwarder.Nodes {
				if fn == nil || fn.Addr == "" {
					continue
				}
				ti := models.ForwardTargetItem{
					Name:    fn.Name,
					Addr:    fn.Addr,
					Network: fn.Network,
					Bypass:  fn.Bypass,
				}
				if fn.HTTP != nil {
					ti.HTTPHost = fn.HTTP.Host
					ti.RequestHeaders = fn.HTTP.RequestHeader
					ti.ResponseHeaders = fn.HTTP.ResponseHeader
					ti.FailCodes = fn.HTTP.FailCodes
				}
				targets = append(targets, ti)
			}
		}

		var fileDir, dnsUpstreams, tunNet, entrypoint, path string
		enableUDP := true
		enableBind := false
		if gsvc.Handler.Metadata != nil {
			if d, ok := gsvc.Handler.Metadata["file.dir"].(string); ok {
				fileDir = d
			} else if d, ok := gsvc.Handler.Metadata["dir"].(string); ok {
				fileDir = d
			} else if d, ok := gsvc.Handler.Metadata["path"].(string); ok && hType == "file" {
				fileDir = d
			}
			if dnsVal, ok := gsvc.Handler.Metadata["dns"].(string); ok {
				dnsUpstreams = dnsVal
			}
			if ep, ok := gsvc.Handler.Metadata["entrypoint"].(string); ok {
				entrypoint = ep
			}
			if b, ok := gsvc.Handler.Metadata["bind"].(bool); ok {
				enableBind = b
			} else if bs, ok := gsvc.Handler.Metadata["bind"].(string); ok && bs == "true" {
				enableBind = true
			}
		}
		if gsvc.Listener != nil && gsvc.Listener.Metadata != nil {
			if n, ok := gsvc.Listener.Metadata["net"].(string); ok {
				tunNet = n
			}
			if p, ok := gsvc.Listener.Metadata["path"].(string); ok {
				path = p
			}
		}

		svcName := strings.TrimSpace(gsvc.Name)
		if svcName == "" || strings.HasPrefix(svcName, "service-") {
			svcName = fmt.Sprintf("svc-%s-%d-%s", hType, sIdx+1, time.Now().Format("150405"))
		}

		_, serr := s.svcMgr.CreateService(models.GostServiceInput{
			Name:             svcName,
			Description:      "从配置 / CLI 命令导入",
			Enabled:          true,
			Addr:             gsvc.Addr,
			Interface:        gsvc.Interface,
			HandlerType:      hType,
			ListenerType:     lType,
			ChainID:          boundChainID,
			AuthUsername:     authUser,
			AuthPassword:     authPass,
			SSCipher:         ssCipher,
			AutherName:       gsvc.Handler.Auther,
			EnableStats:      true,
			EnableUDP:        enableUDP,
			EnableBind:       enableBind,
			FileDir:          fileDir,
			DNSUpstreams:     dnsUpstreams,
			TunNet:           tunNet,
			TunnelEntrypoint: entrypoint,
			TransportPath:    path,
			ForwardStrategy:  fwdStrategy,
			ForwardTargets:   targets,
			Admission:        gsvc.Admission,
			Bypass:           gsvc.Bypass,
			Resolver:         gsvc.Resolver,
			Hosts:            gsvc.Hosts,
			Limiter:          gsvc.Limiter,
			CLimiter:         gsvc.CLimiter,
			RLimiter:         gsvc.RLimiter,
			Quotas:           strings.Join(gsvc.Quotas, ","),
			Cache:            gsvc.Cache,
		})
		if serr == nil {
			res.ImportedServices++
		}
	}

	return res, nil
}

// ImportConfig preserves the original signature for importing a YAML chain while leveraging ImportWorkspaceConfig.
func (s *ConfigService) ImportConfig(yamlContent string, customChainName string) (*models.ProxyChainDTO, error) {
	res, err := s.ImportWorkspaceConfig(yamlContent, customChainName)
	if err != nil {
		return nil, err
	}
	if res.PrimaryChain != nil {
		return res.PrimaryChain, nil
	}
	if res.ImportedServices > 0 {
		chains, _ := s.chainSvc.GetProxyChains()
		if len(chains) > 0 {
			return &chains[0], nil
		}
		return &models.ProxyChainDTO{Name: fmt.Sprintf("已导入 %d 个服务", res.ImportedServices)}, nil
	}
	return nil, errors.New("未在配置中识别到可导入的代理链或服务")
}

// ImportCLICommand converts a `gost -L ... -F ...` CLI command string to YAML via embedded gost.exe and imports everything into SQLite.
func (s *ConfigService) ImportCLICommand(cliText string, customLabel string) (*WorkspaceImportResult, error) {
	customGostPath := ""
	if settings, _ := s.settingsSvc.GetSettings(); settings != nil {
		customGostPath = settings.GostPath
	}
	yamlText, err := engine.ConvertCLIToYAML(cliText, customGostPath)
	if err != nil {
		return nil, err
	}
	return s.ImportWorkspaceConfig(yamlText, customLabel)
}

type backupSnapshot struct {
	Version    string                     `json:"version"`
	CreatedAt  time.Time                  `json:"createdAt"`
	Nodes      []models.NodeInput         `json:"nodes"`
	Chains     []backupChainRecord        `json:"chains"`
	Services   []models.GostServiceItem   `json:"services,omitempty"`
	Governance []models.GovernanceResource `json:"governance,omitempty"`
}

type backupChainRecord struct {
	Chain       models.ProxyChain `json:"chain"`
	NodeIndexes []int             `json:"nodeIndexes"`
}

// CreateBackup creates a timestamped snapshot of all nodes, proxy chains, services, and governance rules in %APPDATA%\GOST-Manager\config\backups.
func (s *ConfigService) CreateBackup() (*models.ConfigBackupInfo, error) {
	db := database.GetDB()
	if db == nil {
		return nil, errors.New("数据库未初始化")
	}
	paths, err := utils.GetAppPaths()
	if err != nil {
		return nil, err
	}

	var nodes []models.Node
	if err := db.Order("id ASC").Find(&nodes).Error; err != nil {
		return nil, err
	}

	nodeIdxByID := make(map[uint]int, len(nodes))
	snapNodes := make([]models.NodeInput, 0, len(nodes))
	for i := range nodes {
		dn, derr := DecryptNodeModel(&nodes[i])
		if derr != nil {
			continue
		}
		nodeIdxByID[nodes[i].ID] = len(snapNodes)
		snapNodes = append(snapNodes, models.NodeInput{
			Name:              dn.Name,
			Protocol:          dn.Protocol,
			ConnectorType:     dn.ConnectorType,
			DialerType:        dn.DialerType,
			SSHMode:           dn.SSHMode,
			Host:              dn.Host,
			Port:              dn.Port,
			Network:           dn.Network,
			Username:          dn.Username,
			Cipher:            dn.Cipher,
			Password:          nodes[i].Credential, // Still DPAPI-protected!
			PrivateKey:        nodes[i].PrivateKey, // Still DPAPI-protected!
			Passphrase:        nodes[i].Passphrase, // Still DPAPI-protected!
			HostKey:           dn.HostKey,
			TLSServerName:     dn.TLSServerName,
			SkipVerify:        dn.SkipVerify,
			TLSALPN:           dn.TLSALPN,
			UTLSFingerprint:   dn.UTLSFingerprint,
			TransportPath:     dn.TransportPath,
			TransportHost:     dn.TransportHost,
			TunnelID:          dn.TunnelID,
			Bypass:            dn.Bypass,
			Resolver:          dn.Resolver,
			Hosts:             dn.Hosts,
			MatcherRule:       dn.MatcherRule,
			MatcherPriority:   dn.MatcherPriority,
			ProbeJSON:         dn.ProbeJSON,
			ExtraMetadataJSON: dn.ExtraMetadataJSON,
			Remark:            dn.Remark,
		})
	}

	var chains []models.ProxyChain
	_ = db.Order("id ASC").Find(&chains).Error

	var snapChains []backupChainRecord
	for _, ch := range chains {
		var links []models.ProxyChainNode
		_ = db.Where("chain_id = ?", ch.ID).Order("sort_order ASC").Find(&links).Error
		var idxs []int
		for _, lk := range links {
			if pos, ok := nodeIdxByID[lk.NodeID]; ok {
				idxs = append(idxs, pos)
			}
		}
		snapChains = append(snapChains, backupChainRecord{
			Chain:       ch,
			NodeIndexes: idxs,
		})
	}

	var svcs []models.GostServiceItem
	_ = db.Order("id ASC").Find(&svcs).Error

	var govs []models.GovernanceResource
	_ = db.Order("id ASC").Find(&govs).Error

	snap := backupSnapshot{
		Version:    "2.0",
		CreatedAt:  time.Now(),
		Nodes:      snapNodes,
		Chains:     snapChains,
		Services:   svcs,
		Governance: govs,
	}

	data, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return nil, err
	}

	fileName := fmt.Sprintf("backup-%s.json", time.Now().Format("20060102-150405"))
	fullPath := filepath.Join(paths.BackupsDir, fileName)
	if err := os.WriteFile(fullPath, data, 0600); err != nil {
		return nil, fmt.Errorf("写入备份文件失败: %w", err)
	}

	info, _ := os.Stat(fullPath)
	utils.GetLogger().Infof("已创建全量工作台快照备份: %s", fileName)
	return &models.ConfigBackupInfo{
		FileName:  fileName,
		FilePath:  fullPath,
		Size:      info.Size(),
		CreatedAt: snap.CreatedAt,
	}, nil
}

// GetBackups lists all saved configuration backups sorted newest-first.
func (s *ConfigService) GetBackups() ([]models.ConfigBackupInfo, error) {
	paths, err := utils.GetAppPaths()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(paths.BackupsDir)
	if err != nil {
		return []models.ConfigBackupInfo{}, nil
	}

	var list []models.ConfigBackupInfo
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".json") {
			continue
		}
		fi, err := e.Info()
		if err != nil {
			continue
		}
		list = append(list, models.ConfigBackupInfo{
			FileName:  e.Name(),
			FilePath:  filepath.Join(paths.BackupsDir, e.Name()),
			Size:      fi.Size(),
			CreatedAt: fi.ModTime(),
		})
	}

	sort.Slice(list, func(i, j int) bool {
		return list[i].CreatedAt.After(list[j].CreatedAt)
	})
	return list, nil
}

// RestoreBackup restores nodes, proxy chains, services, and governance rules from a backup file.
func (s *ConfigService) RestoreBackup(fileName string) error {
	paths, err := utils.GetAppPaths()
	if err != nil {
		return err
	}
	cleanName := filepath.Base(fileName)
	fullPath := filepath.Join(paths.BackupsDir, cleanName)
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return fmt.Errorf("读取备份文件失败: %w", err)
	}

	var snap backupSnapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		return fmt.Errorf("备份文件格式无效: %w", err)
	}

	if engine.GetGostManager().IsRunning() {
		_ = engine.GetGostManager().Stop()
	}

	newIDs := make([]uint, len(snap.Nodes))
	for idx, n := range snap.Nodes {
		dto, err := s.nodeSvc.AddNode(n)
		if err != nil {
			return fmt.Errorf("恢复节点 [%s] 失败: %w", n.Name, err)
		}
		newIDs[idx] = dto.ID
	}

	for _, bc := range snap.Chains {
		var mapped []uint
		for _, pos := range bc.NodeIndexes {
			if pos >= 0 && pos < len(newIDs) && newIDs[pos] > 0 {
				mapped = append(mapped, newIDs[pos])
			}
		}
		_, err := s.chainSvc.CreateProxyChain(models.ProxyChainInput{
			Name:             bc.Chain.Name + " (已恢复)",
			Description:      bc.Chain.Description,
			LocalProtocol:    bc.Chain.LocalProtocol,
			LocalHost:        bc.Chain.LocalHost,
			LocalPort:        bc.Chain.LocalPort,
			HTTPHost:         bc.Chain.HTTPHost,
			HTTPPort:         bc.Chain.HTTPPort,
			EnableSOCKS5:     bc.Chain.EnableSOCKS5,
			EnableHTTP:       bc.Chain.EnableHTTP,
			SelectorStrategy: bc.Chain.SelectorStrategy,
			MaxFails:         bc.Chain.MaxFails,
			FailTimeoutSec:   bc.Chain.FailTimeoutSec,
			BindAuther:       bc.Chain.BindAuther,
			BindAdmission:    bc.Chain.BindAdmission,
			BindBypass:       bc.Chain.BindBypass,
			BindResolver:     bc.Chain.BindResolver,
			BindHosts:        bc.Chain.BindHosts,
			BindLimiter:      bc.Chain.BindLimiter,
			IsDefault:        false,
			NodeIDs:          mapped,
		})
		if err != nil {
			return err
		}
	}

	db := database.GetDB()
	if db != nil {
		for _, svc := range snap.Services {
			cp := svc
			cp.ID = 0
			cp.Name = fmt.Sprintf("%s-restored-%s", svc.Name, time.Now().Format("150405"))
			_ = db.Create(&cp).Error
		}
		for _, gov := range snap.Governance {
			cp := gov
			cp.ID = 0
			_ = db.Create(&cp).Error
		}
	}

	utils.GetLogger().Infof("已从备份 [%s] 恢复 %d 个节点、%d 条代理链、%d 个服务与 %d 项治理规则",
		cleanName, len(snap.Nodes), len(snap.Chains), len(snap.Services), len(snap.Governance))
	return nil
}

// DeleteBackup deletes a backup snapshot file.
func (s *ConfigService) DeleteBackup(fileName string) error {
	paths, err := utils.GetAppPaths()
	if err != nil {
		return err
	}
	cleanName := filepath.Base(fileName)
	return os.Remove(filepath.Join(paths.BackupsDir, cleanName))
}
