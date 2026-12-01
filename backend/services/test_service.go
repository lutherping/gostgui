package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"GOST-Manager/backend/database"
	"GOST-Manager/backend/engine"
	"GOST-Manager/backend/models"
	"GOST-Manager/backend/network"
	"GOST-Manager/backend/utils"
)

// TestService executes real protocol & end-to-end network tests, records history, and pushes Wails events.
type TestService struct {
	nodeSvc     *NodeService
	chainSvc    *ChainService
	settingsSvc *SettingsService
	mu          sync.RWMutex
	emitHandler func(eventName string, data any)
}

func NewTestService(nodeSvc *NodeService, chainSvc *ChainService, settingsSvc *SettingsService) *TestService {
	return &TestService{
		nodeSvc:     nodeSvc,
		chainSvc:    chainSvc,
		settingsSvc: settingsSvc,
	}
}

func (s *TestService) SetEmitter(fn func(eventName string, data any)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.emitHandler = fn
}

func (s *TestService) emit(event string, data any) {
	s.mu.RLock()
	fn := s.emitHandler
	s.mu.RUnlock()
	if fn != nil {
		fn(event, data)
	}
}

// TestNode runs real protocol handshake + proxy request verification on a single node.
func (s *TestService) TestNode(ctx context.Context, nodeID uint) (*network.DetailedTestResult, error) {
	dn, err := s.nodeSvc.GetDecryptedNode(nodeID)
	if err != nil {
		return nil, err
	}
	settings, _ := s.settingsSvc.GetSettings()
	testURL := ""
	ipURL := ""
	gostPath := ""
	if settings != nil {
		testURL = settings.TestURL
		ipURL = settings.IPLookupURL
		gostPath = settings.GostPath
	}

	utils.GetLogger().Infof("开始测试节点 [%s] (%s %s:%d)...", dn.Name, strings.ToUpper(dn.Protocol), dn.Host, dn.Port)
	res := network.TestSingleNode(ctx, dn, testURL, ipURL, gostPath)

	now := time.Now()
	statusStr := "failed"
	if res.Success {
		statusStr = "success"
		utils.GetLogger().Infof("节点 [%s] 测试成功: 延迟 %d ms, 出口 IP=%s", dn.Name, res.LatencyMs, res.ExitIP)
	} else {
		utils.GetLogger().Warnf("节点 [%s] 测试失败: %s", dn.Name, res.ErrorMsg)
	}

	if db := database.GetDB(); db != nil {
		db.Model(&models.Node{}).Where("id = ?", nodeID).Updates(map[string]any{
			"last_test_at": &now,
			"test_status":  statusStr,
			"test_latency": res.LatencyMs,
			"test_error":   res.ErrorMsg,
		})
		s.saveHistory(res, now)
	}

	s.emit("node:test", res)
	return res, nil
}

// TestAllNodes tests all saved nodes concurrently (bounded worker pool of 4) without blocking the UI.
func (s *TestService) TestAllNodes(ctx context.Context) ([]*network.DetailedTestResult, error) {
	nodes, err := s.nodeSvc.GetNodes()
	if err != nil {
		return nil, err
	}
	if len(nodes) == 0 {
		return []*network.DetailedTestResult{}, nil
	}

	utils.GetLogger().Infof("开始批量测试全部 %d 个节点...", len(nodes))
	results := make([]*network.DetailedTestResult, len(nodes))
	sem := make(chan struct{}, 4)
	var wg sync.WaitGroup

	for idx, nd := range nodes {
		wg.Add(1)
		go func(i int, id uint) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			r, err := s.TestNode(ctx, id)
			if err != nil {
				results[i] = &network.DetailedTestResult{
					TargetType: "node",
					TargetID:   id,
					Success:    false,
					ErrorMsg:   err.Error(),
					TestedAt:   time.Now().Format("2006-01-02 15:04:05"),
				}
				return
			}
			results[i] = r
		}(idx, nd.ID)
	}
	wg.Wait()
	return results, nil
}

// TestProxyChain performs end-to-end verification of a multi-hop proxy chain and updates chain status & Exit IP.
func (s *TestService) TestProxyChain(ctx context.Context, chainID uint) (*network.DetailedTestResult, error) {
	chain, orderedNodes, err := s.chainSvc.GetChainWithDecryptedNodes(chainID)
	if err != nil {
		return nil, err
	}
	settings, _ := s.settingsSvc.GetSettings()
	testURL := ""
	ipURL := ""
	gostPath := ""
	if settings != nil {
		testURL = settings.TestURL
		ipURL = settings.IPLookupURL
		gostPath = settings.GostPath
	}

	utils.GetLogger().Infof("开始端到端测试代理链 [%s] (共 %d 跳)...", chain.Name, len(orderedNodes))
	res := network.TestChainEndToEnd(ctx, chain.ID, chain.Name, orderedNodes, testURL, ipURL, gostPath)

	now := time.Now()
	statusStr := "failed"
	if res.Success {
		statusStr = "success"
		utils.GetLogger().Infof("代理链 [%s] 端到端测试通过: 延迟 %d ms, 出口 IP=%s (%s)", chain.Name, res.LatencyMs, res.ExitIP, res.ExitRegion)
	} else {
		utils.GetLogger().Warnf("代理链 [%s] 测试未通过: %s", chain.Name, res.ErrorMsg)
	}

	if db := database.GetDB(); db != nil {
		updates := map[string]any{
			"last_test_at": &now,
			"test_status":  statusStr,
			"test_latency": res.LatencyMs,
		}
		if res.ExitIP != "" {
			updates["exit_ip"] = res.ExitIP
			updates["exit_region"] = res.ExitRegion
		}
		db.Model(&models.ProxyChain{}).Where("id = ?", chain.ID).Updates(updates)
		s.saveHistory(res, now)
	}

	gm := engine.GetGostManager()
	st := gm.GetStatus("")
	if st.Running && st.ChainID == chain.ID && res.Success {
		gm.UpdateExitInfo(res.ExitIP, res.ExitRegion, res.LatencyMs)
	}

	s.emit("chain:test", res)
	return res, nil
}

// TestLatency measures end-to-end proxy request latency for the active or specified chain.
func (s *TestService) TestLatency(ctx context.Context, chainID uint, targetURL string) (*network.DetailedTestResult, error) {
	socksAddr, cleanup, chainName, err := s.acquireChainSocksAddr(chainID)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	if strings.TrimSpace(targetURL) == "" {
		if settings, _ := s.settingsSvc.GetSettings(); settings != nil && settings.TestURL != "" {
			targetURL = settings.TestURL
		}
	}

	res := network.TestHTTPTargetViaSOCKS5(ctx, socksAddr, targetURL, chainName)
	res.TargetID = chainID
	s.saveHistory(res, time.Now())

	if res.Success {
		gm := engine.GetGostManager()
		if st := gm.GetStatus(""); st.Running && (chainID == 0 || st.ChainID == chainID) {
			gm.UpdateExitInfo("", "", res.LatencyMs)
		}
	}
	return res, nil
}

// TestDNS verifies remote DNS resolution and HTTP connectivity over the proxy chain.
func (s *TestService) TestDNS(ctx context.Context, chainID uint, domain string) (*network.DetailedTestResult, error) {
	socksAddr, cleanup, chainName, err := s.acquireChainSocksAddr(chainID)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	if strings.TrimSpace(domain) == "" {
		if settings, _ := s.settingsSvc.GetSettings(); settings != nil && settings.DNSServer != "" {
			domain = settings.DNSServer
		}
	}

	res := network.TestDNSViaSOCKS5(ctx, socksAddr, domain)
	res.TargetID = chainID
	if chainName != "" {
		res.TargetName = fmt.Sprintf("%s @ %s", res.TargetName, chainName)
	}
	s.saveHistory(res, time.Now())
	return res, nil
}

// TestHTTP tests visiting an arbitrary HTTP/HTTPS URL through the active or selected proxy chain.
func (s *TestService) TestHTTP(ctx context.Context, chainID uint, targetURL string) (*network.DetailedTestResult, error) {
	socksAddr, cleanup, chainName, err := s.acquireChainSocksAddr(chainID)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	label := targetURL
	if chainName != "" {
		label = fmt.Sprintf("%s (%s)", targetURL, chainName)
	}
	res := network.TestHTTPTargetViaSOCKS5(ctx, socksAddr, targetURL, label)
	res.TargetID = chainID
	s.saveHistory(res, time.Now())
	return res, nil
}

// GetCurrentExitIP queries the live exit IP & geographic location through the active or specified proxy chain.
func (s *TestService) GetCurrentExitIP(ctx context.Context, chainID uint) (*network.ExitIPInfo, error) {
	socksAddr, cleanup, chainName, err := s.acquireChainSocksAddr(chainID)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	ipURL := ""
	if settings, _ := s.settingsSvc.GetSettings(); settings != nil {
		ipURL = settings.IPLookupURL
	}

	info, err := network.LookupExitIPViaSOCKS5(ctx, socksAddr, ipURL, 12*time.Second)
	now := time.Now()
	if err != nil {
		s.saveHistory(&network.DetailedTestResult{
			TargetType: "exit_ip",
			TargetID:   chainID,
			TargetName: chainName,
			Protocol:   "Exit IP Lookup",
			Success:    false,
			ErrorMsg:   err.Error(),
		}, now)
		return nil, err
	}

	s.saveHistory(&network.DetailedTestResult{
		TargetType:  "exit_ip",
		TargetID:    chainID,
		TargetName:  chainName,
		Protocol:    "Exit IP Lookup",
		Success:     true,
		TCPOK:       true,
		HandshakeOK: true,
		RequestOK:   true,
		LatencyMs:   info.LatencyMs,
		ExitIP:      info.IP,
		ExitRegion:  info.Location,
		Detail:      fmt.Sprintf("出口 IP: %s (%s)", info.IP, info.Location),
	}, now)

	gm := engine.GetGostManager()
	st := gm.GetStatus("")
	if st.Running && (chainID == 0 || st.ChainID == chainID) {
		gm.UpdateExitInfo(info.IP, info.Location, info.LatencyMs)
	}
	if db := database.GetDB(); db != nil && chainID > 0 {
		db.Model(&models.ProxyChain{}).Where("id = ?", chainID).Updates(map[string]any{
			"exit_ip":     info.IP,
			"exit_region": info.Location,
		})
	}
	utils.GetLogger().Infof("出口 IP 查询成功 [%s]: %s (%s)", chainName, info.IP, info.Location)
	return info, nil
}

// GetTestHistory returns recent test records from SQLite.
func (s *TestService) GetTestHistory(limit int) ([]models.TestHistory, error) {
	db := database.GetDB()
	if db == nil {
		return []models.TestHistory{}, nil
	}
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	var list []models.TestHistory
	if err := db.Order("id DESC").Limit(limit).Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// ClearTestHistory deletes all saved test history rows.
func (s *TestService) ClearTestHistory() error {
	db := database.GetDB()
	if db == nil {
		return nil
	}
	return db.Where("1 = 1").Delete(&models.TestHistory{}).Error
}

func (s *TestService) acquireChainSocksAddr(chainID uint) (string, func(), string, error) {
	gm := engine.GetGostManager()
	st := gm.GetStatus("")

	// Reuse running local SOCKS5 listener if testing active chain (or chainID==0)
	if st.Running && st.Socks5Listen != "" && (chainID == 0 || st.ChainID == chainID) {
		return st.Socks5Listen, func() {}, st.ChainName, nil
	}

	targetID := chainID
	if targetID == 0 {
		if settings, _ := s.settingsSvc.GetSettings(); settings != nil && settings.DefaultChainID > 0 {
			targetID = settings.DefaultChainID
		}
	}
	if targetID == 0 {
		chains, _ := s.chainSvc.GetProxyChains()
		if len(chains) > 0 {
			targetID = chains[0].ID
		}
	}
	if targetID == 0 {
		return "", func() {}, "", errors.New("当前没有运行中的代理链，请先选择或创建一条代理链")
	}

	chain, orderedNodes, err := s.chainSvc.GetChainWithDecryptedNodes(targetID)
	if err != nil {
		return "", func() {}, "", err
	}
	gostPath := ""
	if settings, _ := s.settingsSvc.GetSettings(); settings != nil {
		gostPath = settings.GostPath
	}

	inst, err := engine.StartEphemeralChain(orderedNodes, gostPath)
	if err != nil {
		return "", func() {}, chain.Name, err
	}
	return inst.Socks5Addr, func() { inst.Stop() }, chain.Name, nil
}

func (s *TestService) saveHistory(res *network.DetailedTestResult, testedAt time.Time) {
	db := database.GetDB()
	if db == nil || res == nil {
		return
	}
	status := "failed"
	if res.Success {
		status = "success"
	}
	record := models.TestHistory{
		TargetType:  res.TargetType,
		TargetID:    res.TargetID,
		TargetName:  res.TargetName,
		Protocol:    res.Protocol,
		Status:      status,
		LatencyMs:   res.LatencyMs,
		TCPOK:       res.TCPOK,
		HandshakeOK: res.HandshakeOK,
		RequestOK:   res.RequestOK,
		ExitIP:      res.ExitIP,
		ExitRegion:  res.ExitRegion,
		Detail:      res.Detail,
		ErrorMsg:    res.ErrorMsg,
		TestedAt:    testedAt,
	}
	_ = db.Create(&record).Error
}
