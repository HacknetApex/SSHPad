<script setup lang="ts">
import { computed } from 'vue'
import { monitorState } from '../../store'
import { openWindow } from '../../desktop/desktopStore'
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
</script>

<template>
  <div class="desktop">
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
  bottom: 64px;
  z-index: 2;
  pointer-events: none;
}

.desktop-windows > :deep(*) {
  pointer-events: auto;
}
</style>
