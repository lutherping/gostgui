<template>
  <el-dialog
    :model-value="visible"
    :title="isEdit ? `编辑 GOST 服务 — ${form.name}` : '新建全协议服务 / 端口转发 / 穿透映射'"
    width="760px"
    top="5vh"
    destroy-on-close
    @update:model-value="$emit('update:visible', $event)"
  >
    <el-form label-position="top" :model="form" class="svc-form">
      <el-tabs v-model="activeTab">
        <!-- Tab 1: 核心协议与监听配置 -->
        <el-tab-pane label="1. 核心协议与监听" name="basic">
          <div class="grid-3">
            <el-form-item label="服务名称 *" required>
              <el-input v-model="form.name" placeholder="例如：本机多协议代理 / Web端口转发" />
            </el-form-item>

            <el-form-item label="功能归类">
              <el-select v-model="form.category" style="width: 100%">
                <el-option label="代理服务端 (SOCKS5/HTTP/SS/Relay/Auto)" value="proxy_server" />
                <el-option label="端口转发与反向代理 (TCP/UDP/HTTP反代)" value="port_forward" />
                <el-option label="内网穿透与远程映射 (RTCP/RUDP/Tunnel)" value="reverse_tunnel" />
                <el-option label="本地工具与透明代理 (文件共享/DNS/TUN)" value="local_utility" />
              </el-select>
            </el-form-item>

            <el-form-item label="监听地址与端口 *" required>
              <el-input
                v-model="form.addr"
                class="mono"
                placeholder="如 :1080 或 127.0.0.1:8080 (TUN填 :0)"
              />
            </el-form-item>
          </div>

          <div class="grid-2">
            <el-form-item label="业务处理器 (Handler — 决定这个端口提供什么功能) *" required>
              <el-select
                v-model="form.handlerType"
                filterable
                style="width: 100%"
                @change="onHandlerChange"
              >
                <el-option-group
                  v-for="(items, grp) in groupedHandlers"
                  :key="grp"
                  :label="String(grp)"
                >
                  <el-option
                    v-for="it in items"
                    :key="it.value"
                    :label="it.label"
                    :value="it.value"
                  />
                </el-option-group>
              </el-select>
              <div v-if="currentHandlerDesc" class="field-tip">{{ currentHandlerDesc }}</div>
            </el-form-item>

            <el-form-item label="底层传输监听器 (Listener — 决定底层用什么协议承载) *" required>
              <el-select v-model="form.listenerType" filterable style="width: 100%">
                <el-option-group
                  v-for="(items, grp) in groupedListeners"
                  :key="grp"
                  :label="String(grp)"
                >
                  <el-option
                    v-for="it in items"
                    :key="it.value"
                    :label="it.label"
                    :value="it.value"
                  />
                </el-option-group>
              </el-select>
              <div v-if="currentListenerDesc" class="field-tip">{{ currentListenerDesc }}</div>
            </el-form-item>
          </div>

          <div class="grid-2">
            <el-form-item label="上游转发代理链 (可选 — 让此服务流量走代理链出站，或为 RTCP/RUDP 指定公网中继节点)">
              <el-select v-model="form.chainId" clearable style="width: 100%">
                <el-option :value="0" label="不绑定代理链 (本机直接出站 / 直连目标)" />
                <el-option
                  v-for="ch in store.chains"
                  :key="ch.id"
                  :label="`${ch.name} (${ch.hops.length}跳)`"
                  :value="ch.id"
                />
              </el-select>
            </el-form-item>

            <el-form-item label="服务描述 / 备注">
              <el-input v-model="form.description" placeholder="用途说明（如：暴露本机3389远程桌面）" />
            </el-form-item>
          </div>

          <!-- Context-Specific Panels -->
          <!-- Shadowsocks Panel -->
          <div v-if="form.handlerType === 'ss' || form.handlerType === 'ssu'" class="ctx-panel amber">
            <div class="ctx-title">Shadowsocks 加密参数配置</div>
            <div class="grid-2">
              <el-form-item label="加密算法 (Cipher)">
                <el-select v-model="form.ssCipher" style="width: 100%">
                  <el-option
                    v-for="c in store.catalog.ssCiphers"
                    :key="c.value"
                    :label="c.label"
                    :value="c.value"
                  />
                </el-select>
              </el-form-item>
              <el-form-item label="连接密码 (DPAPI 加密保存)">
                <div class="inline-row">
                  <el-input
                    v-model="form.authPassword"
                    type="password"
                    show-password
                    :placeholder="isEdit && editingService?.hasPassword ? '已保存，留空不变' : '输入 SS 密码'"
                  />
                  <el-button @click="form.authPassword = randomPassword(16)">随机生成</el-button>
                </div>
              </el-form-item>
            </div>
          </div>

          <!-- SOCKS5 / Relay / Auto Options -->
          <div
            v-if="['socks5', 'auto', 'relay'].includes(form.handlerType)"
            class="ctx-panel blue"
          >
            <div class="ctx-title">代理与隧道扩展能力</div>
            <div class="switch-row">
              <el-switch
                v-if="form.handlerType !== 'relay'"
                v-model="form.enableUdp"
                active-text="开启 UDP 转发支持 (UDP Associate)"
              />
              <el-switch
                v-model="form.enableBind"
                active-text="允许远程端口绑定 (bind=true，供内网穿透 rtcp/rudp 客户端接入)"
              />
            </div>
          </div>

          <!-- File Server Panel -->
          <div v-if="form.handlerType === 'file'" class="ctx-panel emerald">
            <div class="ctx-title">HTTP 静态文件共享 / WebDAV 目录设置</div>
            <div class="grid-host">
              <el-form-item label="要共享的本地文件夹路径 *" required>
                <div class="inline-row">
                  <el-input v-model="form.fileDir" class="mono" placeholder="选择本地目录，如 D:\Share" />
                  <el-button type="primary" plain @click="pickShareFolder">浏览文件夹...</el-button>
                </div>
              </el-form-item>
              <el-form-item label="写入权限">
                <el-switch v-model="form.fileEnableUpload" active-text="允许上传修改 (PUT/WebDAV)" />
              </el-form-item>
            </div>
          </div>

          <!-- DNS Server Panel -->
          <div v-if="form.handlerType === 'dns'" class="ctx-panel blue">
            <div class="ctx-title">DNS 代理与防污染上游配置</div>
            <div class="preset-chips">
              <span>快速填入上游：</span>
              <el-tag size="small" class="click-tag" @click="form.dnsUpstreams = 'https://1.1.1.1/dns-query,https://8.8.8.8/dns-query'">
                Cloudflare + Google DoH
              </el-tag>
              <el-tag size="small" class="click-tag" @click="form.dnsUpstreams = 'https://dns.alidns.com/dns-query,tls://dot.pub:853'">
                阿里 DoH + 腾讯 DoT
              </el-tag>
              <el-tag size="small" class="click-tag" @click="form.dnsUpstreams = 'udp://223.5.5.5:53,udp://119.29.29.29:53'">
                国内高速 UDP DNS
              </el-tag>
            </div>
            <div class="grid-host">
              <el-form-item label="上游 DNS 服务器列表 (逗号分隔，支持 udp://, tcp://, tls://, https://)">
                <el-input v-model="form.dnsUpstreams" class="mono" placeholder="https://1.1.1.1/dns-query,tls://8.8.8.8:853" />
              </el-form-item>
              <el-form-item label="缓存有效期 (TTL)">
                <el-input v-model="form.dnsTtl" class="mono" placeholder="例如 5m 或 60s" />
              </el-form-item>
            </div>
          </div>

          <!-- TUN / TAP Virtual NIC Panel -->
          <div v-if="['tun', 'tungo', 'tap'].includes(form.handlerType) || ['tun', 'tungo', 'tap'].includes(form.listenerType)" class="ctx-panel purple">
            <div class="ctx-title">TUN / TAP 虚拟网卡透明代理参数 (Windows 运行需管理员权限及 Wintun 驱动)</div>
            <div class="grid-3">
              <el-form-item label="虚拟网卡名称">
                <el-input v-model="form.tunName" placeholder="例如 gost-tun0" />
              </el-form-item>
              <el-form-item label="虚拟网段 CIDR">
                <el-input v-model="form.tunNet" class="mono" placeholder="10.0.85.1/24" />
              </el-form-item>
              <el-form-item label="MTU 大小">
                <el-input-number v-model="form.tunMtu" :min="576" :max="9000" style="width: 100%" />
              </el-form-item>
            </div>
            <div class="grid-3">
              <el-form-item label="虚拟网关 IP (可选)">
                <el-input v-model="form.tunGateway" class="mono" placeholder="10.0.85.1" />
              </el-form-item>
              <el-form-item label="接管路由网段 (逗号分隔 CIDR)">
                <el-input v-model="form.tunRoutes" class="mono" placeholder="例如 192.168.50.0/24 或 0.0.0.0/0" />
              </el-form-item>
              <el-form-item label="网卡 DNS">
                <el-input v-model="form.tunDns" class="mono" placeholder="1.1.1.1,8.8.8.8" />
              </el-form-item>
            </div>
          </div>

          <!-- Tunnel Private Gateway Panel -->
          <div v-if="form.handlerType === 'tunnel'" class="ctx-panel purple">
            <div class="ctx-title">Tunnel 私有反向隧道服务端入口配置</div>
            <div class="grid-3">
              <el-form-item label="外部访客访问入口 (Entrypoint)">
                <el-input v-model="form.tunnelEntrypoint" class="mono" placeholder="例如 :8080" />
              </el-form-item>
              <el-form-item label="关联 Ingress 域名路由表">
                <el-select v-model="form.tunnelIngress" clearable placeholder="可选 Ingress 组件" style="width: 100%">
                  <el-option
                    v-for="ig in govByKind('ingress')"
                    :key="ig.name"
                    :label="ig.name"
                    :value="ig.name"
                  />
                </el-select>
              </el-form-item>
              <el-form-item label="直连隧道模式">
                <el-switch v-model="form.tunnelDirect" active-text="允许按 TunnelID 直接路由" />
              </el-form-item>
            </div>
          </div>

          <!-- WebSocket / gRPC / HTTP2 Path Panel -->
          <div
            v-if="['ws', 'wss', 'mws', 'mwss', 'grpc', 'h2', 'h2c', 'http2', 'pht', 'wt'].includes(form.listenerType)"
            class="ctx-panel blue"
          >
            <div class="ctx-title">WebSocket / gRPC / HTTP 伪装路径设置</div>
            <div class="grid-2">
              <el-form-item label="请求路径 (Path)">
                <el-input v-model="form.transportPath" class="mono" placeholder="/ws" />
              </el-form-item>
              <el-form-item label="匹配域名 (Host / Authority，可选)">
                <el-input v-model="form.transportHost" class="mono" placeholder="example.com" />
              </el-form-item>
            </div>
          </div>
        </el-tab-pane>

        <!-- Tab 2: 转发目标、负载均衡与反向代理重写 -->
        <el-tab-pane
          :label="`2. 转发目标与负载均衡 (${form.forwardTargets.length})`"
          name="forwarder"
        >
          <div class="fwd-header">
            <div class="field-tip">
              适用于 <b>TCP/UDP 端口转发</b>、<b>RTCP/RUDP 内网穿透本地目标</b>、<b>HTTP/SNI 反向代理</b>。添加多个目标即可自动实现负载均衡与故障转移！
            </div>
            <el-button type="primary" size="small" @click="addTarget">+ 添加目标服务器</el-button>
          </div>

          <div v-if="form.forwardTargets.length > 1" class="grid-3" style="margin-top: 10px">
            <el-form-item label="多目标负载均衡策略">
              <el-select v-model="form.forwardStrategy" style="width: 100%">
                <el-option
                  v-for="s in store.catalog.strategies"
                  :key="s.value"
                  :label="s.label"
                  :value="s.value"
                />
              </el-select>
            </el-form-item>
            <el-form-item label="最大失败次数 (MaxFails)">
              <el-input-number v-model="form.forwardMaxFails" :min="1" :max="20" style="width: 100%" />
            </el-form-item>
            <el-form-item label="熔断恢复间隔 (FailTimeout)">
              <el-input v-model="form.forwardFailTimeout" class="mono" placeholder="30s" />
            </el-form-item>
          </div>

          <el-empty
            v-if="form.forwardTargets.length === 0"
            description="暂未配置转发目标（若作为标准代理服务端使用则无需添加转发目标）"
            :image-size="60"
          />

          <div v-else class="target-list">
            <div v-for="(t, idx) in form.forwardTargets" :key="idx" class="target-card">
              <div class="tc-top">
                <span class="mono tc-idx">#{{ idx + 1 }}</span>
                <el-input v-model="t.name" placeholder="目标名称" style="width: 140px" size="small" />
                <el-input
                  v-model="t.addr"
                  class="mono"
                  placeholder="目标地址 IP:Port (如 192.168.1.10:80)"
                  style="flex: 1"
                  size="small"
                />
                <el-select v-model="t.network" style="width: 90px" size="small">
                  <el-option label="TCP" value="tcp" />
                  <el-option label="UDP" value="udp" />
                </el-select>
                <el-button type="danger" link size="small" @click="form.forwardTargets.splice(idx, 1)">
                  移除
                </el-button>
              </div>

              <div class="tc-adv">
                <el-input
                  v-model="t.httpHost"
                  size="small"
                  placeholder="HTTP反代改写 Host 头 (可选)"
                />
                <el-input
                  v-model="t.matcherRule"
                  size="small"
                  class="mono"
                  placeholder="路由匹配规则如 Host(`a.com`) (可选)"
                />
                <el-select v-model="t.probeType" size="small" clearable placeholder="健康检查探针">
                  <el-option label="无探针" value="" />
                  <el-option label="TCP 端口探针" value="tcp" />
                  <el-option label="HTTP 状态探针" value="http" />
                </el-select>
                <el-input
                  v-if="t.probeType === 'http'"
                  v-model="t.probeHttpPath"
                  size="small"
                  class="mono"
                  placeholder="探针路径 /health"
                />
              </div>
            </div>
          </div>
        </el-tab-pane>

        <!-- Tab 3: 安全认证与 TLS 证书 -->
        <el-tab-pane label="3. 认证与 TLS 证书" name="security">
          <div v-if="form.handlerType !== 'ss' && form.handlerType !== 'ssu'" class="grid-3">
            <el-form-item label="单账号用户名 (可选)">
              <el-input v-model="form.authUsername" placeholder="留空表示无需密码认证" />
            </el-form-item>
            <el-form-item label="单账号密码 (DPAPI 加密)">
              <div class="inline-row">
                <el-input
                  v-model="form.authPassword"
                  type="password"
                  show-password
                  :placeholder="isEdit && editingService?.hasPassword ? '已加密保存，留空不变' : '留空不设密码'"
                />
                <el-button @click="form.authPassword = randomPassword(12)">生成</el-button>
              </div>
            </el-form-item>
            <el-form-item label="或引用多用户认证器 (Auther)">
              <el-select v-model="form.autherName" clearable placeholder="选择已配置的认证器" style="width: 100%">
                <el-option
                  v-for="au in govByKind('auther')"
                  :key="au.name"
                  :label="au.name"
                  :value="au.name"
                />
              </el-select>
            </el-form-item>
          </div>

          <el-divider content-position="left">TLS 加密证书设置 (用于 TLS / WSS / HTTPS / HTTP2 / QUIC / HTTP3)</el-divider>

          <div class="grid-2">
            <el-form-item label="TLS 证书加载方式">
              <el-select v-model="form.tlsMode" style="width: 100%">
                <el-option label="不单独配置 (明文或使用 GOST 内置临时证书)" value="none" />
                <el-option label="GOST 自动按域名签发自签证书" value="auto" />
                <el-option label="选用「证书中心」一键管理的证书 (推荐)" value="cert_id" />
                <el-option label="手动指定本地 .crt / .key 文件路径" value="custom" />
              </el-select>
            </el-form-item>

            <el-form-item v-if="form.tlsMode === 'cert_id'" label="选择托管的 TLS 证书">
              <div class="inline-row">
                <el-select v-model="form.certId" placeholder="请选择证书" style="flex: 1">
                  <el-option
                    v-for="c in store.certificates"
                    :key="c.id"
                    :label="`${c.name} (${c.commonName})`"
                    :value="c.id"
                  />
                </el-select>
                <el-button type="primary" plain @click="quickGenCert">一键签发证书</el-button>
              </div>
            </el-form-item>

            <el-form-item v-if="form.tlsMode === 'auto'" label="证书域名 (CommonName / SNI)">
              <el-input v-model="form.tlsServerName" placeholder="例如 proxy.local 或 127.0.0.1" />
            </el-form-item>
          </div>

          <div v-if="form.tlsMode === 'custom'" class="grid-3">
            <el-form-item label="证书文件 (.crt / .pem)">
              <el-input v-model="form.tlsCertFile" class="mono" placeholder="C:\certs\server.crt" />
            </el-form-item>
            <el-form-item label="私钥文件 (.key)">
              <el-input v-model="form.tlsKeyFile" class="mono" placeholder="C:\certs\server.key" />
            </el-form-item>
            <el-form-item label="CA 根证书 (可选，开启双向 mTLS 校验)">
              <el-input v-model="form.tlsCaFile" class="mono" placeholder="C:\certs\ca.crt" />
            </el-form-item>
          </div>
        </el-tab-pane>

        <!-- Tab 4: 分流、限速、配额与审计绑定 -->
        <el-tab-pane label="4. 分流、限速与配额绑定" name="governance">
          <div class="field-tip" style="margin-bottom: 12px">
            可直接下拉绑定在「分流与治理」页面创建的规则组件，无需手写任何配置名称。
          </div>
          <div class="grid-3">
            <el-form-item label="分流/绕过规则 (Bypass)">
              <el-select v-model="form.bypass" clearable placeholder="不绑定" style="width: 100%">
                <el-option v-for="g in govByKind('bypass')" :key="g.name" :label="g.name" :value="g.name" />
              </el-select>
            </el-form-item>
            <el-form-item label="客户端 IP 准入 (Admission)">
              <el-select v-model="form.admission" clearable placeholder="不绑定" style="width: 100%">
                <el-option v-for="g in govByKind('admission')" :key="g.name" :label="g.name" :value="g.name" />
              </el-select>
            </el-form-item>
            <el-form-item label="自定义 DNS 解析器 (Resolver)">
              <el-select v-model="form.resolver" clearable placeholder="系统默认 DNS" style="width: 100%">
                <el-option v-for="g in govByKind('resolver')" :key="g.name" :label="g.name" :value="g.name" />
              </el-select>
            </el-form-item>
          </div>

          <div class="grid-3">
            <el-form-item label="自定义域名映射 (Hosts)">
              <el-select v-model="form.hosts" clearable placeholder="不绑定" style="width: 100%">
                <el-option v-for="g in govByKind('hosts')" :key="g.name" :label="g.name" :value="g.name" />
              </el-select>
            </el-form-item>
            <el-form-item label="带宽速率限制 (Limiter)">
              <el-select v-model="form.limiter" clearable placeholder="不限速" style="width: 100%">
                <el-option v-for="g in govByKind('limiter')" :key="g.name" :label="g.name" :value="g.name" />
              </el-select>
            </el-form-item>
            <el-form-item label="并发连接数限制 (CLimiter)">
              <el-select v-model="form.climiter" clearable placeholder="不限制" style="width: 100%">
                <el-option v-for="g in govByKind('climiter')" :key="g.name" :label="g.name" :value="g.name" />
              </el-select>
            </el-form-item>
          </div>

          <div class="grid-3">
            <el-form-item label="请求频率限制 (RLimiter)">
              <el-select v-model="form.rlimiter" clearable placeholder="不限制" style="width: 100%">
                <el-option v-for="g in govByKind('rlimiter')" :key="g.name" :label="g.name" :value="g.name" />
              </el-select>
            </el-form-item>
            <el-form-item label="累计流量配额包 (Quota)">
              <el-select v-model="selectedQuotas" multiple clearable placeholder="不限流量额度" style="width: 100%">
                <el-option v-for="g in govByKind('quota')" :key="g.name" :label="g.name" :value="g.name" />
              </el-select>
            </el-form-item>
            <el-form-item label="指定出口网卡名/IP (Interface)">
              <el-input v-model="form.interface" placeholder="留空自动选择网卡" />
            </el-form-item>
          </div>

          <div class="grid-2">
            <el-form-item label="流量审计记录器 (Recorder)">
              <el-select v-model="form.recorderName" clearable placeholder="不记录" style="width: 100%">
                <el-option v-for="g in govByKind('recorder')" :key="g.name" :label="g.name" :value="g.name" />
              </el-select>
            </el-form-item>
            <el-form-item label="缓存后端 (Cache)">
              <el-select v-model="form.cache" clearable placeholder="不启用" style="width: 100%">
                <el-option v-for="g in govByKind('cache')" :key="g.name" :label="g.name" :value="g.name" />
              </el-select>
            </el-form-item>
          </div>
        </el-tab-pane>
      </el-tabs>
    </el-form>

    <template #footer>
      <div class="dlg-footer">
        <el-switch v-model="form.enabled" active-text="保存后立即纳入引擎运行" />
        <div class="dlg-btns">
          <el-button @click="$emit('update:visible', false)">取消</el-button>
          <el-button type="primary" :loading="saving" @click="submitForm">
            {{ isEdit ? '保存服务修改' : '确认创建服务' }}
          </el-button>
        </div>
      </div>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { useAppStore } from '../stores/appStore'
import type { GostServiceDTO, GostServiceInput, ProtocolOptionItem } from '../types'
import { BackendAPI } from '../utils/api'
import { randomPassword } from '../utils/format'

const props = defineProps<{
  visible: boolean
  editingService?: GostServiceDTO | null
}>()

const emit = defineEmits<{
  (e: 'update:visible', val: boolean): void
  (e: 'saved', svc: GostServiceDTO): void
}>()

const store = useAppStore()
const activeTab = ref('basic')
const saving = ref(false)
const selectedQuotas = ref<string[]>([])

const isEdit = computed(() => Boolean(props.editingService?.id))

const defaultForm = (): GostServiceInput => ({
  id: undefined,
  name: '',
  category: 'proxy_server',
  description: '',
  enabled: true,
  addr: ':1080',
  interface: '',
  handlerType: 'auto',
  listenerType: 'tcp',
  chainId: 0,
  retries: 0,
  authUsername: '',
  authPassword: '',
  clearPassword: false,
  ssCipher: 'aes-256-gcm',
  autherName: '',
  tlsMode: 'none',
  certId: 0,
  tlsCertFile: '',
  tlsKeyFile: '',
  tlsCaFile: '',
  tlsServerName: '',
  tlsAlpn: '',
  enableStats: true,
  enableUdp: true,
  enableBind: false,
  fileDir: '',
  fileEnableUpload: false,
  dnsUpstreams: 'https://1.1.1.1/dns-query,https://dns.alidns.com/dns-query',
  dnsTtl: '5m',
  tunName: 'gost-tun0',
  tunNet: '10.0.85.1/24',
  tunMtu: 1420,
  tunGateway: '',
  tunRoutes: '',
  tunDns: '1.1.1.1',
  tunnelEntrypoint: ':8080',
  tunnelIngress: '',
  tunnelDirect: true,
  transportPath: '/ws',
  transportHost: '',
  forwardStrategy: 'round',
  forwardMaxFails: 1,
  forwardFailTimeout: '30s',
  forwardTargets: [],
  admission: '',
  bypass: '',
  resolver: '',
  hosts: '',
  limiter: '',
  climiter: '',
  rlimiter: '',
  quotas: '',
  recorderName: '',
  recorderRecord: 'recorder.service.request',
  cache: '',
  observer: '',
})

const form = reactive<GostServiceInput>(defaultForm())

const groupedHandlers = computed(() => groupOptions(store.catalog.handlers))
const groupedListeners = computed(() => groupOptions(store.catalog.listeners))

const currentHandlerDesc = computed(
  () => store.catalog.handlers.find((h) => h.value === form.handlerType)?.description || ''
)
const currentListenerDesc = computed(
  () => store.catalog.listeners.find((l) => l.value === form.listenerType)?.description || ''
)

function groupOptions(list: ProtocolOptionItem[]) {
  const map: Record<string, ProtocolOptionItem[]> = {}
  for (const item of list) {
    const g = item.group || '其他'
    if (!map[g]) map[g] = []
    map[g].push(item)
  }
  return map
}

function govByKind(kind: string) {
  return store.governance.filter((g) => g.kind === kind)
}

watch(
  () => props.visible,
  (open) => {
    if (!open) return
    activeTab.value = 'basic'
    const s = props.editingService
    if (s) {
      Object.assign(form, defaultForm(), {
        ...s,
        authPassword: '',
        clearPassword: false,
        forwardTargets: s.forwardTargets ? JSON.parse(JSON.stringify(s.forwardTargets)) : [],
      })
      selectedQuotas.value = s.quotas
        ? s.quotas
            .split(',')
            .map((x) => x.trim())
            .filter(Boolean)
        : []
    } else {
      Object.assign(form, defaultForm())
      selectedQuotas.value = []
    }
  }
)

function onHandlerChange(h: string) {
  if (isEdit.value) return
  const meta = store.catalog.handlers.find((x) => x.value === h)
  if (meta?.defaultPort !== undefined) {
    form.addr = meta.defaultPort === 0 ? ':0' : `:${meta.defaultPort}`
  }
  if (h === 'udp' || h === 'ssu') form.listenerType = 'udp'
  else if (h === 'rtcp') {
    form.listenerType = 'rtcp'
    form.category = 'reverse_tunnel'
  } else if (h === 'rudp') {
    form.listenerType = 'rudp'
    form.category = 'reverse_tunnel'
  } else if (h === 'tunnel') {
    form.listenerType = 'tls'
    form.category = 'reverse_tunnel'
  } else if (h === 'tcp') {
    form.listenerType = 'tcp'
    form.category = 'port_forward'
  } else if (h === 'file' || h === 'dns' || h === 'tun' || h === 'tungo' || h === 'tap') {
    form.category = 'local_utility'
    if (h === 'dns') form.listenerType = 'dns'
    else if (h === 'tun' || h === 'tungo' || h === 'tap') form.listenerType = h
    else form.listenerType = 'tcp'
  } else if (h === 'http2') {
    form.listenerType = 'http2'
  } else if (h === 'http3' || h === 'masque') {
    form.listenerType = 'http3'
  }

  if ((h === 'tcp' || h === 'udp' || h === 'rtcp' || h === 'rudp') && form.forwardTargets.length === 0) {
    addTarget()
  }
}

function addTarget() {
  form.forwardTargets.push({
    name: `target-${form.forwardTargets.length + 1}`,
    addr: '',
    network: form.handlerType === 'udp' || form.handlerType === 'rudp' ? 'udp' : 'tcp',
    probeType: '',
  })
}

async function pickShareFolder() {
  try {
    const dir = await BackendAPI.selectDirectory('选择要通过 HTTP 共享的本地文件夹')
    if (dir) form.fileDir = dir
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  }
}

async function quickGenCert() {
  try {
    const cert = await BackendAPI.generateCertificate({
      name: `自动证书-${Date.now().toString().slice(-5)}`,
      commonName: form.tlsServerName || '127.0.0.1',
      organization: 'GOST Studio',
      dnsNames: ['localhost'],
      ipAddresses: ['127.0.0.1'],
      validDays: 3650,
      isCa: false,
      keyType: 'ecdsa',
      remark: '创建服务时一键生成',
    })
    await store.refreshCertificates()
    form.certId = cert.id
    ElMessage.success(`已签发并自动选中证书 [${cert.name}]`)
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  }
}

async function submitForm() {
  if (!form.name.trim()) {
    ElMessage.warning('请输入服务名称')
    return
  }
  form.quotas = selectedQuotas.value.join(',')
  saving.value = true
  try {
    const payload = JSON.parse(JSON.stringify(form)) as GostServiceInput
    const saved = isEdit.value
      ? await BackendAPI.updateGostService(payload)
      : await BackendAPI.createGostService(payload)
    ElMessage.success(isEdit.value ? '服务配置已更新' : '新服务已创建')
    emit('saved', saved)
    emit('update:visible', false)
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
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

.grid-host {
  display: grid;
  grid-template-columns: 2fr 1fr;
  gap: 12px;
}

.inline-row {
  display: flex;
  gap: 8px;
  width: 100%;
}

.field-tip {
  font-size: 11.5px;
  color: var(--text-secondary);
  margin-top: 4px;
  line-height: 1.45;
}

.ctx-panel {
  border-radius: 10px;
  padding: 12px 14px 4px;
  margin-bottom: 12px;
  border: 1px solid var(--border-subtle);
}

.ctx-panel.blue {
  background: rgba(59, 130, 246, 0.07);
  border-color: rgba(59, 130, 246, 0.28);
}

.ctx-panel.amber {
  background: rgba(245, 158, 11, 0.07);
  border-color: rgba(245, 158, 11, 0.28);
}

.ctx-panel.emerald {
  background: rgba(16, 185, 129, 0.07);
  border-color: rgba(16, 185, 129, 0.28);
}

.ctx-panel.purple {
  background: rgba(168, 85, 247, 0.07);
  border-color: rgba(168, 85, 247, 0.28);
}

.ctx-title {
  font-size: 12.5px;
  font-weight: 700;
  color: #e2e8f0;
  margin-bottom: 10px;
}

.switch-row {
  display: flex;
  flex-wrap: wrap;
  gap: 20px;
  padding-bottom: 10px;
}

.preset-chips {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 10px;
  font-size: 12px;
  color: var(--text-secondary);
}

.click-tag {
  cursor: pointer;
}

.fwd-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 10px;
}

.target-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
  max-height: 310px;
  overflow-y: auto;
}

.target-card {
  background: rgba(15, 23, 42, 0.7);
  border: 1px solid var(--border-subtle);
  border-radius: 10px;
  padding: 10px 12px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.tc-top {
  display: flex;
  align-items: center;
  gap: 8px;
}

.tc-idx {
  color: #60a5fa;
  font-weight: 700;
}

.tc-adv {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 8px;
}

.dlg-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.dlg-btns {
  display: flex;
  gap: 10px;
}
</style>
