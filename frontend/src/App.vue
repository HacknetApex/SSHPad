<script setup lang="ts">
import { onBeforeUnmount, onMounted } from 'vue'
import { Events } from '@wailsio/runtime'
import { ElMessage } from 'element-plus'
import { ConnectionService } from '../bindings/github.com/sshgo/sshgo-desktop/internal/services'
import type { UpdateInfo } from '../bindings/github.com/sshgo/sshgo-desktop/internal/model/models'
import TopTabBar from './components/desktop/TopTabBar.vue'
import ConnectionLogDialog from './components/desktop/ConnectionLogDialog.vue'
import HomeView from './views/HomeView.vue'
import ServerDesktop from './views/desktop/ServerDesktop.vue'
import {
  appInfo,
  connections,
  downloadAndInstallUpdate,
  loadAppInfo,
  loadMonitorInterval,
  startMonitorListener,
  stopMonitorListener,
  updateState,
} from './store'
import {
  desktopState,
  homeState,
  restoreDesktops,
  startPersistence,
  stopPersistence,
} from './desktop/desktopStore'
import { applyTheme, themeState } from './themes'

let unsubscribe: (() => void) | null = null
let unsubscribeProgress: (() => void) | null = null

function formatSize(bytes: number) {
  if (!bytes || bytes < 0) return '未知'
  if (bytes >= 1024 * 1024) return (bytes / 1024 / 1024).toFixed(1) + ' MB'
  return Math.round(bytes / 1024) + ' KB'
}

async function startUpdate() {
  try {
    await downloadAndInstallUpdate()
    ElMessage.success('更新包已下载，正在启动安装程序…')
  } catch (e) {
    ElMessage.error('更新失败：' + (e as Error).message)
  }
}

async function loadConnections() {
  try {
    const list = (await ConnectionService.ListConnections()) ?? []
    connections.splice(0, connections.length, ...list)
  } catch {
    /* 连接加载失败时仍显示主控桌面 */
  }
}

onMounted(async () => {
  applyTheme(themeState.current)
  loadAppInfo()
  startMonitorListener()
  loadMonitorInterval()
  await loadConnections()
  const skipped = restoreDesktops(connections)
  if (skipped > 0) {
    ElMessage.warning(`已移除 ${skipped} 个连接已删除的桌面`)
  }
  startPersistence()

  unsubscribe = Events.On('update:available', (ev: any) => {
    const info = ev.data as UpdateInfo
    // 自动检查发现新版本时弹出更新窗口，同时在侧边栏保留更新提示。
    if (info && info.hasUpdate) {
      updateState.info = info
      updateState.visible = true
    }
  })

  unsubscribeProgress = Events.On('update:progress', (ev: any) => {
    const p = ev.data as { percent: number; downloaded: number; total: number }
    updateState.percent = p?.percent ?? 0
    updateState.downloaded = p?.downloaded ?? 0
    updateState.total = p?.total ?? 0
  })
})

onBeforeUnmount(() => {
  unsubscribe?.()
  unsubscribeProgress?.()
  stopMonitorListener()
  stopPersistence()
})
</script>

<template>
  <div class="app-shell">
    <TopTabBar v-if="desktopState.desktops.length" />
    <main class="main-area">
      <HomeView v-show="homeState.active || !desktopState.desktops.length" />
      <ServerDesktop
        v-for="desk in desktopState.desktops"
        v-show="!homeState.active && desk.id === desktopState.activeId"
        :key="desk.id"
        :desktop="desk"
      />
    </main>

    <ConnectionLogDialog />

    <el-dialog v-model="updateState.visible" title="发现新版本" width="540px">
      <div class="update-body">
        <p class="update-line">
          当前版本 v{{ updateState.info?.currentVersion }}
          <span class="arrow">→</span>
          最新版本 <strong>v{{ updateState.info?.version }}</strong>
        </p>
        <div class="update-notes">{{ updateState.info?.notes || '本次更新暂无说明' }}</div>
        <div v-if="updateState.downloading" class="update-progress">
          <el-progress
            :percentage="updateState.percent < 0 ? 0 : updateState.percent"
            :indeterminate="updateState.percent < 0"
            :stroke-width="10"
            striped
          />
          <div class="update-progress-text">
            正在下载更新包 {{ formatSize(updateState.downloaded) }} / {{ formatSize(updateState.total) }}
          </div>
        </div>
      </div>
      <template #footer>
        <el-button :disabled="updateState.downloading" @click="updateState.visible = false">稍后再说</el-button>
        <el-button type="primary" :loading="updateState.downloading" @click="startUpdate">
          {{ updateState.downloading ? '正在下载…' : '下载并安装更新' }}
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style>
.update-body {
  font-size: 14px;
}

.update-line {
  margin: 0 0 12px;
  color: var(--sshgo-text-dim);
}

.update-line strong {
  color: var(--sshgo-text);
}

.update-line .arrow {
  margin: 0 6px;
  color: var(--sshgo-primary);
}

.update-progress {
  margin-top: 14px;
}

.update-progress-text {
  margin-top: 8px;
  font-size: 12px;
  color: var(--sshgo-text-dim);
}

.update-notes {
  background: var(--sshgo-bg);
  border: 1px solid var(--sshgo-border);
  border-radius: 8px;
  padding: 12px 14px;
  font-size: 13px;
  line-height: 1.7;
  color: var(--sshgo-text);
  white-space: pre-wrap;
  word-break: break-word;
  max-height: 300px;
  overflow: auto;
  user-select: text;
}
</style>
