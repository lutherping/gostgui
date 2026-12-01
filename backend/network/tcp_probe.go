package network

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"time"
)

// TCPTestResult contains raw TCP reachability and RTT latency.
type TCPTestResult struct {
	Success   bool   `json:"success"`
	LatencyMs int64  `json:"latencyMs"`
	Error     string `json:"error"`
}

// TestTCPConnectivity dials host:port over TCP and measures connection setup latency.
func TestTCPConnectivity(ctx context.Context, host string, port int, timeout time.Duration) TCPTestResult {
	if timeout <= 0 {
		timeout = 6 * time.Second
	}
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	dialer := &net.Dialer{Timeout: timeout}

	start := time.Now()
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	elapsed := time.Since(start).Milliseconds()
	if err != nil {
		return TCPTestResult{
			Success:   false,
			LatencyMs: elapsed,
			Error:     fmt.Sprintf("TCP 连接失败 (%s): %v", addr, err),
		}
	}
	_ = conn.Close()
	if elapsed == 0 {
		elapsed = 1
	}
	return TCPTestResult{
		Success:   true,
		LatencyMs: elapsed,
	}
}
