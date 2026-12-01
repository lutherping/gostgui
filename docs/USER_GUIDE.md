# GOST Studio (GOST v3 全功能可视化工作台) 使用指南

## 一、双击即用，无需任何环境与命令

直接双击运行 **`GOST-Studio.exe`**（或 `build/bin/GOST-Manager.exe`）即可打开图形化主界面：
- 内置锁定版本的 **GOST v3** 核心引擎，首次启动自动校验 SHA-256 并释放至 `%APPDATA%\GOST-Manager\runtime\gost.exe`；
- 所有节点密码、服务认证密码、SSH 私钥均经 **Windows DPAPI** 加密存储在本地 SQLite 数据库中。

---

## 二、核心板块一览（点击即用）

### 1. ⚡ 一键场景向导（Quick Wizards — 新手首选）
不知道怎么配 Handler / Listener？打开左侧 **「一键向导 Wizards」**：
- **粘贴命令行秒转可视化**：把网上搜到的任何 `gost -L ... -F ...` 命令粘贴进去，点击 **「导入并立即运行」**，自动拆解为可视化服务、节点和代理链并立刻启动！
- **8 大场景卡片**：点击卡片填入端口或选择本地文件夹，点击 **「⚡ 一键创建并立即运行」** 即可完成：
  1. 搭建全协议/加密代理服务器（`Auto` / `Shadowsocks` / `Relay+WSS` / `SOCKS5+TLS` / `QUIC`，自动签发证书）
  2. 本地 TCP / UDP 端口转发与多目标负载均衡
  3. HTTP / HTTPS 网站反向代理与 Host 改写
  4. 内网穿透客户端（`RTCP` / `RUDP` 将内网 3389 远程桌面或本地 Web 暴露至公网）
  5. 内网穿透公网服务端（`Relay+TLS` 自动开启 `bind=true`）
  6. 本地文件夹一键变 HTTP 文件共享下载站 / WebDAV
  7. 防污染 DoH / DoT 本地加密 DNS 服务器
  8. 局域网与 `.cn` 国内直连绕过 + 安全 DNS + 单 IP 限速套件

### 2. 服务与转发矩阵（Services — 覆盖全部 `-L` 能力）
- 支持 **27 种业务处理器 × 36 种传输监听器** 任意组合。
- 支持**同时开启任意多个服务**，每个服务卡片实时显示并发连接数与上下行字节数。
- 切换卡片右上角开关即可通过 GOST 在线控制接口执行**零停机热重载**。

### 3. 节点管理与多级代理链（Nodes & Proxy Chains — 覆盖全部 `-F` 能力）
- **节点管理**：支持 `SOCKS5/4`、`HTTP/HTTPS/H2`、`Shadowsocks`、`Relay`、`SSH`、`Tunnel`、`SNI`、`MASQUE`，以及自定义 **Connector × Dialer** 组合（`WSS`、`mWSS`、`gRPC`、`QUIC`、`KCP`、`uTLS` 浏览器指纹伪装、`PHT`、`ICMP` 等）；支持批量粘贴 `ss://`、`socks5://`、`relay+wss://` 链接导入。
- **代理链与负载均衡**：支持拖拽排序与 Vue Flow 实时拓扑展示，还可切换至 **「多节点负载均衡跳点组」** 为每一跳配置多个备用节点，实现轮询或主备自动容灾切换。

### 4. 分流、认证、限流与证书中心（Governance）
- 全表单化配置 **分流绕过 (`Bypass`)**、**IP 黑白名单 (`Admission`)**、**多账号密码表 (`Auther`)**、**加密 DNS (`Resolver`)**、**静态域名 (`Hosts`)**、**域名路由 (`Ingress`)**、**子网路由 (`Router`)**、**带宽/并发/频率限制 (`Limiter/CLimiter/RLimiter`)** 与 **累计流量配额 (`Quota`，支持实时进度条查看与一键在线清零)**。
- **TLS 证书中心**：点击 **「+ 一键签发自签 TLS 证书」** 即可纯图形化生成 X.509 证书，无需手动执行 `openssl` 命令。

### 5. 一键开启 Windows 系统全局代理
- 在左侧边栏底部、仪表盘右上角或系统托盘右键菜单中打开 **「Windows 系统代理」** 开关，即可让浏览器与系统应用立即走 GOST 代理；停止引擎或退出软件时自动恢复原状，绝不残留断网配置。
