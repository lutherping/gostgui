<template>
  <div class="page-shell">
    <div class="page-header">
      <div class="page-title-group">
        <h1 class="page-title">分流、认证、限流与证书中心 Governance</h1>
        <p class="page-subtitle">
          全图形化管理 GOST v3 全部治理模块：域名/IP 分流、准入黑白名单、多用户认证、DoH/DoT 解析、Hosts、Ingress、限速配额与 X.509 证书
        </p>
      </div>

      <div class="header-actions">
        <el-button v-if="activeTab === 'certs'" type="success" :icon="Plus" @click="certGenVisible = true">
          + 一键签发自签 TLS 证书
        </el-button>
        <el-button v-if="activeTab === 'certs'" @click="certImportVisible = true">
          导入已有 PEM 证书
        </el-button>
        <el-button v-else type="primary" :icon="Plus" @click="openCreateGov">
          + 新建{{ currentTabLabel }}
        </el-button>
      </div>
    </div>

    <!-- Governance Category Tabs -->
    <div class="surface-card tabs-shell">
      <el-tabs v-model="activeTab">
        <el-tab-pane
          v-for="t in govTabs"
          :key="t.key"
          :name="t.key"
          :label="`${t.label} (${countForTab(t.key)})`"
        />
        <el-tab-pane :label="`TLS 证书中心 (${store.certificates.length})`" name="certs" />
      </el-tabs>

      <!-- TLS Certificates View -->
      <template v-if="activeTab === 'certs'">
        <el-empty
          v-if="store.certificates.length === 0"
          description="尚未创建 TLS 证书。点击右上角「+ 一键签发自签 TLS 证书」即可零命令生成供 WSS / HTTPS / QUIC / HTTP2 使用的加密证书！"
          :image-size="68"
        />
        <div v-else class="gov-grid">
          <div v-for="c in store.certificates" :key="c.id" class="gov-card">
            <div class="gc-head">
              <span class="gc-name">🔒 {{ c.name }}</span>
              <el-tag :type="c.isCa ? 'warning' : 'success'" size="small">
                {{ c.isCa ? 'CA 根证书' : '服务端/客户端证书' }}
              </el-tag>
            </div>
            <div class="gc-meta mono">CN: {{ c.commonName }} · 指纹: {{ c.fingerprint }}</div>
            <div class="gc-meta">覆盖域名/IP (SAN): {{ c.sans || c.commonName }}</div>
            <div class="gc-meta">有效期至: {{ formatDateTime(c.notAfter) }}</div>
            <div class="gc-foot">
              <span class="mono gc-path">{{ c.certFile }}</span>
              <el-button type="danger" link size="small" @click="handleDeleteCert(c)">删除</el-button>
            </div>
          </div>
        </div>
      </template>

      <!-- Governance Resources Grid -->
      <template v-else>
        <el-empty
          v-if="filteredGovList.length === 0"
          :description="`暂无${currentTabLabel}，点击右上角按钮即可通过可视化表单创建`"
          :image-size="68"
        />
        <div v-else class="gov-grid">
          <div v-for="g in filteredGovList" :key="g.id" class="gov-card">
            <div class="gc-head">
              <div class="gc-title-group">
                <el-tag size="small" effect="dark">{{ g.kind.toUpperCase() }}</el-tag>
                <span class="gc-name">{{ g.name }}</span>
              </div>
              <el-switch
                :model-value="g.enabled"
                size="small"
                @change="handleToggleGov(g, Boolean($event))"
              />
            </div>

            <div v-if="g.description" class="gc-desc">{{ g.description }}</div>

            <!-- Live Quota Usage Progress Bar -->
            <div v-if="g.kind === 'quota' && g.quotaStatus" class="quota-live-box">
              <div class="ql-top mono">
                <span>已用: {{ formatBytes(g.quotaStatus.used) }}</span>
                <span>配额上限: {{ formatBytes(g.quotaStatus.limit) }}</span>
              </div>
              <el-progress
                :percentage="
                  g.quotaStatus.limit > 0
                    ? Math.min(100, Math.round((g.quotaStatus.used / g.quotaStatus.limit) * 100))
                    : 0
                "
                :status="g.quotaStatus.blocked ? 'exception' : undefined"
              />
            </div>

            <pre class="gc-preview mono">{{ summarizeConfig(g) }}</pre>

            <div class="gc-foot">
              <div>
                <el-button
                  v-if="g.kind === 'quota' && store.proxyStatus.running"
                  size="small"
                  type="warning"
                  plain
                  @click="handleResetQuota(g.name)"
                >
                  在线重置已用额度
                </el-button>
              </div>
              <div class="gc-btns">
                <el-button size="small" type="primary" link @click="openEditGov(g)">编辑</el-button>
                <el-button size="small" type="danger" link @click="handleDeleteGov(g)">删除</el-button>
              </div>
            </div>
          </div>
        </div>
      </template>
    </div>

    <!-- Structured Visual Governance Editor Dialog -->
    <el-dialog
      v-model="govDialogVisible"
      :title="govForm.id ? `编辑组件 — ${govForm.name}` : `新建${currentTabLabel}`"
      width="640px"
      destroy-on-close
    >
      <el-form label-position="top">
        <div class="grid-2">
          <el-form-item label="组件类型 *" required>
            <el-select v-model="govForm.kind" :disabled="Boolean(govForm.id)" style="width: 100%">
              <el-option label="分流/绕过规则 (bypass)" value="bypass" />
              <el-option label="客户端 IP 准入 (admission)" value="admission" />
              <el-option label="多用户账号认证器 (auther)" value="auther" />
              <el-option label="自定义 DNS 解析器 (resolver)" value="resolver" />
              <el-option label="静态域名映射 (hosts)" value="hosts" />
              <el-option label="域名反向路由 (ingress)" value="ingress" />
              <el-option label="子网路由表 (router)" value="router" />
              <el-option label="带宽速率限制 (limiter)" value="limiter" />
              <el-option label="并发连接数限制 (climiter)" value="climiter" />
              <el-option label="请求频率限制 (rlimiter)" value="rlimiter" />
              <el-option label="累计流量配额包 (quota)" value="quota" />
              <el-option label="流量审计记录器 (recorder)" value="recorder" />
              <el-option label="内存/Redis 缓存 (cache)" value="cache" />
              <el-option label="外部观测插件 (observer)" value="observer" />
              <el-option label="服务发现插件 (sd)" value="sd" />
              <el-option label="内容重写插件 (rewriter)" value="rewriter" />
            </el-select>
          </el-form-item>

          <el-form-item label="组件唯一标识名称 *" required>
            <el-input v-model="govForm.name" class="mono" placeholder="如 cn-direct / office-users" />
          </el-form-item>
        </div>

        <el-form-item label="备注说明">
          <el-input v-model="govForm.description" placeholder="描述规则用途..." />
        </el-form-item>

        <!-- Visual Form for Bypass / Admission -->
        <template v-if="govForm.kind === 'bypass' || govForm.kind === 'admission'">
          <div class="preset-row">
            <el-switch
              v-model="uiHelper.whitelist"
              :active-text="
                govForm.kind === 'bypass'
                  ? '白名单模式 (仅匹配项允许通过)'
                  : '白名单模式 (仅列表内 IP 允许连接)'
              "
              :inactive-text="
                govForm.kind === 'bypass'
                  ? '黑名单绕过模式 (列表内域名/IP 直连或绕过)'
                  : '黑名单拦截模式 (拒绝列表内 IP)'
              "
            />
            <el-button
              v-if="govForm.kind === 'bypass'"
              size="small"
              @click="fillBypassPreset"
            >
              填入局域网与 .cn 模板
            </el-button>
          </div>
          <el-form-item
            :label="
              govForm.kind === 'bypass'
                ? '匹配规则列表（每行一条，支持 IP、CIDR 网段、域名、*.example.com 通配符）'
                : '客户端 IP / CIDR 网段列表（每行一条，如 192.168.1.0/24）'
            "
          >
            <el-input
              v-model="uiHelper.linesText"
              type="textarea"
              :rows="7"
              class="mono"
              placeholder="127.0.0.1&#10;192.168.0.0/16&#10;*.cn"
            />
          </el-form-item>
        </template>

        <!-- Visual Form for Auther (Multi-User Accounts) -->
        <template v-else-if="govForm.kind === 'auther'">
          <div class="sub-toolbar">
            <span>账号密码列表（支持多用户同时连接认证）</span>
            <el-button size="small" type="primary" plain @click="uiHelper.users.push({ username: '', password: randomPassword(10) })">
              + 添加用户
            </el-button>
          </div>
          <div v-for="(u, i) in uiHelper.users" :key="i" class="inline-item">
            <el-input v-model="u.username" placeholder="用户名" />
            <el-input v-model="u.password" placeholder="密码" class="mono" />
            <el-button type="danger" link @click="uiHelper.users.splice(i, 1)">删除</el-button>
          </div>
        </template>

        <!-- Visual Form for Resolver -->
        <template v-else-if="govForm.kind === 'resolver'">
          <div class="sub-toolbar">
            <span>上游 DNS 服务器列表（支持 DoH / DoT / DoQ / UDP / TCP）</span>
            <el-button size="small" type="primary" plain @click="uiHelper.nameservers.push({ addr: 'https://1.1.1.1/dns-query', prefer: 'ipv4', ttl: '5m' })">
              + 添加 DNS
            </el-button>
          </div>
          <div v-for="(ns, i) in uiHelper.nameservers" :key="i" class="inline-item">
            <el-input v-model="ns.addr" class="mono" placeholder="https://dns.alidns.com/dns-query" style="flex: 2" />
            <el-select v-model="ns.prefer" style="width: 110px">
              <el-option label="IPv4优先" value="ipv4" />
              <el-option label="IPv6优先" value="ipv6" />
            </el-select>
            <el-input v-model="ns.ttl" class="mono" placeholder="TTL 5m" style="width: 95px" />
            <el-button type="danger" link @click="uiHelper.nameservers.splice(i, 1)">删除</el-button>
          </div>
        </template>

        <!-- Visual Form for Hosts -->
        <template v-else-if="govForm.kind === 'hosts'">
          <div class="sub-toolbar">
            <span>静态 IP ↔ 域名解析表</span>
            <el-button size="small" type="primary" plain @click="uiHelper.hosts.push({ ip: '127.0.0.1', hostname: 'app.local' })">
              + 添加映射
            </el-button>
          </div>
          <div v-for="(h, i) in uiHelper.hosts" :key="i" class="inline-item">
            <el-input v-model="h.ip" class="mono" placeholder="目标 IP (如 10.0.0.8)" />
            <el-input v-model="h.hostname" class="mono" placeholder="域名 (如 git.corp.internal)" />
            <el-button type="danger" link @click="uiHelper.hosts.splice(i, 1)">删除</el-button>
          </div>
        </template>

        <!-- Visual Form for Ingress -->
        <template v-else-if="govForm.kind === 'ingress'">
          <div class="sub-toolbar">
            <span>域名反向路由规则（Hostname → TunnelID 或目标地址）</span>
            <el-button size="small" type="primary" plain @click="uiHelper.ingresses.push({ hostname: 'web.example.com', endpoint: '' })">
              + 添加路由
            </el-button>
          </div>
          <div v-for="(ig, i) in uiHelper.ingresses" :key="i" class="inline-item">
            <el-input v-model="ig.hostname" class="mono" placeholder="访问域名如 app.example.com" />
            <el-input v-model="ig.endpoint" class="mono" placeholder="目标 Tunnel UUID 或 IP:Port" />
            <el-button type="danger" link @click="uiHelper.ingresses.splice(i, 1)">删除</el-button>
          </div>
        </template>

        <!-- Visual Form for Router -->
        <template v-else-if="govForm.kind === 'router'">
          <div class="sub-toolbar">
            <span>子网网关路由表（目标网段 CIDR → 下一跳网关）</span>
            <el-button size="small" type="primary" plain @click="uiHelper.routes.push({ dst: '192.168.10.0/24', gateway: '10.0.85.2' })">
              + 添加子网路由
            </el-button>
          </div>
          <div v-for="(rt, i) in uiHelper.routes" :key="i" class="inline-item">
            <el-input v-model="rt.dst" class="mono" placeholder="目标网段 192.168.10.0/24" />
            <el-input v-model="rt.gateway" class="mono" placeholder="网关 10.0.85.2" />
            <el-button type="danger" link @click="uiHelper.routes.splice(i, 1)">删除</el-button>
          </div>
        </template>

        <!-- Visual Form for Limiter / CLimiter / RLimiter -->
        <template v-else-if="['limiter', 'climiter', 'rlimiter'].includes(govForm.kind)">
          <div class="field-tip" style="margin-bottom: 8px">
            语法说明：<code class="mono">$</code> 代表服务整体上限，<code class="mono">$$</code> 代表每个客户端 IP 独立上限。
          </div>
          <div class="preset-row">
            <el-button v-if="govForm.kind === 'limiter'" size="small" @click="uiHelper.linesText = '$ 50MB 50MB\n$$ 5MB 5MB'">
              填入模板：总带宽50MB/s · 单IP 5MB/s
            </el-button>
            <el-button v-if="govForm.kind === 'climiter'" size="small" @click="uiHelper.linesText = '$ 1000\n$$ 64'">
              填入模板：总并发1000 · 单IP最多64连接
            </el-button>
            <el-button v-if="govForm.kind === 'rlimiter'" size="small" @click="uiHelper.linesText = '$ 500\n$$ 30'">
              填入模板：总QPS 500/s · 单IP 30次/s
            </el-button>
          </div>
          <el-form-item label="限制规则条目（每行一条）">
            <el-input v-model="uiHelper.linesText" type="textarea" :rows="5" class="mono" />
          </el-form-item>
        </template>

        <!-- Visual Form for Quota -->
        <template v-else-if="govForm.kind === 'quota'">
          <div class="grid-2">
            <el-form-item label="总流量配额上限 (如 10GB, 500MB, 1TB)">
              <el-input v-model="uiHelper.quotaLimit" class="mono" placeholder="100GB" />
            </el-form-item>
            <el-form-item label="统计方向">
              <el-select v-model="uiHelper.quotaDirection" style="width: 100%">
                <el-option label="双向总和 (both)" value="both" />
                <el-option label="仅入站上传 (in)" value="in" />
                <el-option label="仅出站下载 (out)" value="out" />
              </el-select>
            </el-form-item>
          </div>
        </template>

        <!-- Visual Form for Cache -->
        <template v-else-if="govForm.kind === 'cache'">
          <div class="grid-2">
            <el-form-item label="内存缓存最大条目数">
              <el-input-number v-model="uiHelper.cacheMaxSize" :min="64" :max="1000000" style="width: 100%" />
            </el-form-item>
            <el-form-item label="默认过期时间 (TTL)">
              <el-input v-model="uiHelper.cacheTTL" class="mono" placeholder="10m" />
            </el-form-item>
          </div>
        </template>

        <!-- Visual Form for Recorder / Plugins -->
        <template v-else>
          <el-form-item label="组件参数 JSON 配置">
            <el-input
              v-model="uiHelper.rawJson"
              type="textarea"
              :rows="6"
              class="mono"
              placeholder='例如记录到文件: {"file":{"path":"audit.log"}} 或外部插件: {"plugin":{"type":"grpc","addr":"127.0.0.1:8000"}}'
            />
          </el-form-item>
        </template>
      </el-form>

      <template #footer>
        <el-button @click="govDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="savingGov" @click="submitGov">保存组件配置</el-button>
      </template>
    </el-dialog>

    <!-- 1-Click Generate X.509 Certificate Dialog -->
    <el-dialog v-model="certGenVisible" title="一键签发自签名 X.509 TLS 证书" width="520px" destroy-on-close>
      <el-form label-position="top">
        <div class="grid-2">
          <el-form-item label="证书备注名称 *" required>
            <el-input v-model="certGenForm.name" placeholder="例如：WSS与QUIC通用证书" />
          </el-form-item>
          <el-form-item label="主域名 / IP (CommonName)">
            <el-input v-model="certGenForm.commonName" class="mono" placeholder="gost.local 或服务器 IP" />
          </el-form-item>
        </div>
        <div class="grid-2">
          <el-form-item label="附加域名列表 (逗号分隔)">
            <el-input v-model="certGenDNS" class="mono" placeholder="localhost, *.example.com" />
          </el-form-item>
          <el-form-item label="附加 IP 地址 (逗号分隔)">
            <el-input v-model="certGenIPs" class="mono" placeholder="127.0.0.1" />
          </el-form-item>
        </div>
        <div class="grid-3">
          <el-form-item label="密钥算法">
            <el-select v-model="certGenForm.keyType" style="width: 100%">
              <el-option label="ECDSA P-256 (高速推荐)" value="ecdsa" />
              <el-option label="RSA 2048 (传统兼容)" value="rsa" />
            </el-select>
          </el-form-item>
          <el-form-item label="有效天数">
            <el-input-number v-model="certGenForm.validDays" :min="1" :max="36500" style="width: 100%" />
          </el-form-item>
          <el-form-item label="作为 CA 根证书">
            <el-switch v-model="certGenForm.isCa" active-text="CA 证书" />
          </el-form-item>
        </div>
      </el-form>
      <template #footer>
        <el-button @click="certGenVisible = false">取消</el-button>
        <el-button type="success" :loading="savingCert" @click="submitGenerateCert">
          立即生成证书
        </el-button>
      </template>
    </el-dialog>

    <!-- Import External PEM Certificate Dialog -->
    <el-dialog v-model="certImportVisible" title="导入外部 PEM 证书与私钥" width="560px" destroy-on-close>
      <el-form label-position="top">
        <el-form-item label="证书名称 *" required>
          <el-input v-model="certImportForm.name" placeholder="例如：Let's Encrypt 域名证书" />
        </el-form-item>
        <el-form-item label="证书 PEM 内容 (-----BEGIN CERTIFICATE-----) *" required>
          <el-input v-model="certImportForm.certPem" type="textarea" :rows="4" class="mono" />
        </el-form-item>
        <el-form-item label="私钥 PEM 内容 (-----BEGIN PRIVATE KEY-----) *" required>
          <el-input v-model="certImportForm.keyPem" type="textarea" :rows="4" class="mono" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="certImportVisible = false">取消</el-button>
        <el-button type="primary" :loading="savingCert" @click="submitImportCert">确认导入</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'

import { useAppStore } from '../stores/appStore'
import type { GovernanceDTO, GovernanceInput, TLSCertificate } from '../types'
import { BackendAPI } from '../utils/api'
import { formatBytes, formatDateTime, randomPassword } from '../utils/format'

const store = useAppStore()
const activeTab = ref('bypass')

const govTabs = [
  { key: 'bypass', label: '分流绕过', kinds: ['bypass'] },
  { key: 'admission', label: 'IP准入控制', kinds: ['admission'] },
  { key: 'auther', label: '多用户认证', kinds: ['auther'] },
  { key: 'dns_hosts', label: 'DNS解析 & Hosts', kinds: ['resolver', 'hosts'] },
  { key: 'routing', label: 'Ingress & 子网路由', kinds: ['ingress', 'router'] },
  { key: 'limits', label: '限速 / 并发 / 流量配额', kinds: ['limiter', 'climiter', 'rlimiter', 'quota'] },
  { key: 'plugins', label: '审计 / 缓存 / 插件扩展', kinds: ['recorder', 'cache', 'observer', 'sd', 'rewriter', 'p2p', 'logger'] },
]

const currentTabObj = computed(() => govTabs.find((t) => t.key === activeTab.value))
const currentTabLabel = computed(() => currentTabObj.value?.label || '治理组件')

const filteredGovList = computed(() => {
  const kinds = currentTabObj.value?.kinds || []
  return store.governance.filter((g) => kinds.includes(g.kind))
})

function countForTab(tabKey: string) {
  const kinds = govTabs.find((t) => t.key === tabKey)?.kinds || []
  return store.governance.filter((g) => kinds.includes(g.kind)).length
}

// Governance Editor State
const govDialogVisible = ref(false)
const savingGov = ref(false)
const govForm = reactive<GovernanceInput>({
  id: undefined,
  kind: 'bypass',
  name: '',
  description: '',
  enabled: true,
  configJson: '{}',
})

const uiHelper = reactive({
  whitelist: false,
  linesText: '',
  users: [{ username: 'user1', password: '' }] as Array<{ username: string; password: string }>,
  nameservers: [{ addr: 'https://dns.alidns.com/dns-query', prefer: 'ipv4', ttl: '5m' }] as Array<{
    addr: string
    prefer: string
    ttl: string
  }>,
  hosts: [{ ip: '127.0.0.1', hostname: 'demo.local' }] as Array<{ ip: string; hostname: string }>,
  ingresses: [{ hostname: 'app.example.com', endpoint: '' }] as Array<{
    hostname: string
    endpoint: string
  }>,
  routes: [{ dst: '192.168.50.0/24', gateway: '10.0.85.2' }] as Array<{
    dst: string
    gateway: string
  }>,
  quotaLimit: '100GB',
  quotaDirection: 'both',
  cacheMaxSize: 4096,
  cacheTTL: '10m',
  rawJson: '{"file":{"path":"gost-audit.log"}}',
})

function openCreateGov() {
  const defaultKind = currentTabObj.value?.kinds[0] || 'bypass'
  govForm.id = undefined
  govForm.kind = defaultKind
  govForm.name = ''
  govForm.description = ''
  govForm.enabled = true
  uiHelper.whitelist = false
  uiHelper.linesText = ''
  uiHelper.users = [{ username: 'user1', password: randomPassword(10) }]
  uiHelper.nameservers = [{ addr: 'https://dns.alidns.com/dns-query', prefer: 'ipv4', ttl: '5m' }]
  uiHelper.hosts = [{ ip: '127.0.0.1', hostname: 'service.local' }]
  uiHelper.ingresses = [{ hostname: 'web.example.com', endpoint: '' }]
  uiHelper.routes = [{ dst: '192.168.50.0/24', gateway: '10.0.85.2' }]
  uiHelper.quotaLimit = '100GB'
  uiHelper.quotaDirection = 'both'
  uiHelper.rawJson = '{"file":{"path":"gost-audit.log"}}'
  govDialogVisible.value = true
}

function openEditGov(g: GovernanceDTO) {
  govForm.id = g.id
  govForm.kind = g.kind
  govForm.name = g.name
  govForm.description = g.description
  govForm.enabled = g.enabled

  let obj: any = {}
  try {
    obj = JSON.parse(g.configJson || '{}')
  } catch {
    obj = {}
  }

  if (g.kind === 'bypass' || g.kind === 'admission') {
    uiHelper.whitelist = Boolean(obj.whitelist)
    uiHelper.linesText = (obj.matchers || []).join('\n')
  } else if (g.kind === 'auther') {
    uiHelper.users = obj.auths?.length ? obj.auths : [{ username: '', password: '' }]
  } else if (g.kind === 'resolver') {
    uiHelper.nameservers = obj.nameservers?.length
      ? obj.nameservers
      : [{ addr: 'https://1.1.1.1/dns-query', prefer: 'ipv4', ttl: '5m' }]
  } else if (g.kind === 'hosts') {
    uiHelper.hosts = obj.mappings?.length ? obj.mappings : [{ ip: '127.0.0.1', hostname: '' }]
  } else if (g.kind === 'ingress') {
    uiHelper.ingresses = obj.rules?.length ? obj.rules : [{ hostname: '', endpoint: '' }]
  } else if (g.kind === 'router') {
    uiHelper.routes = obj.routes?.length ? obj.routes : [{ dst: '', gateway: '' }]
  } else if (['limiter', 'climiter', 'rlimiter'].includes(g.kind)) {
    uiHelper.linesText = (obj.limits || []).join('\n')
  } else if (g.kind === 'quota') {
    uiHelper.quotaLimit = obj.limit || '100GB'
    uiHelper.quotaDirection = obj.direction || 'both'
  } else if (g.kind === 'cache') {
    uiHelper.cacheMaxSize = obj.memory?.maxSize || 4096
    uiHelper.cacheTTL = obj.memory?.ttl || '10m'
  } else {
    uiHelper.rawJson = JSON.stringify(obj, null, 2)
  }

  govDialogVisible.value = true
}

function fillBypassPreset() {
  uiHelper.whitelist = false
  uiHelper.linesText = [
    '127.0.0.0/8',
    '10.0.0.0/8',
    '172.16.0.0/12',
    '192.168.0.0/16',
    'localhost',
    '*.local',
    '*.cn',
    '*.baidu.com',
    '*.qq.com',
    '*.aliyun.com',
  ].join('\n')
}

function compileGovJSON(): string {
  const k = govForm.kind
  if (k === 'bypass' || k === 'admission') {
    const matchers = uiHelper.linesText
      .split('\n')
      .map((s) => s.trim())
      .filter(Boolean)
    return JSON.stringify({ whitelist: uiHelper.whitelist, matchers })
  }
  if (k === 'auther') {
    return JSON.stringify({ auths: uiHelper.users.filter((u) => u.username.trim()) })
  }
  if (k === 'resolver') {
    return JSON.stringify({ nameservers: uiHelper.nameservers.filter((n) => n.addr.trim()) })
  }
  if (k === 'hosts') {
    return JSON.stringify({ mappings: uiHelper.hosts.filter((h) => h.ip.trim() && h.hostname.trim()) })
  }
  if (k === 'ingress') {
    return JSON.stringify({ rules: uiHelper.ingresses.filter((r) => r.hostname.trim()) })
  }
  if (k === 'router') {
    return JSON.stringify({ routes: uiHelper.routes.filter((r) => r.dst.trim()) })
  }
  if (['limiter', 'climiter', 'rlimiter'].includes(k)) {
    const limits = uiHelper.linesText
      .split('\n')
      .map((s) => s.trim())
      .filter(Boolean)
    return JSON.stringify({ limits })
  }
  if (k === 'quota') {
    return JSON.stringify({ limit: uiHelper.quotaLimit.trim() || '100GB', direction: uiHelper.quotaDirection })
  }
  if (k === 'cache') {
    return JSON.stringify({ memory: { maxSize: uiHelper.cacheMaxSize, ttl: uiHelper.cacheTTL || '10m' } })
  }
  return uiHelper.rawJson
}

async function submitGov() {
  if (!govForm.name.trim()) {
    ElMessage.warning('请填写组件标识名称')
    return
  }
  savingGov.value = true
  try {
    govForm.configJson = compileGovJSON()
    await BackendAPI.saveGovernance({ ...govForm })
    await store.refreshGovernance()
    govDialogVisible.value = false
    ElMessage.success('治理组件已保存')
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  } finally {
    savingGov.value = false
  }
}

async function handleToggleGov(g: GovernanceDTO, enabled: boolean) {
  try {
    await BackendAPI.toggleGovernance(g.id, enabled)
    await store.refreshGovernance()
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  }
}

async function handleDeleteGov(g: GovernanceDTO) {
  try {
    await ElMessageBox.confirm(`确认删除组件「${g.name}」吗？`, '删除确认', { type: 'warning' })
    await BackendAPI.deleteGovernance(g.id)
    await store.refreshGovernance()
    ElMessage.success('已删除组件')
  } catch (err: any) {
    if (err !== 'cancel') ElMessage.error(String(err?.message || err))
  }
}

async function handleResetQuota(name: string) {
  try {
    await BackendAPI.resetQuotaCounter(name)
    ElMessage.success(`已在线清零配额 [${name}] 的累计流量计数`)
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  }
}

function summarizeConfig(g: GovernanceDTO): string {
  try {
    const obj = JSON.parse(g.configJson || '{}')
    if (obj.matchers) {
      return `${obj.whitelist ? '[白名单]' : '[黑名单/绕过]'} 共 ${obj.matchers.length} 条: ${obj.matchers.slice(0, 5).join(', ')}${obj.matchers.length > 5 ? ' ...' : ''}`
    }
    if (obj.auths) {
      return `共 ${obj.auths.length} 个账号: ${obj.auths.map((a: any) => a.username).join(', ')}`
    }
    if (obj.nameservers) {
      return obj.nameservers.map((n: any) => n.addr).join('\n')
    }
    if (obj.mappings) {
      return obj.mappings.map((m: any) => `${m.ip} -> ${m.hostname}`).join('\n')
    }
    if (obj.limits) {
      return obj.limits.join('\n')
    }
    if (obj.limit) {
      return `流量上限: ${obj.limit} (${obj.direction || 'both'})`
    }
    return JSON.stringify(obj, null, 2)
  } catch {
    return g.configJson
  }
}

// Certificate Dialogs
const certGenVisible = ref(false)
const certImportVisible = ref(false)
const savingCert = ref(false)
const certGenDNS = ref('localhost')
const certGenIPs = ref('127.0.0.1')

const certGenForm = reactive({
  name: '',
  commonName: 'gost.local',
  organization: 'GOST Studio',
  validDays: 3650,
  isCa: false,
  keyType: 'ecdsa',
  remark: '',
})

const certImportForm = reactive({
  name: '',
  certPem: '',
  keyPem: '',
  remark: '',
})

async function submitGenerateCert() {
  if (!certGenForm.name.trim()) {
    ElMessage.warning('请填写证书备注名称')
    return
  }
  savingCert.value = true
  try {
    await BackendAPI.generateCertificate({
      ...certGenForm,
      dnsNames: certGenDNS.value.split(',').map((s) => s.trim()).filter(Boolean),
      ipAddresses: certGenIPs.value.split(',').map((s) => s.trim()).filter(Boolean),
    })
    await store.refreshCertificates()
    certGenVisible.value = false
    ElMessage.success('X.509 加密证书签发成功！现在可在任意服务或节点中直接选用')
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  } finally {
    savingCert.value = false
  }
}

async function submitImportCert() {
  if (!certImportForm.name.trim() || !certImportForm.certPem.trim() || !certImportForm.keyPem.trim()) {
    ElMessage.warning('请完整填写证书名称、证书 PEM 与私钥 PEM')
    return
  }
  savingCert.value = true
  try {
    await BackendAPI.importCertificate({ ...certImportForm })
    await store.refreshCertificates()
    certImportVisible.value = false
    ElMessage.success('证书导入成功')
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  } finally {
    savingCert.value = false
  }
}

async function handleDeleteCert(c: TLSCertificate) {
  try {
    await ElMessageBox.confirm(`确认删除证书「${c.name}」吗？`, '删除确认', { type: 'warning' })
    await BackendAPI.deleteCertificate(c.id)
    await store.refreshCertificates()
    ElMessage.success('证书已删除')
  } catch (err: any) {
    if (err !== 'cancel') ElMessage.error(String(err?.message || err))
  }
}
</script>

<style scoped>
.header-actions {
  display: flex;
  gap: 8px;
}

.tabs-shell {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.gov-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(360px, 1fr));
  gap: 13px;
}

.gov-card {
  background: rgba(15, 23, 42, 0.72);
  border: 1px solid var(--border-subtle);
  border-radius: 11px;
  padding: 13px 15px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.gc-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.gc-title-group {
  display: flex;
  align-items: center;
  gap: 8px;
}

.gc-name {
  font-size: 14.5px;
  font-weight: 700;
  color: #f8fafc;
}

.gc-desc,
.gc-meta {
  font-size: 12px;
  color: var(--text-secondary);
}

.gc-preview {
  margin: 0;
  padding: 8px 10px;
  background: #0b1019;
  border: 1px solid #1e293b;
  border-radius: 7px;
  font-size: 11.5px;
  color: #cbd5e1;
  max-height: 95px;
  overflow-y: auto;
  white-space: pre-wrap;
}

.quota-live-box {
  background: rgba(59, 130, 246, 0.08);
  border-radius: 8px;
  padding: 8px 10px;
}

.ql-top {
  display: flex;
  justify-content: space-between;
  font-size: 11.5px;
  color: #93c5fd;
  margin-bottom: 4px;
}

.gc-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding-top: 6px;
  border-top: 1px solid rgba(148, 163, 184, 0.1);
}

.gc-path {
  font-size: 11px;
  color: #64748b;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 240px;
}

.gc-btns {
  display: flex;
  gap: 6px;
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

.preset-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 10px;
}

.sub-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 10px;
  font-size: 13px;
  font-weight: 600;
}

.inline-item {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}

.field-tip {
  font-size: 12px;
  color: var(--text-secondary);
}
</style>
