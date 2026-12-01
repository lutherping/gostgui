package engine

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"GOST-Manager/backend/models"
	"GOST-Manager/backend/security"
	"GOST-Manager/backend/utils"
)

// ProxyStatus summarizes live GOST engine state, per-service telemetry, quota usage, and real-time traffic metrics.
type ProxyStatus struct {
	Running            bool                                      `json:"running"`
	RunMode            string                                    `json:"runMode"` // "unified" | "chain"
	PID                int                                       `json:"pid"`
	ChainID            uint                                      `json:"chainId"`
	ChainName          string                                    `json:"chainName"`
	Socks5Listen       string                                    `json:"socks5Listen"`
	HTTPListen         string                                    `json:"httpListen"`
	APIListen          string                                    `json:"apiListen"`
	MetricsListen      string                                    `json:"metricsListen"`
	ActiveServiceCount int                                       `json:"activeServiceCount"`
	StartedAt          string                                    `json:"startedAt"`
	UptimeSeconds      int64                                     `json:"uptimeSeconds"`
	UploadBytes        uint64                                    `json:"uploadBytes"`
	DownloadBytes      uint64                                    `json:"downloadBytes"`
	UploadSpeed        uint64                                    `json:"uploadSpeed"`   // bytes/sec
	DownloadSpeed      uint64                                    `json:"downloadSpeed"` // bytes/sec
	TotalConns         uint64                                    `json:"totalConns"`
	CurrentConns       uint64                                    `json:"currentConns"`
	LastError          string                                    `json:"lastError"`
	ExitIP             string                                    `json:"exitIp"`
	ExitRegion         string                                    `json:"exitRegion"`
	LatencyMs          int64                                     `json:"latencyMs"`
	GostBinaryPath     string                                    `json:"gostBinaryPath"`
	GostVersion        string                                    `json:"gostVersion"`
	ServiceStats       map[string]models.ServiceRuntimeTelemetry `json:"serviceStats,omitempty"`
	QuotaStats         map[string]models.QuotaRuntimeStatus      `json:"quotaStats,omitempty"`
}

// GostManager coordinates the primary active GOST v3 subprocess, config lifecycle, hot reload, and live API telemetry.
type GostManager struct {
	mu                 sync.RWMutex
	proc               *ManagedProcess
	runMode            string
	activeChain        *models.ProxyChain
	socks5Listen       string
	httpListen         string
	apiAddr            string
	apiUser            string
	apiPass            string
	metricsAddr        string
	activeServiceCount int
	configPath         string
	lastError          string
	exitIP             string
	exitRegion         string
	latencyMs          int64
	uploadBytes        uint64
	downloadBytes      uint64
	uploadSpeed        uint64
	downloadSpeed      uint64
	totalConns         uint64
	currentConns       uint64
	serviceStats       map[string]models.ServiceRuntimeTelemetry
	quotaStats         map[string]models.QuotaRuntimeStatus
	stopPollCh         chan struct{}
	emitHandler        func(eventName string, data any)
}

var (
	managerInstance *GostManager
	managerOnce     sync.Once
)

// GetGostManager returns the singleton GostManager.
func GetGostManager() *GostManager {
	managerOnce.Do(func() {
		managerInstance = &GostManager{
			serviceStats: make(map[string]models.ServiceRuntimeTelemetry),
			quotaStats:   make(map[string]models.QuotaRuntimeStatus),
		}
	})
	return managerInstance
}

// SetEmitter binds the Wails EventsEmit callback.
func (gm *GostManager) SetEmitter(fn func(eventName string, data any)) {
	gm.mu.Lock()
	defer gm.mu.Unlock()
	gm.emitHandler = fn
}

func (gm *GostManager) emit(event string, data any) {
	gm.mu.RLock()
	fn := gm.emitHandler
	gm.mu.RUnlock()
	if fn != nil {
		fn(event, data)
	}
}

// StartChain generates the GOST v3 config for the given chain + ordered nodes and launches gost.exe.
func (gm *GostManager) StartChain(chain *models.ProxyChain, orderedNodes []*models.DecryptedNode, settings *models.AppSettings) (*ProxyStatus, error) {
	if chain == nil {
		return nil, errors.New("请选择要启动的代理链")
	}
	if len(orderedNodes) == 0 {
		return nil, errors.New("所选代理链不包含任何节点，请先向代理链添加节点")
	}

	pool := make(map[uint]*models.DecryptedNode, len(orderedNodes))
	for _, dn := range orderedNodes {
		if dn != nil {
			pool[dn.ID] = dn
		}
	}

	return gm.StartUnified(UnifiedBuildInput{
		Chains: []ChainBundle{
			{
				Chain:        chain,
				OrderedNodes: orderedNodes,
				NodePool:     pool,
				ExposeLocal:  true,
			},
		},
	}, chain, "chain", settings)
}

// StartUnified compiles and launches a full-featured GOST v3 workspace (multiple Services + ProxyChains + Governance + Certs).
func (gm *GostManager) StartUnified(buildIn UnifiedBuildInput, primaryChain *models.ProxyChain, runMode string, settings *models.AppSettings) (*ProxyStatus, error) {
	if gm.IsRunning() {
		if err := gm.Stop(); err != nil {
			return nil, fmt.Errorf("停止当前运行中的引擎失败: %w", err)
		}
	}

	customGostPath := ""
	logLevel := "info"
	extraArgs := ""
	customAPIAddr := ""
	metricsAddr := ""
	pprofAddr := ""
	if settings != nil {
		customGostPath = settings.GostPath
		if settings.LogLevel != "" {
			logLevel = settings.LogLevel
		}
		extraArgs = settings.GostExtraArgs
		if settings.ExposeAPI && strings.TrimSpace(settings.CustomAPIAddr) != "" {
			customAPIAddr = strings.TrimSpace(settings.CustomAPIAddr)
		}
		if settings.ExposeMetrics && strings.TrimSpace(settings.MetricsAddr) != "" {
			metricsAddr = strings.TrimSpace(settings.MetricsAddr)
		}
		if settings.ExposePprof && strings.TrimSpace(settings.PprofAddr) != "" {
			pprofAddr = strings.TrimSpace(settings.PprofAddr)
		}
	}

	exePath, err := EnsureGostBinary(customGostPath)
	if err != nil {
		return nil, err
	}

	apiAddr := customAPIAddr
	if apiAddr == "" {
		apiPort, perr := AllocateFreeLocalPort()
		if perr != nil {
			return nil, fmt.Errorf("分配本地控制端口失败: %w", perr)
		}
		apiAddr = fmt.Sprintf("127.0.0.1:%d", apiPort)
	}
	var tokenBuf [12]byte
	_, _ = rand.Read(tokenBuf[:])
	apiUser := "gostmgr"
	apiPass := hex.EncodeToString(tokenBuf[:])
	utils.GetLogger().RegisterSecret(apiPass)

	buildIn.Options = GenerateOptions{
		MaskSensitive: false,
		LogLevel:      logLevel,
		APIAddr:       apiAddr,
		APIUser:       apiUser,
		APIPassword:   apiPass,
		MetricsAddr:   metricsAddr,
		PprofAddr:     pprofAddr,
	}

	gostCfg, _, err := GenerateUnifiedWorkspaceConfig(buildIn)
	if err != nil {
		security.CleanupAllRuntimeKeys()
		return nil, err
	}

	// Pre-check TCP listener ports so we report clear port conflict messages before spawning gost.exe
	seenPorts := make(map[string]string)
	for _, svc := range gostCfg.Services {
		if svc == nil || svc.Listener == nil || svc.Addr == "" {
			continue
		}
		lType := strings.ToLower(svc.Listener.Type)
		// Skip remote bind listeners (rtcp/rudp/runix) and virtual NICs (tun/tungo/tap)
		if lType == "rtcp" || lType == "rudp" || lType == "runix" || lType == "tun" || lType == "tungo" || lType == "tap" || lType == "serial" || lType == "unix" || lType == "icmp" {
			continue
		}
		if isTCPBasedListener(lType) {
			h, pStr, splitErr := net.SplitHostPort(svc.Addr)
			if splitErr == nil {
				p, _ := strconv.Atoi(pStr)
				if p > 0 {
					normHost := h
					if normHost == "" || normHost == "0.0.0.0" || normHost == "::" {
						normHost = "127.0.0.1"
					}
					portKey := fmt.Sprintf("%s:%d", strings.ToLower(normHost), p)
					if prevSvc, dup := seenPorts[portKey]; dup {
						security.CleanupAllRuntimeKeys()
						return nil, fmt.Errorf("服务 [%s] 与 [%s] 监听了冲突的本地端口 (%s)", prevSvc, svc.Name, svc.Addr)
					}
					seenPorts[portKey] = svc.Name
					if cerr := CheckPortAvailable(normHost, p); cerr != nil {
						security.CleanupAllRuntimeKeys()
						return nil, fmt.Errorf("服务 [%s] %w", svc.Name, cerr)
					}
				}
			}
		}
	}

	yamlContent, err := RenderYAML(gostCfg)
	if err != nil {
		security.CleanupAllRuntimeKeys()
		return nil, err
	}

	paths, err := utils.GetAppPaths()
	if err != nil {
		security.CleanupAllRuntimeKeys()
		return nil, err
	}

	runtimeCfgPath := filepath.Join(paths.ConfigsDir, "active_runtime.yaml")
	if err := os.WriteFile(runtimeCfgPath, []byte(yamlContent), 0600); err != nil {
		security.CleanupAllRuntimeKeys()
		return nil, fmt.Errorf("写入运行时配置失败: %w", err)
	}

	args := []string{"-C", runtimeCfgPath}
	if strings.TrimSpace(extraArgs) != "" {
		args = append(args, splitCLIArgs(extraArgs)...)
	}

	log := utils.GetLogger()
	var socks5Listen, httpListen string
	var probeTCPAddr string
	for _, svc := range gostCfg.Services {
		if strings.HasPrefix(svc.Name, "local-socks5") && socks5Listen == "" {
			socks5Listen = svc.Addr
		} else if strings.HasPrefix(svc.Name, "local-http") && httpListen == "" {
			httpListen = svc.Addr
		} else if svc.Handler != nil && (svc.Handler.Type == "socks5" || svc.Handler.Type == "auto") && socks5Listen == "" && svc.Listener != nil && svc.Listener.Type == "tcp" {
			socks5Listen = normalizeLoopbackAddr(svc.Addr)
		} else if svc.Handler != nil && svc.Handler.Type == "http" && svc.Forwarder == nil && httpListen == "" && svc.Listener != nil && svc.Listener.Type == "tcp" {
			httpListen = normalizeLoopbackAddr(svc.Addr)
		}
		if probeTCPAddr == "" && svc.Listener != nil && svc.Listener.Type == "tcp" && svc.Addr != "" {
			probeTCPAddr = normalizeLoopbackAddr(svc.Addr)
		}
	}

	titleLabel := "GOST 全功能工作台"
	if primaryChain != nil && primaryChain.Name != "" {
		titleLabel = primaryChain.Name
	}
	log.Infof("正在启动 GOST 引擎 [%s] (共加载 %d 个服务, %d 条代理链)...", titleLabel, len(gostCfg.Services), len(gostCfg.Chains))

	mp, err := StartProcess(exePath, args, func(line string) {
		log.LogGostLine(line)
	}, func(pid int, exitErr error, unexpected bool) {
		gm.handleProcessExit(pid, exitErr, unexpected)
	})
	if err != nil {
		_ = os.Remove(runtimeCfgPath)
		security.CleanupAllRuntimeKeys()
		gm.mu.Lock()
		gm.lastError = err.Error()
		gm.mu.Unlock()
		gm.emit("gost:error", map[string]any{"message": err.Error()})
		return nil, err
	}

	// Wait for GOST control API (or primary TCP listener) to become ready within 4 seconds
	waitAddr := apiAddr
	if strings.HasPrefix(waitAddr, ":") {
		waitAddr = "127.0.0.1" + waitAddr
	}
	if err := waitLocalListenerReady(mp, waitAddr, 4*time.Second); err != nil {
		_ = mp.Stop(2 * time.Second)
		_ = os.Remove(runtimeCfgPath)
		security.CleanupAllRuntimeKeys()
		gm.mu.Lock()
		gm.lastError = err.Error()
		gm.mu.Unlock()
		log.Errorf("GOST 启动自检失败: %v", err)
		gm.emit("gost:error", map[string]any{"message": err.Error()})
		return nil, err
	}
	if probeTCPAddr != "" {
		_ = waitLocalListenerReady(mp, probeTCPAddr, 1500*time.Millisecond)
	}

	stopPoll := make(chan struct{})
	var chainCopy *models.ProxyChain
	if primaryChain != nil {
		cp := *primaryChain
		chainCopy = &cp
	}
	if runMode == "" {
		runMode = "unified"
	}

	gm.mu.Lock()
	gm.proc = mp
	gm.runMode = runMode
	gm.activeChain = chainCopy
	gm.socks5Listen = socks5Listen
	gm.httpListen = httpListen
	gm.apiAddr = waitAddr
	gm.apiUser = apiUser
	gm.apiPass = apiPass
	gm.metricsAddr = metricsAddr
	gm.activeServiceCount = len(gostCfg.Services)
	gm.configPath = runtimeCfgPath
	gm.lastError = ""
	if chainCopy != nil {
		gm.exitIP = chainCopy.ExitIP
		gm.exitRegion = chainCopy.ExitRegion
		gm.latencyMs = chainCopy.TestLatency
	} else {
		gm.exitIP = ""
		gm.exitRegion = ""
		gm.latencyMs = 0
	}
	gm.uploadBytes = 0
	gm.downloadBytes = 0
	gm.uploadSpeed = 0
	gm.downloadSpeed = 0
	gm.totalConns = 0
	gm.currentConns = 0
	gm.serviceStats = make(map[string]models.ServiceRuntimeTelemetry)
	gm.quotaStats = make(map[string]models.QuotaRuntimeStatus)
	gm.stopPollCh = stopPoll
	gm.mu.Unlock()

	go gm.pollStatsLoop(stopPoll, waitAddr, apiUser, apiPass)

	status := gm.GetStatus(customGostPath)
	log.Infof("GOST 引擎启动成功 (PID=%d, 活跃服务=%d, API=%s)", mp.PID(), len(gostCfg.Services), waitAddr)
	gm.emit("gost:started", status)
	gm.emit("gost:status", status)
	return status, nil
}

// HotReloadUnified updates active_runtime.yaml and triggers GOST's live `/config/reload` REST API without dropping unaffected connections.
func (gm *GostManager) HotReloadUnified(buildIn UnifiedBuildInput, primaryChain *models.ProxyChain, runMode string, settings *models.AppSettings) (*ProxyStatus, error) {
	if !gm.IsRunning() {
		return gm.StartUnified(buildIn, primaryChain, runMode, settings)
	}

	gm.mu.RLock()
	apiAddr := gm.apiAddr
	apiUser := gm.apiUser
	apiPass := gm.apiPass
	cfgPath := gm.configPath
	metricsAddr := gm.metricsAddr
	gm.mu.RUnlock()

	if apiAddr == "" || cfgPath == "" {
		return gm.StartUnified(buildIn, primaryChain, runMode, settings)
	}

	logLevel := "info"
	customGostPath := ""
	pprofAddr := ""
	if settings != nil {
		customGostPath = settings.GostPath
		if settings.LogLevel != "" {
			logLevel = settings.LogLevel
		}
		if settings.ExposePprof {
			pprofAddr = settings.PprofAddr
		}
	}

	buildIn.Options = GenerateOptions{
		MaskSensitive: false,
		LogLevel:      logLevel,
		APIAddr:       apiAddr,
		APIUser:       apiUser,
		APIPassword:   apiPass,
		MetricsAddr:   metricsAddr,
		PprofAddr:     pprofAddr,
	}

	gostCfg, _, err := GenerateUnifiedWorkspaceConfig(buildIn)
	if err != nil {
		return nil, err
	}
	yamlContent, err := RenderYAML(gostCfg)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(cfgPath, []byte(yamlContent), 0600); err != nil {
		return nil, err
	}

	client := &http.Client{Timeout: 3 * time.Second}
	reloadURL := fmt.Sprintf("http://%s/config/reload", apiAddr)
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, reloadURL, nil)
	if err != nil {
		return gm.StartUnified(buildIn, primaryChain, runMode, settings)
	}
	req.SetBasicAuth(apiUser, apiPass)
	resp, err := client.Do(req)
	if err != nil {
		utils.GetLogger().Warnf("GOST API 热重载连接受阻 (%v)，自动切换为平滑重启...", err)
		return gm.StartUnified(buildIn, primaryChain, runMode, settings)
	}
	_ = resp.Body.Close()
	if resp.StatusCode >= 300 {
		utils.GetLogger().Warnf("GOST API 热重载返回状态 %d，自动切换为平滑重启...", resp.StatusCode)
		return gm.StartUnified(buildIn, primaryChain, runMode, settings)
	}

	var socks5Listen, httpListen string
	for _, svc := range gostCfg.Services {
		if strings.HasPrefix(svc.Name, "local-socks5") && socks5Listen == "" {
			socks5Listen = svc.Addr
		} else if strings.HasPrefix(svc.Name, "local-http") && httpListen == "" {
			httpListen = svc.Addr
		}
	}

	var chainCopy *models.ProxyChain
	if primaryChain != nil {
		cp := *primaryChain
		chainCopy = &cp
	}

	gm.mu.Lock()
	gm.runMode = runMode
	gm.activeChain = chainCopy
	gm.socks5Listen = socks5Listen
	gm.httpListen = httpListen
	gm.activeServiceCount = len(gostCfg.Services)
	gm.mu.Unlock()

	utils.GetLogger().Infof("GOST 引擎已完成零停机热重载 (当前活跃服务=%d)", len(gostCfg.Services))
	st := gm.GetStatus(customGostPath)
	gm.emit("gost:status", st)
	return st, nil
}

// ResetQuota resets a named traffic quota counter immediately via GOST's live control API.
func (gm *GostManager) ResetQuota(quotaName string) error {
	if !gm.IsRunning() {
		return errors.New("GOST 引擎当前未运行，请启动引擎后再执行在线配额重置")
	}
	gm.mu.RLock()
	apiAddr := gm.apiAddr
	apiUser := gm.apiUser
	apiPass := gm.apiPass
	gm.mu.RUnlock()

	client := &http.Client{Timeout: 3 * time.Second}
	u := fmt.Sprintf("http://%s/config/quotas/%s/reset", apiAddr, url.PathEscape(strings.TrimSpace(quotaName)))
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, u, nil)
	if err != nil {
		return err
	}
	req.SetBasicAuth(apiUser, apiPass)
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("请求 GOST 控制接口失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("重置流量配额失败 (HTTP %d)", resp.StatusCode)
	}
	utils.GetLogger().Infof("已在线重置流量配额计数器 [%s]", quotaName)
	return nil
}

// Stop terminates the managed GOST v3 subprocess by handle/PID and cleans up temporary key & config files.
func (gm *GostManager) Stop() error {
	gm.mu.Lock()
	proc := gm.proc
	stopPoll := gm.stopPollCh
	cfgPath := gm.configPath
	chainName := ""
	if gm.activeChain != nil {
		chainName = gm.activeChain.Name
	}
	gm.proc = nil
	gm.stopPollCh = nil
	gm.configPath = ""
	gm.uploadSpeed = 0
	gm.downloadSpeed = 0
	gm.currentConns = 0
	gm.activeServiceCount = 0
	gm.serviceStats = make(map[string]models.ServiceRuntimeTelemetry)
	gm.quotaStats = make(map[string]models.QuotaRuntimeStatus)
	gm.mu.Unlock()

	if stopPoll != nil {
		close(stopPoll)
	}

	var stopErr error
	if proc != nil {
		pid := proc.PID()
		stopErr = proc.Stop(4 * time.Second)
		utils.GetLogger().Infof("已停止 GOST 引擎进程 (PID=%d, 上下文=%s)", pid, chainName)
	}

	if cfgPath != "" {
		_ = os.Remove(cfgPath)
	}
	security.CleanupAllRuntimeKeys()

	status := gm.GetStatus("")
	gm.emit("gost:stopped", status)
	gm.emit("gost:status", status)
	return stopErr
}

func (gm *GostManager) handleProcessExit(pid int, exitErr error, unexpected bool) {
	if !unexpected {
		return
	}
	errMsg := fmt.Sprintf("GOST 进程 (PID=%d) 异常退出", pid)
	if exitErr != nil {
		errMsg = fmt.Sprintf("GOST 进程 (PID=%d) 异常退出: %v", pid, exitErr)
	}
	utils.GetLogger().Error(errMsg)

	gm.mu.Lock()
	if gm.stopPollCh != nil {
		close(gm.stopPollCh)
		gm.stopPollCh = nil
	}
	if gm.configPath != "" {
		_ = os.Remove(gm.configPath)
		gm.configPath = ""
	}
	gm.proc = nil
	gm.lastError = errMsg
	gm.uploadSpeed = 0
	gm.downloadSpeed = 0
	gm.currentConns = 0
	gm.activeServiceCount = 0
	gm.serviceStats = make(map[string]models.ServiceRuntimeTelemetry)
	gm.mu.Unlock()

	security.CleanupAllRuntimeKeys()
	status := gm.GetStatus("")
	gm.emit("gost:error", map[string]any{"message": errMsg})
	gm.emit("gost:stopped", status)
	gm.emit("gost:status", status)
}

func (gm *GostManager) pollStatsLoop(stopCh chan struct{}, apiAddr, apiUser, apiPass string) {
	client := &http.Client{Timeout: 850 * time.Millisecond}
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	var prevUp, prevDown uint64
	prevSvcBytes := make(map[string][2]uint64)
	svcURL := fmt.Sprintf("http://%s/config/services", apiAddr)
	quotaURL := fmt.Sprintf("http://%s/config/quotas", apiAddr)

	for {
		select {
		case <-stopCh:
			return
		case <-ticker.C:
			req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, svcURL, nil)
			if err != nil {
				continue
			}
			req.SetBasicAuth(apiUser, apiPass)
			resp, err := client.Do(req)
			if err != nil {
				continue
			}

			var payload struct {
				Data struct {
					List []struct {
						Name   string `json:"name"`
						Status *struct {
							State          string `json:"state"`
							StoppedByLimit bool   `json:"stoppedByLimit"`
							Events         []struct {
								Time int64  `json:"time"`
								Msg  string `json:"msg"`
							} `json:"events"`
							Stats *struct {
								TotalConns   uint64 `json:"totalConns"`
								CurrentConns uint64 `json:"currentConns"`
								TotalErrs    uint64 `json:"totalErrs"`
								InputBytes   uint64 `json:"inputBytes"`
								OutputBytes  uint64 `json:"outputBytes"`
							} `json:"stats"`
						} `json:"status"`
					} `json:"list"`
				} `json:"data"`
			}
			decErr := json.NewDecoder(resp.Body).Decode(&payload)
			_ = resp.Body.Close()
			if decErr != nil {
				continue
			}

			var totalIn, totalOut, totalConns, currConns uint64
			liveSvcMap := make(map[string]models.ServiceRuntimeTelemetry, len(payload.Data.List))

			for _, svc := range payload.Data.List {
				tel := models.ServiceRuntimeTelemetry{State: "running"}
				if svc.Status != nil {
					if svc.Status.State != "" {
						tel.State = svc.Status.State
					}
					tel.StoppedByLimit = svc.Status.StoppedByLimit
					if len(svc.Status.Events) > 0 {
						tel.LastEvent = svc.Status.Events[len(svc.Status.Events)-1].Msg
					}
					if svc.Status.Stats != nil {
						inB := svc.Status.Stats.InputBytes
						outB := svc.Status.Stats.OutputBytes
						prevPair := prevSvcBytes[svc.Name]
						var sUp, sDown uint64
						if inB >= prevPair[0] {
							sUp = inB - prevPair[0]
						}
						if outB >= prevPair[1] {
							sDown = outB - prevPair[1]
						}
						prevSvcBytes[svc.Name] = [2]uint64{inB, outB}

						tel.TotalConns = svc.Status.Stats.TotalConns
						tel.CurrentConns = svc.Status.Stats.CurrentConns
						tel.TotalErrs = svc.Status.Stats.TotalErrs
						tel.InputBytes = inB
						tel.OutputBytes = outB
						tel.UploadSpeed = sUp
						tel.DownloadSpeed = sDown

						totalIn += inB
						totalOut += outB
						totalConns += svc.Status.Stats.TotalConns
						currConns += svc.Status.Stats.CurrentConns
					}
				}
				liveSvcMap[svc.Name] = tel
			}

			// Poll quotas if any
			liveQuotaMap := make(map[string]models.QuotaRuntimeStatus)
			if qReq, qErr := http.NewRequestWithContext(context.Background(), http.MethodGet, quotaURL, nil); qErr == nil {
				qReq.SetBasicAuth(apiUser, apiPass)
				if qResp, dErr := client.Do(qReq); dErr == nil {
					var qPayload struct {
						Data struct {
							List []struct {
								Name   string `json:"name"`
								Status *struct {
									Used      uint64 `json:"used"`
									Limit     uint64 `json:"limit"`
									Active    bool   `json:"active"`
									Expired   bool   `json:"expired"`
									Blocked   bool   `json:"blocked"`
									Direction string `json:"direction"`
								} `json:"status"`
							} `json:"list"`
						} `json:"data"`
					}
					if json.NewDecoder(qResp.Body).Decode(&qPayload) == nil {
						for _, q := range qPayload.Data.List {
							if q.Status != nil {
								liveQuotaMap[q.Name] = models.QuotaRuntimeStatus{
									Used:      q.Status.Used,
									Limit:     q.Status.Limit,
									Active:    q.Status.Active,
									Expired:   q.Status.Expired,
									Blocked:   q.Status.Blocked,
									Direction: q.Status.Direction,
								}
							}
						}
					}
					_ = qResp.Body.Close()
				}
			}

			var upSpeed, downSpeed uint64
			if totalIn >= prevUp {
				upSpeed = totalIn - prevUp
			}
			if totalOut >= prevDown {
				downSpeed = totalOut - prevDown
			}
			prevUp = totalIn
			prevDown = totalOut

			gm.mu.Lock()
			gm.uploadBytes = totalIn
			gm.downloadBytes = totalOut
			gm.uploadSpeed = upSpeed
			gm.downloadSpeed = downSpeed
			gm.totalConns = totalConns
			gm.currentConns = currConns
			gm.activeServiceCount = len(payload.Data.List)
			gm.serviceStats = liveSvcMap
			gm.quotaStats = liveQuotaMap
			gm.mu.Unlock()

			gm.emit("gost:status", gm.GetStatus(""))
		}
	}
}

// UpdateExitInfo updates cached exit IP and latency on the active status and broadcasts gost:status.
func (gm *GostManager) UpdateExitInfo(exitIP, exitRegion string, latencyMs int64) {
	gm.mu.Lock()
	if exitIP != "" {
		gm.exitIP = exitIP
	}
	if exitRegion != "" {
		gm.exitRegion = exitRegion
	}
	if latencyMs > 0 {
		gm.latencyMs = latencyMs
	}
	gm.mu.Unlock()
	gm.emit("gost:status", gm.GetStatus(""))
}

func (gm *GostManager) IsRunning() bool {
	gm.mu.RLock()
	proc := gm.proc
	gm.mu.RUnlock()
	return proc != nil && proc.IsRunning()
}

func (gm *GostManager) ActiveSocks5Addr() string {
	gm.mu.RLock()
	defer gm.mu.RUnlock()
	if gm.proc != nil && gm.proc.IsRunning() {
		return gm.socks5Listen
	}
	return ""
}

func (gm *GostManager) ActiveHTTPAddr() string {
	gm.mu.RLock()
	defer gm.mu.RUnlock()
	if gm.proc != nil && gm.proc.IsRunning() {
		return gm.httpListen
	}
	return ""
}

// GetServiceRuntimeMap returns a thread-safe copy of live service telemetry.
func (gm *GostManager) GetServiceRuntimeMap() map[string]models.ServiceRuntimeTelemetry {
	gm.mu.RLock()
	defer gm.mu.RUnlock()
	out := make(map[string]models.ServiceRuntimeTelemetry, len(gm.serviceStats))
	for k, v := range gm.serviceStats {
		out[k] = v
	}
	return out
}

// GetQuotaRuntimeMap returns a thread-safe copy of live quota counters.
func (gm *GostManager) GetQuotaRuntimeMap() map[string]models.QuotaRuntimeStatus {
	gm.mu.RLock()
	defer gm.mu.RUnlock()
	out := make(map[string]models.QuotaRuntimeStatus, len(gm.quotaStats))
	for k, v := range gm.quotaStats {
		out[k] = v
	}
	return out
}

// GetStatus returns a snapshot of the current GOST engine status.
func (gm *GostManager) GetStatus(customGostPath string) *ProxyStatus {
	gm.mu.RLock()
	proc := gm.proc
	runMode := gm.runMode
	chain := gm.activeChain
	socks5 := gm.socks5Listen
	httpL := gm.httpListen
	apiL := gm.apiAddr
	metricsL := gm.metricsAddr
	svcCnt := gm.activeServiceCount
	lastErr := gm.lastError
	exitIP := gm.exitIP
	exitRegion := gm.exitRegion
	latency := gm.latencyMs
	upBytes := gm.uploadBytes
	downBytes := gm.downloadBytes
	upSpeed := gm.uploadSpeed
	downSpeed := gm.downloadSpeed
	totalConns := gm.totalConns
	currConns := gm.currentConns
	svcCopy := make(map[string]models.ServiceRuntimeTelemetry, len(gm.serviceStats))
	for k, v := range gm.serviceStats {
		svcCopy[k] = v
	}
	quotaCopy := make(map[string]models.QuotaRuntimeStatus, len(gm.quotaStats))
	for k, v := range gm.quotaStats {
		quotaCopy[k] = v
	}
	gm.mu.RUnlock()

	st := &ProxyStatus{
		Running:            proc != nil && proc.IsRunning(),
		RunMode:            runMode,
		Socks5Listen:       socks5,
		HTTPListen:         httpL,
		APIListen:          apiL,
		MetricsListen:      metricsL,
		ActiveServiceCount: svcCnt,
		LastError:          lastErr,
		ExitIP:             exitIP,
		ExitRegion:         exitRegion,
		LatencyMs:          latency,
		UploadBytes:        upBytes,
		DownloadBytes:      downBytes,
		UploadSpeed:        upSpeed,
		DownloadSpeed:      downSpeed,
		TotalConns:         totalConns,
		CurrentConns:       currConns,
		ServiceStats:       svcCopy,
		QuotaStats:         quotaCopy,
	}
	if chain != nil {
		st.ChainID = chain.ID
		st.ChainName = chain.Name
	} else if st.Running && svcCnt > 0 {
		st.ChainName = fmt.Sprintf("全功能工作台 (%d 个活跃服务)", svcCnt)
	}
	if st.Running {
		st.PID = proc.PID()
		started := proc.StartedAt()
		if !started.IsZero() {
			st.StartedAt = started.Format("2006-01-02 15:04:05")
			st.UptimeSeconds = int64(time.Since(started).Seconds())
		}
	}
	if paths, err := utils.GetAppPaths(); err == nil {
		if customGostPath != "" {
			st.GostBinaryPath = customGostPath
		} else {
			st.GostBinaryPath = paths.GostExePath
		}
	}
	return st
}

// EphemeralInstance represents an isolated temporary GOST v3 subprocess on 127.0.0.1:<free_port> for testing chains.
type EphemeralInstance struct {
	Socks5Addr string
	Proc       *ManagedProcess
	ConfigPath string
	KeyFiles   []string
	StderrLogs []string
	logMu      sync.Mutex
}

// Stop terminates ONLY this ephemeral test GOST process and removes its temporary files.
func (ei *EphemeralInstance) Stop() {
	if ei == nil {
		return
	}
	if ei.Proc != nil {
		_ = ei.Proc.Stop(2500 * time.Millisecond)
	}
	if ei.ConfigPath != "" {
		_ = os.Remove(ei.ConfigPath)
	}
	for _, kf := range ei.KeyFiles {
		_ = os.Remove(kf)
	}
}

func (ei *EphemeralInstance) DiagnosticSummary() string {
	if ei == nil {
		return ""
	}
	ei.logMu.Lock()
	defer ei.logMu.Unlock()
	if len(ei.StderrLogs) == 0 {
		return ""
	}
	start := 0
	if len(ei.StderrLogs) > 4 {
		start = len(ei.StderrLogs) - 4
	}
	return utils.GetLogger().Sanitize(strings.Join(ei.StderrLogs[start:], " | "))
}

// StartEphemeralChain launches an isolated temporary GOST v3 instance for end-to-end multi-hop chain verification.
func StartEphemeralChain(orderedNodes []*models.DecryptedNode, customGostPath string) (*EphemeralInstance, error) {
	if len(orderedNodes) == 0 {
		return nil, errors.New("代理链节点列表为空")
	}
	exePath, err := EnsureGostBinary(customGostPath)
	if err != nil {
		return nil, err
	}
	freePort, err := AllocateFreeLocalPort()
	if err != nil {
		return nil, err
	}
	socksAddr := net.JoinHostPort("127.0.0.1", strconv.Itoa(freePort))

	dummyChain := &models.ProxyChain{
		ID:           0,
		Name:         "ephemeral-test",
		EnableSOCKS5: true,
		EnableHTTP:   false,
	}
	cfg, keyFiles, err := GenerateChainConfig(dummyChain, orderedNodes, GenerateOptions{
		MaskSensitive:      false,
		LogLevel:           "debug",
		OverrideSocks5Addr: socksAddr,
		DisableHTTP:        true,
	})
	if err != nil {
		return nil, err
	}
	yamlStr, err := RenderYAML(cfg)
	if err != nil {
		for _, kf := range keyFiles {
			_ = os.Remove(kf)
		}
		return nil, err
	}

	paths, err := utils.GetAppPaths()
	if err != nil {
		for _, kf := range keyFiles {
			_ = os.Remove(kf)
		}
		return nil, err
	}

	var randBuf [6]byte
	_, _ = rand.Read(randBuf[:])
	cfgPath := filepath.Join(paths.ConfigsDir, fmt.Sprintf("test_chain_%s.yaml", hex.EncodeToString(randBuf[:])))
	if err := os.WriteFile(cfgPath, []byte(yamlStr), 0600); err != nil {
		for _, kf := range keyFiles {
			_ = os.Remove(kf)
		}
		return nil, err
	}

	inst := &EphemeralInstance{
		Socks5Addr: socksAddr,
		ConfigPath: cfgPath,
		KeyFiles:   keyFiles,
	}

	mp, err := StartProcess(exePath, []string{"-C", cfgPath}, func(line string) {
		lower := strings.ToLower(line)
		if strings.Contains(lower, "error") || strings.Contains(lower, "fail") || strings.Contains(lower, "ssh") || strings.Contains(lower, "refused") || strings.Contains(lower, "prohibited") {
			inst.logMu.Lock()
			inst.StderrLogs = append(inst.StderrLogs, line)
			inst.logMu.Unlock()
		}
	}, nil)
	if err != nil {
		inst.Stop()
		return nil, err
	}
	inst.Proc = mp

	if err := waitLocalListenerReady(mp, socksAddr, 3500*time.Millisecond); err != nil {
		diag := inst.DiagnosticSummary()
		inst.Stop()
		if diag != "" {
			return nil, fmt.Errorf("%w (%s)", err, diag)
		}
		return nil, err
	}

	return inst, nil
}

func isTCPBasedListener(lType string) bool {
	switch lType {
	case "tcp", "tls", "mtls", "mtcp", "ws", "wss", "mws", "mwss", "h2", "h2c", "http2", "grpc", "ssh", "sshd", "pht", "ohttp", "otls":
		return true
	default:
		return false
	}
}

func normalizeLoopbackAddr(addr string) string {
	addr = strings.TrimSpace(addr)
	if strings.HasPrefix(addr, ":") {
		return "127.0.0.1" + addr
	}
	if strings.HasPrefix(addr, "0.0.0.0:") {
		return "127.0.0.1:" + strings.TrimPrefix(addr, "0.0.0.0:")
	}
	return addr
}

func waitLocalListenerReady(mp *ManagedProcess, addr string, timeout time.Duration) error {
	if addr == "" {
		return nil
	}
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if !mp.IsRunning() {
			return errors.New("GOST 进程启动后立即退出，请检查配置参数、端口占用或运行日志")
		}
		conn, err := net.DialTimeout("tcp", addr, 180*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			return nil
		}
		time.Sleep(80 * time.Millisecond)
	}
	return fmt.Errorf("等待本地端口 %s 就绪超时", addr)
}

func splitCLIArgs(s string) []string {
	var args []string
	var cur strings.Builder
	var quote rune
	for _, r := range s {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				cur.WriteRune(r)
			}
		case r == '"' || r == '\'':
			quote = r
		case r == ' ' || r == '\t':
			if cur.Len() > 0 {
				args = append(args, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteRune(r)
		}
	}
	if cur.Len() > 0 {
		args = append(args, cur.String())
	}
	return args
}
