package network

import (
	"fmt"
	"strings"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	internetSettingsKeyPath       = `Software\Microsoft\Windows\CurrentVersion\Internet Settings`
	internetOptionSettingsChanged = 39
	internetOptionRefresh         = 37
	defaultSystemProxyBypass      = "localhost;127.*;10.*;172.16.*;172.17.*;172.18.*;172.19.*;172.20.*;172.21.*;172.22.*;172.23.*;172.24.*;172.25.*;172.26.*;172.27.*;172.28.*;172.29.*;172.30.*;172.31.*;192.168.*;<local>"
)

var (
	wininet                  = windows.NewLazySystemDLL("wininet.dll")
	procInternetSetOptionW   = wininet.NewProc("InternetSetOptionW")
)

// SystemProxyState describes the current Windows WinInet system proxy settings.
type SystemProxyState struct {
	Enabled     bool   `json:"enabled"`
	ProxyServer string `json:"proxyServer"`
	BypassList  string `json:"bypassList"`
}

// GetSystemProxy reads the current user's Windows system proxy state from HKCU Internet Settings.
func GetSystemProxy() (*SystemProxyState, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, internetSettingsKeyPath, registry.QUERY_VALUE)
	if err != nil {
		return &SystemProxyState{}, fmt.Errorf("打开系统代理注册表失败: %w", err)
	}
	defer k.Close()

	enabledVal, _, _ := k.GetIntegerValue("ProxyEnable")
	serverVal, _, _ := k.GetStringValue("ProxyServer")
	bypassVal, _, _ := k.GetStringValue("ProxyOverride")

	return &SystemProxyState{
		Enabled:     enabledVal == 1 && strings.TrimSpace(serverVal) != "",
		ProxyServer: serverVal,
		BypassList:  bypassVal,
	}, nil
}

// SetSystemProxy configures or disables the Windows system proxy and notifies all running WinInet/Chromium browsers immediately.
func SetSystemProxy(enable bool, proxyAddr string, bypassList string) (*SystemProxyState, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, internetSettingsKeyPath, registry.SET_VALUE|registry.QUERY_VALUE)
	if err != nil {
		return nil, fmt.Errorf("写入系统代理注册表失败: %w", err)
	}
	defer k.Close()

	if !enable {
		if err := k.SetDWordValue("ProxyEnable", 0); err != nil {
			return nil, fmt.Errorf("关闭系统代理失败: %w", err)
		}
		refreshWinInetProxy()
		return GetSystemProxy()
	}

	proxyAddr = strings.TrimSpace(proxyAddr)
	if proxyAddr == "" {
		return nil, fmt.Errorf("系统代理地址不能为空")
	}
	// Normalize ":8080" or "0.0.0.0:8080" to "127.0.0.1:8080" for local Windows client usage
	if strings.HasPrefix(proxyAddr, ":") {
		proxyAddr = "127.0.0.1" + proxyAddr
	} else if strings.HasPrefix(proxyAddr, "0.0.0.0:") {
		proxyAddr = "127.0.0.1:" + strings.TrimPrefix(proxyAddr, "0.0.0.0:")
	} else if strings.HasPrefix(proxyAddr, "[::]:") {
		proxyAddr = "127.0.0.1:" + strings.TrimPrefix(proxyAddr, "[::]:")
	}

	bypass := strings.TrimSpace(bypassList)
	if bypass == "" {
		bypass = defaultSystemProxyBypass
	}

	if err := k.SetStringValue("ProxyServer", proxyAddr); err != nil {
		return nil, fmt.Errorf("设置 ProxyServer 失败: %w", err)
	}
	if err := k.SetStringValue("ProxyOverride", bypass); err != nil {
		return nil, fmt.Errorf("设置 ProxyOverride 失败: %w", err)
	}
	if err := k.SetDWordValue("ProxyEnable", 1); err != nil {
		return nil, fmt.Errorf("启用 ProxyEnable 失败: %w", err)
	}

	refreshWinInetProxy()
	return GetSystemProxy()
}

func refreshWinInetProxy() {
	_, _, _ = procInternetSetOptionW.Call(0, internetOptionSettingsChanged, 0, 0)
	_, _, _ = procInternetSetOptionW.Call(0, internetOptionRefresh, 0, 0)
}
