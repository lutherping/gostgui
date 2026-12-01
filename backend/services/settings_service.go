package services

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"GOST-Manager/backend/database"
	"GOST-Manager/backend/engine"
	"GOST-Manager/backend/models"
	"GOST-Manager/backend/tray"
	"GOST-Manager/backend/utils"

	"gorm.io/gorm/clause"
)

const AppVersion = "2.0.0"

// SettingsService manages global software settings stored in SQLite.
type SettingsService struct{}

func NewSettingsService() *SettingsService {
	return &SettingsService{}
}

// GetSettings retrieves all global settings with safe defaults.
func (s *SettingsService) GetSettings() (*models.AppSettings, error) {
	db := database.GetDB()
	paths, _ := utils.GetAppPaths()

	defaultGostPath := ""
	dataDir := ""
	if paths != nil {
		defaultGostPath = paths.GostExePath
		dataDir = paths.BaseDir
	}

	cfg := &models.AppSettings{
		GostPath:           defaultGostPath,
		GostExtraArgs:      "",
		Socks5Host:         "127.0.0.1",
		Socks5Port:         1080,
		EnableSocks5:       true,
		HttpHost:           "127.0.0.1",
		HttpPort:           8080,
		EnableHttp:         true,
		LogLevel:           "info",
		RunMode:            "unified",
		AutoClearSysProxy:  true,
		SysProxyBypass:     "localhost;127.*;10.*;172.16.*;192.168.*;<local>",
		ExposeAPI:          false,
		CustomAPIAddr:      "127.0.0.1:18080",
		ExposeMetrics:      false,
		MetricsAddr:        "127.0.0.1:19090",
		ExposePprof:        false,
		PprofAddr:          "127.0.0.1:16060",
		AutoStart:          tray.IsAutoStartEnabled(),
		MinimizeToTray:     true,
		AutoConnectDefault: false,
		DefaultChainID:     0,
		TestURL:            "http://cp.cloudflare.com/generate_204",
		IPLookupURL:        "",
		DNSServer:          "www.cloudflare.com",
		DataDir:            dataDir,
		AppVersion:         AppVersion,
	}

	if db != nil {
		var items []models.SettingItem
		if err := db.Find(&items).Error; err == nil {
			kv := make(map[string]string, len(items))
			for _, item := range items {
				kv[item.Key] = item.Value
			}
			if v, ok := kv["gost_path"]; ok && strings.TrimSpace(v) != "" {
				cfg.GostPath = v
			}
			if v, ok := kv["gost_extra_args"]; ok {
				cfg.GostExtraArgs = v
			}
			if v, ok := kv["socks5_host"]; ok && strings.TrimSpace(v) != "" {
				cfg.Socks5Host = v
			}
			if v, ok := kv["socks5_port"]; ok {
				if p, err := strconv.Atoi(v); err == nil && p > 0 && p <= 65535 {
					cfg.Socks5Port = p
				}
			}
			if v, ok := kv["enable_socks5"]; ok {
				cfg.EnableSocks5 = v == "true"
			}
			if v, ok := kv["http_host"]; ok && strings.TrimSpace(v) != "" {
				cfg.HttpHost = v
			}
			if v, ok := kv["http_port"]; ok {
				if p, err := strconv.Atoi(v); err == nil && p > 0 && p <= 65535 {
					cfg.HttpPort = p
				}
			}
			if v, ok := kv["enable_http"]; ok {
				cfg.EnableHttp = v == "true"
			}
			if v, ok := kv["log_level"]; ok && v != "" {
				cfg.LogLevel = v
			}
			if v, ok := kv["run_mode"]; ok && v != "" {
				cfg.RunMode = v
			}
			if v, ok := kv["auto_clear_sys_proxy"]; ok {
				cfg.AutoClearSysProxy = v == "true"
			}
			if v, ok := kv["sys_proxy_bypass"]; ok && strings.TrimSpace(v) != "" {
				cfg.SysProxyBypass = v
			}
			if v, ok := kv["expose_api"]; ok {
				cfg.ExposeAPI = v == "true"
			}
			if v, ok := kv["custom_api_addr"]; ok && strings.TrimSpace(v) != "" {
				cfg.CustomAPIAddr = v
			}
			if v, ok := kv["expose_metrics"]; ok {
				cfg.ExposeMetrics = v == "true"
			}
			if v, ok := kv["metrics_addr"]; ok && strings.TrimSpace(v) != "" {
				cfg.MetricsAddr = v
			}
			if v, ok := kv["expose_pprof"]; ok {
				cfg.ExposePprof = v == "true"
			}
			if v, ok := kv["pprof_addr"]; ok && strings.TrimSpace(v) != "" {
				cfg.PprofAddr = v
			}
			if v, ok := kv["minimize_to_tray"]; ok {
				cfg.MinimizeToTray = v == "true"
			}
			if v, ok := kv["auto_connect_default"]; ok {
				cfg.AutoConnectDefault = v == "true"
			}
			if v, ok := kv["default_chain_id"]; ok {
				if id, err := strconv.ParseUint(v, 10, 64); err == nil {
					cfg.DefaultChainID = uint(id)
				}
			}
			if v, ok := kv["test_url"]; ok && strings.TrimSpace(v) != "" {
				cfg.TestURL = v
			}
			if v, ok := kv["ip_lookup_url"]; ok {
				cfg.IPLookupURL = v
			}
			if v, ok := kv["dns_server"]; ok && strings.TrimSpace(v) != "" {
				cfg.DNSServer = v
			}
		}
	}

	cfg.GostVersion = engine.GetGostVersion(cfg.GostPath)
	utils.GetLogger().SetLevel(cfg.LogLevel)
	return cfg, nil
}

// UpdateSettings validates and persists global settings, updating auto-start and logger level.
func (s *SettingsService) UpdateSettings(input models.AppSettings) (*models.AppSettings, error) {
	db := database.GetDB()
	if db == nil {
		return nil, fmt.Errorf("数据库未初始化")
	}

	if input.Socks5Port <= 0 || input.Socks5Port > 65535 {
		return nil, fmt.Errorf("无效 SOCKS5 监听端口: %d", input.Socks5Port)
	}
	if input.HttpPort <= 0 || input.HttpPort > 65535 {
		return nil, fmt.Errorf("无效 HTTP 监听端口: %d", input.HttpPort)
	}
	if strings.TrimSpace(input.Socks5Host) == "" {
		input.Socks5Host = "127.0.0.1"
	}
	if strings.TrimSpace(input.HttpHost) == "" {
		input.HttpHost = "127.0.0.1"
	}
	if input.EnableSocks5 && input.EnableHttp && strings.EqualFold(input.Socks5Host, input.HttpHost) && input.Socks5Port == input.HttpPort {
		return nil, fmt.Errorf("SOCKS5 与 HTTP 本地监听端口不能相同 (%d)", input.Socks5Port)
	}

	if err := tray.SetAutoStart(input.AutoStart); err != nil {
		utils.GetLogger().Warnf("更新开机自启状态提示: %v", err)
	}

	runMode := strings.ToLower(strings.TrimSpace(input.RunMode))
	if runMode != "chain" {
		runMode = "unified"
	}

	pairs := map[string]string{
		"gost_path":            strings.TrimSpace(input.GostPath),
		"gost_extra_args":      strings.TrimSpace(input.GostExtraArgs),
		"socks5_host":          strings.TrimSpace(input.Socks5Host),
		"socks5_port":          strconv.Itoa(input.Socks5Port),
		"enable_socks5":        strconv.FormatBool(input.EnableSocks5),
		"http_host":            strings.TrimSpace(input.HttpHost),
		"http_port":            strconv.Itoa(input.HttpPort),
		"enable_http":          strconv.FormatBool(input.EnableHttp),
		"log_level":            strings.ToLower(strings.TrimSpace(input.LogLevel)),
		"run_mode":             runMode,
		"auto_clear_sys_proxy": strconv.FormatBool(input.AutoClearSysProxy),
		"sys_proxy_bypass":     strings.TrimSpace(input.SysProxyBypass),
		"expose_api":           strconv.FormatBool(input.ExposeAPI),
		"custom_api_addr":      strings.TrimSpace(input.CustomAPIAddr),
		"expose_metrics":       strconv.FormatBool(input.ExposeMetrics),
		"metrics_addr":         strings.TrimSpace(input.MetricsAddr),
		"expose_pprof":         strconv.FormatBool(input.ExposePprof),
		"pprof_addr":           strings.TrimSpace(input.PprofAddr),
		"auto_start":           strconv.FormatBool(input.AutoStart),
		"minimize_to_tray":     strconv.FormatBool(input.MinimizeToTray),
		"auto_connect_default": strconv.FormatBool(input.AutoConnectDefault),
		"default_chain_id":     strconv.FormatUint(uint64(input.DefaultChainID), 10),
		"test_url":             strings.TrimSpace(input.TestURL),
		"ip_lookup_url":        strings.TrimSpace(input.IPLookupURL),
		"dns_server":           strings.TrimSpace(input.DNSServer),
	}

	now := time.Now()
	for k, v := range pairs {
		item := models.SettingItem{
			Key:       k,
			Value:     v,
			UpdatedAt: now,
		}
		if err := db.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "key"}},
			DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at"}),
		}).Create(&item).Error; err != nil {
			return nil, fmt.Errorf("保存设置项 [%s] 失败: %w", k, err)
		}
	}

	utils.GetLogger().SetLevel(input.LogLevel)
	utils.GetLogger().Infof("系统设置已更新 (运行模式=%s, 默认监听 SOCKS5=%s:%d, HTTP=%s:%d, 日志级别=%s)",
		runMode, input.Socks5Host, input.Socks5Port, input.HttpHost, input.HttpPort, strings.ToUpper(input.LogLevel))

	return s.GetSettings()
}

// SaveSingleSetting updates one setting key directly.
func (s *SettingsService) SaveSingleSetting(key, value string) error {
	db := database.GetDB()
	if db == nil {
		return fmt.Errorf("数据库未初始化")
	}
	return db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "key"}},
		DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at"}),
	}).Create(&models.SettingItem{
		Key:       key,
		Value:     value,
		UpdatedAt: time.Now(),
	}).Error
}
