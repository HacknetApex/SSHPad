<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { Dialogs } from '@wailsio/runtime'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Search, Refresh, VideoPlay, Edit, Delete, Link, Upload } from '@element-plus/icons-vue'
import { CommandService, ConnectionService } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/services'
import type {
  BatchAddItem,
  BatchAddResult,
  Connection,
  ServerMetrics,
} from '../../bindings/github.com/sshgo/sshgo-desktop/internal/model/models'
import { connections, monitorState } from '../store'
import { startConnect } from '../desktop/connectFlow'

const loading = ref(false)
const saving = ref(false)
const testing = ref(false)
const query = ref('')
const dialogVisible = ref(false)
const editing = ref(false)
const testResult = ref<{ ok: boolean; message: string } | null>(null)

const form = reactive({
  id: 0,
  name: '',
  host: '',
  port: 22,
  username: 'root',
  authType: 'password',
  password: '',
  privateKey: '',
  passphrase: '',
})

const filtered = computed(() => {
  const q = query.value.trim().toLowerCase()
  if (!q) return connections
  return connections.filter(
    (c) =>
      c.name.toLowerCase().includes(q) ||
      c.host.toLowerCase().includes(q) ||
      c.username.toLowerCase().includes(q)
  )
})

async function load() {
  loading.value = true
  try {
    const list = (await ConnectionService.ListConnections()) ?? []
    connections.splice(0, connections.length, ...list)
  } catch (e) {
    ElMessage.error('加载连接列表失败：' + (e as Error).message)
  } finally {
    loading.value = false
  }
}

function resetForm() {
  form.id = 0
  form.name = ''
  form.host = ''
  form.port = 22
  form.username = 'root'
  form.authType = 'password'
  form.password = ''
  form.privateKey = ''
  form.passphrase = ''
  testResult.value = null
}

function openCreate() {
  editing.value = false
  resetForm()
  dialogVisible.value = true
}

function openEdit(c: Connection) {
  editing.value = true
  testResult.value = null
  form.id = c.id
  form.name = c.name
  form.host = c.host
  form.port = c.port
  form.username = c.username
  form.authType = c.authType
  form.password = ''
  form.privateKey = ''
  form.passphrase = ''
  dialogVisible.value = true
}

async function testConnection() {
  if (!form.host.trim()) {
    ElMessage.warning('请先填写主机地址')
    return
  }
  testing.value = true
  testResult.value = null
  try {
    const result = await ConnectionService.TestConnectivity(form.host.trim(), form.port)
    testResult.value = { ok: result.ok, message: result.message }
    if (result.ok) ElMessage.success(result.message)
    else ElMessage.error(result.message)
  } catch (e) {
    testResult.value = { ok: false, message: (e as Error).message }
    ElMessage.error('检测失败：' + (e as Error).message)
  } finally {
    testing.value = false
  }
}

async function save() {
  if (!form.name.trim() || !form.host.trim() || !form.username.trim()) {
    ElMessage.warning('请填写连接名称、主机地址和用户名')
    return
  }
  if (form.authType === 'key' && !editing.value && !form.privateKey.trim()) {
    ElMessage.warning('私钥认证需要粘贴私钥内容')
    return
  }
  saving.value = true
  try {
    const payload: Connection = {
      id: form.id,
      name: form.name.trim(),
      host: form.host.trim(),
      port: form.port,
      username: form.username.trim(),
      authType: form.authType,
      password: form.password,
      privateKey: form.privateKey,
      passphrase: form.passphrase,
      createdAt: '',
    }
    if (editing.value) {
      await ConnectionService.UpdateConnection(payload)
      ElMessage.success('连接已更新')
    } else {
      await ConnectionService.SaveConnection(payload)
      ElMessage.success('连接已创建')
    }
    dialogVisible.value = false
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    saving.value = false
  }
}

async function remove(c: Connection) {
  try {
    await ElMessageBox.confirm(`确定删除连接「${c.name}」吗？`, '删除确认', {
      type: 'warning',
      confirmButtonText: '删除',
      cancelButtonText: '取消',
    })
    await ConnectionService.DeleteConnection(c.id)
    ElMessage.success('已删除')
    await load()
  } catch (e) {
    if (e !== 'cancel') ElMessage.error('删除失败：' + (e as Error).message)
  }
}

// 在线 / 离线 / 检测中 / 未监控 四种状态，离线数据由后端事件驱动更新。
function statusKey(c: Connection): 'online' | 'offline' | 'checking' | 'unknown' {
  if (monitorState.interval <= 0) return 'unknown'
  const update = monitorState.updates[c.id]
  if (!update) return 'checking'
  return update.online ? 'online' : 'offline'
}

const statusLabels: Record<string, string> = {
  online: '在线',
  offline: '离线',
  checking: '检测中',
  unknown: '未监控',
}

function metricsOf(c: Connection): ServerMetrics | null {
  const update = monitorState.updates[c.id]
  return update?.online ? update.metrics : null
}

function lastOnlineText(c: Connection): string {
  const at = monitorState.updates[c.id]?.lastOnline
  if (!at) return '暂无记录'
  return new Date(at).toLocaleString()
}

function formatSpeed(bps: number): string {
  if (bps >= 1024 * 1024) return (bps / 1024 / 1024).toFixed(2) + ' MB/s'
  if (bps >= 1024) return (bps / 1024).toFixed(1) + ' KB/s'
  return bps + ' B/s'
}

interface BatchExecRow {
  name: string
  host: string
  output: string
  exitCode: number
  error: string
}

const batchAddVisible = ref(false)
const batchText = ref('')
const batchAdding = ref(false)
const batchAddResults = ref<BatchAddResult[]>([])

const ioVisible = ref(false)
const ioBusy = ref(false)

const batchExecVisible = ref(false)
const batchSelected = ref<number[]>([])
const batchCommand = ref('')
const batchRunning = ref(false)
const batchResults = ref<BatchExecRow[]>([])

function openBatchAdd() {
  batchAddResults.value = []
  batchAddVisible.value = true
}

function parseBatchLines(): BatchAddItem[] {
  return batchText.value
    .split('\n')
    .map((line) => line.trim())
    .filter((line) => line && !line.startsWith('#'))
    .map((line) => {
      const parts = line.split(',').map((part) => part.trim())
      if (parts.length >= 5) {
        return {
          name: parts[0],
          host: parts[1],
          port: Number(parts[2]) || 22,
          username: parts[3] || 'root',
          password: parts[4] || '',
          authType: 'password',
        }
      }
      return {
        name: parts[0] || '',
        host: parts[1] || '',
        port: 22,
        username: parts[2] || 'root',
        password: parts[3] || '',
        authType: 'password',
      }
    })
}

async function submitBatchAdd() {
  const items = parseBatchLines()
  if (!items.length) {
    ElMessage.warning('请按 名称,主机,端口,用户,密码 的格式逐行填写')
    return
  }
  batchAdding.value = true
  batchAddResults.value = []
  try {
    batchAddResults.value = (await ConnectionService.BatchAdd(items)) ?? []
    const ok = batchAddResults.value.filter((r) => r.ok).length
    ElMessage.success(`批量添加完成：成功 ${ok} 台，失败 ${batchAddResults.value.length - ok} 台`)
    await load()
  } catch (e) {
    ElMessage.error('批量添加失败：' + (e as Error).message)
  } finally {
    batchAdding.value = false
  }
}

async function exportConnections() {
  try {
    const picked = await Dialogs.SaveFile({
      Title: '导出连接',
      Filename: 'sshgo-connections.json',
    })
    const target = Array.isArray(picked) ? picked[0] : picked
    if (!target) return
    ioBusy.value = true
    const count = await ConnectionService.ExportConnections(target)
    ElMessage.success(`已导出 ${count} 个连接`)
  } catch (e) {
    ElMessage.error('导出失败：' + (e as Error).message)
  } finally {
    ioBusy.value = false
  }
}

async function importConnections() {
  try {
    const picked = await Dialogs.OpenFile({
      Title: '选择连接导入文件',
      CanChooseFiles: true,
      CanChooseDirectories: false,
    })
    const target = Array.isArray(picked) ? picked[0] : picked
    if (!target) return
    ioBusy.value = true
    const count = await ConnectionService.ImportConnections(target)
    ElMessage.success(`已导入 ${count} 个连接`)
    ioVisible.value = false
    await load()
  } catch (e) {
    ElMessage.error('导入失败：' + (e as Error).message)
  } finally {
    ioBusy.value = false
  }
}

function openBatchExec() {
  batchResults.value = []
  batchSelected.value = []
  batchExecVisible.value = true
}

async function runBatchExec() {
  if (!batchSelected.value.length) {
    ElMessage.warning('请至少选择一台机器')
    return
  }
  if (!batchCommand.value.trim()) {
    ElMessage.warning('请输入要执行的命令')
    return
  }
  batchRunning.value = true
  batchResults.value = []
  for (const id of batchSelected.value) {
    const conn = connections.find((c) => c.id === id)
    try {
      const result = await CommandService.Execute(id, batchCommand.value)
      batchResults.value.push({
        name: conn?.name || String(id),
        host: conn?.host || '',
        output: result.output,
        exitCode: result.exitCode,
        error: '',
      })
    } catch (e) {
      batchResults.value.push({
        name: conn?.name || String(id),
        host: conn?.host || '',
        output: '',
        exitCode: -1,
        error: (e as Error).message,
      })
    }
  }
  batchRunning.value = false
  ElMessage.success('批量执行完成')
}

function barColor(value: number): string {
  if (value >= 85) return '#ff6b6b'
  if (value >= 60) return '#f5c451'
  return '#4f8cff'
}

onMounted(load)
</script>

<template>
  <div class="page">
    <div class="page-header">
      <div>
        <h2 class="page-title">连接管理</h2>
        <p class="page-subtitle">保存与管理 SSH 服务器连接，保存前会自动进行连通性检测</p>
      </div>
      <div class="conn-toolbar">
        <el-button :icon="Plus" @click="openCreate">添加机器</el-button>
        <el-button :icon="Plus" @click="openBatchAdd">批量添加</el-button>
        <el-button :icon="Upload" @click="ioVisible = true">导入导出</el-button>
        <el-button :icon="VideoPlay" @click="openBatchExec">批量执行</el-button>
        <el-input v-model="query" placeholder="搜索名称 / 主机 / 用户" clearable style="width: 220px">
          <template #prefix><el-icon><Search /></el-icon></template>
        </el-input>
        <el-button :icon="Refresh" circle @click="load" />
      </div>
    </div>

    <div v-loading="loading">
      <div v-if="filtered.length" class="conn-grid">
        <div
          v-for="c in filtered"
          :key="c.id"
          class="conn-card clickable"
          :class="{ dimmed: statusKey(c) !== 'online' }"
          @click="startConnect(c)"
        >
          <div class="conn-card-head">
            <span class="conn-name">{{ c.name }}</span>
            <span class="status-tag" :class="statusKey(c)">{{ statusLabels[statusKey(c)] }}</span>
          </div>
          <div class="conn-addr">{{ c.username }}@{{ c.host }}:{{ c.port }}</div>

          <template v-if="statusKey(c) === 'online' && metricsOf(c)">
            <div class="metric-bars">
              <div class="bar-row">
                <span class="bar-label">CPU</span>
                <div class="bar-track">
                  <div
                    class="bar-fill"
                    :style="{ width: Math.min(metricsOf(c)!.cpuPercent, 100) + '%', background: barColor(metricsOf(c)!.cpuPercent) }"
                  ></div>
                </div>
                <span class="bar-val">{{ metricsOf(c)!.cpuPercent.toFixed(0) }}%</span>
              </div>
              <div class="bar-row">
                <span class="bar-label">内存</span>
                <div class="bar-track">
                  <div
                    class="bar-fill"
                    :style="{ width: Math.min(metricsOf(c)!.memPercent, 100) + '%', background: barColor(metricsOf(c)!.memPercent) }"
                  ></div>
                </div>
                <span class="bar-val">{{ metricsOf(c)!.memPercent.toFixed(0) }}%</span>
              </div>
              <div class="bar-row">
                <span class="bar-label">磁盘</span>
                <div class="bar-track">
                  <div
                    class="bar-fill"
                    :style="{ width: Math.min(metricsOf(c)!.diskPercent, 100) + '%', background: barColor(metricsOf(c)!.diskPercent) }"
                  ></div>
                </div>
                <span class="bar-val">{{ metricsOf(c)!.diskPercent.toFixed(0) }}%</span>
              </div>
            </div>
            <div class="conn-foot">
              <span class="foot-item">↑ {{ formatSpeed(metricsOf(c)!.netTxBps) }}</span>
              <span class="foot-item">↓ {{ formatSpeed(metricsOf(c)!.netRxBps) }}</span>
              <span class="foot-item">
                负载 {{ metricsOf(c)!.load1.toFixed(2) }} / {{ metricsOf(c)!.load5.toFixed(2) }} /
                {{ metricsOf(c)!.load15.toFixed(2) }}
              </span>
            </div>
          </template>
          <template v-else-if="statusKey(c) === 'offline'">
            <div class="offline-line">最后在线：{{ lastOnlineText(c) }}</div>
          </template>
          <template v-else>
            <div class="offline-line">
              {{ statusKey(c) === 'unknown' ? '监控采集已关闭' : '正在检测服务器状态…' }}
            </div>
          </template>

          <div class="conn-meta">
            <span class="tag" :class="{ key: c.authType === 'key' }">
              {{ c.authType === 'key' ? '私钥' : '密码' }}
            </span>
            <span class="tag" style="background: rgba(255,255,255,0.05); color: #9aa6ba; border-color: transparent">
              端口 {{ c.port }}
            </span>
          </div>
          <div class="conn-actions" @click.stop>
            <el-button type="primary" size="small" :icon="VideoPlay" @click="startConnect(c)">打开桌面</el-button>
            <el-button size="small" :icon="Edit" @click="openEdit(c)">编辑</el-button>
            <el-button size="small" type="danger" plain :icon="Delete" @click="remove(c)">删除</el-button>
          </div>
        </div>
      </div>
      <div v-else class="empty-box">
        <p style="font-size: 15px; margin-bottom: 16px">
          {{ query ? '没有匹配的连接' : '还没有保存任何连接' }}
        </p>
        <el-button v-if="!query" type="primary" :icon="Plus" @click="openCreate">新建第一个连接</el-button>
      </div>
    </div>

    <el-dialog
      v-model="dialogVisible"
      :title="editing ? '编辑连接' : '新建连接'"
      width="560px"
      destroy-on-close
    >
      <el-form label-width="88px" label-position="right">
        <el-form-item label="连接名称" required>
          <el-input v-model="form.name" placeholder="例如：生产服务器" maxlength="60" />
        </el-form-item>
        <el-form-item label="主机地址" required>
          <div style="display: flex; gap: 10px; width: 100%">
            <el-input v-model="form.host" placeholder="IP 或域名" style="flex: 1" />
            <el-input-number v-model="form.port" :min="1" :max="65535" controls-position="right" style="width: 120px" />
          </div>
        </el-form-item>
        <el-form-item label="用户名" required>
          <el-input v-model="form.username" placeholder="例如：root" />
        </el-form-item>
        <el-form-item label="认证方式">
          <el-radio-group v-model="form.authType">
            <el-radio-button value="password">密码</el-radio-button>
            <el-radio-button value="key">私钥</el-radio-button>
          </el-radio-group>
        </el-form-item>

        <template v-if="form.authType === 'password'">
          <el-form-item label="密码">
            <el-input
              v-model="form.password"
              type="password"
              show-password
              :placeholder="editing ? '留空表示不修改' : 'SSH 登录密码'"
            />
          </el-form-item>
        </template>
        <template v-else>
          <el-form-item label="私钥内容">
            <el-input
              v-model="form.privateKey"
              type="textarea"
              :rows="7"
              :placeholder="editing ? '留空表示不修改' : '粘贴 PEM 格式私钥内容'"
            />
          </el-form-item>
          <el-form-item label="私钥口令">
            <el-input
              v-model="form.passphrase"
              type="password"
              show-password
              :placeholder="editing ? '留空表示不修改' : '私钥有口令时填写（可选）'"
            />
          </el-form-item>
        </template>

        <el-form-item>
          <el-button :icon="Link" :loading="testing" @click="testConnection">检测连通性</el-button>
          <span v-if="testResult" :style="{ color: testResult.ok ? '#3fdd8f' : '#ff6b6b', fontSize: '12px' }">
            {{ testResult.message }}
          </span>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="save">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="batchAddVisible" title="批量添加机器" width="640px">
      <p class="dialog-tip">
        每行一台，格式：名称,主机,端口,用户,密码（端口可省略，默认 22；添加时会逐台检测连通性）
      </p>
      <el-input
        v-model="batchText"
        type="textarea"
        :rows="7"
        placeholder="生产服务器,192.168.1.10,22,root,密码&#10;测试机,192.168.1.11,root,密码"
      />
      <div v-if="batchAddResults.length" class="result-list">
        <div
          v-for="(r, i) in batchAddResults"
          :key="i"
          class="result-row"
          :class="{ ok: r.ok }"
        >
          <span class="result-name">{{ r.name }}（{{ r.host }}）</span>
          <span class="result-msg">{{ r.message }}</span>
        </div>
      </div>
      <template #footer>
        <el-button @click="batchAddVisible = false">关闭</el-button>
        <el-button type="primary" :loading="batchAdding" @click="submitBatchAdd">开始添加</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="ioVisible" title="导入导出连接" width="480px">
      <p class="dialog-tip">
        导出文件包含连接凭据，请妥善保管。导入时会写入本地加密存储，不会立即连接服务器。
      </p>
      <div class="io-actions">
        <el-button type="primary" :icon="Upload" :loading="ioBusy" @click="exportConnections">
          导出到文件
        </el-button>
        <el-button :loading="ioBusy" @click="importConnections">从文件导入</el-button>
      </div>
      <template #footer>
        <el-button @click="ioVisible = false">关闭</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="batchExecVisible" title="批量执行命令" width="760px">
      <p class="dialog-tip">选择机器并输入命令，命令将在每台远端服务器上依次执行。</p>
      <el-checkbox-group v-model="batchSelected" class="exec-select">
        <el-checkbox v-for="c in connections" :key="c.id" :value="c.id">
          {{ c.name }}（{{ c.username }}@{{ c.host }}）
        </el-checkbox>
      </el-checkbox-group>
      <el-input
        v-model="batchCommand"
        type="textarea"
        :rows="3"
        placeholder="例如：uname -a && uptime"
        style="margin-top: 10px"
      />
      <div v-if="batchResults.length" class="exec-results">
        <div v-for="(r, i) in batchResults" :key="i" class="exec-block">
          <div class="exec-head" :class="{ failed: r.exitCode !== 0 || r.error }">
            {{ r.name }}（{{ r.host }}）· 退出码 {{ r.exitCode }}
          </div>
          <pre class="exec-output">{{ r.error || r.output || '（无输出）' }}</pre>
        </div>
      </div>
      <template #footer>
        <el-button @click="batchExecVisible = false">关闭</el-button>
        <el-button type="primary" :loading="batchRunning" @click="runBatchExec">执行</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.conn-toolbar {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  justify-content: flex-end;
}

.conn-card.clickable {
  cursor: pointer;
}

.conn-card.dimmed {
  opacity: 0.6;
}

.status-tag {
  flex-shrink: 0;
  font-size: 11px;
  padding: 2px 9px;
  border-radius: 999px;
  font-weight: 600;
  white-space: nowrap;
}

.status-tag.online {
  color: #3fdd8f;
  background: rgba(63, 221, 143, 0.12);
  border: 1px solid rgba(63, 221, 143, 0.35);
}

.status-tag.offline {
  color: #9aa6ba;
  background: rgba(154, 166, 186, 0.12);
  border: 1px solid rgba(154, 166, 186, 0.28);
}

.status-tag.checking,
.status-tag.unknown {
  color: #9aa6ba;
  background: rgba(154, 166, 186, 0.1);
  border: 1px solid rgba(154, 166, 186, 0.22);
}

.metric-bars {
  display: flex;
  flex-direction: column;
  gap: 7px;
}

.bar-row {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 11px;
  color: var(--sshgo-text-dim);
}

.bar-label {
  width: 30px;
  flex-shrink: 0;
}

.bar-track {
  flex: 1;
  height: 6px;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.08);
  overflow: hidden;
}

.bar-fill {
  height: 100%;
  border-radius: 999px;
  transition: width 0.4s ease, background 0.4s ease;
}

.bar-val {
  width: 34px;
  text-align: right;
  font-family: Consolas, "Courier New", monospace;
  flex-shrink: 0;
}

.conn-foot {
  display: flex;
  flex-wrap: wrap;
  gap: 6px 14px;
  font-size: 11px;
  color: var(--sshgo-text-dim);
  font-family: Consolas, "Courier New", monospace;
}

.conn-foot .foot-item {
  white-space: nowrap;
}

.offline-line {
  font-size: 12px;
  color: var(--sshgo-text-dim);
}

.dialog-tip {
  margin: 0 0 12px;
  font-size: 12px;
  line-height: 1.7;
  color: var(--sshgo-text-dim);
}

.result-list {
  margin-top: 10px;
  max-height: 180px;
  overflow: auto;
  border: 1px solid var(--sshgo-border);
  border-radius: 9px;
  padding: 6px 10px;
}

.result-row {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  padding: 4px 0;
  font-size: 12px;
  color: #ff6b6b;
}

.result-row.ok {
  color: #3fdd8f;
}

.result-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.result-msg {
  flex-shrink: 0;
  color: var(--sshgo-text-dim);
}

.io-actions {
  display: flex;
  gap: 10px;
}

.exec-select {
  display: flex;
  flex-direction: column;
  gap: 4px;
  max-height: 180px;
  overflow: auto;
  padding: 8px 10px;
  border: 1px solid var(--sshgo-border);
  border-radius: 9px;
}

.exec-results {
  margin-top: 12px;
  max-height: 300px;
  overflow: auto;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.exec-block {
  border: 1px solid var(--sshgo-border);
  border-radius: 9px;
  overflow: hidden;
}

.exec-head {
  padding: 6px 10px;
  font-size: 12px;
  background: var(--sshgo-panel-soft);
  color: #3fdd8f;
}

.exec-head.failed {
  color: #ff6b6b;
}

.exec-output {
  margin: 0;
  padding: 10px 12px;
  background: #0b0e14;
  color: #c3cad6;
  font-family: Consolas, "Courier New", monospace;
  font-size: 12px;
  line-height: 1.6;
  white-space: pre-wrap;
  word-break: break-all;
  user-select: text;
  max-height: 160px;
  overflow: auto;
}
</style>
