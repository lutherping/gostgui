package network

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"GOST-Manager/backend/engine"
	"GOST-Manager/backend/models"

	"golang.org/x/crypto/ssh"
)

// DetailedTestResult captures multi-stage verification results for both single nodes and full proxy chains.
type DetailedTestResult struct {
	TargetType  string `json:"targetType"` // node, chain, dns, http, exit_ip
	TargetID    uint   `json:"targetId"`
	TargetName  string `json:"targetName"`
	Protocol    string `json:"protocol"`
	Success     bool   `json:"success"`
	TCPOK       bool   `json:"tcpOk"`
	AuthOK      bool   `json:"authOk"`
	HandshakeOK bool   `json:"handshakeOk"`
	RequestOK   bool   `json:"requestOk"`
	LatencyMs   int64  `json:"latencyMs"`
	StatusCode  int    `json:"statusCode"`
	ExitIP      string `json:"exitIp"`
	ExitRegion  string `json:"exitRegion"`
	ResolvedIPs string `json:"resolvedIps"`
	Detail      string `json:"detail"`
	ErrorMsg    string `json:"errorMsg"`
	TestedAt    string `json:"testedAt"`
}

// DefaultProbeTargetURL is used when no custom test URL is configured.
const DefaultProbeTargetURL = "http://cp.cloudflare.com/generate_204"

// TestSingleNode performs real TCP + protocol authentication + proxy forwarding verification on a single node.
func TestSingleNode(ctx context.Context, dn *models.DecryptedNode, testURL, ipLookupURL, customGostPath string) *DetailedTestResult {
	nowStr := time.Now().Format("2006-01-02 15:04:05")
	res := &DetailedTestResult{
		TargetType: "node",
		TargetID:   dn.ID,
		TargetName: dn.Name,
		Protocol:   strings.ToUpper(dn.Protocol),
		TestedAt:   nowStr,
	}

	dialType := strings.ToLower(strings.TrimSpace(dn.DialerType))
	proto := strings.ToLower(strings.TrimSpace(dn.Protocol))
	isUDPOrSpecial := dialType == "udp" || dialType == "quic" || dialType == "kcp" || dialType == "h3" || dialType == "http3" || dialType == "wt" || dialType == "dtls" || dialType == "masque" || dialType == "icmp" || proto == models.ProtocolSSU || proto == models.ProtocolMASQUE || proto == models.ProtocolDirect

	// Stage 1: Raw TCP reachability (for TCP-based transports)
	if !isUDPOrSpecial {
		tcpRes := TestTCPConnectivity(ctx, dn.Host, dn.Port, 6*time.Second)
		if !tcpRes.Success {
			res.ErrorMsg = tcpRes.Error
			return res
		}
		res.TCPOK = true
		res.LatencyMs = tcpRes.LatencyMs
	} else {
		res.TCPOK = true
	}

	// Stage 2: Protocol-specific handshake & capability precheck (for standard TCP/TLS transports)
	targetHostPort, err := extractHostPortFromURL(testURL)
	if err != nil {
		targetHostPort = "cp.cloudflare.com:80"
	}

	if dialType == "" || dialType == "tcp" || dialType == "tls" || dialType == "sshd" || dialType == "ssh" {
		switch proto {
		case models.ProtocolSSH, "sshd":
			authOK, fwdOK, diagErr := verifySSHNodeHandshakeAndForward(ctx, dn, targetHostPort)
			res.AuthOK = authOK
			res.HandshakeOK = fwdOK
			if diagErr != nil {
				res.ErrorMsg = diagErr.Error()
				return res
			}
		case models.ProtocolSOCKS5, "socks":
			if dialType == "" || dialType == "tcp" {
				authOK, hsOK, diagErr := verifySOCKS5Handshake(ctx, dn)
				res.AuthOK = authOK
				res.HandshakeOK = hsOK
				if diagErr != nil {
					res.ErrorMsg = diagErr.Error()
					return res
				}
			}
		case models.ProtocolHTTP, models.ProtocolHTTPS:
			if dialType == "" || dialType == "tcp" || dialType == "tls" {
				authOK, hsOK, diagErr := verifyHTTPConnectHandshake(ctx, dn, targetHostPort)
				res.AuthOK = authOK
				res.HandshakeOK = hsOK
				if diagErr != nil {
					res.ErrorMsg = diagErr.Error()
					return res
				}
			}
		}
	}

	// Stage 3: End-to-end real proxy HTTP request & Exit IP lookup via GOST v3 ephemeral engine
	chainRes := TestChainEndToEnd(ctx, dn.ID, dn.Name, []*models.DecryptedNode{dn}, testURL, ipLookupURL, customGostPath)
	res.RequestOK = chainRes.RequestOK
	res.StatusCode = chainRes.StatusCode
	res.ExitIP = chainRes.ExitIP
	res.ExitRegion = chainRes.ExitRegion
	if chainRes.LatencyMs > 0 {
		res.LatencyMs = chainRes.LatencyMs
	}
	if !chainRes.Success {
		res.Success = false
		res.ErrorMsg = chainRes.ErrorMsg
		return res
	}

	res.AuthOK = true
	res.HandshakeOK = true
	res.Success = true
	res.Detail = chainRes.Detail
	return res
}

// TestChainEndToEnd launches an isolated GOST v3 instance for the exact ordered chain and verifies real HTTP forwarding + Exit IP.
func TestChainEndToEnd(
	ctx context.Context,
	chainID uint,
	chainName string,
	orderedNodes []*models.DecryptedNode,
	testURL string,
	ipLookupURL string,
	customGostPath string,
) *DetailedTestResult {
	nowStr := time.Now().Format("2006-01-02 15:04:05")
	var hopProtos []string
	for _, n := range orderedNodes {
		hopProtos = append(hopProtos, strings.ToUpper(n.Protocol))
	}
	res := &DetailedTestResult{
		TargetType: "chain",
		TargetID:   chainID,
		TargetName: chainName,
		Protocol:   strings.Join(hopProtos, " → "),
		TestedAt:   nowStr,
	}

	if len(orderedNodes) == 0 {
		res.ErrorMsg = "代理链未包含任何节点"
		return res
	}

	// Check first hop TCP connectivity first so user immediately knows if entry node is offline
	firstHop := orderedNodes[0]
	tcpRes := TestTCPConnectivity(ctx, firstHop.Host, firstHop.Port, 6*time.Second)
	if !tcpRes.Success {
		res.ErrorMsg = fmt.Sprintf("入口节点 [%s] %s", firstHop.Name, tcpRes.Error)
		return res
	}
	res.TCPOK = true

	inst, err := engine.StartEphemeralChain(orderedNodes, customGostPath)
	if err != nil {
		res.ErrorMsg = fmt.Sprintf("启动测试代理链失败: %v", err)
		return res
	}
	defer inst.Stop()

	probeURL := strings.TrimSpace(testURL)
	if probeURL == "" {
		probeURL = DefaultProbeTargetURL
	}

	client, err := NewSOCKS5HTTPClient(inst.Socks5Addr, 14*time.Second)
	if err != nil {
		res.ErrorMsg = err.Error()
		return res
	}

	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, probeURL, nil)
	if err != nil {
		res.ErrorMsg = fmt.Sprintf("无效测试 URL (%s): %v", probeURL, err)
		return res
	}
	req.Header.Set("User-Agent", "GOST-Manager-Probe/1.0")

	resp, reqErr := client.Do(req)
	elapsed := time.Since(start).Milliseconds()
	if elapsed == 0 {
		elapsed = 1
	}
	res.LatencyMs = elapsed

	if reqErr != nil {
		diag := classifyChainError(reqErr, inst.DiagnosticSummary(), orderedNodes)
		res.ErrorMsg = diag
		return res
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 32*1024))
	_ = resp.Body.Close()

	res.AuthOK = true
	res.HandshakeOK = true
	res.StatusCode = resp.StatusCode
	if resp.StatusCode >= 500 {
		res.ErrorMsg = fmt.Sprintf("代理转发返回服务端错误状态码: HTTP %d", resp.StatusCode)
		return res
	}
	res.RequestOK = true

	// Query Exit IP through the exact same ephemeral chain
	ipCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if exitInfo, ipErr := LookupExitIPViaSOCKS5(ipCtx, inst.Socks5Addr, ipLookupURL, 10*time.Second); ipErr == nil && exitInfo != nil {
		res.ExitIP = exitInfo.IP
		res.ExitRegion = exitInfo.Location
	}

	res.Success = true
	res.Detail = fmt.Sprintf("端到端请求成功 (HTTP %d, %d 跳, 耗时 %d ms)", resp.StatusCode, len(orderedNodes), elapsed)
	return res
}

// TestHTTPTargetViaSOCKS5 tests HTTP/HTTPS access to a specific URL via a running or ephemeral SOCKS5 proxy.
func TestHTTPTargetViaSOCKS5(ctx context.Context, socks5Addr, targetURL, targetLabel string) *DetailedTestResult {
	res := &DetailedTestResult{
		TargetType: "http",
		TargetName: targetLabel,
		Protocol:   "HTTP/HTTPS",
		TestedAt:   time.Now().Format("2006-01-02 15:04:05"),
	}
	targetURL = strings.TrimSpace(targetURL)
	if targetURL == "" {
		targetURL = DefaultProbeTargetURL
	}
	if !strings.HasPrefix(targetURL, "http://") && !strings.HasPrefix(targetURL, "https://") {
		targetURL = "https://" + targetURL
	}

	client, err := NewSOCKS5HTTPClient(socks5Addr, 12*time.Second)
	if err != nil {
		res.ErrorMsg = err.Error()
		return res
	}

	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		res.ErrorMsg = fmt.Sprintf("URL 格式错误: %v", err)
		return res
	}
	req.Header.Set("User-Agent", "GOST-Manager/1.0")

	resp, err := client.Do(req)
	elapsed := time.Since(start).Milliseconds()
	if elapsed == 0 {
		elapsed = 1
	}
	res.LatencyMs = elapsed
	if err != nil {
		res.ErrorMsg = fmt.Sprintf("HTTP 代理请求失败: %v", err)
		return res
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 32*1024))
	_ = resp.Body.Close()

	res.TCPOK = true
	res.HandshakeOK = true
	res.RequestOK = resp.StatusCode > 0 && resp.StatusCode < 500
	res.StatusCode = resp.StatusCode
	res.Success = res.RequestOK
	res.Detail = fmt.Sprintf("目标 %s 响应 HTTP %d (%d ms)", targetURL, resp.StatusCode, elapsed)
	if !res.Success {
		res.ErrorMsg = fmt.Sprintf("目标返回异常状态码 HTTP %d", resp.StatusCode)
	}
	return res
}

// TestDNSViaSOCKS5 verifies remote domain resolution & reachability over SOCKS5h (ATYP=0x03 domain).
func TestDNSViaSOCKS5(ctx context.Context, socks5Addr, domain string) *DetailedTestResult {
	domain = strings.TrimSpace(domain)
	if domain == "" {
		domain = "www.cloudflare.com"
	}
	// Strip scheme/path if user pasted a full URL
	if strings.Contains(domain, "://") {
		if u, err := url.Parse(domain); err == nil && u.Hostname() != "" {
			domain = u.Hostname()
		}
	}
	if h, _, err := net.SplitHostPort(domain); err == nil && h != "" {
		domain = h
	}

	res := &DetailedTestResult{
		TargetType: "dns",
		TargetName: domain,
		Protocol:   "SOCKS5h Remote DNS",
		TestedAt:   time.Now().Format("2006-01-02 15:04:05"),
	}

	// 1. Check local DNS resolution for comparison (non-fatal if local DNS fails — remote DNS over proxy is what matters!)
	var localIPs []string
	rCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	if ips, err := net.DefaultResolver.LookupHost(rCtx, domain); err == nil && len(ips) > 0 {
		maxN := len(ips)
		if maxN > 3 {
			maxN = 3
		}
		localIPs = ips[:maxN]
	}
	cancel()

	// 2. Verify remote hostname dial via SOCKS5 ATYP=DomainName (0x03) so the exit hop resolves DNS!
	client, err := NewSOCKS5HTTPClient(socks5Addr, 10*time.Second)
	if err != nil {
		res.ErrorMsg = err.Error()
		return res
	}

	probeURL := "http://" + net.JoinHostPort(domain, "80")
	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, probeURL, nil)
	if err != nil {
		res.ErrorMsg = err.Error()
		return res
	}
	req.Header.Set("User-Agent", "GOST-Manager-DNSCheck/1.0")

	resp, err := client.Do(req)
	elapsed := time.Since(start).Milliseconds()
	if elapsed == 0 {
		elapsed = 1
	}
	res.LatencyMs = elapsed
	if err != nil {
		res.ErrorMsg = fmt.Sprintf("远端代理 DNS 解析或连接 %s 失败: %v", domain, err)
		return res
	}
	_ = resp.Body.Close()

	res.TCPOK = true
	res.HandshakeOK = true
	res.RequestOK = true
	res.Success = true
	res.StatusCode = resp.StatusCode
	if len(localIPs) > 0 {
		res.ResolvedIPs = strings.Join(localIPs, ", ")
		res.Detail = fmt.Sprintf("远端 SOCKS5h 域名解析与连接成功 (HTTP %d, %d ms | 本地参考解析: %s)", resp.StatusCode, elapsed, res.ResolvedIPs)
	} else {
		res.Detail = fmt.Sprintf("远端 SOCKS5h 域名解析与连接成功 (HTTP %d, %d ms | 本地无直连解析，已完全由远端代理解析)", resp.StatusCode, elapsed)
	}
	return res
}

func verifySOCKS5Handshake(ctx context.Context, dn *models.DecryptedNode) (authOK bool, hsOK bool, err error) {
	addr := net.JoinHostPort(dn.Host, strconv.Itoa(dn.Port))
	d := &net.Dialer{Timeout: 6 * time.Second}
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return false, false, fmt.Errorf("SOCKS5 TCP 连接失败: %w", err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(6 * time.Second))

	hasCred := strings.TrimSpace(dn.Username) != "" || dn.PlainPassword != ""
	var greeting []byte
	if hasCred {
		greeting = []byte{0x05, 0x02, 0x00, 0x02}
	} else {
		greeting = []byte{0x05, 0x01, 0x00}
	}
	if _, err := conn.Write(greeting); err != nil {
		return false, false, fmt.Errorf("SOCKS5 握手发送失败: %w", err)
	}

	var methodResp [2]byte
	if _, err := io.ReadFull(conn, methodResp[:]); err != nil {
		return false, false, fmt.Errorf("非有效 SOCKS5 服务或握手响应超时: %w", err)
	}
	if methodResp[0] != 0x05 {
		return false, false, fmt.Errorf("协议不匹配：服务端返回版本 0x%02x (非 SOCKS5)", methodResp[0])
	}
	switch methodResp[1] {
	case 0x00:
		return true, true, nil
	case 0x02:
		if !hasCred {
			return false, false, errors.New("SOCKS5 节点需要用户名和密码认证，但当前未配置凭据")
		}
		u := []byte(dn.Username)
		p := []byte(dn.PlainPassword)
		if len(u) > 255 || len(p) > 255 {
			return false, false, errors.New("SOCKS5 用户名或密码长度超过 255 字节限制")
		}
		authPkt := make([]byte, 0, 3+len(u)+len(p))
		authPkt = append(authPkt, 0x01, byte(len(u)))
		authPkt = append(authPkt, u...)
		authPkt = append(authPkt, byte(len(p)))
		authPkt = append(authPkt, p...)
		if _, err := conn.Write(authPkt); err != nil {
			return false, false, fmt.Errorf("SOCKS5 发送认证包失败: %w", err)
		}
		var authResp [2]byte
		if _, err := io.ReadFull(conn, authResp[:]); err != nil {
			return false, false, fmt.Errorf("SOCKS5 读取认证结果失败: %w", err)
		}
		if authResp[1] != 0x00 {
			return false, false, errors.New("SOCKS5 用户名或密码认证失败")
		}
		return true, true, nil
	case 0xFF:
		return false, false, errors.New("SOCKS5 服务端拒绝了所有认证方式 (可能需要用户名/密码)")
	default:
		return false, false, fmt.Errorf("SOCKS5 返回不支持的认证方法: 0x%02x", methodResp[1])
	}
}

func verifyHTTPConnectHandshake(ctx context.Context, dn *models.DecryptedNode, targetHostPort string) (authOK bool, hsOK bool, err error) {
	addr := net.JoinHostPort(dn.Host, strconv.Itoa(dn.Port))
	d := &net.Dialer{Timeout: 7 * time.Second}
	rawConn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return false, false, fmt.Errorf("HTTP 代理连接失败: %w", err)
	}
	defer rawConn.Close()
	_ = rawConn.SetDeadline(time.Now().Add(8 * time.Second))

	conn := rawConn
	if strings.EqualFold(dn.Protocol, models.ProtocolHTTPS) {
		sni := strings.TrimSpace(dn.TLSServerName)
		if sni == "" {
			sni = dn.Host
		}
		tlsConn := tls.Client(rawConn, &tls.Config{
			ServerName:         sni,
			InsecureSkipVerify: dn.SkipVerify,
		})
		if err := tlsConn.HandshakeContext(ctx); err != nil {
			return false, false, fmt.Errorf("HTTPS 代理 TLS 握手失败: %w", err)
		}
		conn = tlsConn
	}

	req := &http.Request{
		Method: http.MethodConnect,
		URL:    &url.URL{Host: targetHostPort},
		Host:   targetHostPort,
		Header: make(http.Header),
	}
	req.Header.Set("Proxy-Connection", "keep-alive")
	if strings.TrimSpace(dn.Username) != "" || dn.PlainPassword != "" {
		token := base64.StdEncoding.EncodeToString([]byte(dn.Username + ":" + dn.PlainPassword))
		req.Header.Set("Proxy-Authorization", "Basic "+token)
	}

	if err := req.Write(conn); err != nil {
		return false, false, fmt.Errorf("发送 HTTP CONNECT 请求失败: %w", err)
	}
	resp, err := http.ReadResponse(bufio.NewReader(conn), req)
	if err != nil {
		return false, false, fmt.Errorf("读取 HTTP CONNECT 响应失败 (非有效 HTTP 代理服务): %w", err)
	}
	if resp.StatusCode == http.StatusProxyAuthRequired {
		return false, false, errors.New("HTTP 代理需要认证或用户名/密码错误 (HTTP 407 Proxy Authentication Required)")
	}
	if resp.StatusCode != http.StatusOK {
		return true, false, fmt.Errorf("HTTP CONNECT 隧道建立失败: %s", resp.Status)
	}
	return true, true, nil
}

func verifySSHNodeHandshakeAndForward(ctx context.Context, dn *models.DecryptedNode, targetHostPort string) (authOK bool, fwdOK bool, err error) {
	if strings.TrimSpace(dn.Username) == "" {
		return false, false, errors.New("SSH 节点未填写用户名")
	}
	var authMethods []ssh.AuthMethod
	if strings.TrimSpace(dn.PlainPrivateKey) != "" {
		var signer ssh.Signer
		var keyErr error
		if dn.PlainPassphrase != "" {
			signer, keyErr = ssh.ParsePrivateKeyWithPassphrase([]byte(dn.PlainPrivateKey), []byte(dn.PlainPassphrase))
		} else {
			signer, keyErr = ssh.ParsePrivateKey([]byte(dn.PlainPrivateKey))
		}
		if keyErr != nil {
			return false, false, fmt.Errorf("SSH 私钥解析失败 (请检查私钥格式或私钥口令): %w", keyErr)
		}
		authMethods = append(authMethods, ssh.PublicKeys(signer))
	}
	if dn.PlainPassword != "" {
		authMethods = append(authMethods, ssh.Password(dn.PlainPassword))
	}
	if len(authMethods) == 0 {
		return false, false, errors.New("SSH 节点未配置密码或私钥")
	}

	addr := net.JoinHostPort(dn.Host, strconv.Itoa(dn.Port))
	d := &net.Dialer{Timeout: 8 * time.Second}
	rawConn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return false, false, fmt.Errorf("SSH TCP 连接失败: %w", err)
	}
	defer rawConn.Close()
	_ = rawConn.SetDeadline(time.Now().Add(10 * time.Second))

	sshCfg := &ssh.ClientConfig{
		User:            strings.TrimSpace(dn.Username),
		Auth:            authMethods,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         8 * time.Second,
	}

	sshConn, chans, reqs, err := ssh.NewClientConn(rawConn, addr, sshCfg)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unable to authenticate") {
			return false, false, fmt.Errorf("SSH 身份认证失败 (用户名、密码或私钥被服务器拒绝): %v", err)
		}
		return false, false, fmt.Errorf("SSH 协议握手失败: %v", err)
	}
	client := ssh.NewClient(sshConn, chans, reqs)
	defer client.Close()

	// Auth succeeded! Now explicitly verify whether this SSH service supports the required forwarding channel!
	if strings.EqualFold(dn.SSHMode, models.SSHModeGostSSH) {
		ch, _, chErr := client.OpenChannel("gost-tunnel", nil)
		if chErr != nil {
			if strings.Contains(strings.ToLower(chErr.Error()), "unknown channel type") {
				return true, false, errors.New("SSH 认证成功，但远端是普通 OpenSSH 服务而非 GOST SSH 隧道服务 (unknown channel type gost-tunnel)，请将节点 SSH 模式改为 OpenSSH (sshd)")
			}
			return true, false, fmt.Errorf("SSH 认证成功，但打开 GOST SSH 隧道失败: %v", chErr)
		}
		_ = ch.Close()
		return true, true, nil
	}

	// Standard OpenSSH mode: test `direct-tcpip` channel forwarding to targetHostPort
	fwdConn, fwdErr := client.Dial("tcp", targetHostPort)
	if fwdErr != nil {
		errLower := strings.ToLower(fwdErr.Error())
		if strings.Contains(errLower, "administratively prohibited") || strings.Contains(errLower, "prohibited") {
			return true, false, fmt.Errorf("SSH 登录认证成功，但远端 OpenSSH 服务禁止了 TCP 端口转发 (AllowTcpForwarding no 或 PermitOpen 限制)，无法作为代理链节点使用: %v", fwdErr)
		}
		if strings.Contains(errLower, "unknown channel type") {
			return true, false, fmt.Errorf("SSH 登录认证成功，但远端 SSH 服务不支持 direct-tcpip 转发通道，无法作为代理链节点: %v", fwdErr)
		}
		return true, false, fmt.Errorf("SSH 登录认证成功，但通过远端 SSH 转发至目标 (%s) 失败: %v", targetHostPort, fwdErr)
	}
	_ = fwdConn.Close()
	return true, true, nil
}

func extractHostPortFromURL(rawURL string) (string, error) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return "cp.cloudflare.com:80", nil
	}
	if !strings.Contains(rawURL, "://") {
		rawURL = "http://" + rawURL
	}
	u, err := url.Parse(rawURL)
	if err != nil || u.Hostname() == "" {
		return "", errors.New("invalid url")
	}
	port := u.Port()
	if port == "" {
		if strings.EqualFold(u.Scheme, "https") {
			port = "443"
		} else {
			port = "80"
		}
	}
	return net.JoinHostPort(u.Hostname(), port), nil
}

func classifyChainError(reqErr error, gostDiag string, nodes []*models.DecryptedNode) string {
	combined := strings.ToLower(reqErr.Error() + " " + gostDiag)
	if strings.Contains(combined, "administratively prohibited") {
		return fmt.Sprintf("代理链转发被拒绝：链路中的 SSH 节点禁用了 TCP 端口转发 (AllowTcpForwarding no)。详情: %s", gostDiag)
	}
	if strings.Contains(combined, "unable to authenticate") {
		return fmt.Sprintf("代理链认证失败：链路中的 SSH 节点用户名/密码/私钥验证未通过。详情: %s", gostDiag)
	}
	if strings.Contains(combined, "407 proxy authentication required") {
		return "代理链认证失败：链路中的 HTTP/HTTPS 代理节点返回 407 需要认证或凭据错误"
	}
	if strings.Contains(combined, "no trusted host key") || strings.Contains(combined, "host key mismatch") {
		return fmt.Sprintf("SSH 主机密钥校验失败：%s", gostDiag)
	}
	if gostDiag != "" {
		return fmt.Sprintf("多级代理链转发失败: %v | 引擎诊断: %s", reqErr, gostDiag)
	}
	return fmt.Sprintf("多级代理链转发失败 (共 %d 跳): %v", len(nodes), reqErr)
}
