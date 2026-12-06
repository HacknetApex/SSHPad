<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { Coin, Document, FolderOpened, HomeFilled, Setting } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import type { Component } from 'vue'
import { FileService, MonitorService } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/services'
import type { DiskPartition, SystemInfo } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/model/models'
import FileBrowser from '../components/FileBrowser.vue'
import type { DesktopState, WindowState } from '../desktop/types'

const props = defineProps<{ win: WindowState; desktop: DesktopState }>()

const connectionId = computed(() => Number(props.win.payload?.connectionId || props.desktop.connectionId) || 0)

const info = ref<SystemInfo | null>(null)
const disks = ref<DiskPartition[]>([])
const home = ref('')
const activePath = ref('')
const reloadKey = ref(0)
const loading = ref(false)

interface QuickLocation {
  label: string
  path: string
  icon: Component
}

const quickLocations = computed<QuickLocation[]>(() => [
  { label: '主目录', path: home.value || '/', icon: HomeFilled },
  { label: '根目录', path: '/', icon: FolderOpened },
  { label: '配置目录', path: '/etc', icon: Setting },
  { label: '站点目录', path: '/var/www', icon: FolderOpened },
  { label: '日志目录', path: '/var/log', icon: Document },
  { label: '可选目录', path: '/opt', icon: Coin },
])

const browserKey = computed(() => `${activePath.value}::${reloadKey.value}`)

async function load() {
  loading.value = true
  try {
    const [sys, parts, homeDir] = await Promise.all([
      MonitorService.GetSystemInfo(connectionId.value),
      FileService.DiskPartitions(connectionId.value),
      FileService.HomeDir(connectionId.value),
    ])
    info.value = sys
    disks.value = parts ?? []
    home.value = homeDir || '/'
    if (!activePath.value) activePath.value = home.value
  } catch (e) {
    ElMessage.error('读取服务器信息失败：' + (e as Error).message)
  } finally {
    loading.value = false
  }
}

function openPath(target: string) {
  if (!target) return
  activePath.value = target
  reloadKey.value += 1
}

function refresh() {
  reloadKey.value += 1
}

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

function diskColor(percent: number) {
  if (percent >= 85) return '#ff6b6b'
  if (percent >= 60) return '#f5c451'
  return 'var(--sshgo-primary)'
}

onMounted(load)
</script>

<template>
  <div class="thispc" v-loading="loading">
    <aside class="pc-side">
      <div class="side-section">
        <div class="side-title">快速访问</div>
        <button
          v-for="loc in quickLocations"
          :key="loc.path"
          class="side-item"
          :class="{ active: activePath === loc.path }"
          type="button"
          @click="openPath(loc.path)"
        >
          <el-icon class="side-icon"><component :is="loc.icon" /></el-icon>
          <span class="side-text">
            <span class="side-label">{{ loc.label }}</span>
            <span class="side-path">{{ loc.path }}</span>
          </span>
        </button>
      </div>

      <div class="side-section">
        <div class="side-title">磁盘</div>
        <button
          v-for="disk in disks"
          :key="disk.mount"
          class="disk-item"
          :class="{ active: activePath === disk.mount }"
          type="button"
          @click="openPath(disk.mount)"
        >
          <div class="disk-line">
            <span class="disk-mount">{{ disk.mount }}</span>
            <span class="disk-pct">{{ disk.percent.toFixed(0) }}%</span>
          </div>
          <div class="disk-bar">
            <div
              class="disk-fill"
              :style="{ width: Math.min(disk.percent, 100) + '%', background: diskColor(disk.percent) }"
            ></div>
          </div>
          <div class="disk-meta">{{ formatKB(disk.usedKb) }} / {{ formatKB(disk.totalKb) }}</div>
        </button>
        <div v-if="!disks.length" class="side-empty">未读取到磁盘</div>
      </div>

      <div class="side-section devices">
        <div class="side-title">设备信息</div>
        <div class="device-row"><span>主机名</span><strong>{{ info?.hostname || '-' }}</strong></div>
        <div class="device-row"><span>系统</span><strong>{{ info?.os || '-' }}</strong></div>
        <div class="device-row"><span>内核</span><strong>{{ info?.kernel || '-' }}</strong></div>
        <div class="device-row"><span>架构</span><strong>{{ info?.arch || '-' }}</strong></div>
        <div class="device-row"><span>运行</span><strong>{{ info ? formatUptime(info.uptimeSeconds) : '-' }}</strong></div>
      </div>
    </aside>

    <section class="pc-main">
      <div class="pc-toolbar">
        <div class="pc-path">
          <span class="path-label">当前位置</span>
          <span class="path-value">{{ activePath || '加载中…' }}</span>
        </div>
        <el-button size="small" @click="refresh">刷新</el-button>
      </div>
      <FileBrowser
        v-if="activePath"
        :key="browserKey"
        :connection-id="connectionId"
        :initial-path="activePath"
      />
      <div v-else class="placeholder" style="flex: 1">
        <div class="big">▤</div>
        <div>正在读取远程目录…</div>
      </div>
    </section>
  </div>
</template>

<style scoped>
.thispc {
  flex: 1;
  min-height: 0;
  display: flex;
  overflow: hidden;
}

.pc-side {
  width: 224px;
  flex-shrink: 0;
  border-right: 1px solid var(--sshgo-border);
  background: var(--sshgo-sidebar);
  overflow-y: auto;
  padding: 12px 10px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.side-section {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.side-title {
  font-size: 11px;
  color: var(--sshgo-text-dim);
  padding: 0 8px 4px;
}

.side-item {
  display: flex;
  align-items: center;
  gap: 9px;
  width: 100%;
  padding: 8px;
  border-radius: 8px;
  border: 1px solid transparent;
  background: transparent;
  color: var(--sshgo-text);
  cursor: pointer;
  text-align: left;
}

.side-item:hover {
  background: rgba(127, 127, 127, 0.12);
}

.side-item.active {
  background: rgba(79, 140, 255, 0.16);
  border-color: rgba(79, 140, 255, 0.35);
}

.side-icon {
  font-size: 16px;
  color: var(--sshgo-primary);
  flex-shrink: 0;
}

.side-text {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.side-label {
  font-size: 13px;
}

.side-path {
  font-size: 10px;
  color: var(--sshgo-text-dim);
  font-family: Consolas, "Courier New", monospace;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.disk-item {
  display: flex;
  flex-direction: column;
  gap: 5px;
  width: 100%;
  padding: 8px;
  border-radius: 8px;
  border: 1px solid transparent;
  background: transparent;
  color: var(--sshgo-text);
  cursor: pointer;
  text-align: left;
}

.disk-item:hover {
  background: rgba(127, 127, 127, 0.12);
}

.disk-item.active {
  background: rgba(79, 140, 255, 0.16);
  border-color: rgba(79, 140, 255, 0.35);
}

.disk-line {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 12px;
  font-weight: 600;
}

.disk-pct {
  color: var(--sshgo-text-dim);
  font-weight: 400;
  font-family: Consolas, "Courier New", monospace;
}

.disk-bar {
  height: 5px;
  border-radius: 999px;
  background: rgba(127, 127, 127, 0.18);
  overflow: hidden;
}

.disk-fill {
  height: 100%;
  border-radius: 999px;
}

.disk-meta {
  font-size: 10px;
  color: var(--sshgo-text-dim);
  font-family: Consolas, "Courier New", monospace;
}

.side-empty {
  font-size: 11px;
  color: var(--sshgo-text-dim);
  padding: 4px 8px;
}

.devices {
  margin-top: auto;
  padding-top: 10px;
  border-top: 1px solid var(--sshgo-border);
}

.device-row {
  display: flex;
  justify-content: space-between;
  gap: 10px;
  font-size: 11px;
  color: var(--sshgo-text-dim);
  padding: 2px 8px;
}

.device-row strong {
  color: var(--sshgo-text);
  font-weight: 500;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.pc-main {
  flex: 1;
  min-width: 0;
  min-height: 0;
  display: flex;
  flex-direction: column;
  padding: 12px 14px;
  gap: 10px;
}

.pc-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-shrink: 0;
}

.pc-path {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
  font-size: 12px;
}

.path-label {
  color: var(--sshgo-text-dim);
  flex-shrink: 0;
}

.path-value {
  font-family: Consolas, "Courier New", monospace;
  color: var(--sshgo-text);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
