# GOST Studio (v2.0) — GOST v3 全功能可视化桌面工作台

基于 **Go + Wails v2 + Vue 3 + TypeScript + Element Plus + Pinia + SQLite + Windows DPAPI + GOST v3** 构建的免安装单文件桌面端软件。**将 GOST 代理与隧道工具的所有命令行能力 100% 转化为图形界面点击操作，双击即用，彻底告别手敲复杂命令。**

---

## 界面预览

![仪表盘 Dashboard](docs/screenshots/dashboard.png)

仪表盘集中展示引擎与服务状态、系统代理接管情况、本地监听端口、当前出口 IP 与地区、实时网络延迟、服务/节点/链资产统计，以及实时流量速率与运行日志。

## 全功能可视化矩阵

1. **⚡ 一键场景向导 (`Quick Wizards`) & 命令行秒转可视化**：
   - 内置 8 大高频场景卡片（全协议/加密代理服务端、TCP/UDP 端口转发与负载均衡、HTTP/HTTPS 站点反向代理、内网穿透客户端 `RTCP/RUDP`、公网穿透服务端 `Relay+TLS Bind`、本地文件夹一键变 HTTP/WebDAV 下载站、防污染 DoH/DoT 本地 DNS 服务器、智能分流与限速套件）。
   - **CLI 命令双向互转**：粘贴任意 `gost -L ... -F ...` 命令，直接调用内置 `gost.exe -O yaml` 无损解析并导入为可视化卡片一键运行；任意可视化配置亦可随时复制等效命令与 YAML。
2. **全协议服务与转发矩阵 (`Services`：27 种 Handler × 36 种 Listener)**：
   - **代理服务端**：`auto`（同端口自动识别 HTTP/SOCKS4/SOCKS5/Relay）、`socks5`（含 UDP/BIND）、`socks4`、`http`、`http2`、`http3`、`ss` / `ssu`（Shadowsocks AEAD & 2022）、`relay`、`sni`、`sshd`、`masque`。
   - **端口转发与反向代理**：本地 `tcp` / `udp` 转发、多目标负载均衡（`round` / `fifo` / `rand` / `least` / `hash` / `parallel`）、主动健康检查探针（`tcp` / `http`）、HTTP 反代 Host 头改写与路由匹配。
   - **内网穿透与私有隧道**：`rtcp` / `rudp` 远程端口暴露、`tunnel` 企业级私有反向隧道网关（支持 Entrypoint + Ingress 域名路由 + UUID TunnelID）。
   - **本地工具与透明代理**：`file` 静态文件共享与 WebDAV 上传服务（带图形化文件夹选择器）、`dns` 防污染缓存 DNS 服务器、`tun` / `tungo` / `tap` 虚拟网卡透明代理、`serial` 串口转发。
   - **多服务并发运行 & 在线零停机热重载**：单引擎同时承载任意数量服务，实时展示每个独立服务的连接数与上下行流量，启停开关通过 GOST REST API `/config/reload` 秒级热生效。
3. **全协议出站节点与多级负载均衡代理链 (`Nodes` & `Proxy Chains`)**：
   - 支持 **17 种 Connector × 28 种 Dialer** 自由组合（`ws`、`wss`、`mws`、`mwss`、`grpc`、`quic`、`kcp`、`h2`、`h3`、`wt`、`mtls`、`utls` 浏览器 TLS 指纹伪装、`dtls`、`pht`、`ohttp`、`otls`、`icmp` 等）。
   - 支持 `ss://`、`socks5://`、`http://`、`relay+wss://`、`ssh://` 分享链接批量粘贴导入。
   - 支持 **SortableJS 拖拽编排 + Vue Flow 实时拓扑图**，以及 **单跳多节点负载均衡 / 主备故障自动切换跳点组**。
4. **全套分流、认证、DNS、限流配额与一键证书中心 (`Governance`)**：
   - 可视化管理 `Bypasses`（分流绕过）、`Admissions`（IP 黑白名单）、`Authers`（多账号密码表）、`Resolvers`（DoH/DoT/DoQ 解析器）、`Hosts`（静态域名映射）、`Ingresses`（域名反向路由）、`Routers`（子网路由表）、`Limiters` / `CLimiters` / `RLimiters`（带宽/并发/QPS 限制）、`Quotas`（累计流量配额进度监控与**一键在线清零**）、`Caches`、`Recorders` 与外部插件。
   - **内置纯 Go X.509 证书签发器**：无需安装 OpenSSL，一键生成带域名与 IP SAN 的 ECDSA/RSA 自签名证书或导入外部 PEM 证书，供所有 TLS/WSS/QUIC/HTTP2 服务直接下拉选用。
5. **Windows 原生桌面体验**：
   - **一键接管 / 恢复 Windows 系统全局代理**（自动通知浏览器立即生效，停止或退出时自动清理防断网）。
   - **Windows DPAPI (`CryptProtectData`)** 硬件级用户凭据加密、日志自动脱敏、系统托盘右键快捷控制、开机自启、单文件免安装 EXE。

---

## 双击直接运行

- **免安装桌面主程序（双击即用）**：
  - [GOST-Studio.exe](GOST-Studio.exe)（项目根目录快捷副本）
  - [build/bin/GOST-Manager.exe](build/bin/GOST-Manager.exe)（Wails 标准编译产物）
- **使用说明**：[docs/USER_GUIDE.md](docs/USER_GUIDE.md)
- **编译文档**：[docs/BUILD.md](docs/BUILD.md)
