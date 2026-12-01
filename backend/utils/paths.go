package utils

import (
	"os"
	"path/filepath"
	"sync"
)

const AppDirName = "GOST-Manager"

var (
	baseDirMu       sync.RWMutex
	baseDirOverride string
)

// AppPaths holds all runtime data directories and file paths under %APPDATA%\GOST-Manager.
type AppPaths struct {
	BaseDir      string `json:"baseDir"`
	DatabaseDir  string `json:"databaseDir"`
	DatabaseFile string `json:"databaseFile"`
	ConfigDir    string `json:"configDir"`
	ConfigsDir   string `json:"configsDir"`
	BackupsDir   string `json:"backupsDir"`
	CertsDir     string `json:"certsDir"`
	LogsDir      string `json:"logsDir"`
	RuntimeDir   string `json:"runtimeDir"`
	KeysDir      string `json:"keysDir"`
	GostExePath  string `json:"gostExePath"`
}

// SetBaseDirOverride overrides the root data directory (primarily used by tests or custom data dir).
func SetBaseDirOverride(dir string) {
	baseDirMu.Lock()
	defer baseDirMu.Unlock()
	baseDirOverride = dir
}

// GetAppPaths resolves and creates all required application directories.
func GetAppPaths() (*AppPaths, error) {
	baseDirMu.RLock()
	override := baseDirOverride
	baseDirMu.RUnlock()

	var base string
	if override != "" {
		base = override
	} else {
		appData, err := os.UserConfigDir()
		if err != nil || appData == "" {
			home, herr := os.UserHomeDir()
			if herr != nil {
				base = filepath.Join(".", AppDirName)
			} else {
				base = filepath.Join(home, "AppData", "Roaming", AppDirName)
			}
		} else {
			base = filepath.Join(appData, AppDirName)
		}
	}

	paths := &AppPaths{
		BaseDir:      base,
		DatabaseDir:  filepath.Join(base, "database"),
		DatabaseFile: filepath.Join(base, "database", "gost.db"),
		ConfigDir:    filepath.Join(base, "config"),
		ConfigsDir:   filepath.Join(base, "config", "configs"),
		BackupsDir:   filepath.Join(base, "config", "backups"),
		CertsDir:     filepath.Join(base, "config", "certs"),
		LogsDir:      filepath.Join(base, "logs"),
		RuntimeDir:   filepath.Join(base, "runtime"),
		KeysDir:      filepath.Join(base, "runtime", "keys"),
		GostExePath:  filepath.Join(base, "runtime", "gost.exe"),
	}

	dirs := []string{
		paths.BaseDir,
		paths.DatabaseDir,
		paths.ConfigDir,
		paths.ConfigsDir,
		paths.BackupsDir,
		paths.CertsDir,
		paths.LogsDir,
		paths.RuntimeDir,
		paths.KeysDir,
	}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0700); err != nil {
			return nil, err
		}
	}

	return paths, nil
}
