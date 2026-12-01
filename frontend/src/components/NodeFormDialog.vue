<template>
  <el-dialog
    :model-value="visible"
    :title="isEdit ? `编辑代理节点 — ${form.name}` : '新增全协议代理节点'"
    width="660px"
    top="6vh"
    destroy-on-close
    @update:model-value="$emit('update:visible', $event)"
  >
    <el-form label-position="top" :model="form" class="node-form">
      <el-tabs v-model="activeTab">
        <el-tab-pane label="1. 基础协议与凭据" name="basic">
          <div class="grid-2">
            <el-form-item label="节点名称 *" required>
              <el-input v-model="form.name" placeholder="例如：香港 Relay-WSS / 日本 SS 节点" />
            </el-form-item>

            <el-form-item label="节点协议模式 *" required>
              <el-select v-model="form.protocol" style="width: 100%" @change="onProtocolChange">
                <el-option-group label="常用标准与加密协议">
                  <el-option label="SOCKS5 代理 (支持 UDP)" value="socks5" />
                  <el-option label="SOCKS4 / SOCKS4a 代理" value="socks4" />
                  <el-option label="HTTP 代理 (HTTP CONNECT)" value="http" />
                  <el-option label="HTTPS CONNECT 加密代理" value="https" />
                  <el-option label="HTTP/2 加密代理" value="http2" />
                  <el-option label="Shadowsocks (SS AEAD / 2022)" value="ss" />
                  <el-option label="Shadowsocks UDP (SSU)" value="ssu" />
                  <el-option label="GOST Relay 加密中继隧道" value="relay" />
                  <el-option label="SSH 跳板机 / 隧道节点" value="ssh" />
                  <el-option label="GOST Tunnel 私有隧道客户端" value="tunnel" />
                  <el-option label="SNI 透明域名代理" value="sni" />
                  <el-option label="MASQUE (HTTP/3 UDP)" value="masque" />
                </el-option-group>
                <el-option-group label="全协议自由组合矩阵 (17种握手 × 28种传输)">
                  <el-option label="✨ 自定义协议组合 (WSS / gRPC / QUIC / KCP / uTLS...)" value="custom" />
                </el-option-group>
              </el-select>
            </el-form-item>
          </div>

          <!-- Custom Connector × Dialer Matrix -->
          <div v-if="form.protocol === 'custom'" class="custom-matrix-box">
            <div class="grid-2">
              <el-form-item label="上层代理握手协议 (Connector)">
                <el-select v-model="form.connectorType" filterable style="width: 100%">
                  <el-option
                    v-for="c in store.catalog.connectors"
                    :key="c.value"
                    :label="c.label"
                    :value="c.value"
                  />
                </el-select>
              </el-form-item>
              <el-form-item label="底层传输隧道协议 (Dialer)">
                <el-select v-model="form.dialerType" filterable style="width: 100%">
                  <el-option
                    v-for="d in store.catalog.dialers"
                    :key="d.value"
                    :label="d.label"
                    :value="d.value"
                  />
                </el-select>
              </el-form-item>
            </div>
          </div>

          <div class="grid-host">
            <el-form-item label="服务器地址 (IP 或域名) *" required>
              <el-input v-model="form.host" placeholder="例如：203.0.113.10 或 node.example.com" />
            </el-form-item>

            <el-form-item label="远程端口 *" required>
              <el-input-number v-model="form.port" :min="1" :max="65535" style="width: 100%" />
            </el-form-item>
          </div>

          <!-- SSH Mode -->
          <div v-if="form.protocol === 'ssh'" class="ssh-mode-banner">
            <el-form-item label="SSH 接入模式">
              <el-radio-group v-model="form.sshMode">
                <el-radio-button value="sshd">标准 OpenSSH / SSHD (direct-tcpip)</el-radio-button>
                <el-radio-button value="gost-ssh">GOST SSH 隧道服务 (ssh://)</el-radio-button>
              </el-radio-group>
            </el-form-item>
          </div>

          <!-- Shadowsocks Cipher -->
          <div v-if="isSSNode" class="grid-2">
            <el-form-item label="Shadowsocks 加密方式 (Cipher)">
              <el-select v-model="form.cipher" style="width: 100%">
                <el-option
                  v-for="c in store.catalog.ssCiphers"
                  :key="c.value"
                  :label="c.label"
                  :value="c.value"
                />
              </el-select>
            </el-form-item>
            <el-form-item label="Shadowsocks 密码 (DPAPI 加密)">
              <el-input
                v-model="form.password"
                type="password"
                show-password
                :placeholder="isEdit && editingNode?.hasPassword ? '已加密保存，留空不变' : '输入 SS 密码'"
              />
            </el-form-item>
          </div>

          <!-- Tunnel ID -->
          <div v-if="form.protocol === 'tunnel' || form.connectorType === 'tunnel'" class="grid-host">
            <el-form-item label="私有隧道 Tunnel.ID (标准 UUID)">
              <el-input v-model="form.tunnelId" class="mono" placeholder="例如 d329c7c0-6e8e-4e47-a96f-9c2d7c7e2c11" />
            </el-form-item>
            <el-form-item label="快捷生成">
              <el-button style="width: 100%" @click="genTunnelUUID">一键生成 UUID</el-button>
            </el-form-item>
          </div>

          <!-- Standard Username & Password -->
          <div v-if="!isSSNode" class="grid-2">
            <el-form-item :label="form.protocol === 'ssh' ? 'SSH 用户名 *' : '认证用户名 (可选)'">
              <el-input v-model="form.username" placeholder="认证用户名 (如 root / user)" />
            </el-form-item>

            <el-form-item label="认证密码 (Windows DPAPI 加密存储)">
              <el-input
                v-model="form.password"
                type="password"
                show-password
                :placeholder="isEdit && editingNode?.hasPassword ? '已加密保存，留空保持不变' : '输入节点密码 (可选)'"
              />
              <el-checkbox v-if="isEdit && editingNode?.hasPassword" v-model="form.clearPassword" size="small">
                清空已保存的密码
              </el-checkbox>
            </el-form-item>
          </div>

          <!-- SSH Private Key -->
          <template v-if="form.protocol === 'ssh'">
            <el-form-item label="SSH 私钥 PEM 内容 (可选，DPAPI 加密保存)">
              <el-input
                v-model="form.privateKey"
                type="textarea"
                :rows="3"
                class="mono"
                :placeholder="
                  isEdit && editingNode?.hasPrivateKey
                    ? '已加密保存 SSH 私钥，留空保持不变'
                    : '-----BEGIN OPENSSH PRIVATE KEY----- ...'
                "
              />
            </el-form-item>
            <div class="grid-2">
              <el-form-item label="私钥口令 Passphrase (如有)">
                <el-input v-model="form.passphrase" type="password" show-password />
              </el-form-item>
              <el-form-item label="固定主机指纹 HostKey (可选)">
                <el-input v-model="form.hostKey" placeholder="SHA256:..." />
              </el-form-item>
            </div>
          </template>

          <el-form-item label="备注用途">
            <el-input v-model="form.remark" placeholder="记录带宽、地区、用途..." />
          </el-form-item>
        </el-tab-pane>

        <el-tab-pane label="2. 传输伪装、TLS 指纹与高级路由" name="transport">
          <div class="grid-2">
            <el-form-item label="底层传输隧道覆盖 (可选，如为任意节点套一层 WSS/QUIC/uTLS)">
              <el-select v-model="form.dialerType" clearable placeholder="使用协议默认传输" style="width: 100%">
                <el-option
                  v-for="d in store.catalog.dialers"
                  :key="d.value"
                  :label="d.label"
                  :value="d.value"
                />
              </el-select>
            </el-form-item>

            <el-form-item label="uTLS 浏览器指纹伪装 (当底层传输选 utls 时生效)">
              <el-select v-model="form.utlsFingerprint" clearable placeholder="不启用 / 默认" style="width: 100%">
                <el-option
                  v-for="fp in store.catalog.utlsFingerprints"
                  :key="fp.value"
                  :label="fp.label"
                  :value="fp.value"
                />
              </el-select>
            </el-form-item>
          </div>

          <div class="grid-2">
            <el-form-item label="WebSocket / gRPC / HTTP2 路径 (Path)">
              <el-input v-model="form.transportPath" class="mono" placeholder="例如 /ws 或 /TunnelService" />
            </el-form-item>
            <el-form-item label="伪装 Host / Authority 域名">
              <el-input v-model="form.transportHost" class="mono" placeholder="cdn.example.com" />
            </el-form-item>
          </div>

          <div class="grid-3">
            <el-form-item label="TLS SNI 域名">
              <el-input v-model="form.tlsServerName" class="mono" placeholder="默认使用服务器地址" />
            </el-form-item>
            <el-form-item label="ALPN 协商列表">
              <el-input v-model="form.tlsAlpn" class="mono" placeholder="如 h2,http/1.1" />
            </el-form-item>
            <el-form-item label="跳过自签证书校验">
              <el-switch v-model="form.skipVerify" active-text="允许自签证书" />
            </el-form-item>
          </div>

          <div class="grid-3">
            <el-form-item label="节点级分流绕过 (Bypass)">
              <el-select v-model="form.bypass" clearable placeholder="不绑定" style="width: 100%">
                <el-option
                  v-for="g in store.governance.filter((x) => x.kind === 'bypass')"
                  :key="g.name"
                  :label="g.name"
                  :value="g.name"
                />
              </el-select>
            </el-form-item>
            <el-form-item label="节点级 DNS 解析器">
              <el-select v-model="form.resolver" clearable placeholder="默认" style="width: 100%">
                <el-option
                  v-for="g in store.governance.filter((x) => x.kind === 'resolver')"
                  :key="g.name"
                  :label="g.name"
                  :value="g.name"
                />
              </el-select>
            </el-form-item>
            <el-form-item label="节点级路由匹配规则 (Matcher)">
              <el-input v-model="form.matcherRule" class="mono" placeholder="如 Host(`*.google.com`)" />
            </el-form-item>
          </div>
        </el-tab-pane>
      </el-tabs>
    </el-form>

    <template #footer>
      <el-button @click="$emit('update:visible', false)">取消</el-button>
      <el-button type="primary" :loading="saving" @click="submitForm">
        {{ isEdit ? '保存节点修改' : '确认添加节点' }}
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { useAppStore } from '../stores/appStore'
import type { NodeDTO, NodeInput } from '../types'
import { BackendAPI } from '../utils/api'

const props = defineProps<{
  visible: boolean
  editingNode?: NodeDTO | null
}>()

const emit = defineEmits<{
  (e: 'update:visible', val: boolean): void
  (e: 'saved', node: NodeDTO): void
}>()

const store = useAppStore()
const activeTab = ref('basic')
const saving = ref(false)
const isEdit = computed(() => Boolean(props.editingNode?.id))

const isSSNode = computed(
  () =>
    form.protocol === 'ss' ||
    form.protocol === 'ssu' ||
    (form.protocol === 'custom' && (form.connectorType === 'ss' || form.connectorType === 'ssu'))
)

const defaultForm = (): NodeInput => ({
  id: undefined,
  name: '',
  protocol: 'socks5',
  connectorType: '',
  dialerType: '',
  sshMode: 'sshd',
  host: '',
  port: 1080,
  network: 'tcp',
  username: '',
  cipher: 'aes-256-gcm',
  password: '',
  clearPassword: false,
  privateKey: '',
  clearPrivateKey: false,
  passphrase: '',
  clearPassphrase: false,
  hostKey: '',
  tlsServerName: '',
  skipVerify: true,
  tlsAlpn: '',
  utlsFingerprint: '',
  transportPath: '',
  transportHost: '',
  tunnelId: '',
  bypass: '',
  resolver: '',
  hosts: '',
  matcherRule: '',
  matcherPriority: 0,
  remark: '',
})

const form = reactive<NodeInput>(defaultForm())

watch(
  () => props.visible,
  (open) => {
    if (!open) return
    activeTab.value = 'basic'
    const n = props.editingNode
    if (n) {
      Object.assign(form, defaultForm(), {
        ...n,
        cipher: n.cipher || 'aes-256-gcm',
        password: '',
        clearPassword: false,
        privateKey: '',
        clearPrivateKey: false,
        passphrase: '',
        clearPassphrase: false,
      })
    } else {
      Object.assign(form, defaultForm())
    }
  }
)

function onProtocolChange(proto: string) {
  if (isEdit.value) return
  if (proto === 'socks5' || proto === 'socks4') form.port = 1080
  else if (proto === 'http') form.port = 8080
  else if (proto === 'https' || proto === 'http2' || proto === 'sni' || proto === 'masque') form.port = 443
  else if (proto === 'ss' || proto === 'ssu') form.port = 8388
  else if (proto === 'relay') form.port = 9443
  else if (proto === 'tunnel') form.port = 8443
  else if (proto === 'ssh') form.port = 22
  else if (proto === 'custom') {
    form.connectorType = 'relay'
    form.dialerType = 'wss'
    form.port = 443
  }
}

async function genTunnelUUID() {
  form.tunnelId = await BackendAPI.generateUUID()
}

async function submitForm() {
  if (!form.name.trim() || !form.host.trim()) {
    ElMessage.warning('请填写节点名称和服务器地址')
    return
  }
  saving.value = true
  try {
    const saved = isEdit.value
      ? await BackendAPI.updateNode({ ...form })
      : await BackendAPI.addNode({ ...form })
    ElMessage.success(isEdit.value ? '节点已更新' : '节点已添加')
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

.custom-matrix-box {
  background: rgba(99, 102, 241, 0.09);
  border: 1px solid rgba(99, 102, 241, 0.3);
  border-radius: 10px;
  padding: 10px 12px 2px;
  margin-bottom: 12px;
}

.ssh-mode-banner {
  background: rgba(168, 85, 247, 0.08);
  border: 1px solid rgba(168, 85, 247, 0.25);
  border-radius: 10px;
  padding: 10px 12px 2px;
  margin-bottom: 12px;
}
</style>
