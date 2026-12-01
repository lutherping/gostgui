package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"GOST-Manager/backend/database"
	"GOST-Manager/backend/engine"
	"GOST-Manager/backend/models"
	"GOST-Manager/backend/utils"

	"gorm.io/gorm"
)

// ChainService manages multi-hop proxy chains, multi-node hop groups, load-balancing strategies, and hop ordering.
type ChainService struct {
	settingsSvc *SettingsService
}

func NewChainService(settingsSvc *SettingsService) *ChainService {
	return &ChainService{settingsSvc: settingsSvc}
}

// GetProxyChains returns all saved proxy chains with their ordered hop nodes and hop-group configs.
func (s *ChainService) GetProxyChains() ([]models.ProxyChainDTO, error) {
	db := database.GetDB()
	if db == nil {
		return nil, errors.New("数据库未初始化")
	}

	var chains []models.ProxyChain
	if err := db.Order("is_default DESC, id DESC").Find(&chains).Error; err != nil {
		return nil, fmt.Errorf("查询代理链列表失败: %w", err)
	}

	var allLinks []models.ProxyChainNode
	if err := db.Order("chain_id ASC, sort_order ASC").Find(&allLinks).Error; err != nil {
		return nil, err
	}

	var allNodes []models.Node
	if err := db.Find(&allNodes).Error; err != nil {
		return nil, err
	}
	nodeMap := make(map[uint]models.NodeDTO, len(allNodes))
	for i := range allNodes {
		nodeMap[allNodes[i].ID] = allNodes[i].ToDTO()
	}

	linksByChain := make(map[uint][]models.ProxyChainNode)
	for _, lk := range allLinks {
		linksByChain[lk.ChainID] = append(linksByChain[lk.ChainID], lk)
	}

	gm := engine.GetGostManager()
	liveStatus := gm.GetStatus("")

	result := make([]models.ProxyChainDTO, 0, len(chains))
	for _, ch := range chains {
		links := linksByChain[ch.ID]
		hops := make([]models.ChainHopDTO, 0, len(links))
		nodeIDs := make([]uint, 0, len(links))
		for _, lk := range links {
			if nd, ok := nodeMap[lk.NodeID]; ok {
				hops = append(hops, models.ChainHopDTO{
					SortOrder: lk.SortOrder,
					NodeID:    lk.NodeID,
					Node:      nd,
				})
				nodeIDs = append(nodeIDs, lk.NodeID)
			}
		}

		var hopGroups []models.HopGroupDefinition
		if strings.TrimSpace(ch.HopGroupsJSON) != "" {
			_ = json.Unmarshal([]byte(ch.HopGroupsJSON), &hopGroups)
		}

		isRunning := liveStatus.Running && liveStatus.ChainID == ch.ID
		testStatus := ch.TestStatus
		if testStatus == "" {
			testStatus = "untested"
		}
		strategy := ch.SelectorStrategy
		if strategy == "" {
			strategy = "round"
		}
		maxFails := ch.MaxFails
		if maxFails <= 0 {
			maxFails = 1
		}
		failTO := ch.FailTimeoutSec
		if failTO <= 0 {
			failTO = 30
		}

		result = append(result, models.ProxyChainDTO{
			ID:               ch.ID,
			Name:             ch.Name,
			Description:      ch.Description,
			LocalProtocol:    ch.LocalProtocol,
			LocalHost:        ch.LocalHost,
			LocalPort:        ch.LocalPort,
			HTTPHost:         ch.HTTPHost,
			HTTPPort:         ch.HTTPPort,
			EnableSOCKS5:     ch.EnableSOCKS5,
			EnableHTTP:       ch.EnableHTTP,
			SelectorStrategy: strategy,
			MaxFails:         maxFails,
			FailTimeoutSec:   failTO,
			MaxLatencyMs:     ch.MaxLatencyMs,
			HopGroups:        hopGroups,
			BindAuther:       ch.BindAuther,
			BindAdmission:    ch.BindAdmission,
			BindBypass:       ch.BindBypass,
			BindResolver:     ch.BindResolver,
			BindHosts:        ch.BindHosts,
			BindLimiter:      ch.BindLimiter,
			Interface:        ch.Interface,
			IsDefault:        ch.IsDefault,
			Enabled:          isRunning,
			LastTestAt:       ch.LastTestAt,
			TestStatus:       testStatus,
			TestLatency:      ch.TestLatency,
			ExitIP:           ch.ExitIP,
			ExitRegion:       ch.ExitRegion,
			NodeIDs:          nodeIDs,
			Hops:             hops,
			CreatedAt:        ch.CreatedAt,
			UpdatedAt:        ch.UpdatedAt,
		})
	}
	return result, nil
}

// GetProxyChainByID returns a single ProxyChainDTO.
func (s *ChainService) GetProxyChainByID(id uint) (*models.ProxyChainDTO, error) {
	all, err := s.GetProxyChains()
	if err != nil {
		return nil, err
	}
	for i := range all {
		if all[i].ID == id {
			return &all[i], nil
		}
	}
	return nil, fmt.Errorf("代理链不存在 (ID=%d)", id)
}

// CreateProxyChain creates a new proxy chain and stores hop nodes strictly in the user's specified order.
func (s *ChainService) CreateProxyChain(input models.ProxyChainInput) (*models.ProxyChainDTO, error) {
	db := database.GetDB()
	if db == nil {
		return nil, errors.New("数据库未初始化")
	}
	if err := s.normalizeAndValidateChainInput(&input); err != nil {
		return nil, err
	}

	hopGroupsStr := ""
	if len(input.HopGroups) > 0 {
		if b, err := json.Marshal(input.HopGroups); err == nil {
			hopGroupsStr = string(b)
		}
		// Ensure NodeIDs reflects primary nodes from HopGroups if NodeIDs was empty
		if len(input.NodeIDs) == 0 {
			for _, g := range input.HopGroups {
				if len(g.NodeIDs) > 0 {
					input.NodeIDs = append(input.NodeIDs, g.NodeIDs[0])
				}
			}
		}
	}

	var createdID uint
	err := db.Transaction(func(tx *gorm.DB) error {
		if input.IsDefault {
			tx.Model(&models.ProxyChain{}).Where("is_default = ?", true).Update("is_default", false)
		}

		chain := models.ProxyChain{
			Name:             input.Name,
			Description:      input.Description,
			LocalProtocol:    input.LocalProtocol,
			LocalHost:        input.LocalHost,
			LocalPort:        input.LocalPort,
			HTTPHost:         input.HTTPHost,
			HTTPPort:         input.HTTPPort,
			EnableSOCKS5:     input.EnableSOCKS5,
			EnableHTTP:       input.EnableHTTP,
			SelectorStrategy: input.SelectorStrategy,
			MaxFails:         input.MaxFails,
			FailTimeoutSec:   input.FailTimeoutSec,
			MaxLatencyMs:     input.MaxLatencyMs,
			HopGroupsJSON:    hopGroupsStr,
			BindAuther:       strings.TrimSpace(input.BindAuther),
			BindAdmission:    strings.TrimSpace(input.BindAdmission),
			BindBypass:       strings.TrimSpace(input.BindBypass),
			BindResolver:     strings.TrimSpace(input.BindResolver),
			BindHosts:        strings.TrimSpace(input.BindHosts),
			BindLimiter:      strings.TrimSpace(input.BindLimiter),
			Interface:        strings.TrimSpace(input.Interface),
			IsDefault:        input.IsDefault,
			Enabled:          false,
			TestStatus:       "untested",
		}
		if err := tx.Create(&chain).Error; err != nil {
			return err
		}
		createdID = chain.ID

		for idx, nid := range input.NodeIDs {
			var cnt int64
			tx.Model(&models.Node{}).Where("id = ?", nid).Count(&cnt)
			if cnt == 0 {
				return fmt.Errorf("代理链中引用的节点不存在 (NodeID=%d)", nid)
			}
			link := models.ProxyChainNode{
				ChainID:   chain.ID,
				NodeID:    nid,
				SortOrder: idx,
			}
			if err := tx.Create(&link).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("创建代理链失败: %w", err)
	}

	if input.IsDefault && s.settingsSvc != nil {
		_ = s.settingsSvc.SaveSingleSetting("default_chain_id", strconv.FormatUint(uint64(createdID), 10))
	}

	utils.GetLogger().Infof("已创建代理链 [%s] (包含 %d 跳)", input.Name, len(input.NodeIDs))
	return s.GetProxyChainByID(createdID)
}

// UpdateProxyChain updates chain metadata and replaces its ordered hop list atomically.
func (s *ChainService) UpdateProxyChain(input models.ProxyChainInput) (*models.ProxyChainDTO, error) {
	db := database.GetDB()
	if db == nil {
		return nil, errors.New("数据库未初始化")
	}
	if input.ID == 0 {
		return nil, errors.New("代理链 ID 不能为空")
	}
	if err := s.normalizeAndValidateChainInput(&input); err != nil {
		return nil, err
	}

	hopGroupsStr := ""
	if len(input.HopGroups) > 0 {
		if b, err := json.Marshal(input.HopGroups); err == nil {
			hopGroupsStr = string(b)
		}
		if len(input.NodeIDs) == 0 {
			for _, g := range input.HopGroups {
				if len(g.NodeIDs) > 0 {
					input.NodeIDs = append(input.NodeIDs, g.NodeIDs[0])
				}
			}
		}
	}

	err := db.Transaction(func(tx *gorm.DB) error {
		var existing models.ProxyChain
		if err := tx.First(&existing, input.ID).Error; err != nil {
			return fmt.Errorf("代理链不存在 (ID=%d)", input.ID)
		}

		if input.IsDefault {
			tx.Model(&models.ProxyChain{}).Where("id <> ?", input.ID).Update("is_default", false)
		}

		existing.Name = input.Name
		existing.Description = input.Description
		existing.LocalProtocol = input.LocalProtocol
		existing.LocalHost = input.LocalHost
		existing.LocalPort = input.LocalPort
		existing.HTTPHost = input.HTTPHost
		existing.HTTPPort = input.HTTPPort
		existing.EnableSOCKS5 = input.EnableSOCKS5
		existing.EnableHTTP = input.EnableHTTP
		existing.SelectorStrategy = input.SelectorStrategy
		existing.MaxFails = input.MaxFails
		existing.FailTimeoutSec = input.FailTimeoutSec
		existing.MaxLatencyMs = input.MaxLatencyMs
		existing.HopGroupsJSON = hopGroupsStr
		existing.BindAuther = strings.TrimSpace(input.BindAuther)
		existing.BindAdmission = strings.TrimSpace(input.BindAdmission)
		existing.BindBypass = strings.TrimSpace(input.BindBypass)
		existing.BindResolver = strings.TrimSpace(input.BindResolver)
		existing.BindHosts = strings.TrimSpace(input.BindHosts)
		existing.BindLimiter = strings.TrimSpace(input.BindLimiter)
		existing.Interface = strings.TrimSpace(input.Interface)
		existing.IsDefault = input.IsDefault

		if err := tx.Save(&existing).Error; err != nil {
			return err
		}

		if err := tx.Where("chain_id = ?", existing.ID).Delete(&models.ProxyChainNode{}).Error; err != nil {
			return err
		}

		for idx, nid := range input.NodeIDs {
			var cnt int64
			tx.Model(&models.Node{}).Where("id = ?", nid).Count(&cnt)
			if cnt == 0 {
				return fmt.Errorf("代理链中引用的节点不存在 (NodeID=%d)", nid)
			}
			link := models.ProxyChainNode{
				ChainID:   existing.ID,
				NodeID:    nid,
				SortOrder: idx,
			}
			if err := tx.Create(&link).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("保存代理链失败: %w", err)
	}

	if input.IsDefault && s.settingsSvc != nil {
		_ = s.settingsSvc.SaveSingleSetting("default_chain_id", strconv.FormatUint(uint64(input.ID), 10))
	}

	utils.GetLogger().Infof("已更新代理链 [%s] (当前共 %d 跳)", input.Name, len(input.NodeIDs))
	return s.GetProxyChainByID(input.ID)
}

// DuplicateProxyChain clones an existing proxy chain along with its exact hop sequence and hop groups.
func (s *ChainService) DuplicateProxyChain(id uint) (*models.ProxyChainDTO, error) {
	src, err := s.GetProxyChainByID(id)
	if err != nil {
		return nil, err
	}
	return s.CreateProxyChain(models.ProxyChainInput{
		Name:             src.Name + " - 副本",
		Description:      src.Description,
		LocalProtocol:    src.LocalProtocol,
		LocalHost:        src.LocalHost,
		LocalPort:        src.LocalPort,
		HTTPHost:         src.HTTPHost,
		HTTPPort:         src.HTTPPort,
		EnableSOCKS5:     src.EnableSOCKS5,
		EnableHTTP:       src.EnableHTTP,
		SelectorStrategy: src.SelectorStrategy,
		MaxFails:         src.MaxFails,
		FailTimeoutSec:   src.FailTimeoutSec,
		MaxLatencyMs:     src.MaxLatencyMs,
		HopGroups:        src.HopGroups,
		BindAuther:       src.BindAuther,
		BindAdmission:    src.BindAdmission,
		BindBypass:       src.BindBypass,
		BindResolver:     src.BindResolver,
		BindHosts:        src.BindHosts,
		BindLimiter:      src.BindLimiter,
		Interface:        src.Interface,
		IsDefault:        false,
		NodeIDs:          src.NodeIDs,
	})
}

// DeleteProxyChain stops the proxy if this chain is running and deletes the chain and hop links.
func (s *ChainService) DeleteProxyChain(id uint) error {
	db := database.GetDB()
	if db == nil {
		return errors.New("数据库未初始化")
	}

	var chain models.ProxyChain
	if err := db.First(&chain, id).Error; err != nil {
		return fmt.Errorf("代理链不存在 (ID=%d)", id)
	}

	gm := engine.GetGostManager()
	st := gm.GetStatus("")
	if st.Running && st.ChainID == id {
		_ = gm.Stop()
	}

	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("chain_id = ?", id).Delete(&models.ProxyChainNode{}).Error; err != nil {
			return err
		}
		return tx.Delete(&models.ProxyChain{}, id).Error
	})
	if err != nil {
		return fmt.Errorf("删除代理链失败: %w", err)
	}

	utils.GetLogger().Infof("已删除代理链 [%s]", chain.Name)
	return nil
}

// SetDefaultProxyChain marks the specified chain as the default chain.
func (s *ChainService) SetDefaultProxyChain(id uint) error {
	db := database.GetDB()
	if db == nil {
		return errors.New("数据库未初始化")
	}
	var chain models.ProxyChain
	if err := db.First(&chain, id).Error; err != nil {
		return fmt.Errorf("代理链不存在 (ID=%d)", id)
	}

	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.ProxyChain{}).Where("1 = 1").Update("is_default", false).Error; err != nil {
			return err
		}
		return tx.Model(&models.ProxyChain{}).Where("id = ?", id).Update("is_default", true).Error
	})
	if err != nil {
		return err
	}

	if s.settingsSvc != nil {
		_ = s.settingsSvc.SaveSingleSetting("default_chain_id", strconv.FormatUint(uint64(id), 10))
	}
	utils.GetLogger().Infof("已将 [%s] 设为默认代理链", chain.Name)
	return nil
}

// MarkActiveChain updates the `enabled` column so at most one chain is marked active at any time.
func (s *ChainService) MarkActiveChain(activeID uint) {
	db := database.GetDB()
	if db == nil {
		return
	}
	_ = db.Transaction(func(tx *gorm.DB) error {
		tx.Model(&models.ProxyChain{}).Where("1 = 1").Update("enabled", false)
		if activeID > 0 {
			tx.Model(&models.ProxyChain{}).Where("id = ?", activeID).Update("enabled", true)
		}
		return nil
	})
}

// GetChainWithDecryptedNodes loads a ProxyChain and its decrypted hop nodes strictly sorted by sort_order ASC.
func (s *ChainService) GetChainWithDecryptedNodes(chainID uint) (*models.ProxyChain, []*models.DecryptedNode, error) {
	db := database.GetDB()
	if db == nil {
		return nil, nil, errors.New("数据库未初始化")
	}

	var chain models.ProxyChain
	if err := db.First(&chain, chainID).Error; err != nil {
		return nil, nil, fmt.Errorf("未找到代理链 (ID=%d)", chainID)
	}

	var links []models.ProxyChainNode
	if err := db.Where("chain_id = ?", chainID).Order("sort_order ASC").Find(&links).Error; err != nil {
		return nil, nil, err
	}
	if len(links) == 0 {
		return &chain, nil, errors.New("该代理链尚未添加任何节点")
	}

	ordered := make([]*models.DecryptedNode, 0, len(links))
	for _, lk := range links {
		var n models.Node
		if err := db.First(&n, lk.NodeID).Error; err != nil {
			return nil, nil, fmt.Errorf("代理链中的节点 (ID=%d) 已不存在", lk.NodeID)
		}
		dn, err := DecryptNodeModel(&n)
		if err != nil {
			return nil, nil, err
		}
		ordered = append(ordered, dn)
	}
	return &chain, ordered, nil
}

func (s *ChainService) normalizeAndValidateChainInput(input *models.ProxyChainInput) error {
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" {
		return errors.New("请输入代理链名称")
	}
	input.Description = strings.TrimSpace(input.Description)

	if strings.TrimSpace(input.LocalHost) == "" {
		input.LocalHost = "127.0.0.1"
	}
	if input.LocalPort <= 0 {
		input.LocalPort = 1080
	}
	if input.LocalPort > 65535 {
		return fmt.Errorf("无效 SOCKS5 监听端口: %d", input.LocalPort)
	}

	if strings.TrimSpace(input.HTTPHost) == "" {
		input.HTTPHost = "127.0.0.1"
	}
	if input.HTTPPort <= 0 {
		input.HTTPPort = 8080
	}
	if input.HTTPPort > 65535 {
		return fmt.Errorf("无效 HTTP 监听端口: %d", input.HTTPPort)
	}

	if strings.TrimSpace(input.SelectorStrategy) == "" {
		input.SelectorStrategy = "round"
	}
	if input.MaxFails <= 0 {
		input.MaxFails = 1
	}
	if input.FailTimeoutSec <= 0 {
		input.FailTimeoutSec = 30
	}

	switch strings.ToLower(strings.TrimSpace(input.LocalProtocol)) {
	case "socks5":
		input.LocalProtocol = "socks5"
		input.EnableSOCKS5 = true
		input.EnableHTTP = false
	case "http":
		input.LocalProtocol = "http"
		input.EnableSOCKS5 = false
		input.EnableHTTP = true
	case "auto":
		input.LocalProtocol = "auto"
		input.EnableSOCKS5 = true
		input.EnableHTTP = false
	case "none":
		input.LocalProtocol = "none"
		input.EnableSOCKS5 = false
		input.EnableHTTP = false
	default:
		if !input.EnableSOCKS5 && !input.EnableHTTP {
			input.EnableSOCKS5 = true
			input.EnableHTTP = true
		}
		if input.EnableSOCKS5 && input.EnableHTTP {
			input.LocalProtocol = "both"
		} else if input.EnableSOCKS5 {
			input.LocalProtocol = "socks5"
		} else {
			input.LocalProtocol = "http"
		}
	}

	if input.EnableSOCKS5 && input.EnableHTTP && strings.EqualFold(input.LocalHost, input.HTTPHost) && input.LocalPort == input.HTTPPort {
		return fmt.Errorf("本地 SOCKS5 端口与 HTTP 端口不能冲突 (%d)", input.LocalPort)
	}
	return nil
}
