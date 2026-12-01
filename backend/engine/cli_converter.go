package engine

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

// ConvertCLIToYAML invokes the embedded GOST v3 binary with `-O yaml` to losslessly convert any `gost -L ... -F ...` command into standard GOST v3 YAML.
func ConvertCLIToYAML(cliCommand string, customGostPath string) (string, error) {
	cleaned := normalizeCLICommandText(cliCommand)
	if cleaned == "" {
		return "", errors.New("请输入要解析的 gost 命令（例如：gost -L :1080 -F ss://aes-256-gcm:pass@1.2.3.4:8388）")
	}

	rawArgs := splitCLIArgs(cleaned)
	if len(rawArgs) == 0 {
		return "", errors.New("未识别到有效的命令参数")
	}

	// Strip leading program name (`gost`, `./gost`, `gost.exe`, `/usr/local/bin/gost`, etc.)
	firstLower := strings.ToLower(rawArgs[0])
	if firstLower == "gost" || strings.HasSuffix(firstLower, "/gost") || strings.HasSuffix(firstLower, `\gost`) || strings.HasSuffix(firstLower, "gost.exe") {
		rawArgs = rawArgs[1:]
	}

	// Filter out `-O` if user already passed one, and disallow `-V` / `-h`
	var safeArgs []string
	for i := 0; i < len(rawArgs); i++ {
		tok := rawArgs[i]
		if tok == "-O" || tok == "--O" {
			if i+1 < len(rawArgs) {
				i++
			}
			continue
		}
		if strings.HasPrefix(tok, "-O=") {
			continue
		}
		if tok == "-V" || tok == "-h" || tok == "--help" {
			return "", errors.New("该命令仅包含帮助或版本参数，请提供包含 -L 或 -F 的功能命令")
		}
		safeArgs = append(safeArgs, tok)
	}

	if len(safeArgs) == 0 {
		return "", errors.New("命令中缺少 -L (本地服务) 或 -F (转发链) 参数")
	}

	safeArgs = append(safeArgs, "-O", "yaml")

	exePath, err := EnsureGostBinary(customGostPath)
	if err != nil {
		return "", err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, exePath, safeArgs...)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		errDetail := strings.TrimSpace(stderr.String())
		if errDetail == "" {
			errDetail = err.Error()
		}
		return "", fmt.Errorf("GOST 命令解析失败: %s", errDetail)
	}

	yamlOut := strings.TrimSpace(stdout.String())
	if yamlOut == "" {
		return "", errors.New("GOST 未生成配置内容，请检查命令中的 -L / -F 语法是否正确")
	}

	return "# Converted from GOST CLI command\n" + yamlOut + "\n", nil
}

func normalizeCLICommandText(s string) string {
	// Support multi-line shell commands using backslash `\`, PowerShell backtick `` ` ``, or CMD `^` line continuations
	s = strings.ReplaceAll(s, "\\\r\n", " ")
	s = strings.ReplaceAll(s, "\\\n", " ")
	s = strings.ReplaceAll(s, "`\r\n", " ")
	s = strings.ReplaceAll(s, "`\n", " ")
	s = strings.ReplaceAll(s, "^\r\n", " ")
	s = strings.ReplaceAll(s, "^\n", " ")
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	return strings.TrimSpace(s)
}
