package services

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"GOST-Manager/backend/database"
	"GOST-Manager/backend/engine"
	"GOST-Manager/backend/models"
	"GOST-Manager/backend/utils"
)

func TestFullGostCapabilitiesEndToEnd(t *testing.T) {
	tmpDir := t.TempDir()
	utils.SetBaseDirOverride(tmpDir)
	defer func() {
		_ = engine.GetGostManager().Stop()
		_ = database.CloseDatabase()
		utils.GetLogger().Close()
		utils.SetBaseDirOverride("")
	}()

	if _, err := database.InitDatabase(); err != nil {
		t.Fatalf("InitDatabase failed: %v", err)
	}

	settingsSvc := NewSettingsService()
	nodeSvc := NewNodeService()
	chainSvc := NewChainService(settingsSvc)
	svcMgr := NewGostServiceManager()
	govSvc := NewGovernanceService()
	cfgSvc := NewConfigService(nodeSvc, chainSvc, settingsSvc)

	// 1. Test 1-Click Self-Signed TLS Certificate Generation
	cert, err := govSvc.GenerateCertificate(models.GenerateCertRequest{
		Name:       "test-wss-cert",
		CommonName: "127.0.0.1",
		IPAddresses: []string{"127.0.0.1"},
		ValidDays:  365,
	})
	if err != nil {
		t.Fatalf("GenerateCertificate failed: %v", err)
	}
	if cert.CertFile == "" || cert.KeyFile == "" {
		t.Fatalf("expected cert files to be written")
	}

	// 2. Test Proxy URI Link Import (SIP002 Shadowsocks + Relay+WSS)
	importedNodes, err := nodeSvc.ImportNodesFromLinks("ss://YWVzLTI1Ni1nY206c2VjcmV0MTIz@127.0.0.1:18388#MySSNode\nrelay+wss://user:pass@127.0.0.1:19443?path=/ws#MyRelayWSS")
	if err != nil || len(importedNodes) != 2 {
		t.Fatalf("ImportNodesFromLinks failed: len=%d, err=%v", len(importedNodes), err)
	}
	if importedNodes[0].Protocol != models.ProtocolSS || importedNodes[0].Cipher != "aes-256-gcm" {
		t.Fatalf("unexpected imported SS node: %+v", importedNodes[0])
	}

	// 3. Test CLI-to-Visual Workspace Import (`gost -L ... -F ...`)
	cliImportRes, err := cfgSvc.ImportCLICommand(`gost -L "tcp://127.0.0.1:28080/127.0.0.1:28081" -F "socks5://127.0.0.1:21080"`, "CLI导入测试链")
	if err != nil {
		t.Fatalf("ImportCLICommand failed: %v", err)
	}
	if cliImportRes.ImportedServices < 1 || cliImportRes.ImportedChains < 1 || cliImportRes.ImportedNodes < 1 {
		t.Fatalf("expected CLI import to create service, chain, and node: %+v", cliImportRes)
	}
	// Disable that CLI imported service so we control ports cleanly below
	allSvcs, _ := svcMgr.GetServices()
	for _, s := range allSvcs {
		_, _ = svcMgr.ToggleService(s.ID, false)
	}

	// 4. Start a local target HTTP server to verify TCP port forwarding AND Shadowsocks proxy chain!
	backendSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("HELLO-FROM-GOST-FULL-WORKBENCH"))
	}))
	defer backendSrv.Close()
	backendAddr := strings.TrimPrefix(backendSrv.URL, "http://")

	// Prepare a shared directory for GOST `file` server
	shareDir := filepath.Join(tmpDir, "shared_files")
	_ = os.MkdirAll(shareDir, 0700)
	_ = os.WriteFile(filepath.Join(shareDir, "hello.txt"), []byte("FILE-SERVER-OK"), 0600)

	// Create Governance Auther + Quota
	_, err = govSvc.SaveGovernance(models.GovernanceInput{
		Kind:       models.GovKindAuther,
		Name:       "file-users",
		Enabled:    true,
		ConfigJSON: `{"auths":[{"username":"admin","password":"pw123"}]}`,
	})
	if err != nil {
		t.Fatalf("SaveGovernance auther failed: %v", err)
	}
	_, err = govSvc.SaveGovernance(models.GovernanceInput{
		Kind:       models.GovKindQuota,
		Name:       "monthly-10gb",
		Enabled:    true,
		ConfigJSON: `{"limit":"10GB","direction":"both"}`,
	})
	if err != nil {
		t.Fatalf("SaveGovernance quota failed: %v", err)
	}

	ssServerPort, _ := engine.AllocateFreeLocalPort()
	tcpForwardPort, _ := engine.AllocateFreeLocalPort()
	fileServerPort, _ := engine.AllocateFreeLocalPort()
	chainSocksPort, _ := engine.AllocateFreeLocalPort()
	chainHTTPPort, _ := engine.AllocateFreeLocalPort()

	// Create Service A: Shadowsocks Server (with TLS WSS or TCP)
	_, err = svcMgr.CreateService(models.GostServiceInput{
		Name:         "local-ss-server",
		Category:     models.ServiceCategoryProxyServer,
		Enabled:      true,
		Addr:         fmt.Sprintf("127.0.0.1:%d", ssServerPort),
		HandlerType:  "ss",
		ListenerType: "tcp",
		SSCipher:     "aes-256-gcm",
		AuthPassword: "ss-strong-password",
		Quotas:       "monthly-10gb",
		EnableStats:  true,
	})
	if err != nil {
		t.Fatalf("CreateService ss failed: %v", err)
	}

	// Create Service B: TCP Port Forward to backendSrv
	_, err = svcMgr.CreateService(models.GostServiceInput{
		Name:         "local-tcp-forward",
		Category:     models.ServiceCategoryPortForward,
		Enabled:      true,
		Addr:         fmt.Sprintf("127.0.0.1:%d", tcpForwardPort),
		HandlerType:  "tcp",
		ListenerType: "tcp",
		EnableStats:  true,
		ForwardTargets: []models.ForwardTargetItem{
			{Name: "web-1", Addr: backendAddr},
		},
	})
	if err != nil {
		t.Fatalf("CreateService tcp forward failed: %v", err)
	}

	// Create Service C: Authenticated HTTP File Server (`file` handler + `file-users` auther)
	_, err = svcMgr.CreateService(models.GostServiceInput{
		Name:         "local-file-share",
		Category:     models.ServiceCategoryLocalUtility,
		Enabled:      true,
		Addr:         fmt.Sprintf("127.0.0.1:%d", fileServerPort),
		HandlerType:  "file",
		ListenerType: "tcp",
		AutherName:   "file-users",
		FileDir:      shareDir,
		EnableStats:  true,
	})
	if err != nil {
		t.Fatalf("CreateService file share failed: %v", err)
	}

	// Create Service D: Relay over WSS Server using our generated X.509 certificate!
	relayWSSPort, _ := engine.AllocateFreeLocalPort()
	_, err = svcMgr.CreateService(models.GostServiceInput{
		Name:          "local-relay-wss-server",
		Category:      models.ServiceCategoryProxyServer,
		Enabled:       true,
		Addr:          fmt.Sprintf("127.0.0.1:%d", relayWSSPort),
		HandlerType:   "relay",
		ListenerType:  "wss",
		AuthUsername:  "relayuser",
		AuthPassword:  "relaypass",
		TLSMode:       "cert_id",
		CertID:        cert.ID,
		TransportPath: "/ws-tunnel",
		EnableBind:    true,
		EnableStats:   true,
	})
	if err != nil {
		t.Fatalf("CreateService relay+wss failed: %v", err)
	}

	// Create Outbound Relay+WSS Node pointing to `local-relay-wss-server` + ProxyChain!
	relayNode, err := nodeSvc.AddNode(models.NodeInput{
		Name:          "本机Relay-WSS节点",
		Protocol:      models.ProtocolCustom,
		ConnectorType: "relay",
		DialerType:    "wss",
		Host:          "127.0.0.1",
		Port:          relayWSSPort,
		Username:      "relayuser",
		Password:      "relaypass",
		SkipVerify:    true,
		TransportPath: "/ws-tunnel",
	})
	if err != nil {
		t.Fatalf("AddNode Relay+WSS failed: %v", err)
	}

	// Also create Outbound Shadowsocks Node pointing to `local-ss-server` (tested via isolated EphemeralInstance process so process-global SS saltfilter doesn't self-collide)
	ssNode, err := nodeSvc.AddNode(models.NodeInput{
		Name:     "本机SS加密节点",
		Protocol: models.ProtocolSS,
		Host:     "127.0.0.1",
		Port:     ssServerPort,
		Cipher:   "aes-256-gcm",
		Password: "ss-strong-password",
	})
	if err != nil {
		t.Fatalf("AddNode SS failed: %v", err)
	}

	ssChain, err := chainSvc.CreateProxyChain(models.ProxyChainInput{
		Name:         "Relay-WSS测试链路",
		LocalHost:    "127.0.0.1",
		LocalPort:    chainSocksPort,
		HTTPHost:     "127.0.0.1",
		HTTPPort:     chainHTTPPort,
		EnableSOCKS5: true,
		EnableHTTP:   true,
		NodeIDs:      []uint{relayNode.ID},
	})
	if err != nil {
		t.Fatalf("CreateProxyChain failed: %v", err)
	}

	// 5. Launch Unified Engine running SS Server + TCP Forward + File Server + SS Client Chain simultaneously!
	settings, _ := settingsSvc.GetSettings()
	buildIn, primaryCh, err := cfgSvc.BuildUnifiedInput(ssChain.ID, true, false)
	if err != nil {
		t.Fatalf("BuildUnifiedInput failed: %v", err)
	}
	status, err := engine.GetGostManager().StartUnified(buildIn, primaryCh, "unified", settings)
	if err != nil {
		t.Fatalf("StartUnified failed: %v", err)
	}
	if !status.Running {
		t.Fatalf("expected unified engine to be running")
	}

	client := &http.Client{Timeout: 5 * time.Second}

	// Verify TCP Port Forward
	fwdResp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d/", tcpForwardPort))
	if err != nil {
		t.Fatalf("TCP port forward request failed: %v", err)
	}
	fwdBody, _ := io.ReadAll(fwdResp.Body)
	_ = fwdResp.Body.Close()
	if string(fwdBody) != "HELLO-FROM-GOST-FULL-WORKBENCH" {
		t.Fatalf("unexpected TCP forward response: %s", string(fwdBody))
	}

	// Verify Authenticated File Server (401 without auth, 200 with admin:pw123)
	unauthResp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d/hello.txt", fileServerPort))
	if err != nil {
		t.Fatalf("file server unauth request failed: %v", err)
	}
	_ = unauthResp.Body.Close()
	if unauthResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 on file server without auth, got %d", unauthResp.StatusCode)
	}

	authReq, _ := http.NewRequest(http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d/hello.txt", fileServerPort), nil)
	authReq.SetBasicAuth("admin", "pw123")
	authResp, err := client.Do(authReq)
	if err != nil {
		t.Fatalf("file server auth request failed: %v", err)
	}
	fileBody, _ := io.ReadAll(authResp.Body)
	_ = authResp.Body.Close()
	if string(fileBody) != "FILE-SERVER-OK" {
		t.Fatalf("unexpected file server content: %s", string(fileBody))
	}

	// Verify Outbound Relay+WSS Chain via HTTP proxy listener
	proxyURL, _ := url.Parse(fmt.Sprintf("http://127.0.0.1:%d", chainHTTPPort))
	proxiedClient := &http.Client{
		Timeout:   5 * time.Second,
		Transport: &http.Transport{Proxy: http.ProxyURL(proxyURL)},
	}
	ssResp, err := proxiedClient.Get(backendSrv.URL)
	if err != nil {
		t.Fatalf("request through Relay+WSS proxy chain failed: %v", err)
	}
	ssBody, _ := io.ReadAll(ssResp.Body)
	_ = ssResp.Body.Close()
	if string(ssBody) != "HELLO-FROM-GOST-FULL-WORKBENCH" {
		for _, le := range utils.GetLogger().GetEntries("ALL", "", 40) {
			t.Logf("[%s] %s", le.Level, le.Message)
		}
		t.Fatalf("unexpected Relay+WSS chain status=%d body: %s", ssResp.StatusCode, string(ssBody))
	}

	// Verify Shadowsocks server + client end-to-end across separate OS processes via StartEphemeralChain!
	decSSNode, err := nodeSvc.GetDecryptedNode(ssNode.ID)
	if err != nil {
		t.Fatalf("GetDecryptedNode SS failed: %v", err)
	}
	ephInst, err := engine.StartEphemeralChain([]*models.DecryptedNode{decSSNode}, settings.GostPath)
	if err != nil {
		t.Fatalf("StartEphemeralChain SS failed: %v", err)
	}
	defer ephInst.Stop()
	ephSocksURL, _ := url.Parse("socks5://" + ephInst.Socks5Addr)
	ephClient := &http.Client{
		Timeout:   5 * time.Second,
		Transport: &http.Transport{Proxy: http.ProxyURL(ephSocksURL)},
	}
	ephResp, err := ephClient.Get(backendSrv.URL)
	if err != nil {
		t.Fatalf("Shadowsocks ephemeral client request failed: %v", err)
	}
	ephBody, _ := io.ReadAll(ephResp.Body)
	_ = ephResp.Body.Close()
	if string(ephBody) != "HELLO-FROM-GOST-FULL-WORKBENCH" {
		t.Fatalf("unexpected Shadowsocks response: %s", string(ephBody))
	}

	// 6. Test Live Zero-Downtime Hot Reload (`HotReloadUnified`): dynamically add a 2nd TCP forward port while engine is running!
	hotPort, _ := engine.AllocateFreeLocalPort()
	_, err = svcMgr.CreateService(models.GostServiceInput{
		Name:           "hot-added-forward",
		Category:       models.ServiceCategoryPortForward,
		Enabled:        true,
		Addr:           fmt.Sprintf("127.0.0.1:%d", hotPort),
		HandlerType:    "tcp",
		ListenerType:   "tcp",
		ForwardTargets: []models.ForwardTargetItem{{Name: "web-hot", Addr: backendAddr}},
	})
	if err != nil {
		t.Fatalf("CreateService hot failed: %v", err)
	}
	hotIn, hotCh, err := cfgSvc.BuildUnifiedInput(ssChain.ID, true, false)
	if err != nil {
		t.Fatalf("BuildUnifiedInput hot failed: %v", err)
	}
	_, err = engine.GetGostManager().HotReloadUnified(hotIn, hotCh, "unified", settings)
	if err != nil {
		t.Fatalf("HotReloadUnified failed: %v", err)
	}

	// Wait briefly for GOST hot-reloaded listener to accept connections
	var hotOK bool
	for i := 0; i < 15; i++ {
		if c, derr := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", hotPort), 150*time.Millisecond); derr == nil {
			_ = c.Close()
			hotOK = true
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !hotOK {
		t.Fatalf("expected hot-reloaded service port %d to become reachable", hotPort)
	}

	// Verify Quota online reset via GOST REST API
	if err := engine.GetGostManager().ResetQuota("monthly-10gb"); err != nil {
		t.Fatalf("ResetQuota failed: %v", err)
	}
}
