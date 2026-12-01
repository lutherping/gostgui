<template>
  <div class="page-shell">
    <div class="page-header">
      <div class="page-title-group">
        <h1 class="page-title">配置与命令互转中心 Configurations</h1>
        <p class="page-subtitle">
          支持全量工作台 YAML 生成、等效 CLI 命令预览、任意 GOST 命令行/YAML 双向导入与全量 DPAPI 快照备份恢复
        </p>
      </div>

      <div class="header-actions">
        <el-button :icon="FolderOpened" @click="handleImportFile">导入 YAML 文件</el-button>
        <el-button type="primary" :icon="Download" @click="exportDialogVisible = true">
          导出 YAML 配置
        </el-button>
      </div>
    </div>

    <div class="config-layout">
      <!-- Left: YAML & Equivalent CLI Viewer / Validator -->
      <div class="surface-card yaml-panel">
        <div class="yaml-toolbar">
          <div class="yt-left">
            <el-radio-group v-model="configScope" size="small" @change="reloadPreview">
              <el-radio-button value="workspace">全功能工作台合并配置</el-radio-button>
              <el-radio-button value="chain">指定单条代理链</el-radio-button>
            </el-radio-group>

            <el-select
              v-model="selectedChainId"
              placeholder="选择代理链"
              clearable
              style="width: 190px"
              size="small"
              @change="reloadPreview"
            >
              <el-option :value="0" label="不附带代理链默认监听" />
              <el-option
                v-for="ch in store.chains"
                :key="ch.id"
                :label="`${ch.name} (${ch.hops.length}跳)`"
                :value="ch.id"
              />
            </el-select>

            <el-switch
              v-model="maskSensitive"
              active-text="脱敏密码"
              size="small"
              @change="reloadPreview"
            />
          </div>

          <div class="yt-right">
            <el-button size="small" @click="runSyntaxCheck">语法检查</el-button>
            <el-button size="small" @click="copyYAML">复制 YAML</el-button>
            <el-button size="small" type="success" plain @click="importCurrentYAMLText">
              导入当前 YAML 到可视化工作台
            </el-button>
          </div>
        </div>

        <!-- Equivalent CLI Command Preview Bar -->
        <div v-if="cliPreview" class="cli-equiv-bar">
          <span class="ceb-tag">等效命令</span>
          <code class="mono ceb-code">{{ cliPreview }}</code>
          <el-button size="small" link type="primary" @click="copyCLI">复制命令</el-button>
        </div>

        <el-input
          v-model="yamlText"
          type="textarea"
          :rows="17"
          class="mono yaml-editor"
          placeholder="# 自动生成 GOST v3 标准 YAML，也可在此粘贴任意 GOST v3 YAML 进行校验与一键导入..."
        />

        <div v-if="validation" class="validation-box" :class="validation.valid ? 'ok' : 'err'">
          <div class="vb-title">
            {{
              validation.valid
                ? `✓ 配置语法检查通过 (Services: ${validation.serviceCount}, Chains: ${validation.chainCount}, Hops: ${validation.hopCount})`
                : '✕ 配置语法检查未通过'
            }}
          </div>
          <div v-for="(e, i) in validation.errors" :key="`err-${i}`" class="vb-err">• {{ e }}</div>
          <div v-for="(w, i) in validation.warnings" :key="`warn-${i}`" class="vb-warn">
            ⚠ {{ w }}
          </div>
        </div>
      </div>

      <!-- Right: Full Workspace Snapshot Backups -->
      <div class="surface-card backup-panel">
        <div class="card-section-title">
          <span>全量快照备份 (服务+节点+链+治理)</span>
          <el-button size="small" type="primary" :loading="creatingBackup" @click="handleCreateBackup">
            + 创建备份
          </el-button>
        </div>

        <p class="backup-tip">
          备份保存在 <code class="mono">%APPDATA%\GOST-Manager\config\backups</code>，包含所有服务、转发规则、节点、代理链与分流治理组件，密码仍受 DPAPI 加密保护。
        </p>

        <div v-if="backups.length === 0" class="empty-backups">暂无快照备份</div>

        <div class="backup-list">
          <div v-for="bk in backups" :key="bk.fileName" class="backup-item">
            <div class="bk-name mono">{{ bk.fileName }}</div>
            <div class="bk-meta">
              <span>{{ formatDateTime(bk.createdAt) }}</span>
              <span class="mono">{{ formatBytes(bk.size) }}</span>
            </div>
            <div class="bk-actions">
              <el-button size="small" type="primary" link @click="handleRestore(bk.fileName)">
                恢复此备份
              </el-button>
              <el-button size="small" type="danger" link @click="handleDeleteBackup(bk.fileName)">
                删除
              </el-button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <el-dialog v-model="exportDialogVisible" title="导出 GOST v3 YAML 配置文件" width="440px">
      <div style="display: flex; flex-direction: column; gap: 12px">
        <div>请选择敏感凭据导出策略：</div>
        <el-radio-group
          v-model="exportMaskOption"
          style="display: flex; flex-direction: column; align-items: flex-start; gap: 10px"
        >
          <el-radio :value="true">
            <b>脱敏导出（推荐）</b> — 隐藏密码与私钥，适合分享或排错
          </el-radio>
          <el-radio :value="false">
            <b>完整凭据导出</b> — 可直接被外部 gost -C 加载运行，请妥善保管
          </el-radio>
        </el-radio-group>
      </div>
      <template #footer>
        <el-button @click="exportDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="confirmExport">选择路径导出</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { FolderOpened, Download } from '@element-plus/icons-vue'

import { useAppStore } from '../stores/appStore'
import type { ConfigBackupInfo, ConfigValidationResult } from '../types'
import { BackendAPI } from '../utils/api'
import { formatBytes, formatDateTime } from '../utils/format'

const store = useAppStore()

const configScope = ref<'workspace' | 'chain'>('workspace')
const selectedChainId = ref<number>(0)
const maskSensitive = ref(true)
const yamlText = ref('')
const cliPreview = ref('')
const validation = ref<ConfigValidationResult | null>(null)
const backups = ref<ConfigBackupInfo[]>([])
const creatingBackup = ref(false)

const exportDialogVisible = ref(false)
const exportMaskOption = ref(true)

async function loadBackups() {
  backups.value = (await BackendAPI.getConfigBackups()) || []
}

async function reloadPreview() {
  try {
    const cid = selectedChainId.value || 0
    if (configScope.value === 'workspace') {
      yamlText.value = await BackendAPI.generateFullWorkspaceYAML(cid, maskSensitive.value)
      cliPreview.value = await BackendAPI.generateEquivalentCLI(cid, true, maskSensitive.value)
    } else if (cid > 0) {
      yamlText.value = await BackendAPI.generateConfig(cid, maskSensitive.value)
      cliPreview.value = await BackendAPI.generateEquivalentCLI(cid, false, maskSensitive.value)
    } else {
      yamlText.value = '# 请在上方下拉框选择一条代理链'
      cliPreview.value = ''
      validation.value = null
      return
    }
    validation.value = await BackendAPI.validateConfig(yamlText.value)
  } catch (err: any) {
    yamlText.value = `# 当前尚未添加启用中的服务或代理链 (${err?.message || err})`
    cliPreview.value = ''
    validation.value = null
  }
}

onMounted(() => {
  if (store.activeChain) {
    selectedChainId.value = store.activeChain.id
  }
  reloadPreview()
  loadBackups()
})

async function runSyntaxCheck() {
  validation.value = await BackendAPI.validateConfig(yamlText.value)
  if (validation.value.valid) {
    ElMessage.success('YAML 配置语法与引用检查通过')
  } else {
    ElMessage.error('YAML 配置存在错误')
  }
}

async function copyYAML() {
  if (!yamlText.value) return
  await navigator.clipboard.writeText(yamlText.value)
  ElMessage.success('已复制 YAML 配置')
}

async function copyCLI() {
  if (!cliPreview.value) return
  await navigator.clipboard.writeText(cliPreview.value)
  ElMessage.success('已复制等效 GOST 命令')
}

async function handleImportFile() {
  try {
    const imported = await BackendAPI.importConfigFromFile()
    if (!imported) return
    await store.refreshWorkspaceAll()
    await reloadPreview()
    ElMessage.success(`成功导入配置 [${imported.name}]`)
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  }
}

async function importCurrentYAMLText() {
  if (!yamlText.value.trim()) {
    ElMessage.warning('请先输入或粘贴 YAML 配置内容')
    return
  }
  try {
    const res = await BackendAPI.importWorkspaceYAML(yamlText.value, '')
    await store.refreshWorkspaceAll()
    ElMessage.success(
      `导入完成：服务 ${res.importedServices} 个、代理链 ${res.importedChains} 条、节点 ${res.importedNodes} 个、治理规则 ${res.importedGovernance} 项`
    )
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  }
}

async function confirmExport() {
  try {
    const cid = configScope.value === 'workspace' ? 0 : selectedChainId.value || 0
    const savedPath = await BackendAPI.exportConfig(cid, exportMaskOption.value)
    exportDialogVisible.value = false
    if (savedPath) {
      ElMessage.success(`已导出配置文件至: ${savedPath}`)
    }
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  }
}

async function handleCreateBackup() {
  creatingBackup.value = true
  try {
    await BackendAPI.createConfigBackup()
    await loadBackups()
    ElMessage.success('全量工作台快照备份已创建')
  } catch (err: any) {
    ElMessage.error(String(err?.message || err))
  } finally {
    creatingBackup.value = false
  }
}

async function handleRestore(fileName: string) {
  try {
    await ElMessageBox.confirm(`将从备份「${fileName}」恢复工作台数据，是否继续？`, '确认恢复备份', {
      type: 'info',
    })
    await BackendAPI.restoreConfigBackup(fileName)
    await store.refreshWorkspaceAll()
    ElMessage.success('全量备份已成功恢复')
  } catch (err: any) {
    if (err !== 'cancel') ElMessage.error(String(err?.message || err))
  }
}

async function handleDeleteBackup(fileName: string) {
  await BackendAPI.deleteConfigBackup(fileName)
  await loadBackups()
  ElMessage.success('已删除该备份文件')
}
</script>

<style scoped>
.header-actions {
  display: flex;
  gap: 10px;
}

.config-layout {
  display: grid;
  grid-template-columns: 1.75fr 1fr;
  gap: 16px;
  align-items: start;
}

.yaml-panel {
  display: flex;
  flex-direction: column;
  gap: 11px;
}

.yaml-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px;
}

.yt-left,
.yt-right {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.cli-equiv-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  background: rgba(59, 130, 246, 0.09);
  border: 1px solid rgba(59, 130, 246, 0.28);
  border-radius: 8px;
  padding: 6px 10px;
  font-size: 12px;
}

.ceb-tag {
  background: #2563eb;
  color: #fff;
  font-size: 10.5px;
  font-weight: 700;
  padding: 1px 6px;
  border-radius: 4px;
  flex-shrink: 0;
}

.ceb-code {
  flex: 1;
  overflow-x: auto;
  white-space: nowrap;
  color: #bfdbfe;
}

.yaml-editor :deep(textarea) {
  background: #0b1019 !important;
  color: #e2e8f0 !important;
  font-family: 'Cascadia Code', 'Consolas', monospace !important;
  font-size: 12.5px !important;
  line-height: 1.55 !important;
}

.validation-box {
  padding: 10px 14px;
  border-radius: 9px;
  font-size: 12.5px;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.validation-box.ok {
  background: rgba(16, 185, 129, 0.12);
  border: 1px solid rgba(16, 185, 129, 0.35);
  color: #6ee7b7;
}

.validation-box.err {
  background: rgba(239, 68, 68, 0.12);
  border: 1px solid rgba(239, 68, 68, 0.35);
  color: #fca5a5;
}

.vb-title {
  font-weight: 700;
}

.vb-warn {
  color: #fcd34d;
}

.backup-tip {
  font-size: 12px;
  color: var(--text-secondary);
  margin: -4px 0 12px;
  line-height: 1.5;
}

.empty-backups {
  text-align: center;
  color: var(--text-muted);
  padding: 28px 0;
  font-size: 13px;
}

.backup-list {
  display: flex;
  flex-direction: column;
  gap: 9px;
  max-height: 410px;
  overflow-y: auto;
}

.backup-item {
  padding: 10px 12px;
  border-radius: 9px;
  background: rgba(15, 23, 42, 0.65);
  border: 1px solid var(--border-subtle);
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.bk-name {
  font-size: 12.5px;
  font-weight: 600;
  color: #f1f5f9;
}

.bk-meta {
  display: flex;
  justify-content: space-between;
  font-size: 11.5px;
  color: var(--text-muted);
}

.bk-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
</style>
