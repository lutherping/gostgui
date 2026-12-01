package engine

// ProtocolOptionItem describes a selectable GOST v3 component (handler, listener, connector, dialer, cipher, strategy, etc.) for the visual UI.
type ProtocolOptionItem struct {
	Value       string `json:"value"`
	Label       string `json:"label"`
	Group       string `json:"group"`
	DefaultPort int    `json:"defaultPort,omitempty"`
	NeedsTLS    bool   `json:"needsTls,omitempty"`
	NeedsTarget bool   `json:"needsTarget,omitempty"`
	Description string `json:"description"`
}

// GostCapabilityCatalog provides the frontend with full metadata for every compiled GOST v3 module.
type GostCapabilityCatalog struct {
	Handlers         []ProtocolOptionItem `json:"handlers"`
	Listeners        []ProtocolOptionItem `json:"listeners"`
	Connectors       []ProtocolOptionItem `json:"connectors"`
	Dialers          []ProtocolOptionItem `json:"dialers"`
	SSCiphers        []ProtocolOptionItem `json:"ssCiphers"`
	UTLSFingerprints []ProtocolOptionItem `json:"utlsFingerprints"`
	Strategies       []ProtocolOptionItem `json:"strategies"`
}

// GetGostCatalog returns all GOST v3 (go-gost/x v0.28.1) handlers, listeners, connectors, dialers, ciphers, and load-balancing strategies.
func GetGostCatalog() GostCapabilityCatalog {
	return GostCapabilityCatalog{
		Handlers: []ProtocolOptionItem{
			// 代理服务端
			{Value: "auto", Label: "Auto 智能多协议合一 (HTTP/SOCKS4/SOCKS5/Relay/SS)", Group: "代理服务", DefaultPort: 1080, Description: "单端口自动识别 HTTP、SOCKS4、SOCKS5、Relay 等多种代理请求"},
			{Value: "socks5", Label: "SOCKS5 代理服务 (支持 TCP / UDP / BIND)", Group: "代理服务", DefaultPort: 1080, Description: "标准 SOCKS5 代理，支持账号认证、UDP 转发与 BIND 模式"},
			{Value: "socks4", Label: "SOCKS4 / SOCKS4a 代理服务", Group: "代理服务", DefaultPort: 1080, Description: "兼容旧版 SOCKS4 / SOCKS4a 客户端"},
			{Value: "http", Label: "HTTP / HTTPS CONNECT 代理与反向代理", Group: "代理服务", DefaultPort: 8080, Description: "标准 HTTP 代理，搭配转发目标时可作为增强型 HTTP 反向代理（支持改写 Host/Header/URL/Body）"},
			{Value: "http2", Label: "HTTP/2 代理服务", Group: "代理服务", DefaultPort: 8443, NeedsTLS: true, Description: "基于 HTTP/2 多路复用的高性能加密代理"},
			{Value: "http3", Label: "HTTP/3 代理服务", Group: "代理服务", DefaultPort: 8443, NeedsTLS: true, Description: "基于 QUIC / HTTP/3 的抗丢包加密代理"},
			{Value: "ss", Label: "Shadowsocks (SS) TCP 加密代理", Group: "代理服务", DefaultPort: 8388, Description: "支持 AEAD 与 Shadowsocks 2022 系列加密算法"},
			{Value: "ssu", Label: "Shadowsocks (SSU) UDP 加密代理", Group: "代理服务", DefaultPort: 8388, Description: "Shadowsocks UDP 数据包转发服务"},
			{Value: "relay", Label: "GOST Relay 全功能中继/隧道服务端", Group: "代理服务", DefaultPort: 9443, Description: "支持 TCP/UDP 代理、端口转发及远程反向绑定穿透 (开启 bind=true 可接收 rtcp/rudp)"},
			{Value: "sni", Label: "SNI 透明 TLS/HTTP 域名代理", Group: "代理服务", DefaultPort: 443, Description: "根据 TLS SNI 或 HTTP Host 自动转发流量，常用于反代分流"},
			{Value: "sshd", Label: "SSHD 加密跳板服务", Group: "代理服务", DefaultPort: 2222, Description: "内置 SSH 服务端协议，支持标准 SSH 客户端动态/本地/远程端口转发"},
			{Value: "masque", Label: "MASQUE (CONNECT-UDP / HTTP3) 代理", Group: "代理服务", DefaultPort: 8443, NeedsTLS: true, Description: "IETF 标准 MASQUE 协议代理"},
			// 端口转发与内网穿透
			{Value: "tcp", Label: "TCP 本地端口转发 / 负载均衡", Group: "端口转发与穿透", DefaultPort: 8000, NeedsTarget: true, Description: "将本地监听端口流量转发至一个或多个远程 TCP 目标"},
			{Value: "udp", Label: "UDP 本地端口转发 / 负载均衡", Group: "端口转发与穿透", DefaultPort: 8000, NeedsTarget: true, Description: "将本地 UDP 端口数据包转发至一个或多个远程 UDP 目标"},
			{Value: "rtcp", Label: "RTCP 远程 TCP 端口暴露 (内网穿透客户端)", Group: "端口转发与穿透", DefaultPort: 2222, NeedsTarget: true, Description: "在远端 Relay/SSH 服务器上开启监听端口，将公网流量穿透回本机内网目标服务"},
			{Value: "rudp", Label: "RUDP 远程 UDP 端口暴露 (内网穿透客户端)", Group: "端口转发与穿透", DefaultPort: 5353, NeedsTarget: true, Description: "在远端 Relay 服务器上开启 UDP 端口并穿透映射回内网服务"},
			{Value: "tunnel", Label: "Tunnel 私有反向隧道网关 (支持多域名 Ingress)", Group: "端口转发与穿透", DefaultPort: 8443, Description: "企业级私有隧道服务端，配合公网 Entrypoint 与 UUID TunnelID 实现内网多服务暴露"},
			// 本地工具与透明代理
			{Value: "file", Label: "HTTP 静态文件共享 / WebDAV 服务器", Group: "网络工具与透明代理", DefaultPort: 8090, Description: "一键将本地任意文件夹共享为 HTTP 文件浏览下载与上传服务"},
			{Value: "dns", Label: "DNS 防污染代理与缓存服务器", Group: "网络工具与透明代理", DefaultPort: 5353, Description: "提供本地 DNS 服务，支持上游 DoH/DoT/DoQ、代理链解析与缓存"},
			{Value: "tun", Label: "TUN 三层虚拟网卡透明代理", Group: "网络工具与透明代理", DefaultPort: 0, Description: "创建操作系统 TUN 虚拟网卡接管全局或指定网段 IP 流量"},
			{Value: "tungo", Label: "TunGo 用户态栈虚拟网卡代理", Group: "网络工具与透明代理", DefaultPort: 0, Description: "内置用户态 TCP/IP 协议栈的 TUN 透明代理处理器"},
			{Value: "tap", Label: "TAP 二层以太网虚拟网卡桥接", Group: "网络工具与透明代理", DefaultPort: 0, Description: "二层以太网帧虚拟网卡隧道"},
			{Value: "router", Label: "Router 智能路由转发器", Group: "网络工具与透明代理", DefaultPort: 0, Description: "按子网路由表分发数据包"},
			{Value: "red", Label: "Redirect TCP 透明重定向", Group: "网络工具与透明代理", DefaultPort: 12345, Description: "透明 TCP 流量重定向处理器"},
			{Value: "redu", Label: "Redirect UDP 透明重定向", Group: "网络工具与透明代理", DefaultPort: 12345, Description: "透明 UDP 流量重定向处理器"},
			{Value: "serial", Label: "Serial 串口通信转发", Group: "网络工具与透明代理", DefaultPort: 0, Description: "COM 串口数据流与网络隧道互转"},
			{Value: "unix", Label: "Unix Domain Socket 处理器", Group: "网络工具与透明代理", DefaultPort: 0, Description: "本地 Unix 域套接字转发"},
			{Value: "api", Label: "GOST 控制 API 服务", Group: "系统控制与监控", DefaultPort: 18080, Description: "独立暴露 GOST RESTful 控制接口"},
			{Value: "metrics", Label: "Prometheus Metrics 指标服务", Group: "系统控制与监控", DefaultPort: 19090, Description: "暴露 Prometheus 监控采集端点"},
		},
		Listeners: []ProtocolOptionItem{
			{Value: "tcp", Label: "TCP 标准监听", Group: "基础传输", Description: "原生 TCP 传输层监听"},
			{Value: "udp", Label: "UDP 数据报监听", Group: "基础传输", Description: "原生 UDP 传输层监听"},
			{Value: "tls", Label: "TLS 加密传输", Group: "TLS 与多路复用", NeedsTLS: true, Description: "基于 TLS 1.2/1.3 的安全加密传输"},
			{Value: "mtls", Label: "mTLS 多路复用 TLS", Group: "TLS 与多路复用", NeedsTLS: true, Description: "单条 TLS 连接多路复用承载高并发流，大幅降低握手延迟"},
			{Value: "mtcp", Label: "mTCP 多路复用 TCP", Group: "TLS 与多路复用", Description: "基于 smux/yamux 的 TCP 连接多路复用"},
			{Value: "ws", Label: "WS (WebSocket)", Group: "Web 伪装与 CDN", Description: "WebSocket 明文传输，可自定义 Path 与 Host"},
			{Value: "wss", Label: "WSS (WebSocket over TLS)", Group: "Web 伪装与 CDN", NeedsTLS: true, Description: "加密 WebSocket，完美兼容 Nginx 反代与 Cloudflare 等 CDN"},
			{Value: "mws", Label: "mWS (多路复用 WebSocket)", Group: "Web 伪装与 CDN", Description: "多路复用 WebSocket，减少连接建立开销"},
			{Value: "mwss", Label: "mWSS (多路复用 WSS)", Group: "Web 伪装与 CDN", NeedsTLS: true, Description: "多路复用加密 WebSocket，高并发抗审查首选"},
			{Value: "h2", Label: "H2 (HTTP/2 TLS)", Group: "Web 伪装与 CDN", NeedsTLS: true, Description: "HTTP/2 流式加密传输"},
			{Value: "h2c", Label: "H2C (HTTP/2 明文)", Group: "Web 伪装与 CDN", Description: "HTTP/2 Cleartext 明文传输（适合后端网关反代）"},
			{Value: "http2", Label: "HTTP/2 标准监听", Group: "Web 伪装与 CDN", NeedsTLS: true, Description: "用于搭配 HTTP2 代理处理器"},
			{Value: "h3", Label: "H3 (HTTP/3 over QUIC)", Group: "QUIC / UDP 加速", NeedsTLS: true, Description: "基于 HTTP/3 的新一代 UDP 加密传输"},
			{Value: "http3", Label: "HTTP/3 标准监听", Group: "QUIC / UDP 加速", NeedsTLS: true, Description: "HTTP/3 服务监听器"},
			{Value: "wt", Label: "WebTransport (HTTP/3)", Group: "QUIC / UDP 加速", NeedsTLS: true, Description: "基于 HTTP/3 WebTransport 双向流传输"},
			{Value: "quic", Label: "QUIC 原生多路复用", Group: "QUIC / UDP 加速", NeedsTLS: true, Description: "基于 UDP 的 0-RTT 低延迟多路复用加密传输"},
			{Value: "kcp", Label: "KCP 弱网加速传输 (KCPTun 兼容)", Group: "QUIC / UDP 加速", Description: "高丢包网络下的 ARQ 快速重传加速协议"},
			{Value: "dtls", Label: "DTLS 数据报加密", Group: "QUIC / UDP 加速", NeedsTLS: true, Description: "UDP 上的 TLS 安全加密层"},
			{Value: "grpc", Label: "gRPC 流式传输", Group: "Web 伪装与 CDN", Description: "基于 gRPC 双向流协议，支持 CDN 与微服务网关穿透"},
			{Value: "pht", Label: "PHT (纯 HTTP 轮询隧道)", Group: "混淆与特殊隧道", Description: "将双向流拆分为标准 HTTP GET/POST 请求，穿透严苛防火墙"},
			{Value: "ohttp", Label: "Obfs-HTTP 流量混淆", Group: "混淆与特殊隧道", Description: "Simple-Obfs HTTP 伪装混淆"},
			{Value: "otls", Label: "Obfs-TLS 流量混淆", Group: "混淆与特殊隧道", Description: "Simple-Obfs TLS 伪装混淆"},
			{Value: "ftcp", Label: "FakeTCP 伪 TCP 传输", Group: "混淆与特殊隧道", Description: "绕过运营商 UDP 限速的伪 TCP 封装"},
			{Value: "icmp", Label: "ICMP (Ping 隧道)", Group: "混淆与特殊隧道", Description: "将数据封装在 ICMP Echo 包中穿透网络隔离（需管理员权限）"},
			{Value: "ssh", Label: "GOST SSH 隧道监听", Group: "SSH 与反向穿透", Description: "GOST 专用 SSH 隧道传输层"},
			{Value: "sshd", Label: "SSHD 服务端监听", Group: "SSH 与反向穿透", Description: "标准 SSH 协议监听器"},
			{Value: "rtcp", Label: "RTCP 远程反向 TCP 监听", Group: "SSH 与反向穿透", Description: "搭配代理链在远端 Relay/SSH 节点上绑定并监听 TCP 端口（内网穿透必备）"},
			{Value: "rudp", Label: "RUDP 远程反向 UDP 监听", Group: "SSH 与反向穿透", Description: "搭配代理链在远端节点上绑定并监听 UDP 端口"},
			{Value: "dns", Label: "DNS 协议监听 (UDP/TCP/DoT/DoH)", Group: "专用设备与系统监听", Description: "供 DNS 处理器使用的专用监听器"},
			{Value: "tun", Label: "TUN 虚拟网卡监听", Group: "专用设备与系统监听", Description: "配合 TUN 处理器创建虚拟网卡"},
			{Value: "tungo", Label: "TunGo 虚拟网卡监听", Group: "专用设备与系统监听", Description: "配合 TunGo 处理器创建虚拟网卡"},
			{Value: "tap", Label: "TAP 二层虚拟网卡监听", Group: "专用设备与系统监听", Description: "配合 TAP 处理器创建二层网卡"},
			{Value: "serial", Label: "Serial 串口监听", Group: "专用设备与系统监听", Description: "监听本地物理/虚拟串口 (如 COM3,9600)"},
			{Value: "unix", Label: "Unix Socket 监听", Group: "专用设备与系统监听", Description: "本地 Unix 域套接字监听"},
			{Value: "runix", Label: "Remote Unix Socket 监听", Group: "专用设备与系统监听", Description: "远端反向 Unix 套接字监听"},
		},
		Connectors: []ProtocolOptionItem{
			{Value: "socks5", Label: "SOCKS5 协议握手", Group: "标准代理", DefaultPort: 1080, Description: "支持无认证/账号密码、UDP Associate 与 BIND"},
			{Value: "socks4", Label: "SOCKS4 / SOCKS4a 协议", Group: "标准代理", DefaultPort: 1080, Description: "SOCKS4 协议连接器"},
			{Value: "http", Label: "HTTP CONNECT 代理握手", Group: "标准代理", DefaultPort: 8080, Description: "标准 HTTP CONNECT 隧道协议"},
			{Value: "http2", Label: "HTTP/2 CONNECT 代理握手", Group: "标准代理", DefaultPort: 443, Description: "HTTP/2 代理连接器"},
			{Value: "ss", Label: "Shadowsocks (SS) TCP", Group: "加密隧道", DefaultPort: 8388, Description: "Shadowsocks AEAD / 2022 协议连接器"},
			{Value: "ssu", Label: "Shadowsocks (SSU) UDP", Group: "加密隧道", DefaultPort: 8388, Description: "Shadowsocks UDP 协议连接器"},
			{Value: "relay", Label: "GOST Relay 协议", Group: "加密隧道", DefaultPort: 9443, Description: "支持 TCP/UDP 转发与远程端口绑定 (rtcp/rudp 首选上游)"},
			{Value: "sshd", Label: "OpenSSH / SSHD (direct-tcpip)", Group: "加密隧道", DefaultPort: 22, Description: "连接标准 Linux OpenSSH 服务器进行端口转发"},
			{Value: "tunnel", Label: "GOST Tunnel 私有隧道连接器", Group: "加密隧道", DefaultPort: 8443, Description: "通过 UUID TunnelID 注册至远端 Tunnel 入口网关"},
			{Value: "sni", Label: "SNI 协议连接器", Group: "特殊转发", DefaultPort: 443, Description: "SNI 代理上游连接器"},
			{Value: "masque", Label: "MASQUE 协议连接器", Group: "特殊转发", DefaultPort: 443, Description: "HTTP/3 MASQUE 连接器"},
			{Value: "forward", Label: "Forward 透明直传", Group: "特殊转发", DefaultPort: 80, Description: "不做代理协议握手，直接透传数据流"},
			{Value: "direct", Label: "Direct 本地直连", Group: "特殊转发", DefaultPort: 0, Description: "直接向目标发起连接"},
			{Value: "router", Label: "Router 路由连接器", Group: "特殊转发", DefaultPort: 0, Description: "路由转发连接器"},
			{Value: "tcp", Label: "TCP 原始流连接器", Group: "特殊转发", DefaultPort: 80, Description: "原始 TCP 连接器"},
			{Value: "serial", Label: "Serial 串口连接器", Group: "特殊转发", DefaultPort: 0, Description: "串口连接器"},
			{Value: "unix", Label: "Unix Socket 连接器", Group: "特殊转发", DefaultPort: 0, Description: "Unix 套接字连接器"},
		},
		Dialers: []ProtocolOptionItem{
			{Value: "tcp", Label: "TCP 原生直连", Group: "基础拨号", Description: "标准 TCP 传输拨号"},
			{Value: "udp", Label: "UDP 原生直连", Group: "基础拨号", Description: "标准 UDP 传输拨号"},
			{Value: "tls", Label: "TLS 加密拨号", Group: "TLS 与指纹伪装", NeedsTLS: true, Description: "标准 TLS 加密握手"},
			{Value: "mtls", Label: "mTLS 多路复用加密拨号", Group: "TLS 与指纹伪装", NeedsTLS: true, Description: "多路复用 TLS 拨号"},
			{Value: "utls", Label: "uTLS 浏览器指纹伪装拨号", Group: "TLS 与指纹伪装", NeedsTLS: true, Description: "伪装 Chrome / Firefox / Safari / iOS 的真实 TLS JA3 指纹"},
			{Value: "mtcp", Label: "mTCP 多路复用拨号", Group: "TLS 与指纹伪装", Description: "TCP 多路复用拨号"},
			{Value: "ws", Label: "WS (WebSocket)", Group: "Web 伪装与 CDN", Description: "WebSocket 明文拨号"},
			{Value: "wss", Label: "WSS (WebSocket over TLS)", Group: "Web 伪装与 CDN", NeedsTLS: true, Description: "加密 WebSocket 拨号，支持 CDN 中转"},
			{Value: "mws", Label: "mWS (多路复用 WS)", Group: "Web 伪装与 CDN", Description: "多路复用 WebSocket 拨号"},
			{Value: "mwss", Label: "mWSS (多路复用 WSS)", Group: "Web 伪装与 CDN", NeedsTLS: true, Description: "多路复用加密 WebSocket 拨号"},
			{Value: "grpc", Label: "gRPC 双向流拨号", Group: "Web 伪装与 CDN", Description: "gRPC 传输拨号"},
			{Value: "h2", Label: "H2 (HTTP/2 TLS)", Group: "Web 伪装与 CDN", NeedsTLS: true, Description: "HTTP/2 TLS 多路复用拨号"},
			{Value: "h2c", Label: "H2C (HTTP/2 明文)", Group: "Web 伪装与 CDN", Description: "HTTP/2 明文拨号"},
			{Value: "http2", Label: "HTTP/2 标准拨号", Group: "Web 伪装与 CDN", NeedsTLS: true, Description: "HTTP/2 拨号"},
			{Value: "h3", Label: "H3 (HTTP/3)", Group: "QUIC / UDP 加速", NeedsTLS: true, Description: "HTTP/3 传输拨号"},
			{Value: "http3", Label: "HTTP/3 标准拨号", Group: "QUIC / UDP 加速", NeedsTLS: true, Description: "HTTP/3 拨号"},
			{Value: "wt", Label: "WebTransport (HTTP/3)", Group: "QUIC / UDP 加速", NeedsTLS: true, Description: "WebTransport 拨号"},
			{Value: "masque", Label: "MASQUE (UDP-over-H3)", Group: "QUIC / UDP 加速", NeedsTLS: true, Description: "MASQUE 拨号"},
			{Value: "quic", Label: "QUIC 原生拨号", Group: "QUIC / UDP 加速", NeedsTLS: true, Description: "QUIC 低延迟多路复用拨号"},
			{Value: "kcp", Label: "KCP 弱网加速拨号", Group: "QUIC / UDP 加速", Description: "KCP ARQ 加速拨号"},
			{Value: "dtls", Label: "DTLS 加密拨号", Group: "QUIC / UDP 加速", NeedsTLS: true, Description: "DTLS 拨号"},
			{Value: "sshd", Label: "OpenSSH (sshd) 拨号", Group: "SSH 与特殊隧道", Description: "标准 SSH 服务器连接拨号"},
			{Value: "ssh", Label: "GOST SSH 隧道拨号", Group: "SSH 与特殊隧道", Description: "对接 GOST ssh:// 服务端"},
			{Value: "pht", Label: "PHT (HTTP 轮询隧道)", Group: "SSH 与特殊隧道", Description: "纯 HTTP GET/POST 穿透拨号"},
			{Value: "ohttp", Label: "Obfs-HTTP 混淆拨号", Group: "SSH 与特殊隧道", Description: "HTTP 流量混淆"},
			{Value: "otls", Label: "Obfs-TLS 混淆拨号", Group: "SSH 与特殊隧道", Description: "TLS 流量混淆"},
			{Value: "ftcp", Label: "FakeTCP 拨号", Group: "SSH 与特殊隧道", Description: "伪 TCP 拨号"},
			{Value: "icmp", Label: "ICMP (Ping 隧道) 拨号", Group: "SSH 与特殊隧道", Description: "ICMP 协议隧道拨号"},
			{Value: "direct", Label: "Direct 直连拨号", Group: "SSH 与特殊隧道", Description: "直连虚拟拨号"},
			{Value: "serial", Label: "Serial 串口拨号", Group: "SSH 与特殊隧道", Description: "串口通信拨号"},
			{Value: "unix", Label: "Unix Socket 拨号", Group: "SSH 与特殊隧道", Description: "Unix 域套接字拨号"},
		},
		SSCiphers: []ProtocolOptionItem{
			{Value: "aes-256-gcm", Label: "aes-256-gcm (推荐通用 AEAD)", Group: "AEAD 标准加密"},
			{Value: "chacha20-ietf-poly1305", Label: "chacha20-ietf-poly1305 (移动端/低功耗高速)", Group: "AEAD 标准加密"},
			{Value: "aes-128-gcm", Label: "aes-128-gcm (轻量高速 AEAD)", Group: "AEAD 标准加密"},
			{Value: "2022-blake3-aes-256-gcm", Label: "2022-blake3-aes-256-gcm (SS-2022 抗重放)", Group: "Shadowsocks 2022"},
			{Value: "2022-blake3-aes-128-gcm", Label: "2022-blake3-aes-128-gcm (SS-2022 轻量)", Group: "Shadowsocks 2022"},
			{Value: "2022-blake3-chacha20-poly1305", Label: "2022-blake3-chacha20-poly1305 (SS-2022 ChaCha20)", Group: "Shadowsocks 2022"},
			{Value: "none", Label: "none (不加密，配合外层 TLS/WSS/QUIC 使用)", Group: "无加密"},
		},
		UTLSFingerprints: []ProtocolOptionItem{
			{Value: "chrome", Label: "Chrome 现代浏览器指纹 (推荐)", Group: "桌面端"},
			{Value: "firefox", Label: "Firefox 浏览器指纹", Group: "桌面端"},
			{Value: "edge", Label: "Microsoft Edge 浏览器指纹", Group: "桌面端"},
			{Value: "safari", Label: "macOS Safari 浏览器指纹", Group: "桌面端"},
			{Value: "ios", Label: "Apple iOS Safari 指纹", Group: "移动端"},
			{Value: "android", Label: "Android Chrome 指纹", Group: "移动端"},
			{Value: "randomized", Label: "Randomized 随机化 TLS 指纹", Group: "动态混淆"},
		},
		Strategies: []ProtocolOptionItem{
			{Value: "round", Label: "轮询均衡 (round) — 依次均匀分配请求", Description: "按顺序轮流使用健康节点"},
			{Value: "fifo", Label: "主备故障转移 (fifo) — 优先使用主节点，故障自动切备", Description: "始终优先选择排在前面的可用节点"},
			{Value: "rand", Label: "随机负载 (rand) — 随机挑选健康节点", Description: "每次连接随机选择节点"},
			{Value: "least", Label: "最少负载/最快响应 (least)", Description: "优先选择当前连接最少或延迟更优的节点"},
			{Value: "hash", Label: "源/目标哈希保持 (hash) — 会话粘滞", Description: "相同目标或客户端固定落到同一节点"},
			{Value: "parallel", Label: "并发竞速 (parallel) — 多节点同时拨号取最快连接", Description: "并发连接候选节点，谁先握手成功就用谁"},
		},
	}
}
