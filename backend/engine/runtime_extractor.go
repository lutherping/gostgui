package engine

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"

	"GOST-Manager/backend/utils"
)

//go:embed assets/gost.exe.gz assets/gost.sha256
var embeddedGostFS embed.FS

var extractMu sync.Mutex

// EmbeddedGostSHA256 returns the expected SHA-256 digest of the bundled gost.exe binary.
func EmbeddedGostSHA256() string {
	data, err := embeddedGostFS.ReadFile("assets/gost.sha256")
	if err != nil {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(string(data)))
}

// EnsureGostBinary guarantees %APPDATA%\GOST-Manager\runtime\gost.exe (or custom path) exists and is valid.
func EnsureGostBinary(customPath string) (string, error) {
	extractMu.Lock()
	defer extractMu.Unlock()

	paths, err := utils.GetAppPaths()
	if err != nil {
		return "", err
	}

	targetPath := strings.TrimSpace(customPath)
	if targetPath == "" {
		targetPath = paths.GostExePath
	}

	// If user explicitly configured a different external gost.exe path and it exists, respect it.
	if !strings.EqualFold(filepath.Clean(targetPath), filepath.Clean(paths.GostExePath)) {
		if info, statErr := os.Stat(targetPath); statErr == nil && !info.IsDir() {
			return targetPath, nil
		}
	}

	// Default runtime path: verify SHA-256 against embedded binary.
	targetPath = paths.GostExePath
	expectedHash := EmbeddedGostSHA256()
	if info, statErr := os.Stat(targetPath); statErr == nil && !info.IsDir() && info.Size() > 0 {
		if expectedHash == "" || fileSHA256(targetPath) == expectedHash {
			return targetPath, nil
		}
	}

	if err := os.MkdirAll(filepath.Dir(targetPath), 0700); err != nil {
		return "", fmt.Errorf("create runtime directory failed: %w", err)
	}

	gzBytes, err := embeddedGostFS.ReadFile("assets/gost.exe.gz")
	if err != nil {
		return "", fmt.Errorf("read embedded gost.exe.gz failed: %w", err)
	}

	gzReader, err := gzip.NewReader(bytes.NewReader(gzBytes))
	if err != nil {
		return "", fmt.Errorf("decompress gost.exe.gz header failed: %w", err)
	}
	defer gzReader.Close()

	tmpPath := targetPath + ".tmp"
	outFile, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0755)
	if err != nil {
		return "", fmt.Errorf("create temporary gost binary failed: %w", err)
	}

	if _, err := io.Copy(outFile, gzReader); err != nil {
		_ = outFile.Close()
		_ = os.Remove(tmpPath)
		return "", fmt.Errorf("extract gost.exe failed: %w", err)
	}
	if err := outFile.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return "", err
	}

	if err := os.Rename(tmpPath, targetPath); err != nil {
		// If existing gost.exe is locked, check if existing file is still usable
		_ = os.Remove(tmpPath)
		if info, statErr := os.Stat(targetPath); statErr == nil && info.Size() > 0 {
			return targetPath, nil
		}
		return "", fmt.Errorf("finalize gost.exe failed: %w", err)
	}

	utils.GetLogger().Infof("GOST v3 runtime binary initialized at %s", targetPath)
	return targetPath, nil
}

// GetGostVersion queries `gost.exe -V` without flashing a console window on Windows.
func GetGostVersion(customPath string) string {
	exePath, err := EnsureGostBinary(customPath)
	if err != nil {
		return "unknown"
	}
	cmd := exec.Command(exePath, "-V")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "GOST v3 (embedded)"
	}
	v := strings.TrimSpace(string(out))
	if v == "" {
		return "GOST v3 (embedded)"
	}
	return v
}

func fileSHA256(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return ""
	}
	return hex.EncodeToString(h.Sum(nil))
}
