<script setup lang="ts">
import { computed, ref } from 'vue'
import {
  Box,
  Connection,
  DataLine,
  Delete,
  FolderOpened,
  Monitor,
  Operation,
  Platform,
  Plus,
  Promotion,
  Setting,
} from '@element-plus/icons-vue'
import type { Component } from 'vue'
import type { Connection as ConnectionModel } from '../../../bindings/github.com/sshgo/sshgo-desktop/internal/model/models'
import { monitorState } from '../../store'
import { openDesktop, openWindow } from '../../desktop/desktopStore'
import { windowRegistry } from '../../desktop/registry'
import type { DesktopState, WindowKind } from '../../desktop/types'
import DesktopIcon from './DesktopIcon.vue'
import WindowFrame from './WindowFrame.vue'
import Taskbar from './Taskbar.vue'
import ServerPicker from './ServerPicker.vue'

const props = defineProps<{ desktop: DesktopState }>()

interface IconItem {
  key: WindowKind | 'new-session'
  label: string
  icon: Component
}

const masterIcons: IconItem[] = [
  { key: 'connections', label: '连接管理', icon: Connection },
  { key: 'settings', label: '设置', icon: Setting },
  { key: 'new-session', label: '新建会话', icon: Plus },
]

const serverIcons: IconItem[] = [
  { key: 'thispc', label: '此电脑', icon: Monitor },
  { key: 'recycle', label: '回收站', icon: Delete },
  { key: 'website', label: '网站管理', icon: Promotion },
  { key: 'docker', label: 'Docker', icon: Box },
  { key: 'monitor', label: '服务器监控', icon: DataLine },
  { key: 'files', label: '文件管理', icon: FolderOpened },
  { key: 'terminal', label: '终端', icon: Platform },
  { key: 'quickcommands', label: '快捷命令', icon: Operation },
]

const icons = computed(() => (props.desktop.connectionId === 0 ? masterIcons : serverIcons))

function enabled(item: IconItem) {
  if (item.key === 'new-session') return true
  return !!windowRegistry[item.key]
}

const pickerVisible = ref(false)

function onIconOpen(item: IconItem) {
  if (!enabled(item)) return
  if (item.key === 'new-session') {
    pickerVisible.value = true
    return
  }
  openWindow(props.desktop.id, item.key)
}

function onPick(conn: ConnectionModel) {
  openDesktop(conn)
}

const serverUpdate = computed(() => monitorState.updates[props.desktop.connectionId])
const online = computed(() => serverUpdate.value?.online === true)
const metrics = computed(() => (online.value ? serverUpdate.value?.metrics : null))
</script>

<template>
  <div class="desktop">
    <div class="desktop-icons">
      <DesktopIcon
        v-for="item in icons"
        :key="item.key"
        :label="item.label"
        :icon="item.icon"
        :disabled="!enabled(item)"
        @open="onIconOpen(item)"
      />
    </div>

    <div v-if="desktop.connectionId" class="server-badge">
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
        <component :is="windowRegistry[win.kind] ?? undefined" v-if="windowRegistry[win.kind]" :win="win" :desktop="desktop" />
        <div v-else class="window-placeholder">
          <div class="big">◌</div>
          <div>{{ win.title }} 功能开发中</div>
        </div>
      </WindowFrame>
    </div>

    <Taskbar :desktop="desktop" />

    <ServerPicker v-model="pickerVisible" @select="onPick" />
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
  grid-template-rows: repeat(auto-fill, 102px);
  gap: 2px 4px;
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
  bottom: 46px;
  z-index: 2;
  pointer-events: none;
}

.desktop-windows > :deep(*) {
  pointer-events: auto;
}
</style>
