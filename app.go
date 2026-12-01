package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"GOST-Manager/backend/database"
	"GOST-Manager/backend/engine"
	"GOST-Manager/backend/models"
	"GOST-Manager/backend/network"
	"GOST-Manager/backend/security"
	"GOST-Manager/backend/services"
	"GOST-Manager/backend/tray"
	"GOST-Manager/backend/utils"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// App is the primary Wails backend controller bound to the Vue 3 frontend.
type App struct {
	ctx            context.Context
	settingsSvc    *services.SettingsService
	nodeSvc        *services.NodeService
	chainSvc       *services.ChainService
	svcMgr         *services.GostServiceManager
	govSvc         *services.GovernanceService
	configSvc      *services.ConfigService
	testSvc        *services.TestService
	sysTray        *tray.SystemTray
	forceQuit      atomic.Bool
	sysProxyActive atomic.Bool
}

// NewApp constructs the App controller and all domain services.
func NewApp() *App {
	settingsSvc := services.NewSettingsService()
	nodeSvc := services.NewNodeService()
	chainSvc := services.NewChainService(settingsSvc)
	svcMgr := services.NewGostServiceManager()
	govSvc := services.NewGovernanceService()
	configSvc := services.NewConfigService(nodeSvc, chainSvc, settingsSvc)
	testSvc := services.NewTestService(nodeSvc, chainSvc, settingsSvc)

	return &App{
		settingsSvc: settingsSvc,
		nodeSvc:     nodeSvc,
		chainSvc:    chainSvc,
		svcMgr:      svcMgr,
		govSvc:      govSvc,
		configSvc:   configSvc,
		testSvc:     testSvc,
	}
}

// startup runs when the Wails application starts.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	log := utils.GetLogger()

	emitFn := func(eventName string, data any) {
		if a.ctx != nil {
			wailsRuntime.EventsEmit(a.ctx, eventName, data)
		}
		if a.sysTray != nil && (eventName == "gost:started" || eventName == "gost:stopped" || eventName == "gost:status") {
			if st, ok := data.(*engine.ProxyStatus); ok && st != nil {
				a.sysTray.UpdateState(st.Running, st.ChainName)
			}
		}
	}

	log.SetEmitter(emitFn)
	engine.GetGostManager().SetEmitter(emitFn)
	a.testSvc.SetEmitter(emitFn)

	if _, err := database.InitDatabase(); err != nil {
		log.Errorf("初始化 SQLite 数据库失败: %v", err)
	} else {
		log.Info("SQLite 数据库初始化完成")
	}

	settings, _ := a.settingsSvc.GetSettings()
	gostCustomPath := ""
	if settings != nil {
		gostCustomPath = settings.GostPath
	}

	go func() {
		if _, err := engine.EnsureGostBinary(gostCustomPath); err != nil {
			log.Errorf("释放 GOST v3 运行时程序失败: %v", err)
		}
		if settings != nil && settings.AutoConnectDefault {
			time.Sleep(400 * time.Millisecond)
			log.Infof("正在按自动启动策略开启 GOST 引擎...")
			_, _ = a.StartProxy(settings.DefaultChainID)
		}
	}()

	// Initialize Windows System Tray
	a.sysTray = tray.NewSystemTray(tray.Callbacks{
		OnShowWindow: func() {
			if a.ctx != nil {
				wailsRuntime.WindowUnminimise(a.ctx)
				wailsRuntime.WindowShow(a.ctx)
				wailsRuntime.WindowSetAlwaysOnTop(a.ctx, true)
				wailsRuntime.WindowSetAlwaysOnTop(a.ctx, false)
			}
		},
		OnStartProxy: func() {
			_, _ = a.StartProxy(0)
		},
		OnStopProxy: func() {
			_ = a.StopProxy()
		},
		OnRestartProxy: func() {
			_, _ = a.RestartProxy(0)
		},
		OnToggleSysProxy: func() {
			cur, _ := network.GetSystemProxy()
			nextEnable := cur == nil || !cur.Enabled
			st, err := a.SetSystemProxy(nextEnable, "")
			if err == nil && a.ctx != nil {
				wailsRuntime.EventsEmit(a.ctx, "sysproxy:changed", st)
			}
		},
		OnExitApp: func() {
			a.QuitApp()
		},
		IsProxyRunning: func() bool {
			return engine.GetGostManager().IsRunning()
		},
		IsSysProxyEnabled: func() bool {
			cur, _ := network.GetSystemProxy()
			return cur != nil && cur.Enabled
		},
	})
	a.sysTray.Start()

	// Support `--minimized` startup flag from Windows Run registry
	for _, arg := range os.Args[1:] {
		if strings.EqualFold(arg, "--minimized") {
			go func() {
				time.Sleep(250 * time.Millisecond)
				if a.ctx != nil {
					wailsRuntime.WindowHide(a.ctx)
				}
			}()
			break
		}
	}
}

// beforeClose intercepts the window close button to optionally minimize to the Windows System Tray.
func (a *App) beforeClose(ctx context.Context) (prevent bool) {
	if a.forceQuit.Load() {
		return false
	}
	settings, err := a.settingsSvc.GetSettings()
	if err == nil && settings != nil && settings.MinimizeToTray {
		wailsRuntime.WindowHide(ctx)
		utils.GetLogger().Info("主窗口已最小化至系统托盘运行")
		return true
	}
	return false
}

// shutdown cleans up the GOST child process, system proxy (if managed), temporary keys, system tray, and database handles.
func (a *App) shutdown(ctx context.Context) {
	if a.sysProxyActive.Load() {
		if settings, _ := a.settingsSvc.GetSettings(); settings == nil || settings.AutoClearSysProxy {
			_, _ = network.SetSystemProxy(false, "", "")
		}
	}
	_ = engine.GetGostManager().Stop()
	a.chainSvc.MarkActiveChain(0)
	security.CleanupAllRuntimeKeys()
	if a.sysTray != nil {
		a.sysTray.Stop()
	}
	_ = database.CloseDatabase()
	utils.GetLogger().Close()
}

// QuitApp exits the entire application immediately (invoked from Tray or UI).
func (a *App) QuitApp() {
	a.forceQuit.Store(true)
	if a.sysProxyActive.Load() {
		if settings, _ := a.settingsSvc.GetSettings(); settings == nil || settings.AutoClearSysProxy {
			_, _ = network.SetSystemProxy(false, "", "")
		}
	}
	_ = engine.GetGostManager().Stop()
	if a.ctx != nil {
		wailsRuntime.Quit(a.ctx)
	}
}

// ============================================================================
// 0. 协议目录与辅助能力 (GOST Capability Catalog & Helpers)
// ============================================================================

func (a *App) GetGostCatalog() engine.GostCapabilityCatalog {
	return engine.GetGostCatalog()
}

func (a *App) GenerateUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func (a *App) SelectDirectory(title string) (string, error) {
	if a.ctx == nil {
		return "", errors.New("窗口上下文未就绪")
	}
	if strings.TrimSpace(title) == "" {
		title = "选择本地文件夹"
	}
	return wailsRuntime.OpenDirectoryDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: title,
	})
}

func (a *App) GetSystemProxy() (*network.SystemProxyState, error) {
	return network.GetSystemProxy()
}

func (a *App) SetSystemProxy(enable bool, customAddr string) (*network.SystemProxyState, error) {
	settings, _ := a.settingsSvc.GetSettings()
	bypass := ""
	if settings != nil {
		bypass = settings.SysProxyBypass
	}

	if !enable {
		a.sysProxyActive.Store(false)
		st, err := network.SetSystemProxy(false, "", bypass)
		if err == nil {
			utils.GetLogger().Info("已关闭 Windows 系统代理")
		}
		return st, err
	}

	addr := strings.TrimSpace(customAddr)
	if addr == "" {
		live := engine.GetGostManager().GetStatus("")
		if live.HTTPListen != "" {
			addr = live.HTTPListen
		} else if live.Socks5Listen != "" {
			addr = "socks=" + live.Socks5Listen
		} else if settings != nil {
			if settings.EnableHttp {
				addr = fmt.Sprintf("%s:%d", settings.HttpHost, settings.HttpPort)
			} else {
				addr = fmt.Sprintf("socks=%s:%d", settings.Socks5Host, settings.Socks5Port)
			}
		}
	}

	st, err := network.SetSystemProxy(true, addr, bypass)
	if err == nil {
		a.sysProxyActive.Store(true)
		utils.GetLogger().Infof("已启用 Windows 系统代理 -> %s", st.ProxyServer)
	}
	return st, err
}

// ============================================================================
// 1. 节点管理 (Node Management — All Outbound Protocols & Share Links)
// ============================================================================

func (a *App) GetNodes() ([]models.NodeDTO, error) {
	return a.nodeSvc.GetNodes()
}

func (a *App) AddNode(input models.NodeInput) (*models.NodeDTO, error) {
	return a.nodeSvc.AddNode(input)
}

func (a *App) UpdateNode(input models.NodeInput) (*models.NodeDTO, error) {
	dto, err := a.nodeSvc.UpdateNode(input)
	if err == nil && engine.GetGostManager().IsRunning() {
		_, _ = a.HotReloadWorkspace()
	}
	return dto, err
}

func (a *App) ImportNodesFromLinks(rawLinks string) ([]models.NodeDTO, error) {
	return a.nodeSvc.ImportNodesFromLinks(rawLinks)
}

func (a *App) DuplicateNode(id uint) (*models.NodeDTO, error) {
	return a.nodeSvc.DuplicateNode(id)
}

func (a *App) DeleteNode(id uint) error {
	return a.nodeSvc.DeleteNode(id)
}

func (a *App) TestNode(id uint) (*network.DetailedTestResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 22*time.Second)
	defer cancel()
	return a.testSvc.TestNode(ctx, id)
}

func (a *App) TestAllNodes() ([]*network.DetailedTestResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	return a.testSvc.TestAllNodes(ctx)
}

// ============================================================================
// 2. 代理链与多节点负载均衡管理 (Proxy Chain & Hop Group Management)
// ============================================================================

func (a *App) GetProxyChains() ([]models.ProxyChainDTO, error) {
	return a.chainSvc.GetProxyChains()
}

func (a *App) CreateProxyChain(input models.ProxyChainInput) (*models.ProxyChainDTO, error) {
	return a.chainSvc.CreateProxyChain(input)
}

func (a *App) UpdateProxyChain(input models.ProxyChainInput) (*models.ProxyChainDTO, error) {
	dto, err := a.chainSvc.UpdateProxyChain(input)
	if err != nil {
		return nil, err
	}
	st := engine.GetGostManager().GetStatus("")
	if st.Running && (st.ChainID == input.ID || st.RunMode == "unified") {
		_, _ = a.HotReloadWorkspace()
		return a.chainSvc.GetProxyChainByID(input.ID)
	}
	return dto, nil
}

func (a *App) DuplicateProxyChain(id uint) (*models.ProxyChainDTO, error) {
	return a.chainSvc.DuplicateProxyChain(id)
}

func (a *App) DeleteProxyChain(id uint) error {
	return a.chainSvc.DeleteProxyChain(id)
}

func (a *App) SetDefaultProxyChain(id uint) error {
	return a.chainSvc.SetDefaultProxyChain(id)
}

// ============================================================================
// 3. 全协议服务与端口转发/穿透矩阵 (GOST Services Matrix: -L)
// ============================================================================

func (a *App) GetGostServices() ([]models.GostServiceDTO, error) {
	return a.svcMgr.GetServices()
}

func (a *App) CreateGostService(input models.GostServiceInput) (*models.GostServiceDTO, error) {
	dto, err := a.svcMgr.CreateService(input)
	if err == nil && dto != nil && dto.Enabled && engine.GetGostManager().IsRunning() {
		_, _ = a.HotReloadWorkspace()
	}
	return dto, err
}

func (a *App) UpdateGostService(input models.GostServiceInput) (*models.GostServiceDTO, error) {
	dto, err := a.svcMgr.UpdateService(input)
	if err == nil && engine.GetGostManager().IsRunning() {
		_, _ = a.HotReloadWorkspace()
	}
	return dto, err
}

func (a *App) ToggleGostService(id uint, enabled bool) (*models.GostServiceDTO, error) {
	dto, err := a.svcMgr.ToggleService(id, enabled)
	if err == nil && engine.GetGostManager().IsRunning() {
		_, _ = a.HotReloadWorkspace()
	}
	return dto, err
}

func (a *App) DuplicateGostService(id uint) (*models.GostServiceDTO, error) {
	return a.svcMgr.DuplicateService(id)
}

func (a *App) DeleteGostService(id uint) error {
	err := a.svcMgr.DeleteService(id)
	if err == nil && engine.GetGostManager().IsRunning() {
		_, _ = a.HotReloadWorkspace()
	}
	return err
}

// ============================================================================
// 4. 分流、认证、DNS、限流、配额与证书中心 (Governance & TLS Certificates)
// ============================================================================

func (a *App) GetGovernanceList(kind string) ([]models.GovernanceDTO, error) {
	return a.govSvc.GetGovernanceList(kind)
}

func (a *App) SaveGovernance(input models.GovernanceInput) (*models.GovernanceDTO, error) {
	dto, err := a.govSvc.SaveGovernance(input)
	if err == nil && engine.GetGostManager().IsRunning() {
		_, _ = a.HotReloadWorkspace()
	}
	return dto, err
}

func (a *App) ToggleGovernance(id uint, enabled bool) (*models.GovernanceDTO, error) {
	dto, err := a.govSvc.ToggleGovernance(id, enabled)
	if err == nil && engine.GetGostManager().IsRunning() {
		_, _ = a.HotReloadWorkspace()
	}
	return dto, err
}

func (a *App) DeleteGovernance(id uint) error {
	err := a.govSvc.DeleteGovernance(id)
	if err == nil && engine.GetGostManager().IsRunning() {
		_, _ = a.HotReloadWorkspace()
	}
	return err
}

func (a *App) ResetQuotaCounter(quotaName string) error {
	return engine.GetGostManager().ResetQuota(quotaName)
}

func (a *App) GetCertificates() ([]models.TLSCertificate, error) {
	return a.govSvc.GetCertificates()
}

func (a *App) GenerateCertificate(req models.GenerateCertRequest) (*models.TLSCertificate, error) {
	return a.govSvc.GenerateCertificate(req)
}

func (a *App) ImportCertificate(req models.ImportCertRequest) (*models.TLSCertificate, error) {
	return a.govSvc.ImportCertificate(req)
}

func (a *App) DeleteCertificate(id uint) error {
	return a.govSvc.DeleteCertificate(id)
}

// ============================================================================
// 5. 统一代理引擎控制与在线热重载 (GOST Unified Engine & Hot Reload)
// ============================================================================

func (a *App) StartProxy(chainID uint) (*engine.ProxyStatus, error) {
	settings, _ := a.settingsSvc.GetSettings()
	includeServices := settings == nil || settings.RunMode != "chain"

	targetID := chainID
	if targetID == 0 && settings != nil && settings.DefaultChainID > 0 {
		targetID = settings.DefaultChainID
	}
	if targetID == 0 {
		chains, _ := a.chainSvc.GetProxyChains()
		if len(chains) > 0 {
			targetID = chains[0].ID
		}
	}

	// Check if any enabled custom services exist when targetID == 0
	enabledSvcs, _ := a.svcMgr.GetEnabledDecryptedServices()
	if targetID == 0 && len(enabledSvcs) == 0 {
		return nil, errors.New("当前没有可启动的服务或代理链！请前往「一键向导」「服务与转发」或「代理链」创建后再启动")
	}

	// If user explicitly chose a chain, or if unified mode is active
	runMode := "unified"
	if !includeServices && targetID > 0 {
		runMode = "chain"
	}

	buildIn, primaryChain, err := a.configSvc.BuildUnifiedInput(targetID, includeServices || targetID == 0, false)
	if err != nil {
		// If primaryChain failed (e.g. empty chain) but enabled services exist, run enabled services!
		if len(enabledSvcs) > 0 && chainID == 0 {
			buildIn, primaryChain, err = a.configSvc.BuildUnifiedInput(0, true, false)
		}
		if err != nil {
			return nil, err
		}
	}

	status, err := engine.GetGostManager().StartUnified(buildIn, primaryChain, runMode, settings)
	if err != nil {
		return nil, err
	}

	activeCID := uint(0)
	activeName := status.ChainName
	if primaryChain != nil {
		activeCID = primaryChain.ID
		activeName = primaryChain.Name
		go func(cid uint) {
			ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
			defer cancel()
			_, _ = a.testSvc.GetCurrentExitIP(ctx, cid)
		}(primaryChain.ID)
	}
	a.chainSvc.MarkActiveChain(activeCID)
	if a.sysTray != nil {
		a.sysTray.UpdateState(true, activeName)
	}

	return status, nil
}

// StartUnifiedServicesOnly starts ONLY all enabled GostServiceItem entries without opening a default chain's local port.
func (a *App) StartUnifiedServicesOnly() (*engine.ProxyStatus, error) {
	settings, _ := a.settingsSvc.GetSettings()
	buildIn, _, err := a.configSvc.BuildUnifiedInput(0, true, false)
	if err != nil {
		return nil, err
	}
	if len(buildIn.Services) == 0 {
		return nil, errors.New("当前没有已启用的自定义服务，请先在「服务与转发」或「一键向导」中添加并启用服务")
	}
	status, err := engine.GetGostManager().StartUnified(buildIn, nil, "unified", settings)
	if err != nil {
		return nil, err
	}
	a.chainSvc.MarkActiveChain(0)
	if a.sysTray != nil {
		a.sysTray.UpdateState(true, status.ChainName)
	}
	return status, nil
}

// HotReloadWorkspace triggers zero-downtime hot reload of the running GOST engine via GOST's `/config/reload` API.
func (a *App) HotReloadWorkspace() (*engine.ProxyStatus, error) {
	gm := engine.GetGostManager()
	st := gm.GetStatus("")
	if !st.Running {
		return a.StartProxy(st.ChainID)
	}
	settings, _ := a.settingsSvc.GetSettings()
	includeServices := st.RunMode != "chain"
	buildIn, primaryChain, err := a.configSvc.BuildUnifiedInput(st.ChainID, includeServices, false)
	if err != nil {
		return nil, err
	}
	return gm.HotReloadUnified(buildIn, primaryChain, st.RunMode, settings)
}

func (a *App) StopProxy() error {
	if a.sysProxyActive.Load() {
		if settings, _ := a.settingsSvc.GetSettings(); settings == nil || settings.AutoClearSysProxy {
			_, _ = network.SetSystemProxy(false, "", "")
			a.sysProxyActive.Store(false)
			if a.ctx != nil {
				if sp, err := network.GetSystemProxy(); err == nil {
					wailsRuntime.EventsEmit(a.ctx, "sysproxy:changed", sp)
				}
			}
		}
	}
	err := engine.GetGostManager().Stop()
	a.chainSvc.MarkActiveChain(0)
	if a.sysTray != nil {
		a.sysTray.UpdateState(false, "")
	}
	return err
}

func (a *App) RestartProxy(chainID uint) (*engine.ProxyStatus, error) {
	targetID := chainID
	if targetID == 0 {
		st := engine.GetGostManager().GetStatus("")
		targetID = st.ChainID
	}
	_ = engine.GetGostManager().Stop()
	time.Sleep(150 * time.Millisecond)
	return a.StartProxy(targetID)
}

func (a *App) GetProxyStatus() *engine.ProxyStatus {
	customPath := ""
	if settings, _ := a.settingsSvc.GetSettings(); settings != nil {
		customPath = settings.GostPath
	}
	st := engine.GetGostManager().GetStatus(customPath)
	st.GostVersion = engine.GetGostVersion(customPath)
	return st
}

func (a *App) CheckLocalPort(host string, port int) error {
	return engine.CheckPortAvailable(host, port)
}

// ============================================================================
// 6. 配置生成、命令行双向转换与快照备份 (Configs & CLI Converter)
// ============================================================================

func (a *App) GenerateConfig(chainID uint, maskSensitive bool) (string, error) {
	return a.configSvc.GenerateConfig(chainID, maskSensitive)
}

func (a *App) GenerateFullWorkspaceYAML(chainID uint, maskSensitive bool) (string, error) {
	return a.configSvc.GenerateFullWorkspaceYAML(chainID, maskSensitive)
}

func (a *App) GenerateEquivalentCLI(chainID uint, includeServices bool, maskSensitive bool) (string, error) {
	return a.configSvc.GenerateEquivalentCLICommand(chainID, includeServices, maskSensitive)
}

func (a *App) ConvertCLIToYAML(cliText string) (string, error) {
	customPath := ""
	if settings, _ := a.settingsSvc.GetSettings(); settings != nil {
		customPath = settings.GostPath
	}
	return engine.ConvertCLIToYAML(cliText, customPath)
}

func (a *App) ImportCLICommand(cliText string, customLabel string) (*services.WorkspaceImportResult, error) {
	return a.configSvc.ImportCLICommand(cliText, customLabel)
}

func (a *App) ImportWorkspaceYAML(yamlContent string, customLabel string) (*services.WorkspaceImportResult, error) {
	return a.configSvc.ImportWorkspaceConfig(yamlContent, customLabel)
}

func (a *App) ValidateConfig(yamlContent string) engine.ConfigValidationResult {
	return a.configSvc.ValidateConfig(yamlContent)
}

func (a *App) ImportConfig(yamlContent string, chainName string) (*models.ProxyChainDTO, error) {
	return a.configSvc.ImportConfig(yamlContent, chainName)
}

func (a *App) ImportConfigFromFile() (*models.ProxyChainDTO, error) {
	if a.ctx == nil {
		return nil, errors.New("窗口上下文未就绪")
	}
	path, err := wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "选择要导入的 GOST v3 YAML 配置文件",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "YAML 配置文件 (*.yaml;*.yml)", Pattern: "*.yaml;*.yml"},
			{DisplayName: "所有文件 (*.*)", Pattern: "*.*"},
		},
	})
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(path) == "" {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取文件失败: %w", err)
	}
	return a.configSvc.ImportConfig(string(data), "")
}

func (a *App) ExportConfig(chainID uint, maskSensitive bool) (string, error) {
	if a.ctx == nil {
		return "", errors.New("窗口上下文未就绪")
	}
	defaultName := fmt.Sprintf("gost-workspace-%s.yaml", time.Now().Format("20060102"))
	if chainID > 0 {
		defaultName = fmt.Sprintf("gost-chain-%d.yaml", chainID)
	}
	if !maskSensitive {
		defaultName = strings.TrimSuffix(defaultName, ".yaml") + "-full.yaml"
	}
	savePath, err := wailsRuntime.SaveFileDialog(a.ctx, wailsRuntime.SaveDialogOptions{
		Title:           "导出 GOST v3 YAML 配置文件",
		DefaultFilename: defaultName,
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "YAML 配置文件 (*.yaml)", Pattern: "*.yaml"},
		},
	})
	if err != nil || strings.TrimSpace(savePath) == "" {
		return "", err
	}
	if err := a.configSvc.ExportConfig(chainID, savePath, maskSensitive); err != nil {
		return "", err
	}
	return savePath, nil
}

func (a *App) CreateConfigBackup() (*models.ConfigBackupInfo, error) {
	return a.configSvc.CreateBackup()
}

func (a *App) GetConfigBackups() ([]models.ConfigBackupInfo, error) {
	return a.configSvc.GetBackups()
}

func (a *App) RestoreConfigBackup(fileName string) error {
	return a.configSvc.RestoreBackup(fileName)
}

func (a *App) DeleteConfigBackup(fileName string) error {
	return a.configSvc.DeleteBackup(fileName)
}

// ============================================================================
// 7. 网络测试与诊断 (Network Diagnostics & Testing)
// ============================================================================

func (a *App) TestProxyChain(chainID uint) (*network.DetailedTestResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 28*time.Second)
	defer cancel()
	return a.testSvc.TestProxyChain(ctx, chainID)
}

func (a *App) TestLatency(chainID uint, targetURL string) (*network.DetailedTestResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 18*time.Second)
	defer cancel()
	return a.testSvc.TestLatency(ctx, chainID, targetURL)
}

func (a *App) TestDNS(chainID uint, domain string) (*network.DetailedTestResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 18*time.Second)
	defer cancel()
	return a.testSvc.TestDNS(ctx, chainID, domain)
}

func (a *App) TestHTTP(chainID uint, targetURL string) (*network.DetailedTestResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 18*time.Second)
	defer cancel()
	return a.testSvc.TestHTTP(ctx, chainID, targetURL)
}

func (a *App) GetCurrentExitIP(chainID uint) (*network.ExitIPInfo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 16*time.Second)
	defer cancel()
	return a.testSvc.GetCurrentExitIP(ctx, chainID)
}

func (a *App) GetTestHistory(limit int) ([]models.TestHistory, error) {
	return a.testSvc.GetTestHistory(limit)
}

func (a *App) ClearTestHistory() error {
	return a.testSvc.ClearTestHistory()
}

// ============================================================================
// 8. 日志与系统设置 (Real-Time Logs & Settings)
// ============================================================================

func (a *App) GetLogs(level string, keyword string, limit int) []utils.LogEntry {
	return utils.GetLogger().GetEntries(level, keyword, limit)
}

func (a *App) ClearLogs() {
	utils.GetLogger().Clear()
}

func (a *App) ExportLogs(level string, keyword string) (string, error) {
	if a.ctx == nil {
		return "", errors.New("窗口上下文未就绪")
	}
	defaultName := fmt.Sprintf("gost-manager-logs-%s.log", time.Now().Format("20060102-150405"))
	savePath, err := wailsRuntime.SaveFileDialog(a.ctx, wailsRuntime.SaveDialogOptions{
		Title:           "导出运行日志",
		DefaultFilename: defaultName,
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "日志文件 (*.log;*.txt)", Pattern: "*.log;*.txt"},
		},
	})
	if err != nil || strings.TrimSpace(savePath) == "" {
		return "", err
	}
	if err := utils.GetLogger().ExportToFile(savePath, level, keyword); err != nil {
		return "", err
	}
	return savePath, nil
}

func (a *App) GetSettings() (*models.AppSettings, error) {
	return a.settingsSvc.GetSettings()
}

func (a *App) UpdateSettings(input models.AppSettings) (*models.AppSettings, error) {
	return a.settingsSvc.UpdateSettings(input)
}

func (a *App) SelectGostExecutable() (string, error) {
	if a.ctx == nil {
		return "", errors.New("窗口上下文未就绪")
	}
	return wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "选择 GOST v3 可执行文件 (gost.exe)",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "可执行文件 (*.exe)", Pattern: "*.exe"},
		},
	})
}

func (a *App) OpenDataDirectory() error {
	paths, err := utils.GetAppPaths()
	if err != nil {
		return err
	}
	cmd := exec.Command("explorer.exe", paths.BaseDir)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.Start()
}
