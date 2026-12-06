<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Refresh, Delete } from '@element-plus/icons-vue'
import { MonitorService } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/services'
import type {
  ProcessInfo,
  ServiceInfo,
  ServerMetrics,
  SystemInfo,
} from '../../bindings/github.com/sshgo/sshgo-desktop/internal/model/models'
import { monitorState } from '../store'
import type { DesktopState, WindowState } from '../desktop/types'

const props = defineProps<{ win: WindowState; desktop: DesktopState }>()

const connectionId = computed(() => Number(props.win.payload?.connectionId || props.desktop.connectionId) || 0)

const tab = ref<'processes' | 'performance' | 'services'>('processes')
const loading = ref(false)
const processes = ref<ProcessInfo[]>([])
const services = ref<ServiceInfo[]>([])
const info = ref<SystemInfo | null>(null)
const fetchedMetrics = ref<ServerMetrics | null>(null)

const metrics = computed<ServerMetrics | null>(
  () => monitorState.updates[connectionId.value]?.metrics ?? fetchedMetrics.value
)

async function loadAll() {
  if (!connectionId.value) return
  loading.value = true
  try {
    const [sys, procs, svcs, m] = await Promise.all([
      MonitorService.GetSystemInfo(connectionId.value),
      MonitorService.ListProcesses(connectionId.value),
      MonitorService.ListServices(connectionId.value),
      MonitorService.GetMetrics(connectionId.value),
    ])
    info.value = sys
    processes.value = procs ?? []
    services.value = svcs ?? []
    fetchedMetrics.value = m
  } catch (e) {
    ElMessage.error('读取任务管理器数据失败：' + (e as Error).message)
  } finally {
    loading.value = false
  }
}

async function refresh() {
  await loadAll()
  ElMessage.success('已刷新')
}

async function killProcess(row: ProcessInfo) {
  try {
    await ElMessageBox.confirm(
      `确定结束进程 ${row.command}（PID ${row.pid}）吗？`,
      '结束进程',
      { type: 'warning', confirmButtonText: '结束', cancelButtonText: '取消' }
    )
    await MonitorService.KillProcess(connectionId.value, row.pid)
    ElMessage.success('进程已结束')
    processes.value = (await MonitorService.ListProcesses(connectionId.value)) ?? []
  } catch (e) {
    if (e !== 'cancel') ElMessage.error('操作失败：' + (e as Error).message)
  }
}

async function controlService(row: ServiceInfo, action: 'start' | 'stop' | 'restart') {
  const labels = { start: '启动', stop: '停止', restart: '重启' }
  try {
    await ElMessageBox.confirm(`确定${labels[action]}服务 ${row.name} 吗？`, `${labels[action]}服务`, {
      type: 'warning',
      confirmButtonText: labels[action],
      cancelButtonText: '取消',
    })
    await MonitorService.ControlService(connectionId.value, row.name, action)
    ElMessage.success(`${row.name} ${labels[action]}成功`)
    services.value = (await MonitorService.ListServices(connectionId.value)) ?? []
  } catch (e) {
    if (e !== 'cancel') ElMessage.error('操作失败：' + (e as Error).message)
  }
}

function formatKB(kb: number) {
  if (kb >= 1024 * 1024) return (kb / 1024 / 1024).toFixed(1) + ' GB'
  if (kb >= 1024) return (kb / 1024).toFixed(0) + ' MB'
  return kb + ' KB'
}

function formatSpeed(bps: number) {
  if (bps >= 1024 * 1024) return (bps / 1024 / 1024).toFixed(2) + ' MB/s'
  if (bps >= 1024) return (bps / 1024).toFixed(1) + ' KB/s'
  return bps + ' B/s'
}

function formatUptime(sec: number) {
  if (!sec) return '-'
  const d = Math.floor(sec / 86400)
  const h = Math.floor((sec % 86400) / 3600)
  const m = Math.floor((sec % 3600) / 60)
  if (d > 0) return `${d} 天 ${h} 小时`
  if (h > 0) return `${h} 小时 ${m} 分`
  return `${m} 分钟`
}

function barColor(value: number) {
  if (value >= 85) return '#ff6b6b'
  if (value >= 60) return '#f5c451'
  return 'var(--sshgo-primary)'
}

const perfRows = computed(() => {
  const m = metrics.value
  if (!m) return []
  return [
    { label: 'CPU 使用率', value: m.cpuPercent, detail: `${m.cpuPercent.toFixed(1)}%` },
    {
      label: '内存使用率',
      value: m.memPercent,
      detail: `${formatKB(m.memUsedKb)} / ${formatKB(m.memTotalKb)}`,
    },
    {
      label: '磁盘使用率',
      value: m.diskPercent,
      detail: `${formatKB(m.diskUsedKb)} / ${formatKB(m.diskTotalKb)}`,
    },
  ]
})

onMounted(loadAll)
</script>

<template>
  <div class="page task-manager" v-loading="loading">
    <div class="page-header">
      <div>
        <h2 class="page-title">任务管理器</h2>
        <p class="page-subtitle">{{ desktop.username }}@{{ desktop.host }} 的进程、性能与服务</p>
      </div>
      <el-button :icon="Refresh" size="small" @click="refresh">刷新</el-button>
    </div>

    <el-tabs v-model="tab" class="tm-tabs">
      <el-tab-pane label="进程" name="processes">
        <el-table :data="processes" size="small" height="100%" stripe>
          <el-table-column prop="pid" label="PID" width="76" />
          <el-table-column prop="user" label="用户" width="110" />
          <el-table-column label="CPU" width="80">
            <template #default="{ row }">{{ row.cpu.toFixed(1) }}%</template>
          </el-table-column>
          <el-table-column label="内存" width="80">
            <template #default="{ row }">{{ row.mem.toFixed(1) }}%</template>
          </el-table-column>
          <el-table-column label="常驻内存" width="110">
            <template #default="{ row }">{{ formatKB(row.rssKb) }}</template>
          </el-table-column>
          <el-table-column prop="command" label="命令" min-width="220" show-overflow-tooltip />
          <el-table-column label="操作" width="96" align="right">
            <template #default="{ row }">
              <el-button size="small" type="danger" plain :icon="Delete" @click="killProcess(row)">
                结束
              </el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>

      <el-tab-pane label="性能" name="performance">
        <div class="perf-body">
          <div class="perf-card card">
            <div class="perf-title">系统</div>
            <div class="perf-row"><span>主机名</span><strong>{{ info?.hostname || '-' }}</strong></div>
            <div class="perf-row"><span>系统</span><strong>{{ info?.os || '-' }}</strong></div>
            <div class="perf-row"><span>内核</span><strong>{{ info?.kernel || '-' }}</strong></div>
            <div class="perf-row"><span>运行时间</span><strong>{{ info ? formatUptime(info.uptimeSeconds) : '-' }}</strong></div>
            <div class="perf-row">
              <span>负载</span>
              <strong>{{ metrics ? `${metrics.load1.toFixed(2)} / ${metrics.load5.toFixed(2)} / ${metrics.load15.toFixed(2)}` : '-' }}</strong>
            </div>
            <div class="perf-row">
              <span>实时网速</span>
              <strong v-if="metrics">↑ {{ formatSpeed(metrics.netTxBps) }} · ↓ {{ formatSpeed(metrics.netRxBps) }}</strong>
              <strong v-else>-</strong>
            </div>
          </div>

          <div class="perf-card card">
            <div class="perf-title">资源占用</div>
            <div v-for="row in perfRows" :key="row.label" class="usage-row">
              <div class="usage-head">
                <span>{{ row.label }}</span>
                <span class="usage-detail">{{ row.detail }}</span>
              </div>
              <div class="usage-bar">
                <div
                  class="usage-fill"
                  :style="{ width: Math.min(row.value, 100) + '%', background: barColor(row.value) }"
                ></div>
              </div>
            </div>
            <div v-if="!perfRows.length" class="empty-box" style="padding: 20px">暂无性能数据</div>
          </div>
        </div>
      </el-tab-pane>

      <el-tab-pane label="服务" name="services">
        <el-table :data="services" size="small" height="100%" stripe>
          <el-table-column prop="name" label="服务名" min-width="180" />
          <el-table-column label="运行状态" width="110">
            <template #default="{ row }">
              <span class="svc-state" :class="{ active: row.active === 'active' }">{{ row.active }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="enabled" label="开机启动" width="110" />
          <el-table-column label="操作" width="220" align="right">
            <template #default="{ row }">
              <el-button size="small" @click="controlService(row, 'start')">启动</el-button>
              <el-button size="small" @click="controlService(row, 'restart')">重启</el-button>
              <el-button size="small" type="danger" plain @click="controlService(row, 'stop')">停止</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<style scoped>
.task-manager {
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.task-manager .page-header {
  flex-shrink: 0;
}

.tm-tabs {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
}

.tm-tabs :deep(.el-tabs__content) {
  flex: 1;
  min-height: 0;
}

.tm-tabs :deep(.el-tab-pane) {
  height: 100%;
}

.perf-body {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(320px, 1fr));
  gap: 14px;
  height: 100%;
  align-content: start;
}

.perf-card {
  padding: 16px 18px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.perf-title {
  font-size: 14px;
  font-weight: 700;
  margin-bottom: 4px;
}

.perf-row {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  font-size: 12px;
  color: var(--sshgo-text-dim);
  border-top: 1px solid var(--sshgo-border);
  padding-top: 8px;
}

.perf-row strong {
  color: var(--sshgo-text);
  font-weight: 500;
  text-align: right;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.usage-row {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.usage-head {
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  color: var(--sshgo-text-dim);
}

.usage-detail {
  font-family: Consolas, "Courier New", monospace;
}

.usage-bar {
  height: 7px;
  border-radius: 999px;
  background: rgba(127, 127, 127, 0.18);
  overflow: hidden;
}

.usage-fill {
  height: 100%;
  border-radius: 999px;
  transition: width 0.35s ease;
}

.svc-state {
  font-size: 11px;
  padding: 2px 8px;
  border-radius: 999px;
  color: var(--sshgo-text-dim);
  background: rgba(127, 127, 127, 0.14);
}

.svc-state.active {
  color: #3fdd8f;
  background: rgba(63, 221, 143, 0.14);
}
</style>
