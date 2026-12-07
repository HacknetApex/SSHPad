<script setup lang="ts">
import { onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { Events } from '@wailsio/runtime'
import * as echarts from 'echarts/core'
import { LineChart, GaugeChart } from 'echarts/charts'
import { GridComponent, TooltipComponent } from 'echarts/components'
import { CanvasRenderer } from 'echarts/renderers'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Refresh, CopyDocument, Delete, VideoPlay, VideoPause, RefreshRight } from '@element-plus/icons-vue'
import { MonitorService } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/services'
import { ConnectionService } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/services'
import type {
  ServerMetrics,
  SystemInfo,
  ProcessInfo,
  ServiceInfo,
  PanelCommand,
  MonitorUpdate,
} from '../../bindings/github.com/sshgo/sshgo-desktop/internal/model/models'
import { connections } from '../store'

echarts.use([LineChart, GaugeChart, GridComponent, TooltipComponent, CanvasRenderer])

const POINTS = 60

const props = defineProps<{ connectionId?: number }>()

const selectedId = ref<number | null>(props.connectionId ?? null)
const metrics = ref<ServerMetrics | null>(null)
const info = ref<SystemInfo | null>(null)
const processes = ref<ProcessInfo[]>([])
const services = ref<ServiceInfo[]>([])
const panels = ref<PanelCommand[]>([])
const tab = ref('process')
const online = ref(false)
const loadingProc = ref(false)
const loadingSvc = ref(false)
const loadingMetrics = ref(false)

const history = reactive<{ cpu: number[]; mem: number[] }>({ cpu: [], mem: [] })

const cpuEl = ref<HTMLDivElement>()
const memEl = ref<HTMLDivElement>()
const diskEl = ref<HTMLDivElement>()

let cpuChart: echarts.ECharts | null = null
let memChart: echarts.ECharts | null = null
let diskChart: echarts.ECharts | null = null
let monitorUnsub: (() => void) | null = null
let tick = 0
let busy = false

function lineOption(name: string, color: string) {
  return {
    animationDurationUpdate: 400,
    grid: { left: 6, right: 6, top: 10, bottom: 6, containLabel: false },
    xAxis: { type: 'category', show: false, boundaryGap: false, data: Array.from({ length: POINTS }, (_, i) => i) },
    yAxis: { type: 'value', min: 0, max: 100, show: false },
    tooltip: {
      trigger: 'axis',
      backgroundColor: '#1a2029',
      borderColor: '#2a3342',
      textStyle: { color: '#e6eaf2', fontSize: 12 },
      formatter: (params: any) => {
        const p = Array.isArray(params) ? params[0] : params
        return `${name}：${p.value}%`
      },
    },
    series: [
      {
        type: 'line',
        smooth: true,
        symbol: 'none',
        lineStyle: { color, width: 2 },
        areaStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: hexToRgba(color, 0.35) },
            { offset: 1, color: hexToRgba(color, 0.02) },
          ]),
        },
        data: [] as number[],
      },
    ],
  }
}

function hexToRgba(hex: string, alpha: number) {
  const value = hex.replace('#', '')
  const r = parseInt(value.substring(0, 2), 16)
  const g = parseInt(value.substring(2, 4), 16)
  const b = parseInt(value.substring(4, 6), 16)
  return `rgba(${r}, ${g}, ${b}, ${alpha})`
}

function initCharts() {
  if (cpuEl.value) {
    cpuChart = echarts.init(cpuEl.value)
    cpuChart.setOption(lineOption('CPU', '#4f8cff'))
  }
  if (memEl.value) {
    memChart = echarts.init(memEl.value)
    memChart.setOption(lineOption('内存', '#22d3ee'))
  }
  if (diskEl.value) {
    diskChart = echarts.init(diskEl.value)
    diskChart.setOption({
      animationDurationUpdate: 500,
      series: [
        {
          type: 'gauge',
          startAngle: 220,
          endAngle: -40,
          min: 0,
          max: 100,
          radius: '92%',
          progress: { show: true, width: 10, itemStyle: { color: '#f5c451' } },
          axisLine: { lineStyle: { width: 10, color: [[1, '#2a3342']] } },
          pointer: { show: false },
          axisTick: { show: false },
          splitLine: { show: false },
          axisLabel: { show: false },
          anchor: { show: false },
          detail: {
            formatter: '{value}%',
            color: '#e6eaf2',
            fontSize: 22,
            fontWeight: 700,
            offsetCenter: [0, '0%'],
          },
          title: { show: false },
          data: [{ value: 0 }],
        },
      ],
    })
  }
}

function renderCharts() {
  if (!metrics.value) return
  cpuChart?.setOption({ series: [{ data: history.cpu }] })
  memChart?.setOption({ series: [{ data: history.mem }] })
  diskChart?.setOption({ series: [{ data: [{ value: metrics.value.diskPercent }] }] })
}

function resetCharts() {
  history.cpu = []
  history.mem = []
  cpuChart?.setOption({ series: [{ data: [] }] })
  memChart?.setOption({ series: [{ data: [] }] })
  diskChart?.setOption({ series: [{ data: [{ value: 0 }] }] })
}

function pushHistory(m: ServerMetrics) {
  history.cpu.push(m.cpuPercent)
  history.mem.push(m.memPercent)
  if (history.cpu.length > POINTS) history.cpu.shift()
  if (history.mem.length > POINTS) history.mem.shift()
}

async function loadMetrics() {
  if (!selectedId.value || busy) return
  busy = true
  loadingMetrics.value = true
  try {
    const m = await MonitorService.GetMetrics(selectedId.value)
    metrics.value = m
    online.value = true
    pushHistory(m)
    renderCharts()
    tick++
    if (tick === 1 || tick % 15 === 0) await loadInfo()
  } catch {
    online.value = false
  } finally {
    busy = false
    loadingMetrics.value = false
  }
}

async function loadInfo() {
  if (!selectedId.value) return
  try {
    info.value = await MonitorService.GetSystemInfo(selectedId.value)
  } catch {
    /* 静默忽略，指标轮询会反映在线状态 */
  }
}

async function loadProcesses() {
  if (!selectedId.value) return
  loadingProc.value = true
  try {
    processes.value = (await MonitorService.ListProcesses(selectedId.value)) ?? []
  } catch (e) {
    ElMessage.error('获取进程列表失败：' + (e as Error).message)
  } finally {
    loadingProc.value = false
  }
}

async function loadServices() {
  if (!selectedId.value) return
  loadingSvc.value = true
  try {
    services.value = (await MonitorService.ListServices(selectedId.value)) ?? []
  } catch (e) {
    ElMessage.error('获取服务状态失败：' + (e as Error).message)
  } finally {
    loadingSvc.value = false
  }
}

async function killProcess(p: ProcessInfo) {
  if (!selectedId.value) return
  try {
    await ElMessageBox.confirm(`确定结束进程「${p.command}」(${p.pid}) 吗？`, '结束进程', {
      type: 'warning',
      confirmButtonText: '结束',
      cancelButtonText: '取消',
    })
    await MonitorService.KillProcess(selectedId.value, p.pid)
    ElMessage.success('进程已结束')
    await loadProcesses()
  } catch (e) {
    if (e !== 'cancel') ElMessage.error((e as Error).message)
  }
}

async function controlService(s: ServiceInfo, action: 'start' | 'stop' | 'restart') {
  if (!selectedId.value) return
  try {
    await MonitorService.ControlService(selectedId.value, s.name, action)
    ElMessage.success('操作成功')
    await loadServices()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function copyCommand(cmd: string) {
  try {
    await navigator.clipboard.writeText(cmd)
    ElMessage.success('命令已复制')
  } catch {
    ElMessage.error('复制失败，请手动选择复制')
  }
}

async function onServerChange() {
  online.value = false
  metrics.value = null
  info.value = null
  processes.value = []
  services.value = []
  resetCharts()
  tick = 0
  if (!selectedId.value) return
  await loadInfo()
  await loadMetrics()
  if (tab.value === 'process') await loadProcesses()
  if (tab.value === 'service') await loadServices()
}

watch(selectedId, onServerChange)
watch(tab, (value) => {
  if (value === 'process' && !processes.value.length) loadProcesses()
  if (value === 'service' && !services.value.length) loadServices()
})

function formatKB(kb: number) {
  if (kb >= 1024 * 1024) return (kb / 1024 / 1024).toFixed(1) + ' GB'
  if (kb >= 1024) return (kb / 1024).toFixed(0) + ' MB'
  return kb + ' KB'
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

function serviceTagType(active: string) {
  if (active === 'active') return 'success'
  if (active === 'failed') return 'danger'
  return 'info'
}

function handleResize() {
  cpuChart?.resize()
  memChart?.resize()
  diskChart?.resize()
}

onMounted(async () => {
  initCharts()
  window.addEventListener('resize', handleResize)
  monitorUnsub = Events.On('monitor:metrics', (ev: any) => {
    const update = ev.data as MonitorUpdate
    if (!update || !selectedId.value || update.connectionId !== selectedId.value) return
    if (!update.online) {
      online.value = false
      return
    }
    metrics.value = update.metrics
    online.value = true
    pushHistory(update.metrics)
    renderCharts()
    tick++
    if (tick === 1 || tick % 15 === 0) loadInfo()
  })
  if (!connections.length) {
    try {
      const list = (await ConnectionService.ListConnections()) ?? []
      connections.splice(0, connections.length, ...list)
    } catch {
      /* 忽略 */
    }
  }
  try {
    panels.value = (await MonitorService.ListPanelCommands()) ?? []
  } catch {
    /* 忽略 */
  }
  if (selectedId.value) await onServerChange()
})

onBeforeUnmount(() => {
  monitorUnsub?.()
  monitorUnsub = null
  window.removeEventListener('resize', handleResize)
  cpuChart?.dispose()
  memChart?.dispose()
  diskChart?.dispose()
  cpuChart = memChart = diskChart = null
})
</script>

<template>
  <div class="page">
    <div class="page-header">
      <div>
        <h2 class="page-title">服务器面板</h2>
        <p class="page-subtitle">实时监控 CPU / 内存 / 磁盘，管理进程与服务</p>
      </div>
      <div style="display: flex; gap: 10px; align-items: center">
        <el-select
          v-if="!connectionId"
          v-model="selectedId"
          placeholder="选择服务器"
          style="width: 260px"
          clearable
          filterable
        >
          <el-option
            v-for="c in connections"
            :key="c.id"
            :label="`${c.name}（${c.host}）`"
            :value="c.id"
          />
        </el-select>
        <el-button
          :icon="Refresh"
          :loading="loadingMetrics"
          :disabled="!selectedId"
          @click="loadMetrics"
        >
          刷新
        </el-button>
      </div>
    </div>

    <div v-show="!selectedId" class="placeholder" style="height: 60%">
      <div class="big">◔</div>
      <div>请选择一台服务器查看监控面板</div>
    </div>

    <div v-show="!!selectedId">
      <div v-if="!online && !metrics" class="card" style="padding: 40px; text-align: center; color: #8b95a8">
        正在连接服务器采集数据…
      </div>

      <div class="metric-grid">
        <div class="metric-card card">
          <div class="metric-head">
            <span>CPU 使用率</span>
            <span class="metric-value">{{ metrics ? metrics.cpuPercent.toFixed(1) : '--' }}<small>%</small></span>
          </div>
          <div ref="cpuEl" class="chart-box"></div>
          <div class="metric-foot">
            负载 {{ metrics ? `${metrics.load1} / ${metrics.load5} / ${metrics.load15}` : '--' }}
          </div>
        </div>

        <div class="metric-card card">
          <div class="metric-head">
            <span>内存使用率</span>
            <span class="metric-value">{{ metrics ? metrics.memPercent.toFixed(1) : '--' }}<small>%</small></span>
          </div>
          <div ref="memEl" class="chart-box"></div>
          <div class="metric-foot">
            {{ metrics ? `${formatKB(metrics.memUsedKb)} / ${formatKB(metrics.memTotalKb)}` : '--' }}
          </div>
        </div>

        <div class="metric-card card">
          <div class="metric-head">
            <span>磁盘使用率</span>
            <span class="metric-value">{{ metrics ? metrics.diskPercent.toFixed(1) : '--' }}<small>%</small></span>
          </div>
          <div ref="diskEl" class="chart-box"></div>
          <div class="metric-foot">
            {{ metrics ? `${formatKB(metrics.diskUsedKb)} / ${formatKB(metrics.diskTotalKb)}` : '--' }}
          </div>
        </div>
      </div>

      <div class="info-card card">
        <div class="info-item"><span class="label">主机名</span><span>{{ info?.hostname || '-' }}</span></div>
        <div class="info-item"><span class="label">操作系统</span><span>{{ info?.os || '-' }}</span></div>
        <div class="info-item"><span class="label">内核</span><span>{{ info?.kernel || '-' }}</span></div>
        <div class="info-item"><span class="label">架构</span><span>{{ info?.arch || '-' }}</span></div>
        <div class="info-item"><span class="label">运行时间</span><span>{{ info ? formatUptime(info.uptimeSeconds) : '-' }}</span></div>
        <div class="info-item">
          <span class="label">负载</span>
          <span>{{ info ? `${info.load1} / ${info.load5} / ${info.load15}` : '-' }}</span>
        </div>
      </div>

      <el-tabs v-model="tab" class="panel-tabs">
        <el-tab-pane label="进程管理" name="process">
          <div style="display: flex; justify-content: flex-end; margin-bottom: 10px">
            <el-button size="small" :icon="Refresh" :loading="loadingProc" @click="loadProcesses">刷新进程</el-button>
          </div>
          <el-table :data="processes" v-loading="loadingProc" height="360" size="small" stripe>
            <el-table-column prop="pid" label="PID" width="80" />
            <el-table-column prop="user" label="用户" width="110" />
            <el-table-column prop="cpu" label="CPU%" width="90">
              <template #default="{ row }">{{ row.cpu }}%</template>
            </el-table-column>
            <el-table-column prop="mem" label="内存%" width="90">
              <template #default="{ row }">{{ row.mem }}%</template>
            </el-table-column>
            <el-table-column prop="command" label="命令" min-width="200" show-overflow-tooltip />
            <el-table-column label="操作" width="110" align="right">
              <template #default="{ row }">
                <el-button size="small" type="danger" plain :icon="Delete" @click="killProcess(row)">结束</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>

        <el-tab-pane label="服务管理" name="service">
          <div style="display: flex; justify-content: flex-end; margin-bottom: 10px">
            <el-button size="small" :icon="Refresh" :loading="loadingSvc" @click="loadServices">刷新服务</el-button>
          </div>
          <div v-loading="loadingSvc">
            <div v-if="!services.length" class="empty-box">未检测到常见服务</div>
            <div v-else class="service-list">
              <div v-for="s in services" :key="s.name" class="service-row card">
                <div class="service-name">
                  <span>{{ s.name }}</span>
                  <el-tag size="small" :type="serviceTagType(s.active)">{{ s.active }}</el-tag>
                  <el-tag size="small" type="info" effect="plain">{{ s.enabled }}</el-tag>
                </div>
                <div style="display: flex; gap: 8px">
                  <el-button size="small" :icon="VideoPlay" @click="controlService(s, 'start')">启动</el-button>
                  <el-button size="small" :icon="VideoPause" @click="controlService(s, 'stop')">停止</el-button>
                  <el-button size="small" :icon="RefreshRight" @click="controlService(s, 'restart')">重启</el-button>
                </div>
              </div>
            </div>
          </div>
        </el-tab-pane>

        <el-tab-pane label="面板安装" name="panel">
          <p style="color: #8b95a8; font-size: 13px; margin-top: 0">
            以下命令仅供参考，SSHPad 不会代为执行，请在终端中自行确认后运行。
          </p>
          <div v-for="p in panels" :key="p.name" class="panel-item card">
            <div class="panel-head">
              <div>
                <div style="font-weight: 600">{{ p.name }}</div>
                <div style="font-size: 12px; color: #8b95a8">{{ p.description }}</div>
              </div>
              <el-button size="small" :icon="CopyDocument" @click="copyCommand(p.command)">复制命令</el-button>
            </div>
            <pre class="cmd-block">{{ p.command }}</pre>
          </div>
        </el-tab-pane>
      </el-tabs>
    </div>
  </div>
</template>

<style scoped>
.metric-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 14px;
  margin-bottom: 14px;
}

.metric-card {
  padding: 14px 16px;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.metric-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  font-size: 13px;
  color: #8b95a8;
}

.metric-value {
  font-size: 22px;
  font-weight: 700;
  color: #e6eaf2;
}

.metric-value small {
  font-size: 12px;
  font-weight: 400;
  color: #8b95a8;
  margin-left: 2px;
}

.chart-box {
  height: 82px;
  width: 100%;
}

.metric-foot {
  font-size: 12px;
  color: #6d7789;
}

.info-card {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 12px 24px;
  padding: 16px 18px;
}

.info-item {
  display: flex;
  gap: 10px;
  font-size: 13px;
  min-width: 0;
}

.info-item .label {
  color: #8b95a8;
  flex-shrink: 0;
}

.info-item span:last-child {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.panel-tabs {
  margin-top: 18px;
}

.service-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.service-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 14px;
}

.service-name {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 14px;
}

.panel-item {
  padding: 14px 16px;
  margin-bottom: 12px;
}

.panel-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 10px;
}

.cmd-block {
  margin: 0;
  padding: 10px 12px;
  background: #0b0e14;
  border: 1px solid #2a3342;
  border-radius: 8px;
  font-family: Consolas, "Courier New", monospace;
  font-size: 12px;
  color: #9cc0ff;
  white-space: pre-wrap;
  word-break: break-all;
  user-select: text;
}
</style>
