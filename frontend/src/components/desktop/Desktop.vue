<script setup lang="ts">
import { computed, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { Brush, FolderOpened, Grid, Monitor, Platform, Refresh, Setting } from '@element-plus/icons-vue'
import { monitorState } from '../../store'
import { launchApp, openWindow } from '../../desktop/desktopStore'
import { applyTheme, themeState, themes } from '../../themes'
import { windowRegistry } from '../../desktop/registry'
import { desktopApps } from '../../desktop/apps'
import type { DesktopApp } from '../../desktop/apps'
import type { DesktopState } from '../../desktop/types'
import DesktopIcon from './DesktopIcon.vue'
import WindowFrame from './WindowFrame.vue'
import Taskbar from './Taskbar.vue'

const props = defineProps<{ desktop: DesktopState }>()

const icons = desktopApps

function onIconOpen(app: DesktopApp) {
  openWindow(props.desktop.id, app.key)
}

const serverUpdate = computed(() => monitorState.updates[props.desktop.connectionId])
const online = computed(() => serverUpdate.value?.online === true)
const metrics = computed(() => (online.value ? serverUpdate.value?.metrics : null))

const menuVisible = ref(false)
const menuX = ref(0)
const menuY = ref(0)

function onDesktopContextMenu(event: MouseEvent) {
  const target = event.target as HTMLElement
  if (target.closest('.window-frame, .desktop-dock, .desktop-icon, .server-badge, .desk-ctx-menu')) {
    return
  }
  event.preventDefault()
  menuX.value = Math.min(event.clientX, window.innerWidth - 200)
  menuY.value = Math.min(event.clientY, window.innerHeight - 320)
  menuVisible.value = true
}

function closeMenu() {
  menuVisible.value = false
}

function runMenu(action: string) {
  closeMenu()
  if (action === 'terminal') launchApp(props.desktop.id, 'terminal')
  else if (action === 'files') launchApp(props.desktop.id, 'files')
  else if (action === 'thispc') launchApp(props.desktop.id, 'thispc')
  else if (action === 'appcenter') launchApp(props.desktop.id, 'appcenter')
  else if (action === 'settings') launchApp(props.desktop.id, 'settings')
  else if (action === 'theme') {
    const index = themes.findIndex((t) => t.key === themeState.current)
    applyTheme(themes[(index + 1) % themes.length].key)
  } else if (action === 'refresh') {
    ElMessage.success('桌面已刷新')
  }
}
</script>

<template>
  <div class="desktop" @contextmenu="onDesktopContextMenu">
    <div class="desktop-icons">
      <DesktopIcon
        v-for="item in icons"
        :key="item.key"
        :label="item.label"
        :icon="item.icon"
        @open="onIconOpen(item)"
      />
    </div>

    <div class="server-badge">
      <div class="badge-head">
        <span class="badge-dot" :class="{ online }"></span>
        <span class="badge-name">{{ desktop.title }}</span>
        <span class="badge-state">{{ online ? '在线' : '离线' }}</span>
      </div>
      <div class="badge-host">{{ desktop.username }}@{{ desktop.host }}</div>
      <div v-if="metrics" class="badge-metrics">
        <span>CPU {{ metrics.cpuPercent.toFixed(0) }}%</span>
        <span>内存 {{ metrics.memPercent.toFixed(0) }}%</span>
        <span>磁盘 {{ metrics.diskPercent.toFixed(0) }}%</span>
      </div>
    </div>

    <div class="desktop-windows">
      <WindowFrame
        v-for="win in desktop.windows"
        v-show="!win.minimized"
        :key="win.id"
        :win="win"
        :desktop="desktop"
      >
        <component
          :is="windowRegistry[win.kind] ?? undefined"
          v-if="windowRegistry[win.kind]"
          :win="win"
          :desktop="desktop"
        />
        <div v-else class="window-placeholder">
          <div class="big">◌</div>
          <div>{{ win.title }} 功能开发中</div>
        </div>
      </WindowFrame>
    </div>

    <Taskbar :desktop="desktop" />

    <teleport to="body">
      <div v-if="menuVisible" class="desk-ctx-backdrop" @click="closeMenu" @contextmenu.prevent="closeMenu"></div>
      <div v-if="menuVisible" class="desk-ctx-menu" :style="{ left: menuX + 'px', top: menuY + 'px' }">
        <div class="desk-ctx-head">桌面</div>
        <button class="desk-ctx-item" type="button" @click="runMenu('terminal')">
          <el-icon><Platform /></el-icon><span>打开终端</span>
        </button>
        <button class="desk-ctx-item" type="button" @click="runMenu('files')">
          <el-icon><FolderOpened /></el-icon><span>文件管理</span>
        </button>
        <button class="desk-ctx-item" type="button" @click="runMenu('thispc')">
          <el-icon><Monitor /></el-icon><span>此电脑</span>
        </button>
        <button class="desk-ctx-item" type="button" @click="runMenu('appcenter')">
          <el-icon><Grid /></el-icon><span>应用中心</span>
        </button>
        <div class="desk-ctx-sep"></div>
        <button class="desk-ctx-item" type="button" @click="runMenu('refresh')">
          <el-icon><Refresh /></el-icon><span>刷新桌面</span>
        </button>
        <button class="desk-ctx-item" type="button" @click="runMenu('theme')">
          <el-icon><Brush /></el-icon><span>切换主题</span>
        </button>
        <button class="desk-ctx-item" type="button" @click="runMenu('settings')">
          <el-icon><Setting /></el-icon><span>打开设置</span>
        </button>
      </div>
    </teleport>
  </div>
</template>

<style scoped>
.desktop {
  position: relative;
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  background: var(--sshgo-wallpaper);
}

.desktop-icons {
  position: absolute;
  top: 18px;
  left: 18px;
  display: grid;
  grid-auto-flow: column;
  grid-auto-columns: 92px;
  grid-template-rows: repeat(6, 96px);
  gap: 4px;
  z-index: 1;
}

.server-badge {
  position: absolute;
  top: 16px;
  right: 18px;
  z-index: 1;
  min-width: 200px;
  padding: 12px 14px;
  border-radius: 12px;
  background: rgba(10, 14, 22, 0.42);
  border: 1px solid rgba(255, 255, 255, 0.14);
  backdrop-filter: blur(14px);
  color: #fff;
  font-size: 12px;
}

html:not(.dark) .server-badge {
  background: rgba(255, 255, 255, 0.72);
  border-color: rgba(0, 0, 0, 0.08);
  color: var(--sshgo-text);
}

.badge-head {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  font-weight: 600;
}

.badge-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #8b95a8;
}

.badge-dot.online {
  background: #3fdd8f;
  box-shadow: 0 0 8px rgba(63, 221, 143, 0.7);
}

.badge-state {
  margin-left: auto;
  font-size: 11px;
  font-weight: 400;
  opacity: 0.8;
}

.badge-host {
  margin-top: 6px;
  font-family: Consolas, "Courier New", monospace;
  opacity: 0.78;
}

.badge-metrics {
  margin-top: 8px;
  display: flex;
  gap: 10px;
  font-family: Consolas, "Courier New", monospace;
  opacity: 0.85;
}

.desktop-windows {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  z-index: 2;
  pointer-events: none;
}

.desktop-windows > :deep(*) {
  pointer-events: auto;
}

.desk-ctx-backdrop {
  position: fixed;
  inset: 0;
  z-index: 10058;
}

.desk-ctx-menu {
  position: fixed;
  z-index: 10059;
  width: 190px;
  padding: 6px;
  border-radius: 10px;
  background: var(--sshgo-sidebar);
  border: 1px solid var(--sshgo-border);
  box-shadow: var(--sshgo-shadow);
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.desk-ctx-head {
  padding: 6px 8px 8px;
  margin-bottom: 4px;
  border-bottom: 1px solid var(--sshgo-border);
  font-size: 12px;
  color: var(--sshgo-text-dim);
}

.desk-ctx-item {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 7px 9px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: var(--sshgo-text);
  font-size: 13px;
  text-align: left;
  cursor: pointer;
}

.desk-ctx-item:hover {
  background: rgba(127, 127, 127, 0.14);
}

.desk-ctx-sep {
  height: 1px;
  margin: 4px 2px;
  background: var(--sshgo-border);
}
</style>
