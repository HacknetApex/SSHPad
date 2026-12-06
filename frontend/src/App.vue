<script setup lang="ts">
import { onBeforeUnmount, onMounted, watch } from 'vue'
import { Events } from '@wailsio/runtime'
import { Connection, Monitor, DataLine, FolderOpened, Setting, Moon, Sunny } from '@element-plus/icons-vue'
import ConnectionsView from './views/ConnectionsView.vue'
import TerminalView from './views/TerminalView.vue'
import PanelView from './views/PanelView.vue'
import FilesView from './views/FilesView.vue'
import SettingsView from './views/SettingsView.vue'
import {
  appState,
  navigate,
  tabs,
  appInfo,
  loadAppInfo,
  updateState,
  openOfficialPage,
  loadMonitorInterval,
  startMonitorListener,
  stopMonitorListener,
} from './store'
import type { UpdateInfo } from '../bindings/github.com/sshgo/sshgo-desktop/internal/model/models'

let unsubscribe: (() => void) | null = null

const navItems = [
  { key: 'connections', label: '连接管理', icon: Connection },
  { key: 'terminal', label: '终端', icon: Monitor },
  { key: 'panel', label: '面板', icon: DataLine },
  { key: 'files', label: '文件管理', icon: FolderOpened },
  { key: 'settings', label: '设置', icon: Setting },
] as const

onMounted(() => {
  const saved = localStorage.getItem('sshgo-theme')
  if (saved === 'light') appState.dark = false
  applyTheme()
  loadAppInfo()
  startMonitorListener()
  loadMonitorInterval()
  unsubscribe = Events.On('update:available', (ev: any) => {
    const info = ev.data as UpdateInfo
    if (info && info.hasUpdate) {
      updateState.info = info
      updateState.visible = true
    }
  })
})

onBeforeUnmount(() => {
  unsubscribe?.()
  stopMonitorListener()
})

watch(
  () => appState.dark,
  () => {
    applyTheme()
    localStorage.setItem('sshgo-theme', appState.dark ? 'dark' : 'light')
  }
)

function applyTheme() {
  document.documentElement.classList.toggle('dark', appState.dark)
}
</script>

<template>
  <div class="app-shell">
    <aside class="sidebar">
      <div class="brand">
        <div class="logo"><span class="ssh">ssh</span><span class="go">GO</span></div>
      </div>
      <nav class="nav">
        <button
          v-for="item in navItems"
          :key="item.key"
          class="nav-item"
          :class="{ active: appState.view === item.key }"
          @click="navigate(item.key)"
        >
          <el-icon><component :is="item.icon" /></el-icon>
          <span>{{ item.label }}</span>
          <span v-if="item.key === 'terminal' && tabs.length" class="tag" style="margin-left: auto">
            {{ tabs.length }}
          </span>
        </button>
      </nav>
      <div class="sidebar-footer">
        <div style="display: flex; align-items: center; justify-content: space-between">
          <span style="display: flex; align-items: center; gap: 6px">
            <el-icon><component :is="appState.dark ? Moon : Sunny" /></el-icon>
            暗色模式
          </span>
          <el-switch v-model="appState.dark" size="small" />
        </div>
        <div style="opacity: 0.7">sshGO v{{ appInfo.version }} · 免费开源</div>
      </div>
    </aside>

    <main class="main-area">
      <ConnectionsView v-show="appState.view === 'connections'" />
      <TerminalView v-show="appState.view === 'terminal'" />
      <PanelView v-show="appState.view === 'panel'" />
      <FilesView v-show="appState.view === 'files'" />
      <SettingsView v-show="appState.view === 'settings'" />
    </main>

    <el-dialog v-model="updateState.visible" title="发现新版本" width="540px">
      <div class="update-body">
        <p class="update-line">
          当前版本 v{{ updateState.info?.currentVersion }}
          <span class="arrow">→</span>
          最新版本 <strong>v{{ updateState.info?.version }}</strong>
        </p>
        <div class="update-notes">{{ updateState.info?.notes || '本次更新暂无说明' }}</div>
      </div>
      <template #footer>
        <el-button @click="updateState.visible = false">稍后再说</el-button>
        <el-button type="primary" @click="openOfficialPage">前往官网更新</el-button>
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
  color: #8b95a8;
}

.update-line strong {
  color: #e6eaf2;
}

.update-line .arrow {
  margin: 0 6px;
  color: #4f8cff;
}

.update-notes {
  background: #0b0e14;
  border: 1px solid #2a3342;
  border-radius: 8px;
  padding: 12px 14px;
  font-size: 13px;
  line-height: 1.7;
  color: #c9d3e3;
  white-space: pre-wrap;
  word-break: break-word;
  max-height: 300px;
  overflow: auto;
  user-select: text;
}
</style>
