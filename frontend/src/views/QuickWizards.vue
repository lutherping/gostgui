<template>
  <div class="page-shell">
    <div class="page-header">
      <div class="page-title-group">
        <h1 class="page-title">一键场景向导 Quick Wizards</h1>
        <p class="page-subtitle">
          零命令门槛！选择常见使用场景填写几个关键项即可一键生成配置并立即启动，或直接粘贴任意 GOST 命令自动转为可视化卡片
        </p>
      </div>
    </div>

    <!-- Top Banner: Paste Any GOST CLI Command -> Instant Visual Import & Run -->
    <div class="surface-card cli-magic-card">
      <div class="cm-header">
        <div>
          <div class="cm-title">🪄 命令行秒转可视化（告别敲命令）</div>
          <div class="cm-sub">
            将网上教程或文档里的任意 <code class="mono">gost -L ... -F ...</code> 命令粘贴到下方，系统调用内置引擎无损解析为可视化服务、节点与代理链！
          </div>
        </div>
        <div class="cm-presets">
          <el-tag size="small" class="click-tag" @click="fillSampleCLI(1)">示例：端口转发</el-tag>
          <el-tag size="small" class="click-tag" @click="fillSampleCLI(2)">示例：SS二级链</el-tag>
          <el-tag size="small" class="click-tag" @click="fillSampleCLI(3)">示例：RTCP内网穿透</el-tag>
        </div>
      </div>

      <div class="cm-input-row">
        <el-input
          v-model="cliInput"
          class="mono"
          placeholder='例如：gost -L "socks5://:1080?udp=true" -L "tcp://:8080/192.168.1.100:80" -F "ss://aes-256-gcm:pass123@1.2.3.4:8388"'
        />
        <el-button :loading="convertingCLI" @click="handlePreviewCLI">预览 YAML</el-button>
        <el-button type="primary" :loading="importingCLI" @click="handleImportCLI(false)">
          一键转为可视化配置
        </el-button>
        <el-button type="success" :loading="importingCLI" @click="handleImportCLI(true)">
          导入并立即运行
        </el-button>
      </div>

      <pre v-if="cliPreviewYAML" class="cli-yaml-preview mono">{{ cliPreviewYAML }}</pre>
    </div>

    <!-- 8 One-Click Scenario Cards -->
    <div class="wizard-grid">
      <div
        v-for="w in wizardCards"
        :key="w.id"
        class="surface-card wiz-card"
        @click="openWizard(w.id)"
      >
        <div class="wc-badge" :style="{ background: w.bg, color: w.color }">{{ w.tag }}</div>
        <div class="wc-title">{{ w.title }}</div>
        <div class="wc-desc">{{ w.desc }}</div>
        <div class="wc-foot">
          <span class="mono wc-proto">{{ w.protoHint }}</span>
          <el-button type="primary" size="small" plain>点击配置启用 →</el-button>
        </div>
      </div>
    </div>

    <!-- Interactive Scenario Wizard Dialog -->
    <el-dialog
      v-model="wizVisible"
      :title="activeWizardMeta?.title || '场景向导'"
      width="620px"
      destroy-on-close
    >
      <el-form label-position="top">
        <!-- 1. 搭建加密代理服务端 -->
        <template v-if="activeWiz === 'proxy_server'">
          <div class="grid-2">
            <el-form-item label="代理服务协议">
              <el-select v-model="wizForm.serverProto" style="width: 100%" @change="onServerProtoPreset">
                <el-option label="Auto 智能多协议合一 (HTTP+SOCKS5+Relay同端口)" value="auto+tcp" />
                <el-option label="Shadowsocks (AEAD / SS-2022 加密服务端)" value="ss+tcp" />
                <el-option label="Relay + WSS (抗审查 WebSocket+TLS 隧道服务端)" value="relay+wss" />
                <el-option label="SOCKS5 over TLS (加密 SOCKS5 服务端)" value="socks5+tls" />
                <el-option label="HTTPS CONNECT 加密代理服务端" value="http+tls" />
                <el-option label="SOCKS5 + QUIC (UDP 抗丢包多路复用服务端)" value="socks5+quic" />
              </el-select>
            </el-form-item>
            <el-form-item label="本机监听地址与端口">
              <el-input v-model="wizForm.listenAddr" class="mono" placeholder="0.0.0.0:10808" />
            </el-form-item>
          </div>
          <div class="grid-2">
            <el-form-item v-if="wizForm.serverProto.startsWith('ss')" label="Shadowsocks 加密方式">
              <el-select v-model="wizForm.ssCipher" style="width: 100%">
                <el-option
                  v-for="c in store.catalog.ssCiphers"
                  :key="c.value"
                  :label="c.label"
                  :value="c.value"
                />
              </el-select>
            </el-form-item>
            <el-form-item v-else label="连接用户名 (留空免密)">
              <el-input v-model="wizForm.username" placeholder="如 gostuser" />
            </el-form-item>
            <el-form-item label="连接密码">
              <div class="inline-row">
                <el-input v-model="wizForm.password" placeholder="设置访问密码" />
                <el-button @click="wizForm.password = randomPassword(14)">随机强密码</el-button>
              </div>
            </el-form-item>
          </div>
          <div class="wiz-note">
            提示：选择带 TLS / WSS / QUIC 的加密协议时，系统将<b>自动为您签发并绑定 X.509 证书</b>，无需手动准备证书文件！
          </div>
        </template>

        <!-- 2. 本地 TCP / UDP 端口转发 -->
        <template v-else-if="activeWiz === 'port_forward'">
          <div class="grid-3">
            <el-form-item label="转发协议">
              <el-select v-model="wizForm.fwdProto" style="width: 100%">
                <el-option label="TCP 端口转发" value="tcp" />
                <el-option label="UDP 端口转发" value="udp" />
                <el-option label="TCP + UDP 双栈同时创建" value="both" />
              </el-select>
            </el-form-item>
            <el-form-item label="本地监听端口">
              <el-input v-model="wizForm.listenAddr" class="mono" placeholder=":8000" />
            </el-form-item>
            <el-form-item label="多目标负载策略">
              <el-select v-model="wizForm.strategy" style="width: 100%">
                <el-option label="轮询均衡 (round)" value="round" />
                <el-option label="主备容灾 (fifo)" value="fifo" />
                <el-option label="最少负载 (least)" value="least" />
              </el-select>
            </el-form-item>
          </div>
          <el-form-item label="远程目标地址 IP:Port（多个目标用逗号或换行分隔即可开启负载均衡！）">
            <el-input
              v-model="wizForm.targetsText"
              type="textarea"
              :rows="3"
              class="mono"
              placeholder="例如：192.168.1.20:3389 或多目标：10.0.0.11:80, 10.0.0.12:80"
            />
          </el-form-item>
          <el-form-item label="可选：经过哪条代理链转发？（留空则本机直连目标）">
            <el-select v-model="wizForm.chainId" clearable style="width: 100%">
              <el-option :value="0" label="本机直接转发至目标" />
              <el-option v-for="c in store.chains" :key="c.id" :label="c.name" :value="c.id" />
            </el-select>
          </el-form-item>
        </template>

        <!-- 3. HTTP / HTTPS 反向代理 -->
        <template v-else-if="activeWiz === 'reverse_proxy'">
          <div class="grid-2">
            <el-form-item label="本地反代监听端口">
              <el-input v-model="wizForm.listenAddr" class="mono" placeholder=":8088" />
            </el-form-item>
            <el-form-item label="启用 HTTPS 加密监听">
              <el-switch v-model="wizForm.enableTLS" active-text="自动签发证书开启 HTTPS" />
            </el-form-item>
          </div>
          <div class="grid-2">
            <el-form-item label="后端源站地址 (IP:Port 或 Domain:Port)">
              <el-input v-model="wizForm.targetSingle" class="mono" placeholder="127.0.0.1:3000" />
            </el-form-item>
            <el-form-item label="改写请求 Host 头 (可选)">
              <el-input v-model="wizForm.rewriteHost" class="mono" placeholder="internal.app.local" />
            </el-form-item>
          </div>
        </template>

        <!-- 4. 内网穿透客户端 (RTCP / RUDP) -->
        <template v-else-if="activeWiz === 'intranet_client'">
          <div class="wiz-note" style="margin-bottom: 12px">
            将本机内网服务（如远程桌面 <code class="mono">127.0.0.1:3389</code>、Web 站点、NAS、SSH）通过一台公网 Relay 或 OpenSSH 服务器暴露到公网端口！
          </div>
          <div class="grid-3">
            <el-form-item label="穿透类型">
              <el-select v-model="wizForm.rtcpType" style="width: 100%">
                <el-option label="RTCP (暴露内网 TCP 服务)" value="rtcp" />
                <el-option label="RUDP (暴露内网 UDP 服务)" value="rudp" />
              </el-select>
            </el-form-item>
            <el-form-item label="公网服务器暴露端口">
              <el-input v-model="wizForm.listenAddr" class="mono" placeholder=":13389" />
            </el-form-item>
            <el-form-item label="本机/内网目标地址">
              <el-input v-model="wizForm.targetSingle" class="mono" placeholder="127.0.0.1:3389" />
            </el-form-item>
          </div>
          <el-divider content-position="left">公网中继服务器信息（也可以在「服务与转发」中直接绑定已有代理链）</el-divider>
          <div class="grid-3">
            <el-form-item label="公网服务器协议">
              <el-select v-model="wizForm.relayProto" style="width: 100%">
                <el-option label="GOST Relay+TLS 服务端" value="relay" />
                <el-option label="标准 Linux OpenSSH (22)" value="ssh" />
              </el-select>
            </el-form-item>
            <el-form-item label="公网服务器 IP / 域名">
              <el-input v-model="wizForm.remoteHost" class="mono" placeholder="203.0.113.88" />
            </el-form-item>
            <el-form-item label="公网服务器连接端口">
              <el-input-number v-model="wizForm.remotePort" :min="1" :max="65535" style="width: 100%" />
            </el-form-item>
          </div>
          <div class="grid-2">
            <el-form-item label="公网中继账号 (SSH必填)">
              <el-input v-model="wizForm.username" placeholder="root / relayuser" />
            </el-form-item>
            <el-form-item label="公网中继密码">
              <el-input v-model="wizForm.password" type="password" show-password placeholder="输入密码" />
            </el-form-item>
          </div>
        </template>

        <!-- 5. 内网穿透公网服务端 (Relay Bind Server) -->
        <template v-else-if="activeWiz === 'intranet_server'">
          <div class="wiz-note" style="margin-bottom: 12px">
            部署在拥有公网 IP 的服务器上：自动开启 <code class="mono">relay+tls</code> 并启用 <code class="mono">bind=true</code>，允许您的内网电脑随时通过「内网穿透客户端」将端口映射过来！
          </div>
          <div class="grid-2">
            <el-form-item label="服务端监听端口">
              <el-input v-model="wizForm.listenAddr" class="mono" placeholder="0.0.0.0:9443" />
            </el-form-item>
            <el-form-item label="接入认证账号">
              <el-input v-model="wizForm.username" placeholder="tunneladmin" />
            </el-form-item>
          </div>
          <el-form-item label="接入认证强密码">
            <div class="inline-row">
              <el-input v-model="wizForm.password" />
              <el-button @click="wizForm.password = randomPassword(16)">重新随机生成</el-button>
            </div>
          </el-form-item>
        </template>

        <!-- 6. 本地文件夹 HTTP 文件共享 / WebDAV -->
        <template v-else-if="activeWiz === 'file_server'">
          <el-form-item label="选择要共享的本地文件夹 *" required>
            <div class="inline-row">
              <el-input v-model="wizForm.fileDir" class="mono" placeholder="点击右侧按钮选择目录..." />
              <el-button type="primary" @click="browseDir">选择文件夹...</el-button>
            </div>
          </el-form-item>
          <div class="grid-2">
            <el-form-item label="HTTP 访问监听端口">
              <el-input v-model="wizForm.listenAddr" class="mono" placeholder="0.0.0.0:8090" />
            </el-form-item>
            <el-form-item label="允许上传修改文件 (WebDAV/PUT)">
              <el-switch v-model="wizForm.fileUpload" active-text="允许上传" />
            </el-form-item>
          </div>
          <div class="grid-2">
            <el-form-item label="访问保护账号 (留空则免密公开)">
              <el-input v-model="wizForm.username" placeholder="可选账号" />
            </el-form-item>
            <el-form-item label="访问保护密码">
              <el-input v-model="wizForm.password" type="password" show-password placeholder="可选密码" />
            </el-form-item>
          </div>
        </template>

        <!-- 7. 防污染加密 DNS 服务器 -->
        <template v-else-if="activeWiz === 'dns_server'">
          <div class="grid-2">
            <el-form-item label="本地 DNS 监听地址 (5353免管理员，53可做系统DNS)">
              <el-input v-model="wizForm.listenAddr" class="mono" placeholder="127.0.0.1:5353" />
            </el-form-item>
            <el-form-item label="通过代理链查询上游 DNS (防污染)">
              <el-select v-model="wizForm.chainId" clearable style="width: 100%">
                <el-option :value="0" label="直接请求加密 DoH/DoT 上游" />
                <el-option v-for="c in store.chains" :key="c.id" :label="c.name" :value="c.id" />
              </el-select>
            </el-form-item>
          </div>
          <el-form-item label="加密上游 DNS 服务器 (支持 https:// DoH 与 tls:// DoT)">
            <el-input
              v-model="wizForm.dnsUpstreams"
              class="mono"
              placeholder="https://dns.alidns.com/dns-query,https://1.1.1.1/dns-query"
            />
          </el-form-item>
        </template>

        <!-- 8. 国内直连 + 局域网绕过智能分流预设 -->
        <template v-else-if="activeWiz === 'smart_bypass'">
          <div class="wiz-note">
            一键生成全套<b>「局域网私有网段 + 常见 `.cn` 域名直连分流规则 (Bypass)」</b>、<b>「防污染解析器 (Resolver)」</b>以及<b>「单 IP 带宽限速保护器」</b>，创建后可在任意代理链或服务中直接勾选使用！
          </div>
        </template>
      </el-form>

      <template #footer>
        <el-button @click="wizVisible = false">取消</el-button>
        <el-button type="primary" :loading="wizSubmitting" @click="submitWizard(false)">
          仅创建配置
        </el-button>
        <el-button type="success" :loading="wizSubmitting" @click="submitWizard(true)">
          ⚡ 一键创建并立即运行
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'

import { useAppStore } from '../stores/appStore'
import { BackendAPI } from '../utils/api'
import { randomPassword } from '../utils/format'

const store = useAppStore()
const router = useRouter()

const cliInput = ref('')
const cliPreviewYAML = ref('')
const convertingCLI = ref(false)
const importingCLI = ref(false)

const wizVisible = ref(false)
const activeWiz = ref('')
const wizSubmitting = ref(false)

const wizForm = reactive({
  serverProto: 'auto+tcp',
  ssCipher: 'aes-256-gcm',
  listenAddr: '0.0.0.0:10808',
  username: '',
  password: randomPassword(12),
  fwdProto: 'tcp',
  strategy: 'round',
  targetsText: '',
  targetSingle: '127.0.0.1:3389',
  rewriteHost: '',
  enableTLS: false,
  chainId: 0,
  rtcpType: 'rtcp',
  relayProto: 'relay',
  remoteHost: '',
  remotePort: 9443,
  fileDir: '',
  fileUpload: false,
  dnsUpstreams: 'https://dns.alidns.com/dns-query,https://1.1.1.1/dns-query',
})

const wizardCards = [
  {
    id: 'proxy_server',
    tag: '代理服务端',
    color: '#60a5fa',
    bg: 'rgba(59,130,246,0.16)',
    title: '搭建全协议 / 加密代理服务器',
    desc: '一键开启 Auto多协议合一、Shadowsocks、Relay+WSS、SOCKS5+TLS、HTTPS 或 QUIC 代理服务端，自动签发证书。',
    protoHint: 'auto / ss / relay+wss / quic',
  },
  {
    id: 'port_forward',
    tag: '端口转发',
    color: '#34d399',
    bg: 'rgba(16,185,129,0.16)',
    title: 'TCP / UDP 端口转发与负载均衡',
    desc: '将本机端口高速转发至单个或多个远程服务器 IP:Port，支持轮询均衡与主备自动故障转移。',
    protoHint: 'tcp / udp + forwarder',
  },
  {
    id: 'reverse_proxy',
    tag: '反向代理',
    color: '#22d3ee',
    bg: 'rgba(6,182,212,0.16)',
    title: 'HTTP / HTTPS 站点反向代理',
    desc: '代理内网 Web 应用，支持自动签发 HTTPS 证书与自定义改写后端 Host 请求头。',
    protoHint: 'http / http+tls',
  },
  {
    id: 'intranet_client',
    tag: '内网穿透 · 客户端',
    color: '#f472b6',
    bg: 'rgba(236,72,153,0.16)',
    title: '内网服务穿透暴露到公网 (RTCP/RUDP)',
    desc: '无需公网 IP，将本机 3389 远程桌面、NAS 或本地开发端口映射到公网 Relay / SSH 服务器。',
    protoHint: 'rtcp / rudp -> relay/sshd',
  },
  {
    id: 'intranet_server',
    tag: '内网穿透 · 服务端',
    color: '#c084fc',
    bg: 'rgba(168,85,247,0.16)',
    title: '部署公网 Relay 穿透中继服务端',
    desc: '在公网机器上一键开启加密 Relay 服务并激活 bind 权限，供任意内网穿透客户端安全连接。',
    protoHint: 'relay+tls (bind=true)',
  },
  {
    id: 'file_server',
    tag: '文件共享',
    color: '#fbbf24',
    bg: 'rgba(245,158,11,0.16)',
    title: '本地文件夹秒变 HTTP 下载站 / WebDAV',
    desc: '点选任意本地文件夹即可通过浏览器浏览下载或上传文件，支持账号密码访问保护。',
    protoHint: 'file:// (HTTP / WebDAV)',
  },
  {
    id: 'dns_server',
    tag: '加密 DNS',
    color: '#818cf8',
    bg: 'rgba(99,102,241,0.16)',
    title: '防污染 DoH / DoT 本地 DNS 服务器',
    desc: '在本地提供高速 DNS 解析与缓存，自动转发至加密 DoH/DoT 上游或经代理链安全查询。',
    protoHint: 'dns -> DoH / DoT',
  },
  {
    id: 'smart_bypass',
    tag: '分流与限流预设',
    color: '#2dd4bf',
    bg: 'rgba(20,184,166,0.16)',
    title: '一键生成局域网/国内分流与限速套件',
    desc: '自动在治理中心创建「局域网与 .cn 直连绕过规则」「加密 DNS 解析器」与「单 IP 限速模板」。',
    protoHint: 'bypass / resolver / limiter',
  },
]

const activeWizardMeta = computed(() => wizardCards.find((x) => x.id === activeWiz.value))

function fillSampleCLI(idx: number) {
  cliPreviewYAML.value = ''
  if (idx === 1) {
    cliInput.value = 'gost -L "tcp://127.0.0.1:18000/example.com:80"'
  } else if (idx === 2) {
    cliInput.value = 'gost -L "socks5://127.0.0.1:11080?udp=true" -F "ss://aes-256-gcm:pass123@203.0.113.10:8388" -F "http://203.0.113.20:8080"'
  } else {
    cliInput.value = 'gost -L "rtcp://:23389/127.0.0.1:3389" -F "relay+tls://admin:secret@203.0.113.50:9443"'
  }
}

async function handlePreviewCLI() {
  if (!cliInput.value.trim()) {
    ElMessage.warning('请先粘贴或输入 gost 命令')
    return
  }
  convertingCLI.value = true
  try {
    cliPreviewYAML.value = await BackendAPI.convertCLIToYAML(cliInput.value)
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  } finally {
    convertingCLI.value = false
  }
}

async function handleImportCLI(runNow: boolean) {
  if (!cliInput.value.trim()) {
    ElMessage.warning('请先粘贴或输入 gost 命令')
    return
  }
  importingCLI.value = true
  try {
    const res = await BackendAPI.importCLICommand(cliInput.value, '')
    await store.refreshWorkspaceAll()
    ElMessage.success(
      `导入成功：新增 ${res.importedServices} 个服务、${res.importedChains} 条代理链、${res.importedNodes} 个节点！`
    )
    if (runNow) {
      await store.startProxy(res.primaryChain?.id || 0)
      ElMessage.success('已立即启动 GOST 引擎运行导入的功能！')
    }
    cliPreviewYAML.value = ''
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  } finally {
    importingCLI.value = false
  }
}

function openWizard(id: string) {
  activeWiz.value = id
  wizForm.password = randomPassword(12)
  if (id === 'proxy_server') {
    wizForm.serverProto = 'auto+tcp'
    wizForm.listenAddr = '0.0.0.0:10808'
    wizForm.username = ''
  } else if (id === 'port_forward') {
    wizForm.listenAddr = ':8000'
    wizForm.targetsText = ''
  } else if (id === 'reverse_proxy') {
    wizForm.listenAddr = ':8088'
    wizForm.targetSingle = '127.0.0.1:3000'
  } else if (id === 'intranet_client') {
    wizForm.listenAddr = ':13389'
    wizForm.targetSingle = '127.0.0.1:3389'
    wizForm.remotePort = 9443
  } else if (id === 'intranet_server') {
    wizForm.listenAddr = '0.0.0.0:9443'
    wizForm.username = 'relayadmin'
  } else if (id === 'file_server') {
    wizForm.listenAddr = '0.0.0.0:8090'
    wizForm.username = ''
    wizForm.password = ''
  } else if (id === 'dns_server') {
    wizForm.listenAddr = '127.0.0.1:5353'
  }
  wizVisible.value = true
}

function onServerProtoPreset(v: string) {
  if (v === 'ss+tcp') wizForm.listenAddr = '0.0.0.0:8388'
  else if (v === 'relay+wss') wizForm.listenAddr = '0.0.0.0:9443'
  else wizForm.listenAddr = '0.0.0.0:10808'
}

async function browseDir() {
  const d = await BackendAPI.selectDirectory('选择要共享的文件夹')
  if (d) wizForm.fileDir = d
}

async function ensureQuickCert(label: string): Promise<number> {
  if (store.certificates.length > 0) {
    return store.certificates[0].id
  }
  const c = await BackendAPI.generateCertificate({
    name: `向导证书-${label}`,
    commonName: 'gost.local',
    organization: 'GOST Studio',
    dnsNames: ['localhost', 'gost.local'],
    ipAddresses: ['127.0.0.1'],
    validDays: 3650,
    isCa: false,
    keyType: 'ecdsa',
    remark: '场景向导自动签发',
  })
  await store.refreshCertificates()
  return c.id
}

async function submitWizard(startImmediately: boolean) {
  wizSubmitting.value = true
  const tag = Date.now().toString().slice(-4)
  try {
    if (activeWiz.value === 'proxy_server') {
      const [hType, lType] = wizForm.serverProto.split('+')
      const needsTLS = ['tls', 'wss', 'quic', 'http2', 'http3'].includes(lType)
      const certId = needsTLS ? await ensureQuickCert(tag) : 0
      await BackendAPI.createGostService({
        name: `${hType}-server-${tag}`,
        category: 'proxy_server',
        description: `一键向导创建的 ${wizForm.serverProto.toUpperCase()} 代理服务端`,
        enabled: true,
        addr: wizForm.listenAddr,
        handlerType: hType,
        listenerType: lType,
        chainId: 0,
        authUsername: hType === 'ss' ? '' : wizForm.username,
        authPassword: wizForm.password,
        ssCipher: wizForm.ssCipher,
        tlsMode: needsTLS ? 'cert_id' : 'none',
        certId,
        transportPath: lType === 'wss' ? '/ws' : '',
        enableStats: true,
        enableUdp: true,
        enableBind: hType === 'relay',
        forwardTargets: [],
      })
    } else if (activeWiz.value === 'port_forward') {
      const rawTargets = wizForm.targetsText
        .split(/[\n,]+/)
        .map((s) => s.trim())
        .filter(Boolean)
      if (rawTargets.length === 0) {
        ElMessage.warning('请填写至少一个远程目标地址 IP:Port')
        return
      }
      const protos = wizForm.fwdProto === 'both' ? ['tcp', 'udp'] : [wizForm.fwdProto]
      for (const p of protos) {
        await BackendAPI.createGostService({
          name: `${p}-forward-${tag}`,
          category: 'port_forward',
          description: `转发至 ${rawTargets.join(', ')}`,
          enabled: true,
          addr: wizForm.listenAddr,
          handlerType: p,
          listenerType: p,
          chainId: wizForm.chainId || 0,
          enableStats: true,
          enableUdp: true,
          enableBind: false,
          forwardStrategy: wizForm.strategy,
          forwardTargets: rawTargets.map((addr, idx) => ({
            name: `target-${idx + 1}`,
            addr,
            network: p,
          })),
        })
      }
    } else if (activeWiz.value === 'reverse_proxy') {
      if (!wizForm.targetSingle.trim()) {
        ElMessage.warning('请填写后端源站地址')
        return
      }
      const certId = wizForm.enableTLS ? await ensureQuickCert(tag) : 0
      await BackendAPI.createGostService({
        name: `web-revproxy-${tag}`,
        category: 'port_forward',
        description: `HTTP 反代至 ${wizForm.targetSingle}`,
        enabled: true,
        addr: wizForm.listenAddr,
        handlerType: 'http',
        listenerType: wizForm.enableTLS ? 'tls' : 'tcp',
        chainId: 0,
        tlsMode: wizForm.enableTLS ? 'cert_id' : 'none',
        certId,
        enableStats: true,
        enableUdp: false,
        enableBind: false,
        forwardTargets: [
          {
            name: 'origin-1',
            addr: wizForm.targetSingle.trim(),
            network: 'tcp',
            httpHost: wizForm.rewriteHost.trim(),
          },
        ],
      })
    } else if (activeWiz.value === 'intranet_client') {
      if (!wizForm.remoteHost.trim() || !wizForm.targetSingle.trim()) {
        ElMessage.warning('请填写公网中继服务器地址与本机内网目标地址')
        return
      }
      const node = await BackendAPI.addNode({
        name: `穿透公网节点-${wizForm.remoteHost}`,
        protocol: wizForm.relayProto === 'ssh' ? 'ssh' : 'relay',
        sshMode: 'sshd',
        host: wizForm.remoteHost.trim(),
        port: wizForm.remotePort,
        username: wizForm.username.trim(),
        password: wizForm.password,
        privateKey: '',
        passphrase: '',
        hostKey: '',
        tlsServerName: '',
        skipVerify: true,
        remark: '内网穿透向导自动创建',
      })
      const chain = await BackendAPI.createProxyChain({
        name: `穿透隧道链-${tag}`,
        description: '供 RTCP/RUDP 内网穿透绑定使用',
        localProtocol: 'none',
        localHost: '127.0.0.1',
        localPort: 1080,
        httpHost: '127.0.0.1',
        httpPort: 8080,
        enableSocks5: false,
        enableHttp: false,
        isDefault: false,
        nodeIds: [node.id],
      })
      await BackendAPI.createGostService({
        name: `${wizForm.rtcpType}-expose-${tag}`,
        category: 'reverse_tunnel',
        description: `公网 ${wizForm.listenAddr} -> 内网 ${wizForm.targetSingle}`,
        enabled: true,
        addr: wizForm.listenAddr,
        handlerType: wizForm.rtcpType,
        listenerType: wizForm.rtcpType,
        chainId: chain.id,
        enableStats: true,
        enableUdp: true,
        enableBind: false,
        forwardTargets: [
          {
            name: 'local-target',
            addr: wizForm.targetSingle.trim(),
            network: wizForm.rtcpType === 'rudp' ? 'udp' : 'tcp',
          },
        ],
      })
    } else if (activeWiz.value === 'intranet_server') {
      const certId = await ensureQuickCert(tag)
      await BackendAPI.createGostService({
        name: `relay-bind-hub-${tag}`,
        category: 'reverse_tunnel',
        description: '公网内网穿透服务端 (已启用 bind=true)',
        enabled: true,
        addr: wizForm.listenAddr,
        handlerType: 'relay',
        listenerType: 'tls',
        chainId: 0,
        authUsername: wizForm.username,
        authPassword: wizForm.password,
        tlsMode: 'cert_id',
        certId,
        enableStats: true,
        enableUdp: true,
        enableBind: true,
        forwardTargets: [],
      })
    } else if (activeWiz.value === 'file_server') {
      if (!wizForm.fileDir.trim()) {
        ElMessage.warning('请先选择要共享的本地文件夹')
        return
      }
      await BackendAPI.createGostService({
        name: `file-share-${tag}`,
        category: 'local_utility',
        description: `共享目录: ${wizForm.fileDir}`,
        enabled: true,
        addr: wizForm.listenAddr,
        handlerType: 'file',
        listenerType: 'tcp',
        chainId: 0,
        authUsername: wizForm.username,
        authPassword: wizForm.password,
        fileDir: wizForm.fileDir.trim(),
        fileEnableUpload: wizForm.fileUpload,
        enableStats: true,
        enableUdp: false,
        enableBind: false,
        forwardTargets: [],
      })
    } else if (activeWiz.value === 'dns_server') {
      await BackendAPI.createGostService({
        name: `doh-dns-${tag}`,
        category: 'local_utility',
        description: '防污染加密 DNS 服务',
        enabled: true,
        addr: wizForm.listenAddr,
        handlerType: 'dns',
        listenerType: 'dns',
        chainId: wizForm.chainId || 0,
        dnsUpstreams: wizForm.dnsUpstreams,
        dnsTtl: '5m',
        enableStats: true,
        enableUdp: true,
        enableBind: false,
        forwardTargets: [],
      })
    } else if (activeWiz.value === 'smart_bypass') {
      await BackendAPI.saveGovernance({
        kind: 'bypass',
        name: `cn-lan-direct-${tag}`,
        description: '局域网私有地址与 .cn 域名直连绕过规则',
        enabled: true,
        configJson: JSON.stringify({
          whitelist: false,
          matchers: [
            '127.0.0.0/8',
            '10.0.0.0/8',
            '172.16.0.0/12',
            '192.168.0.0/16',
            'localhost',
            '*.local',
            '*.cn',
            '*.baidu.com',
            '*.qq.com',
            '*.taobao.com',
            '*.bilibili.com',
          ],
        }),
      })
      await BackendAPI.saveGovernance({
        kind: 'resolver',
        name: `secure-doh-${tag}`,
        description: '阿里 + Cloudflare 双栈加密 DoH 解析器',
        enabled: true,
        configJson: JSON.stringify({
          nameservers: [
            { addr: 'https://dns.alidns.com/dns-query', prefer: 'ipv4', ttl: '5m' },
            { addr: 'https://1.1.1.1/dns-query', prefer: 'ipv4', ttl: '5m' },
          ],
        }),
      })
      await BackendAPI.saveGovernance({
        kind: 'limiter',
        name: `per-ip-10mb-${tag}`,
        description: '总带宽 50MB/s，单客户端 IP 限速 10MB/s',
        enabled: true,
        configJson: JSON.stringify({
          limits: ['$ 50MB 50MB', '$$ 10MB 10MB'],
        }),
      })
      await store.refreshGovernance()
      wizVisible.value = false
      ElMessage.success('已一键生成分流绕过、安全 DNS 与限速套件！')
      router.push('/governance')
      return
    }

    await store.refreshWorkspaceAll()
    wizVisible.value = false

    if (startImmediately) {
      await store.startProxy(0)
      ElMessage.success('场景服务已创建并成功启动运行！')
    } else {
      ElMessage.success('场景服务已创建，可在「服务与转发」中随时查看或调整')
    }
    router.push('/services')
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  } finally {
    wizSubmitting.value = false
  }
}
</script>

<style scoped>
.cli-magic-card {
  border-color: rgba(99, 102, 241, 0.4);
  background: linear-gradient(135deg, rgba(30, 41, 59, 0.94) 0%, rgba(17, 24, 39, 0.96) 100%);
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.cm-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px;
}

.cm-title {
  font-size: 15.5px;
  font-weight: 700;
  color: #f8fafc;
}

.cm-sub {
  font-size: 12.5px;
  color: var(--text-secondary);
  margin-top: 4px;
}

.cm-presets {
  display: flex;
  gap: 8px;
}

.click-tag {
  cursor: pointer;
}

.cm-input-row {
  display: flex;
  gap: 8px;
}

.cli-yaml-preview {
  margin: 0;
  padding: 10px 12px;
  background: #0b1019;
  border: 1px solid #243247;
  border-radius: 8px;
  font-size: 12px;
  max-height: 190px;
  overflow-y: auto;
  color: #93c5fd;
}

.wizard-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(290px, 1fr));
  gap: 14px;
}

.wiz-card {
  cursor: pointer;
  display: flex;
  flex-direction: column;
  gap: 9px;
  transition: transform 0.16s ease, border-color 0.16s ease;
}

.wiz-card:hover {
  transform: translateY(-2px);
  border-color: #3b82f6;
}

.wc-badge {
  align-self: flex-start;
  font-size: 11px;
  font-weight: 700;
  padding: 2px 9px;
  border-radius: 6px;
}

.wc-title {
  font-size: 15px;
  font-weight: 700;
  color: #f8fafc;
}

.wc-desc {
  font-size: 12.5px;
  color: var(--text-secondary);
  line-height: 1.5;
  flex: 1;
}

.wc-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding-top: 8px;
  border-top: 1px solid rgba(148, 163, 184, 0.1);
}

.wc-proto {
  font-size: 11px;
  color: #94a3b8;
}

.grid-2 {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}

.grid-3 {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
}

.inline-row {
  display: flex;
  gap: 8px;
  width: 100%;
}

.wiz-note {
  background: rgba(59, 130, 246, 0.1);
  border: 1px solid rgba(59, 130, 246, 0.28);
  border-radius: 8px;
  padding: 10px 12px;
  font-size: 12.5px;
  color: #cbd5e1;
  line-height: 1.5;
}
</style>
