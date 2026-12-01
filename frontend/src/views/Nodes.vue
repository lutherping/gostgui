<template>
  <div class="page-shell">
    <div class="page-header">
      <div class="page-title-group">
        <h1 class="page-title">节点管理 Nodes</h1>
        <p class="page-subtitle">
          支持 SOCKS5/4、HTTP/HTTPS/H2、Shadowsocks、Relay、SSH、Tunnel 及 WSS/gRPC/QUIC/KCP/uTLS 全组合节点，凭据采用 DPAPI 加密
        </p>
      </div>

      <div class="header-actions">
        <el-button @click="linkDialogVisible = true">🔗 粘贴链接批量导入</el-button>
        <el-button :loading="batchTesting" :icon="Connection" @click="handleBatchTest">
          批量协议测速
        </el-button>
        <el-button type="primary" :icon="Plus" @click="openCreateDialog">
          + 新增节点
        </el-button>
      </div>
    </div>

    <!-- Filter & Search Bar -->
    <div class="surface-card filter-bar">
      <div class="proto-tabs">
        <el-radio-group v-model="protocolFilter" size="default">
          <el-radio-button value="all">全部 ({{ store.nodes.length }})</el-radio-button>
          <el-radio-button value="socks5">SOCKS5</el-radio-button>
          <el-radio-button value="ss">Shadowsocks</el-radio-button>
          <el-radio-button value="relay">Relay</el-radio-button>
          <el-radio-button value="http">HTTP/HTTPS</el-radio-button>
          <el-radio-button value="ssh">SSH</el-radio-button>
          <el-radio-button value="custom">高级组合</el-radio-button>
        </el-radio-group>
      </div>

      <div class="search-box">
        <el-input
          v-model="searchKeyword"
          placeholder="搜索节点名称、IP、域名、协议或备注..."
          clearable
          :prefix-icon="Search"
          style="width: 270px"
        />
      </div>
    </div>

    <!-- Node Cards Grid -->
    <div v-if="filteredNodes.length > 0" class="nodes-grid">
      <NodeCard
        v-for="node in filteredNodes"
        :key="node.id"
        :node="node"
        :testing="Boolean(store.testingNodeIds[node.id])"
        @test="handleTestSingle"
        @edit="openEditDialog"
        @duplicate="handleDuplicate"
        @delete="handleDelete"
      />
    </div>

    <div v-else class="surface-card empty-wrap">
      <el-empty description="暂无匹配的代理节点，点击右上角「+ 新增节点」或「🔗 粘贴链接批量导入」" />
    </div>

    <NodeFormDialog
      v-model:visible="dialogVisible"
      :editing-node="editingNode"
      @saved="store.refreshNodes()"
    />

    <!-- Batch Proxy URI Import Dialog -->
    <el-dialog v-model="linkDialogVisible" title="批量导入代理节点链接" width="560px" destroy-on-close>
      <div style="margin-bottom: 10px; font-size: 12.5px; color: var(--text-secondary)">
        支持每行一条粘贴 <code class="mono">ss://</code> (含 SIP002 Base64)、<code class="mono">socks5://</code>、<code class="mono">http://</code>、<code class="mono">https://</code>、<code class="mono">relay+wss://</code>、<code class="mono">ssh://</code> 等链接：
      </div>
      <el-input
        v-model="rawLinksText"
        type="textarea"
        :rows="7"
        class="mono"
        placeholder="ss://aes-256-gcm:password@1.2.3.4:8388#HK-SS&#10;relay+wss://user:pass@example.com:443?path=/ws#WSS-Relay&#10;socks5://127.0.0.1:1080#LocalSocks"
      />
      <template #footer>
        <el-button @click="linkDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="importingLinks" @click="handleImportLinks">
          一键解析导入
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Search, Connection } from '@element-plus/icons-vue'

import NodeCard from '../components/NodeCard.vue'
import NodeFormDialog from '../components/NodeFormDialog.vue'
import { useAppStore } from '../stores/appStore'
import type { NodeDTO } from '../types'
import { BackendAPI } from '../utils/api'

const store = useAppStore()

const protocolFilter = ref('all')
const searchKeyword = ref('')
const dialogVisible = ref(false)
const editingNode = ref<NodeDTO | null>(null)
const batchTesting = ref(false)

const linkDialogVisible = ref(false)
const rawLinksText = ref('')
const importingLinks = ref(false)

const filteredNodes = computed(() => {
  const kw = searchKeyword.value.trim().toLowerCase()
  return store.nodes.filter((n) => {
    if (protocolFilter.value !== 'all') {
      if (protocolFilter.value === 'http') {
        if (!['http', 'https', 'http2'].includes(n.protocol)) return false
      } else if (protocolFilter.value === 'ss') {
        if (!['ss', 'ssu'].includes(n.protocol)) return false
      } else if (n.protocol !== protocolFilter.value) {
        return false
      }
    }
    if (!kw) return true
    return (
      n.name.toLowerCase().includes(kw) ||
      n.host.toLowerCase().includes(kw) ||
      n.protocol.toLowerCase().includes(kw) ||
      (n.connectorType || '').toLowerCase().includes(kw) ||
      (n.dialerType || '').toLowerCase().includes(kw) ||
      (n.remark || '').toLowerCase().includes(kw) ||
      String(n.port).includes(kw)
    )
  })
})

function openCreateDialog() {
  editingNode.value = null
  dialogVisible.value = true
}

function openEditDialog(node: NodeDTO) {
  editingNode.value = node
  dialogVisible.value = true
}

async function handleImportLinks() {
  if (!rawLinksText.value.trim()) {
    ElMessage.warning('请粘贴至少一条代理链接')
    return
  }
  importingLinks.value = true
  try {
    const added = await BackendAPI.importNodesFromLinks(rawLinksText.value)
    await store.refreshNodes()
    linkDialogVisible.value = false
    rawLinksText.value = ''
    ElMessage.success(`成功导入 ${added.length} 个代理节点！`)
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  } finally {
    importingLinks.value = false
  }
}

async function handleTestSingle(node: NodeDTO) {
  try {
    const res = await store.runNodeTest(node.id)
    if (res.success) {
      ElMessage.success(
        `节点 [${node.name}] 转发正常 (${res.latencyMs} ms${res.exitIp ? `, 出口 ${res.exitIp}` : ''})`
      )
    } else {
      ElMessage.error(`节点 [${node.name}] 不可用: ${res.errorMsg}`)
    }
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  }
}

async function handleBatchTest() {
  if (store.nodes.length === 0) {
    ElMessage.warning('当前没有任何节点可测试')
    return
  }
  batchTesting.value = true
  try {
    const results = await BackendAPI.testAllNodes()
    await store.refreshNodes()
    const okCount = (results || []).filter((r) => r?.success).length
    ElMessage.success(`批量测试完成：${okCount} / ${store.nodes.length} 个节点可用`)
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  } finally {
    batchTesting.value = false
  }
}

async function handleDuplicate(node: NodeDTO) {
  try {
    await BackendAPI.duplicateNode(node.id)
    await store.refreshNodes()
    ElMessage.success(`已复制节点 [${node.name}]`)
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  }
}

async function handleDelete(node: NodeDTO) {
  try {
    await ElMessageBox.confirm(
      `确定要删除节点「${node.name}」吗？加密保存的凭据也将一并安全清除。`,
      '确认删除节点',
      { type: 'warning', confirmButtonText: '确认删除', cancelButtonText: '取消' }
    )
    await BackendAPI.deleteNode(node.id)
    await Promise.all([store.refreshNodes(), store.refreshChains()])
    ElMessage.success('节点已删除')
  } catch (err: any) {
    if (err !== 'cancel') {
      ElMessage.error(String(err?.message || err))
    }
  }
}
</script>

<style scoped>
.header-actions {
  display: flex;
  gap: 10px;
}

.filter-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
  padding: 13px 18px;
}

.nodes-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(310px, 1fr));
  gap: 14px;
}

.empty-wrap {
  padding: 46px 0;
}
</style>
