package tray

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/sys/windows/registry"
)

const (
	runRegistryPath = `Software\Microsoft\Windows\CurrentVersion\Run`
	runValueName    = "GOST-Manager"
)

// IsAutoStartEnabled checks whether GOST Manager is registered in HKCU Run.
func IsAutoStartEnabled() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runRegistryPath, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()

	val, _, err := k.GetStringValue(runValueName)
	return err == nil && strings.TrimSpace(val) != ""
}

// SetAutoStart enables or disables launch-on-Windows-login for the current user.
func SetAutoStart(enable bool) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runRegistryPath, registry.SET_VALUE|registry.QUERY_VALUE)
	if err != nil {
		return fmt.Errorf("打开注册表启动项失败: %w", err)
	}
	defer k.Close()

	if !enable {
		err := k.DeleteValue(runValueName)
		if err != nil && err != registry.ErrNotExist {
			return fmt.Errorf("移除开机自启注册表项失败: %w", err)
		}
		return nil
	}

	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("获取程序路径失败: %w", err)
	}
	cmdValue := fmt.Sprintf(`"%s" --minimized`, exePath)
	if err := k.SetStringValue(runValueName, cmdValue); err != nil {
		return fmt.Errorf("写入开机自启注册表项失败: %w", err)
	}
	return nil
}
