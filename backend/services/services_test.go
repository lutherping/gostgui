package services_test

import (
	"strings"
	"testing"

	"GOST-Manager/backend/database"
	"GOST-Manager/backend/models"
	"GOST-Manager/backend/services"
	"GOST-Manager/backend/utils"
)

func TestNodeChainConfigAndDPAPIStorage(t *testing.T) {
	tmp := t.TempDir()
	utils.SetBaseDirOverride(tmp)
	defer func() {
		_ = database.CloseDatabase()
		utils.GetLogger().Close()
		utils.SetBaseDirOverride("")
	}()

	db, err := database.InitDatabase()
	if err != nil {
		t.Fatalf("InitDatabase: %v", err)
	}

	settingsSvc := services.NewSettingsService()
	nodeSvc := services.NewNodeService()
	chainSvc := services.NewChainService(settingsSvc)
	configSvc := services.NewConfigService(nodeSvc, chainSvc, settingsSvc)

	n1, err := nodeSvc.AddNode(models.NodeInput{
		Name:     "HK-Entry-SOCKS5",
		Protocol: "socks5",
		Host:     "10.0.0.1",
		Port:     1080,
		Username: "user1",
		Password: "MyPlaintextPassword#1",
	})
	if err != nil {
		t.Fatalf("AddNode n1: %v", err)
	}

	n2, err := nodeSvc.AddNode(models.NodeInput{
		Name:     "JP-Mid-SSH",
		Protocol: "ssh",
		SSHMode:  "sshd",
		Host:     "10.0.0.2",
		Port:     22,
		Username: "ubuntu",
		Password: "MySSHPassword#2",
	})
	if err != nil {
		t.Fatalf("AddNode n2: %v", err)
	}

	n3, err := nodeSvc.AddNode(models.NodeInput{
		Name:     "US-Exit-HTTP",
		Protocol: "http",
		Host:     "10.0.0.3",
		Port:     8080,
	})
	if err != nil {
		t.Fatalf("AddNode n3: %v", err)
	}

	// Verify SQLite never stores plaintext password
	var rawNode models.Node
	if err := db.First(&rawNode, n1.ID).Error; err != nil {
		t.Fatalf("read raw node: %v", err)
	}
	if strings.Contains(rawNode.Credential, "MyPlaintextPassword#1") || !strings.HasPrefix(rawNode.Credential, "dpapi:") {
		t.Fatalf("SQLite stored unencrypted credential: %s", rawNode.Credential)
	}

	// Create chain in exact order [n3, n1, n2] and verify strict order preservation
	chain, err := chainSvc.CreateProxyChain(models.ProxyChainInput{
		Name:         "Custom-Order-Chain",
		Description:  "3-hop test",
		LocalHost:    "127.0.0.1",
		LocalPort:    11080,
		HTTPHost:     "127.0.0.1",
		HTTPPort:     18080,
		EnableSOCKS5: true,
		EnableHTTP:   true,
		IsDefault:    true,
		NodeIDs:      []uint{n3.ID, n1.ID, n2.ID},
	})
	if err != nil {
		t.Fatalf("CreateProxyChain: %v", err)
	}
	if len(chain.Hops) != 3 || chain.Hops[0].NodeID != n3.ID || chain.Hops[1].NodeID != n1.ID || chain.Hops[2].NodeID != n2.ID {
		t.Fatalf("chain hop order not preserved: %+v", chain.Hops)
	}

	// Generate masked YAML and verify password masking + valid syntax
	maskedYAML, err := configSvc.GenerateConfig(chain.ID, true)
	if err != nil {
		t.Fatalf("GenerateConfig masked: %v", err)
	}
	if strings.Contains(maskedYAML, "MyPlaintextPassword#1") || strings.Contains(maskedYAML, "MySSHPassword#2") {
		t.Fatalf("masked YAML leaked password!\n%s", maskedYAML)
	}
	valRes := configSvc.ValidateConfig(maskedYAML)
	if !valRes.Valid {
		t.Fatalf("generated YAML failed validation: %+v", valRes)
	}

	// Test ImportConfig roundtrip from full YAML
	fullYAML, err := configSvc.GenerateConfig(chain.ID, false)
	if err != nil {
		t.Fatalf("GenerateConfig full: %v", err)
	}
	importedChain, err := configSvc.ImportConfig(fullYAML, "Imported-3Hop")
	if err != nil {
		t.Fatalf("ImportConfig: %v", err)
	}
	if len(importedChain.Hops) != 3 {
		t.Fatalf("imported chain expected 3 hops, got %d", len(importedChain.Hops))
	}

	// Test Backup & Restore
	bk, err := configSvc.CreateBackup()
	if err != nil {
		t.Fatalf("CreateBackup: %v", err)
	}
	if err := configSvc.RestoreBackup(bk.FileName); err != nil {
		t.Fatalf("RestoreBackup: %v", err)
	}
}
