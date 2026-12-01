package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"GOST-Manager/backend/database"
	"GOST-Manager/backend/engine"
	"GOST-Manager/backend/models"
	"GOST-Manager/backend/security"
	"GOST-Manager/backend/utils"
)

// GostServiceManager handles CRUD, DPAPI credential storage, and live runtime telemetry mapping for GOST Services.
type GostServiceManager struct{}

func NewGostServiceManager() *GostServiceManager {
	return &GostServiceManager{}
}

// GetServices returns all configured GOST Services enriched with live telemetry and bound chain names.
func (m *GostServiceManager) GetServices() ([]models.GostServiceDTO, error) {
	db := database.GetDB()
	if db == nil {
		return nil, errors.New("数据库未初始化")
	}

	var items []models.GostServiceItem
	if err := db.Order("id DESC").Find(&items).Error; err != nil {
		return nil, fmt.Errorf("查询服务列表失败: %w", err)
	}

	var chains []models.ProxyChain
	_ = db.Find(&chains).Error
	chainNames := make(map[uint]string, len(chains))
	for _, ch := range chains {
		chainNames[ch.ID] = ch.Name
	}

	liveStats := engine.GetGostManager().GetServiceRuntimeMap()

	out := make([]models.GostServiceDTO, 0, len(items))
	for i := range items {
		dto := toGostServiceDTO(&items[i], chainNames, liveStats)
		out = append(out, dto)
	}
	return out, nil
}

// CreateService validates and persists a new GOST Service item.
func (m *GostServiceManager) CreateService(input models.GostServiceInput) (*models.GostServiceDTO, error) {
	db := database.GetDB()
	if db == nil {
		return nil, errors.New("数据库未初始化")
	}

	if err := normalizeAndValidateServiceInput(&input); err != nil {
		return nil, err
	}

	var dupCnt int64
	db.Model(&models.GostServiceItem{}).Where("name = ?", input.Name).Count(&dupCnt)
	if dupCnt > 0 {
		return nil, fmt.Errorf("服务名称 [%s] 已存在，请更换名称", input.Name)
	}

	encPass, err := security.EncryptString(input.AuthPassword)
	if err != nil {
		return nil, fmt.Errorf("加密服务认证密码失败: %w", err)
	}

	targetsJSON := ""
	if len(input.ForwardTargets) > 0 {
		if b, err := json.Marshal(input.ForwardTargets); err == nil {
			targetsJSON = string(b)
		}
	}

	rec := models.GostServiceItem{
		Name:                 input.Name,
		Category:             input.Category,
		Description:          strings.TrimSpace(input.Description),
		Enabled:              input.Enabled,
		Addr:                 strings.TrimSpace(input.Addr),
		Interface:            strings.TrimSpace(input.Interface),
		HandlerType:          input.HandlerType,
		ListenerType:         input.ListenerType,
		ChainID:              input.ChainID,
		CustomChainName:      strings.TrimSpace(input.CustomChainName),
		Retries:              input.Retries,
		AuthUsername:         strings.TrimSpace(input.AuthUsername),
		AuthCredential:       encPass,
		SSCipher:             strings.TrimSpace(input.SSCipher),
		AutherName:           strings.TrimSpace(input.AutherName),
		TLSMode:              input.TLSMode,
		CertID:               input.CertID,
		TLSCertFile:          strings.TrimSpace(input.TLSCertFile),
		TLSKeyFile:           strings.TrimSpace(input.TLSKeyFile),
		TLSCAFile:            strings.TrimSpace(input.TLSCAFile),
		TLSServerName:        strings.TrimSpace(input.TLSServerName),
		TLSALPN:              strings.TrimSpace(input.TLSALPN),
		EnableStats:          input.EnableStats,
		EnableUDP:            input.EnableUDP,
		EnableBind:           input.EnableBind,
		FileDir:              strings.TrimSpace(input.FileDir),
		FileEnableUpload:     input.FileEnableUpload,
		DNSUpstreams:         strings.TrimSpace(input.DNSUpstreams),
		DNSTTL:               strings.TrimSpace(input.DNSTTL),
		TunName:              strings.TrimSpace(input.TunName),
		TunNet:               strings.TrimSpace(input.TunNet),
		TunMTU:               input.TunMTU,
		TunGateway:           strings.TrimSpace(input.TunGateway),
		TunRoutes:            strings.TrimSpace(input.TunRoutes),
		TunDNS:               strings.TrimSpace(input.TunDNS),
		TunnelEntrypoint:     strings.TrimSpace(input.TunnelEntrypoint),
		TunnelIngress:        strings.TrimSpace(input.TunnelIngress),
		TunnelDirect:         input.TunnelDirect,
		TransportPath:        strings.TrimSpace(input.TransportPath),
		TransportHost:        strings.TrimSpace(input.TransportHost),
		ForwardStrategy:      input.ForwardStrategy,
		ForwardMaxFails:      input.ForwardMaxFails,
		ForwardFailTimeout:   input.ForwardFailTimeout,
		ForwardTargetsJSON:   targetsJSON,
		Admission:            strings.TrimSpace(input.Admission),
		Bypass:               strings.TrimSpace(input.Bypass),
		Resolver:             strings.TrimSpace(input.Resolver),
		Hosts:                strings.TrimSpace(input.Hosts),
		Limiter:              strings.TrimSpace(input.Limiter),
		CLimiter:             strings.TrimSpace(input.CLimiter),
		RLimiter:             strings.TrimSpace(input.RLimiter),
		Quotas:               strings.TrimSpace(input.Quotas),
		RecorderName:         strings.TrimSpace(input.RecorderName),
		RecorderRecord:       strings.TrimSpace(input.RecorderRecord),
		Cache:                strings.TrimSpace(input.Cache),
		Observer:             strings.TrimSpace(input.Observer),
		HandlerMetadataJSON:  strings.TrimSpace(input.HandlerMetadataJSON),
		ListenerMetadataJSON: strings.TrimSpace(input.ListenerMetadataJSON),
		ServiceMetadataJSON:  strings.TrimSpace(input.ServiceMetadataJSON),
	}

	if err := db.Create(&rec).Error; err != nil {
		return nil, fmt.Errorf("保存服务失败: %w", err)
	}

	utils.GetLogger().Infof("新增 GOST 服务 [%s] (%s+%s @ %s)", rec.Name, rec.HandlerType, rec.ListenerType, rec.Addr)
	return m.GetServiceByID(rec.ID)
}

// UpdateService updates an existing GOST Service item.
func (m *GostServiceManager) UpdateService(input models.GostServiceInput) (*models.GostServiceDTO, error) {
	db := database.GetDB()
	if db == nil {
		return nil, errors.New("数据库未初始化")
	}
	if input.ID == 0 {
		return nil, errors.New("服务 ID 不能为空")
	}
	if err := normalizeAndValidateServiceInput(&input); err != nil {
		return nil, err
	}

	var existing models.GostServiceItem
	if err := db.First(&existing, input.ID).Error; err != nil {
		return nil, fmt.Errorf("服务不存在 (ID=%d)", input.ID)
	}

	var dupCnt int64
	db.Model(&models.GostServiceItem{}).Where("name = ? AND id <> ?", input.Name, input.ID).Count(&dupCnt)
	if dupCnt > 0 {
		return nil, fmt.Errorf("服务名称 [%s] 已被其他服务占用", input.Name)
	}

	targetsJSON := ""
	if len(input.ForwardTargets) > 0 {
		if b, err := json.Marshal(input.ForwardTargets); err == nil {
			targetsJSON = string(b)
		}
	}

	existing.Name = input.Name
	existing.Category = input.Category
	existing.Description = strings.TrimSpace(input.Description)
	existing.Enabled = input.Enabled
	existing.Addr = strings.TrimSpace(input.Addr)
	existing.Interface = strings.TrimSpace(input.Interface)
	existing.HandlerType = input.HandlerType
	existing.ListenerType = input.ListenerType
	existing.ChainID = input.ChainID
	existing.CustomChainName = strings.TrimSpace(input.CustomChainName)
	existing.Retries = input.Retries
	existing.AuthUsername = strings.TrimSpace(input.AuthUsername)
	existing.SSCipher = strings.TrimSpace(input.SSCipher)
	existing.AutherName = strings.TrimSpace(input.AutherName)
	existing.TLSMode = input.TLSMode
	existing.CertID = input.CertID
	existing.TLSCertFile = strings.TrimSpace(input.TLSCertFile)
	existing.TLSKeyFile = strings.TrimSpace(input.TLSKeyFile)
	existing.TLSCAFile = strings.TrimSpace(input.TLSCAFile)
	existing.TLSServerName = strings.TrimSpace(input.TLSServerName)
	existing.TLSALPN = strings.TrimSpace(input.TLSALPN)
	existing.EnableStats = input.EnableStats
	existing.EnableUDP = input.EnableUDP
	existing.EnableBind = input.EnableBind
	existing.FileDir = strings.TrimSpace(input.FileDir)
	existing.FileEnableUpload = input.FileEnableUpload
	existing.DNSUpstreams = strings.TrimSpace(input.DNSUpstreams)
	existing.DNSTTL = strings.TrimSpace(input.DNSTTL)
	existing.TunName = strings.TrimSpace(input.TunName)
	existing.TunNet = strings.TrimSpace(input.TunNet)
	existing.TunMTU = input.TunMTU
	existing.TunGateway = strings.TrimSpace(input.TunGateway)
	existing.TunRoutes = strings.TrimSpace(input.TunRoutes)
	existing.TunDNS = strings.TrimSpace(input.TunDNS)
	existing.TunnelEntrypoint = strings.TrimSpace(input.TunnelEntrypoint)
	existing.TunnelIngress = strings.TrimSpace(input.TunnelIngress)
	existing.TunnelDirect = input.TunnelDirect
	existing.TransportPath = strings.TrimSpace(input.TransportPath)
	existing.TransportHost = strings.TrimSpace(input.TransportHost)
	existing.ForwardStrategy = input.ForwardStrategy
	existing.ForwardMaxFails = input.ForwardMaxFails
	existing.ForwardFailTimeout = input.ForwardFailTimeout
	existing.ForwardTargetsJSON = targetsJSON
	existing.Admission = strings.TrimSpace(input.Admission)
	existing.Bypass = strings.TrimSpace(input.Bypass)
	existing.Resolver = strings.TrimSpace(input.Resolver)
	existing.Hosts = strings.TrimSpace(input.Hosts)
	existing.Limiter = strings.TrimSpace(input.Limiter)
	existing.CLimiter = strings.TrimSpace(input.CLimiter)
	existing.RLimiter = strings.TrimSpace(input.RLimiter)
	existing.Quotas = strings.TrimSpace(input.Quotas)
	existing.RecorderName = strings.TrimSpace(input.RecorderName)
	existing.RecorderRecord = strings.TrimSpace(input.RecorderRecord)
	existing.Cache = strings.TrimSpace(input.Cache)
	existing.Observer = strings.TrimSpace(input.Observer)
	existing.HandlerMetadataJSON = strings.TrimSpace(input.HandlerMetadataJSON)
	existing.ListenerMetadataJSON = strings.TrimSpace(input.ListenerMetadataJSON)
	existing.ServiceMetadataJSON = strings.TrimSpace(input.ServiceMetadataJSON)

	if input.ClearPassword {
		existing.AuthCredential = ""
	} else if input.AuthPassword != "" {
		enc, err := security.EncryptString(input.AuthPassword)
		if err != nil {
			return nil, err
		}
		existing.AuthCredential = enc
	}

	if err := db.Save(&existing).Error; err != nil {
		return nil, fmt.Errorf("更新服务失败: %w", err)
	}

	utils.GetLogger().Infof("已更新 GOST 服务 [%s] (%s+%s @ %s)", existing.Name, existing.HandlerType, existing.ListenerType, existing.Addr)
	return m.GetServiceByID(existing.ID)
}

// ToggleService enables or disables a single GOST Service.
func (m *GostServiceManager) ToggleService(id uint, enabled bool) (*models.GostServiceDTO, error) {
	db := database.GetDB()
	if db == nil {
		return nil, errors.New("数据库未初始化")
	}
	if err := db.Model(&models.GostServiceItem{}).Where("id = ?", id).Update("enabled", enabled).Error; err != nil {
		return nil, err
	}
	return m.GetServiceByID(id)
}

// DuplicateService clones an existing GOST Service with a unique name.
func (m *GostServiceManager) DuplicateService(id uint) (*models.GostServiceDTO, error) {
	db := database.GetDB()
	if db == nil {
		return nil, errors.New("数据库未初始化")
	}
	var src models.GostServiceItem
	if err := db.First(&src, id).Error; err != nil {
		return nil, fmt.Errorf("原服务不存在 (ID=%d)", id)
	}
	clone := src
	clone.ID = 0
	clone.Name = fmt.Sprintf("%s-copy", src.Name)
	clone.Enabled = false

	var suffix int
	for {
		var cnt int64
		db.Model(&models.GostServiceItem{}).Where("name = ?", clone.Name).Count(&cnt)
		if cnt == 0 {
			break
		}
		suffix++
		clone.Name = fmt.Sprintf("%s-copy-%d", src.Name, suffix)
	}

	if err := db.Create(&clone).Error; err != nil {
		return nil, err
	}
	return m.GetServiceByID(clone.ID)
}

// DeleteService removes a GOST Service from SQLite.
func (m *GostServiceManager) DeleteService(id uint) error {
	db := database.GetDB()
	if db == nil {
		return errors.New("数据库未初始化")
	}
	var svc models.GostServiceItem
	if err := db.First(&svc, id).Error; err != nil {
		return fmt.Errorf("服务不存在 (ID=%d)", id)
	}
	if err := db.Delete(&models.GostServiceItem{}, id).Error; err != nil {
		return err
	}
	utils.GetLogger().Infof("已删除 GOST 服务 [%s]", svc.Name)
	return nil
}

// GetServiceByID loads a single GostServiceDTO.
func (m *GostServiceManager) GetServiceByID(id uint) (*models.GostServiceDTO, error) {
	all, err := m.GetServices()
	if err != nil {
		return nil, err
	}
	for i := range all {
		if all[i].ID == id {
			return &all[i], nil
		}
	}
	return nil, fmt.Errorf("服务不存在 (ID=%d)", id)
}

// GetEnabledDecryptedServices returns all enabled GOST Services with decrypted passwords in memory.
func (m *GostServiceManager) GetEnabledDecryptedServices() ([]*models.DecryptedGostService, error) {
	db := database.GetDB()
	if db == nil {
		return nil, errors.New("数据库未初始化")
	}
	var items []models.GostServiceItem
	if err := db.Where("enabled = ?", true).Order("id ASC").Find(&items).Error; err != nil {
		return nil, err
	}
	out := make([]*models.DecryptedGostService, 0, len(items))
	for i := range items {
		d, err := DecryptServiceModel(&items[i])
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

// DecryptServiceModel decrypts AuthCredential in memory.
func DecryptServiceModel(item *models.GostServiceItem) (*models.DecryptedGostService, error) {
	d := &models.DecryptedGostService{
		GostServiceItem: *item,
	}
	if item.AuthCredential != "" {
		plain, err := security.DecryptString(item.AuthCredential)
		if err != nil {
			return nil, fmt.Errorf("解密服务 [%s] 认证凭据失败: %w", item.Name, err)
		}
		d.PlainPassword = plain
	}
	return d, nil
}

func toGostServiceDTO(item *models.GostServiceItem, chainNames map[uint]string, liveStats map[string]models.ServiceRuntimeTelemetry) models.GostServiceDTO {
	var targets []models.ForwardTargetItem
	if strings.TrimSpace(item.ForwardTargetsJSON) != "" {
		_ = json.Unmarshal([]byte(item.ForwardTargetsJSON), &targets)
	}
	if targets == nil {
		targets = []models.ForwardTargetItem{}
	}

	var rt *models.ServiceRuntimeTelemetry
	if tel, ok := liveStats[item.Name]; ok {
		cp := tel
		rt = &cp
	}

	return models.GostServiceDTO{
		ID:                   item.ID,
		Name:                 item.Name,
		Category:             item.Category,
		Description:          item.Description,
		Enabled:              item.Enabled,
		Addr:                 item.Addr,
		Interface:            item.Interface,
		HandlerType:          item.HandlerType,
		ListenerType:         item.ListenerType,
		ChainID:              item.ChainID,
		ChainName:            chainNames[item.ChainID],
		CustomChainName:      item.CustomChainName,
		Retries:              item.Retries,
		AuthUsername:         item.AuthUsername,
		HasPassword:          item.AuthCredential != "",
		SSCipher:             item.SSCipher,
		AutherName:           item.AutherName,
		TLSMode:              item.TLSMode,
		CertID:               item.CertID,
		TLSCertFile:          item.TLSCertFile,
		TLSKeyFile:           item.TLSKeyFile,
		TLSCAFile:            item.TLSCAFile,
		TLSServerName:        item.TLSServerName,
		TLSALPN:              item.TLSALPN,
		EnableStats:          item.EnableStats,
		EnableUDP:            item.EnableUDP,
		EnableBind:           item.EnableBind,
		FileDir:              item.FileDir,
		FileEnableUpload:     item.FileEnableUpload,
		DNSUpstreams:         item.DNSUpstreams,
		DNSTTL:               item.DNSTTL,
		TunName:              item.TunName,
		TunNet:               item.TunNet,
		TunMTU:               item.TunMTU,
		TunGateway:           item.TunGateway,
		TunRoutes:            item.TunRoutes,
		TunDNS:               item.TunDNS,
		TunnelEntrypoint:     item.TunnelEntrypoint,
		TunnelIngress:        item.TunnelIngress,
		TunnelDirect:         item.TunnelDirect,
		TransportPath:        item.TransportPath,
		TransportHost:        item.TransportHost,
		ForwardStrategy:      item.ForwardStrategy,
		ForwardMaxFails:      item.ForwardMaxFails,
		ForwardFailTimeout:   item.ForwardFailTimeout,
		ForwardTargets:       targets,
		Admission:            item.Admission,
		Bypass:               item.Bypass,
		Resolver:             item.Resolver,
		Hosts:                item.Hosts,
		Limiter:              item.Limiter,
		CLimiter:             item.CLimiter,
		RLimiter:             item.RLimiter,
		Quotas:               item.Quotas,
		RecorderName:         item.RecorderName,
		RecorderRecord:       item.RecorderRecord,
		Cache:                item.Cache,
		Observer:             item.Observer,
		HandlerMetadataJSON:  item.HandlerMetadataJSON,
		ListenerMetadataJSON: item.ListenerMetadataJSON,
		ServiceMetadataJSON:  item.ServiceMetadataJSON,
		Runtime:              rt,
		CreatedAt:            item.CreatedAt,
		UpdatedAt:            item.UpdatedAt,
	}
}

func normalizeAndValidateServiceInput(in *models.GostServiceInput) error {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		return errors.New("请输入服务名称")
	}
	in.HandlerType = strings.ToLower(strings.TrimSpace(in.HandlerType))
	if in.HandlerType == "" {
		in.HandlerType = "auto"
	}
	in.ListenerType = strings.ToLower(strings.TrimSpace(in.ListenerType))
	if in.ListenerType == "" {
		switch in.HandlerType {
		case "udp", "ssu":
			in.ListenerType = "udp"
		case "rtcp":
			in.ListenerType = "rtcp"
		case "rudp":
			in.ListenerType = "rudp"
		case "tun":
			in.ListenerType = "tun"
		case "tungo":
			in.ListenerType = "tungo"
		case "tap":
			in.ListenerType = "tap"
		case "dns":
			in.ListenerType = "dns"
		default:
			in.ListenerType = "tcp"
		}
	}

	in.Addr = strings.TrimSpace(in.Addr)
	if in.Addr == "" {
		if in.HandlerType == "tun" || in.HandlerType == "tungo" || in.HandlerType == "tap" || in.HandlerType == "router" {
			in.Addr = ":0"
		} else {
			return errors.New("请输入监听地址（例如 :1080 或 127.0.0.1:8080）")
		}
	}
	// Auto-prefix bare port numbers like "8080" -> ":8080"
	if !strings.Contains(in.Addr, ":") && in.HandlerType != "serial" && in.HandlerType != "unix" {
		in.Addr = ":" + in.Addr
	}

	if strings.TrimSpace(in.Category) == "" {
		switch in.HandlerType {
		case "tcp", "udp":
			in.Category = models.ServiceCategoryPortForward
		case "rtcp", "rudp", "tunnel":
			in.Category = models.ServiceCategoryReverseTunnel
		case "file", "dns", "tun", "tungo", "tap", "router", "serial", "unix", "api", "metrics":
			in.Category = models.ServiceCategoryLocalUtility
		default:
			in.Category = models.ServiceCategoryProxyServer
		}
	}

	if strings.TrimSpace(in.TLSMode) == "" {
		in.TLSMode = "none"
	}
	if strings.TrimSpace(in.ForwardStrategy) == "" {
		in.ForwardStrategy = "round"
	}
	if in.ForwardMaxFails <= 0 {
		in.ForwardMaxFails = 1
	}
	if strings.TrimSpace(in.ForwardFailTimeout) == "" {
		in.ForwardFailTimeout = "30s"
	}
	return nil
}
