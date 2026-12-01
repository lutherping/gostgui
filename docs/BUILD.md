# GOST Manager 编译与打包说明 (Windows 10/11 x64)

## 一、编译环境依赖（仅开发编译需要，运行最终 EXE 无需安装）

| 工具 | 版本要求 | 说明 |
|---|---|---|
| 操作系统 | Windows 10 / 11 x64 | 目标运行与构建平台 |
| Go | Go 1.24+（推荐 1.26+） | 纯 Go 编译，SQLite 使用纯 Go 驱动无 CGO 依赖 |
| Node.js | Node.js 18+ / 22+ | 用于编译 Vue 3 + TypeScript 前端资源 |
| Wails CLI | Wails v2 (`v2.10+`) | `go install github.com/wailsapp/wails/v2/cmd/wails@latest` |
| WebView2 | Windows 10/11 系统自带 | Wails v2 桌面渲染运行时 |

---

## 二、国内网络加速配置（可选）

```powershell
go env -w GOPROXY=https://goproxy.cn,direct
npm config set registry https://registry.npmmirror.com
```

---

## 三、开发调试与测试命令

### 1. 运行后端与真实多级代理链集成测试

项目内置完整自动化集成测试（自动在本地启动真实 SOCKS5、OpenSSH、HTTP CONNECT、HTTPS CONNECT 代理服务与目标站点，驱动内置 `gost.exe` 验证单跳与 `SOCKS5 → SSH → HTTP CONNECT` 三级混合协议链转发、SSH 端口转发受限诊断及 Windows DPAPI 凭据保护）：

```powershell
cd e:\bysj\gostgui
go test -v ./backend/...
```

### 2. 前端类型检查与独立构建验证

```powershell
cd e:\bysj\gostgui\frontend
npm install
npm run build
```

### 3. 启动热重载桌面开发模式

```powershell
cd e:\bysj\gostgui
wails dev
```

---

## 四、编译独立单文件 Windows 桌面程序 (`GOST-Manager.exe`)

项目已通过 Go `//go:embed` 将压缩后的锁定版 `gost.exe` (`backend/engine/assets/gost.exe.gz`) 及前端 `dist` 静态资源统一内嵌到单个可执行文件中：

```powershell
cd e:\bysj\gostgui
wails build -clean -platform windows/amd64
```

编译完成后产物位于：

```text
e:\bysj\gostgui\build\bin\GOST-Manager.exe
```

该 `GOST-Manager.exe` 为独立单文件程序：
- **无需安装 Python、Go 或 Node.js**；
- 首次启动时自动校验 SHA-256 并将内置 GOST v3 引擎释放至 `%APPDATA%\GOST-Manager\runtime\gost.exe`。

---

## 五、更换或升级内置 GOST v3 二进制文件（可选）

若后续需升级锁定的 `gost.exe` 版本（位于 `third_party/gost/gost.exe`），在 PowerShell 执行以下命令重新生成内嵌包并重编译即可：

```powershell
$src = "e:\bysj\gostgui\third_party\gost\gost.exe"
$hash = (Get-FileHash -Algorithm SHA256 $src).Hash.ToLower()
Set-Content -NoNewline -Path "e:\bysj\gostgui\backend\engine\assets\gost.sha256" -Value $hash

$inStream = [System.IO.File]::OpenRead($src)
$outStream = [System.IO.File]::Create("e:\bysj\gostgui\backend\engine\assets\gost.exe.gz")
$gzip = New-Object System.IO.Compression.GZipStream($outStream, [System.IO.Compression.CompressionLevel]::Optimal)
$inStream.CopyTo($gzip)
$gzip.Close(); $outStream.Close(); $inStream.Close()

wails build -clean -platform windows/amd64
```
