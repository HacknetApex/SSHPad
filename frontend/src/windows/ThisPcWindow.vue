<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { Coin, Document, FolderOpened, HomeFilled, Refresh, Setting } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import type { Component } from 'vue'
import { FileService, MonitorService } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/services'
import type { DiskPartition, SystemInfo } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/model/models'
import { focusWindow, openWindow } from '../desktop/desktopStore'
import type { DesktopState, WindowState } from '../desktop/types'

const props = defineProps<{ win: WindowState; desktop: DesktopState }>()

const connectionId = computed(() => Number(props.win.payload?.connectionId || props.desktop.connectionId) || 0)

const info = ref<SystemInfo | null>(null)
const disks = ref<DiskPartition[]>([])
const home = ref('')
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

async function load() {
  if (!connectionId.value) return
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
  } catch (e) {
    ElMessage.error('读取服务器信息失败：' + (e as Error).message)
  } finally {
    loading.value = false
  }
}

function openInFiles(path: string) {
  const existing = props.desktop.windows.find((w) => w.kind === 'files')
  if (existing) {
    existing.payload = { ...(existing.payload || {}), connectionId: connectionId.value, path }
    focusWindow(props.desktop.id, existing.id)
    return
  }
  openWindow(props.desktop.id, 'files', {
    title: '文件管理',
    payload: { connectionId: connectionId.value, path },
  })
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
  <div class="page thispc" v-loading="loading">
    <div class="page-header">
      <div>
        <h2 class="page-title">此电脑</h2>
        <p class="page-subtitle">{{ info?.hostname || desktop.host }} 的磁盘、常用位置与设备信息</p>
      </div>
      <el-button :icon="Refresh" size="small" @click="load">刷新</el-button>
    </div>

    <div class="pc-scroll">
      <section class="pc-section">
        <div class="section-title">设备和驱动器</div>
        <div class="drive-grid">
          <button
            v-for="disk in disks"
            :key="disk.mount"
            class="drive-card card"
            type="button"
            @click="openInFiles(disk.mount)"
          >
            <div class="drive-head">
              <span class="drive-icon"><el-icon><Coin /></el-icon></span>
              <span class="drive-name">{{ disk.mount }}</span>
              <span class="drive-fs">{{ disk.fsType }}</span>
            </div>
            <div class="drive-bar">
              <div
                class="drive-fill"
                :style="{ width: Math.min(disk.percent, 100) + '%', background: diskColor(disk.percent) }"
              ></div>
            </div>
            <div class="drive-meta">
              <span>已用 {{ formatKB(disk.usedKb) }} / {{ formatKB(disk.totalKb) }}</span>
              <span>{{ disk.percent.toFixed(0) }}%</span>
            </div>
            <div class="drive-device">{{ disk.device }}</div>
          </button>
          <div v-if="!disks.length" class="empty-box">未读取到磁盘信息</div>
        </div>
      </section>

      <section class="pc-section">
        <div class="section-title">常用位置</div>
        <div class="loc-grid">
          <button
            v-for="loc in quickLocations"
            :key="loc.path"
            class="loc-card card"
            type="button"
            @click="openInFiles(loc.path)"
          >
            <span class="loc-icon"><el-icon><component :is="loc.icon" /></el-icon></span>
            <span class="loc-text">
              <span class="loc-label">{{ loc.label }}</span>
              <span class="loc-path">{{ loc.path }}</span>
            </span>
          </button>
        </div>
      </section>

      <section class="pc-section">
        <div class="section-title">设备信息</div>
        <div class="info-grid">
          <div class="info-row"><span>主机名</span><strong>{{ info?.hostname || '-' }}</strong></div>
          <div class="info-row"><span>操作系统</span><strong>{{ info?.os || '-' }}</strong></div>
          <div class="info-row"><span>内核版本</span><strong>{{ info?.kernel || '-' }}</strong></div>
          <div class="info-row"><span>架构</span><strong>{{ info?.arch || '-' }}</strong></div>
          <div class="info-row"><span>运行时间</span><strong>{{ info ? formatUptime(info.uptimeSeconds) : '-' }}</strong></div>
          <div class="info-row">
            <span>负载</span>
            <strong>{{ info ? `${info.load1.toFixed(2)} / ${info.load5.toFixed(2)} / ${info.load15.toFixed(2)}` : '-' }}</strong>
          </div>
        </div>
      </section>
    </div>
  </div>
</template>

<style scoped>
.thispc {
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.thispc .page-header {
  flex-shrink: 0;
}

.pc-scroll {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 18px;
  padding-right: 4px;
}

.pc-section {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.section-title {
  font-size: 12px;
  font-weight: 600;
  color: var(--sshgo-text-dim);
}

.drive-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  gap: 12px;
}

.drive-card {
  padding: 14px 16px;
  display: flex;
  flex-direction: column;
  gap: 9px;
  text-align: left;
  cursor: pointer;
  color: var(--sshgo-text);
}

.drive-card:hover,
.loc-card:hover {
  border-color: var(--sshgo-primary);
}

.drive-head {
  display: flex;
  align-items: center;
  gap: 9px;
}

.drive-icon {
  width: 34px;
  height: 34px;
  border-radius: 9px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 17px;
  color: var(--sshgo-primary);
  background: rgba(79, 140, 255, 0.12);
  border: 1px solid rgba(79, 140, 255, 0.26);
}

.drive-name {
  font-size: 14px;
  font-weight: 600;
  font-family: Consolas, "Courier New", monospace;
}

.drive-fs {
  margin-left: auto;
  font-size: 10px;
  color: var(--sshgo-text-dim);
  border: 1px solid var(--sshgo-border);
  border-radius: 999px;
  padding: 1px 7px;
}

.drive-bar {
  height: 6px;
  border-radius: 999px;
  background: rgba(127, 127, 127, 0.18);
  overflow: hidden;
}

.drive-fill {
  height: 100%;
  border-radius: 999px;
}

.drive-meta {
  display: flex;
  justify-content: space-between;
  font-size: 11px;
  color: var(--sshgo-text-dim);
  font-family: Consolas, "Courier New", monospace;
}

.drive-device {
  font-size: 10px;
  color: var(--sshgo-text-dim);
  font-family: Consolas, "Courier New", monospace;
  opacity: 0.75;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.loc-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 10px;
}

.loc-card {
  display: flex;
  align-items: center;
  gap: 11px;
  padding: 11px 13px;
  text-align: left;
  cursor: pointer;
  color: var(--sshgo-text);
}

.loc-icon {
  width: 34px;
  height: 34px;
  flex-shrink: 0;
  border-radius: 9px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 17px;
  color: var(--sshgo-accent);
  background: rgba(245, 196, 81, 0.12);
  border: 1px solid rgba(245, 196, 81, 0.24);
}

.loc-text {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.loc-label {
  font-size: 13px;
}

.loc-path {
  font-size: 10px;
  color: var(--sshgo-text-dim);
  font-family: Consolas, "Courier New", monospace;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.info-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 10px 14px;
}

.info-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 12px;
  border-radius: 9px;
  background: var(--sshgo-panel);
  border: 1px solid var(--sshgo-border);
  font-size: 12px;
}

.info-row span {
  color: var(--sshgo-text-dim);
}

.info-row strong {
  color: var(--sshgo-text);
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
