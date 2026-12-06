<script setup lang="ts">
import { onMounted, watch } from 'vue'
import { Connection, Monitor, DataLine, FolderOpened, Setting, Moon, Sunny } from '@element-plus/icons-vue'
import ConnectionsView from './views/ConnectionsView.vue'
import TerminalView from './views/TerminalView.vue'
import PanelView from './views/PanelView.vue'
import FilesView from './views/FilesView.vue'
import SettingsView from './views/SettingsView.vue'
import { appState, navigate, tabs } from './store'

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
        <div style="opacity: 0.7">sshGO · 免费开源</div>
      </div>
    </aside>

    <main class="main-area">
      <ConnectionsView v-show="appState.view === 'connections'" />
      <TerminalView v-show="appState.view === 'terminal'" />
      <PanelView v-show="appState.view === 'panel'" />
      <FilesView v-show="appState.view === 'files'" />
      <SettingsView v-show="appState.view === 'settings'" />
    </main>
  </div>
</template>
