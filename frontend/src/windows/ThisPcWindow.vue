<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { FolderOpened, HomeFilled, Setting } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { FileService } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/services'
import { MonitorService } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/services'
import type {
  DiskPartition,
  SystemInfo,
} from '../../bindings/github.com/sshgo/sshgo-desktop/internal/model/models'
import { openWindow } from '../desktop/desktopStore'
import type { DesktopState, WindowState } from '../desktop/types'

const props = defineProps<{ win: WindowState; desktop: DesktopState }>()

const connectionId = computed(() => Number(props.win.payload?.connectionId || props.desktop.connectionId) || 0)

const info = ref<SystemInfo | null>(null)
const disks = ref<DiskPartition[]>([])
const home = ref('')
const loading = ref(false)

const locations = computed(() => {
  const list = [
    { label: '主目录', path: home.value || '/', icon: HomeFilled },
    { label: '根目录', path: '/', icon: FolderOpened },
    { label: '配置目录', path: '/etc', icon: Setting },
    { label: '站点目录', path: '/var/www', icon: FolderOpened },
    { label: '可选目录', path: '/opt', icon: FolderOpened },
  ]
  return list
})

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
  } catch (e) {
    ElMessage.error('读取服务器信息失败：' + (e as Error).message)
  } finally {
    loading.value = false
  }
}

function openPath(target: string, label: string) {
  if (!target) return
  openWindow(props.desktop.id, 'files', {
    payload: { connectionId: connectionId.value, path: target },
    title: `文件 · ${label}`,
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

onMounted(load)
</script>

<template>
  <div class="page" v-loading="loading">
    <div class="page-header">
      <div>
        <h2 class="page-title">此电脑 · {{ desktop.title }}</h2>
        <p class="page-subtitle">{{ desktop.username }}@{{ desktop.host }} 的远程磁盘与常用位置</p>
      </div>
      <el-button size="small" @click="load">刷新</el-button>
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

    <h3 class="section-title">磁盘分区</h3>
    <div v-if="disks.length" class="disk-grid">
      <button v-for="disk in disks" :key="disk.mount" class="disk-card card" type="button" @click="openPath(disk.mount, disk.mount)">
        <div class="disk-head">
          <span class="disk-mount">{{ disk.mount }}</span>
          <span class="disk-pct">{{ disk.percent.toFixed(0) }}%</span>
        </div>
        <div class="bar-track">
          <div
            class="bar-fill"
            :style="{
              width: Math.min(disk.percent, 100) + '%',
              background: disk.percent >= 85 ? '#ff6b6b' : disk.percent >= 60 ? '#f5c451' : 'var(--sshgo-primary)',
            }"
          ></div>
        </div>
        <div class="disk-foot">
          <span>{{ formatKB(disk.usedKb) }} / {{ formatKB(disk.totalKb) }}</span>
          <span>{{ disk.fsType || disk.device }}</span>
        </div>
      </button>
    </div>
    <div v-else class="empty-box">未读取到磁盘分区</div>

    <h3 class="section-title">常用位置</h3>
    <div class="location-grid">
      <button
        v-for="loc in locations"
        :key="loc.path"
        class="location-item card"
        type="button"
        @click="openPath(loc.path, loc.label)"
      >
        <el-icon class="loc-icon"><component :is="loc.icon" /></el-icon>
        <span class="loc-label">{{ loc.label }}</span>
        <span class="loc-path">{{ loc.path }}</span>
      </button>
    </div>
  </div>
</template>

<style scoped>
.info-card {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 12px 24px;
  padding: 16px 18px;
  margin-bottom: 18px;
}

.info-item {
  display: flex;
  gap: 10px;
  font-size: 13px;
  min-width: 0;
}

.info-item .label {
  color: var(--sshgo-text-dim);
  flex-shrink: 0;
}

.info-item span:last-child {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.section-title {
  font-size: 14px;
  margin: 0 0 10px;
}

.disk-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  gap: 12px;
  margin-bottom: 18px;
}

.disk-card {
  padding: 14px 16px;
  display: flex;
  flex-direction: column;
  gap: 9px;
  text-align: left;
  cursor: pointer;
  color: var(--sshgo-text);
}

.disk-card:hover {
  border-color: var(--sshgo-primary);
}

.disk-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 13px;
  font-weight: 600;
}

.disk-pct {
  color: var(--sshgo-text-dim);
  font-weight: 400;
  font-family: Consolas, "Courier New", monospace;
}

.bar-track {
  height: 7px;
  border-radius: 999px;
  background: rgba(127, 127, 127, 0.18);
  overflow: hidden;
}

.bar-fill {
  height: 100%;
  border-radius: 999px;
  transition: width 0.35s ease;
}

.disk-foot {
  display: flex;
  justify-content: space-between;
  gap: 10px;
  font-size: 11px;
  color: var(--sshgo-text-dim);
  font-family: Consolas, "Courier New", monospace;
}

.location-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
  gap: 12px;
}

.location-item {
  padding: 14px;
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 5px;
  cursor: pointer;
  color: var(--sshgo-text);
  text-align: left;
}

.location-item:hover {
  border-color: var(--sshgo-primary);
}

.loc-icon {
  font-size: 20px;
  color: var(--sshgo-primary);
}

.loc-label {
  font-size: 13px;
  font-weight: 600;
}

.loc-path {
  font-size: 11px;
  color: var(--sshgo-text-dim);
  font-family: Consolas, "Courier New", monospace;
  word-break: break-all;
}
</style>
