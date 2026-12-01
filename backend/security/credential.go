package security

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"GOST-Manager/backend/utils"

	"golang.org/x/sys/windows"
)

const dpapiPrefix = "dpapi:"

// optionalEntropy adds application-scoped entropy on top of current Windows user DPAPI master key.
var optionalEntropy = []byte("GOST-Manager-Credential-Protection-v1")

func bytesToDataBlob(b []byte) *windows.DataBlob {
	if len(b) == 0 {
		return &windows.DataBlob{}
	}
	return &windows.DataBlob{
		Size: uint32(len(b)),
		Data: &b[0],
	}
}

// EncryptString encrypts plaintext using Windows DPAPI (CryptProtectData) tied to the current Windows user.
func EncryptString(plaintext string) (string, error) {
	if plaintext == "" {
		return "", nil
	}
	if strings.HasPrefix(plaintext, dpapiPrefix) {
		return plaintext, nil
	}

	utils.GetLogger().RegisterSecret(plaintext)

	inBlob := bytesToDataBlob([]byte(plaintext))
	entropyBlob := bytesToDataBlob(optionalEntropy)
	var outBlob windows.DataBlob

	err := windows.CryptProtectData(
		inBlob,
		nil,
		entropyBlob,
		0,
		nil,
		windows.CRYPTPROTECT_UI_FORBIDDEN,
		&outBlob,
	)
	if err != nil {
		return "", fmt.Errorf("DPAPI encrypt failed: %w", err)
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(outBlob.Data)))

	cipherBytes := unsafe.Slice(outBlob.Data, outBlob.Size)
	encoded := base64.StdEncoding.EncodeToString(cipherBytes)
	return dpapiPrefix + encoded, nil
}

// DecryptString decrypts a DPAPI-protected string back to plaintext in memory.
func DecryptString(encrypted string) (string, error) {
	if encrypted == "" {
		return "", nil
	}
	if !strings.HasPrefix(encrypted, dpapiPrefix) {
		return "", errors.New("invalid credential format: missing dpapi prefix")
	}

	rawBase64 := strings.TrimPrefix(encrypted, dpapiPrefix)
	cipherBytes, err := base64.StdEncoding.DecodeString(rawBase64)
	if err != nil {
		return "", fmt.Errorf("invalid base64 credential: %w", err)
	}
	if len(cipherBytes) == 0 {
		return "", nil
	}

	inBlob := bytesToDataBlob(cipherBytes)
	entropyBlob := bytesToDataBlob(optionalEntropy)
	var outBlob windows.DataBlob

	err = windows.CryptUnprotectData(
		inBlob,
		nil,
		entropyBlob,
		0,
		nil,
		windows.CRYPTPROTECT_UI_FORBIDDEN,
		&outBlob,
	)
	if err != nil {
		return "", fmt.Errorf("DPAPI decrypt failed: %w", err)
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(outBlob.Data)))

	plainBytes := make([]byte, outBlob.Size)
	copy(plainBytes, unsafe.Slice(outBlob.Data, outBlob.Size))
	plain := string(plainBytes)
	utils.GetLogger().RegisterSecret(plain)
	return plain, nil
}

// WriteRuntimePrivateKey materializes a decrypted SSH private key into a restricted runtime file for GOST.
func WriteRuntimePrivateKey(nodeID uint, pemContent string) (string, error) {
	pemContent = strings.TrimSpace(pemContent)
	if pemContent == "" {
		return "", nil
	}
	if !strings.HasSuffix(pemContent, "\n") {
		pemContent += "\n"
	}

	paths, err := utils.GetAppPaths()
	if err != nil {
		return "", err
	}

	var randBuf [6]byte
	_, _ = rand.Read(randBuf[:])
	filename := fmt.Sprintf("node_%d_%s.key", nodeID, hex.EncodeToString(randBuf[:]))
	fullPath := filepath.Join(paths.KeysDir, filename)

	if err := os.WriteFile(fullPath, []byte(pemContent), 0600); err != nil {
		return "", fmt.Errorf("write runtime ssh key failed: %w", err)
	}
	utils.GetLogger().RegisterSecret(fullPath)
	return filepath.ToSlash(fullPath), nil
}

// CleanupNodeRuntimeKeys securely overwrites and deletes temporary SSH key files for a specific node.
func CleanupNodeRuntimeKeys(nodeID uint) {
	paths, err := utils.GetAppPaths()
	if err != nil {
		return
	}
	pattern := filepath.Join(paths.KeysDir, fmt.Sprintf("node_%d_*.key", nodeID))
	matches, _ := filepath.Glob(pattern)
	for _, f := range matches {
		secureRemove(f)
	}
}

// CleanupAllRuntimeKeys wipes all temporary SSH key files in the runtime/keys directory.
func CleanupAllRuntimeKeys() {
	paths, err := utils.GetAppPaths()
	if err != nil {
		return
	}
	matches, _ := filepath.Glob(filepath.Join(paths.KeysDir, "*.key"))
	for _, f := range matches {
		secureRemove(f)
	}
}

func secureRemove(path string) {
	if info, err := os.Stat(path); err == nil && !info.IsDir() {
		zeros := make([]byte, info.Size())
		_ = os.WriteFile(path, zeros, 0600)
	}
	_ = os.Remove(path)
}
