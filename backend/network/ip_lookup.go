package network

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"golang.org/x/net/proxy"
)

// ExitIPInfo contains exit IP and geographic / ISP metadata retrieved through the proxy chain.
type ExitIPInfo struct {
	IP        string `json:"ip"`
	Country   string `json:"country"`
	Region    string `json:"region"`
	City      string `json:"city"`
	ISP       string `json:"isp"`
	Location  string `json:"location"`
	SourceURL string `json:"sourceUrl"`
	LatencyMs int64  `json:"latencyMs"`
}

// NewSOCKS5HTTPClient builds an *http.Client that routes all TCP & DNS resolution (socks5h) through socks5Addr.
func NewSOCKS5HTTPClient(socks5Addr string, timeout time.Duration) (*http.Client, error) {
	if strings.TrimSpace(socks5Addr) == "" {
		return nil, errors.New("本地 SOCKS5 代理地址为空")
	}
	if timeout <= 0 {
		timeout = 12 * time.Second
	}

	dialer, err := proxy.SOCKS5("tcp", socks5Addr, nil, &net.Dialer{
		Timeout:   timeout,
		KeepAlive: 15 * time.Second,
	})
	if err != nil {
		return nil, fmt.Errorf("创建 SOCKS5 拨号器失败: %w", err)
	}

	ctxDialer, ok := dialer.(proxy.ContextDialer)
	tr := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			if ok {
				return ctxDialer.DialContext(ctx, network, addr)
			}
			return dialer.Dial(network, addr)
		},
		TLSClientConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
		},
		DisableKeepAlives:     true,
		TLSHandshakeTimeout:   timeout,
		ResponseHeaderTimeout: timeout,
	}

	return &http.Client{
		Transport: tr,
		Timeout:   timeout,
	}, nil
}

// LookupExitIPViaSOCKS5 queries Exit IP and region through the given local SOCKS5 listener.
func LookupExitIPViaSOCKS5(ctx context.Context, socks5Addr string, customURL string, timeout time.Duration) (*ExitIPInfo, error) {
	client, err := NewSOCKS5HTTPClient(socks5Addr, timeout)
	if err != nil {
		return nil, err
	}

	var endpoints []string
	if strings.TrimSpace(customURL) != "" {
		endpoints = append(endpoints, strings.TrimSpace(customURL))
	}
	endpoints = append(endpoints,
		"http://ip-api.com/json/?fields=status,message,country,regionName,city,isp,query",
		"https://api.ipify.org?format=json",
		"https://myip.ipip.net/json",
		"https://ifconfig.me/ip",
	)

	var lastErr error
	for _, ep := range endpoints {
		start := time.Now()
		req, reqErr := http.NewRequestWithContext(ctx, http.MethodGet, ep, nil)
		if reqErr != nil {
			lastErr = reqErr
			continue
		}
		req.Header.Set("User-Agent", "GOST-Manager/1.0")
		req.Header.Set("Accept", "application/json, text/plain, */*")

		resp, doErr := client.Do(req)
		if doErr != nil {
			lastErr = doErr
			continue
		}
		bodyBytes, readErr := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
		_ = resp.Body.Close()
		elapsed := time.Since(start).Milliseconds()
		if elapsed == 0 {
			elapsed = 1
		}

		if readErr != nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			lastErr = fmt.Errorf("HTTP %d from %s", resp.StatusCode, ep)
			continue
		}

		info, parseErr := parseExitIPPayload(bodyBytes)
		if parseErr != nil || info.IP == "" {
			lastErr = parseErr
			continue
		}
		info.SourceURL = ep
		info.LatencyMs = elapsed
		return info, nil
	}

	if lastErr == nil {
		lastErr = errors.New("所有出口 IP 查询服务均不可达")
	}
	return nil, fmt.Errorf("出口 IP 查询失败: %w", lastErr)
}

func parseExitIPPayload(raw []byte) (*ExitIPInfo, error) {
	text := strings.TrimSpace(string(raw))
	if text == "" {
		return nil, errors.New("empty response")
	}

	// Plain text IP fallback (e.g. ifconfig.me/ip or local test server returning plain IP)
	if ip := net.ParseIP(text); ip != nil {
		return &ExitIPInfo{
			IP:       ip.String(),
			Location: "Direct IP Response",
		}, nil
	}

	var generic map[string]any
	if err := json.Unmarshal(raw, &generic); err != nil {
		return nil, err
	}

	info := &ExitIPInfo{}

	// Format 1: ip-api.com {"query":"1.2.3.4","country":"Japan","regionName":"Tokyo","city":"Tokyo","isp":"..."}
	if q, ok := generic["query"].(string); ok && q != "" {
		info.IP = q
	}
	// Format 2: ipify / custom {"ip":"1.2.3.4", "region":"...", "country":"..."}
	if info.IP == "" {
		if ipStr, ok := generic["ip"].(string); ok && ipStr != "" {
			info.IP = ipStr
		}
	}
	if info.IP == "" {
		if ipStr, ok := generic["origin"].(string); ok && ipStr != "" {
			info.IP = strings.TrimSpace(strings.Split(ipStr, ",")[0])
		}
	}
	// Format 3: ipip.net {"ret":"ok","data":{"ip":"1.2.3.4","location":["中国","北京",...]}}
	if dataObj, ok := generic["data"].(map[string]any); ok {
		if ipStr, ok := dataObj["ip"].(string); ok && ipStr != "" {
			info.IP = ipStr
		}
		if locArr, ok := dataObj["location"].([]any); ok {
			var parts []string
			for _, item := range locArr {
				if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
					parts = append(parts, strings.TrimSpace(s))
				}
			}
			info.Location = strings.Join(parts, " ")
		}
	}

	if c, ok := generic["country"].(string); ok {
		info.Country = c
	}
	if r, ok := generic["regionName"].(string); ok {
		info.Region = r
	} else if r, ok := generic["region"].(string); ok {
		info.Region = r
	}
	if city, ok := generic["city"].(string); ok {
		info.City = city
	}
	if isp, ok := generic["isp"].(string); ok {
		info.ISP = isp
	}

	if info.Location == "" {
		var parts []string
		for _, p := range []string{info.Country, info.Region, info.City} {
			if strings.TrimSpace(p) != "" {
				parts = append(parts, strings.TrimSpace(p))
			}
		}
		if info.ISP != "" {
			parts = append(parts, info.ISP)
		}
		info.Location = strings.Join(parts, " · ")
	}

	if info.IP == "" {
		return nil, errors.New("响应未包含有效出口 IP")
	}
	return info, nil
}
