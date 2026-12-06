<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { Grid } from '@element-plus/icons-vue'
import { dockApps } from '../../desktop/apps'
import type { DesktopApp } from '../../desktop/apps'
import type { DesktopState, WindowState } from '../../desktop/types'
import { focusWindow, launchApp, minimizeWindow } from '../../desktop/desktopStore'
import StartMenu from './StartMenu.vue'

const props = defineProps<{ desktop: DesktopState }>()

const showStart = ref(false)
const now = ref(new Date())
let clockTimer: number | undefined

const topZ = computed(() => Math.max(0, ...props.desktop.windows.map((w) => w.z)))

function windowOfKind(kind: string): WindowState | undefined {
  return props.desktop.windows.find((w) => w.kind === kind)
}

function isRunning(app: DesktopApp) {
  return !!windowOfKind(app.key)
}

function isActive(app: DesktopApp) {
  const win = windowOfKind(app.key)
  return !!win && win.z === topZ.value && !win.minimized
}

function onAppClick(app: DesktopApp) {
  const win = windowOfKind(app.key)
  if (!win) {
    launchApp(props.desktop.id, app.key)
    return
  }
  if (win.minimized) {
    focusWindow(props.desktop.id, win.id)
    return
  }
  if (win.z === topZ.value) {
    minimizeWindow(props.desktop.id, win.id)
  } else {
    focusWindow(props.desktop.id, win.id)
  }
}

const extraWindows = computed(() =>
  props.desktop.windows.filter((w) => !dockApps.some((a) => a.key === w.kind))
)

function onChipClick(windowId: string, minimized: boolean) {
  const win = props.desktop.windows.find((w) => w.id === windowId)
  if (!win) return
  if (minimized) {
    focusWindow(props.desktop.id, windowId)
  } else if (win.z === topZ.value) {
    minimizeWindow(props.desktop.id, windowId)
  } else {
    focusWindow(props.desktop.id, windowId)
  }
}

const clock = computed(() =>
  now.value.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', hour12: false })
)
const dateText = computed(() =>
  now.value.toLocaleDateString('zh-CN', { month: '2-digit', day: '2-digit' })
)

onMounted(() => {
  clockTimer = window.setInterval(() => {
    now.value = new Date()
  }, 1000)
})

onBeforeUnmount(() => window.clearInterval(clockTimer))
</script>

<template>
  <footer class="desktop-dock">
    <button
      class="start-btn"
      :class="{ open: showStart }"
      type="button"
      title="开始菜单"
      @click="showStart = !showStart"
    >
      <el-icon><Grid /></el-icon>
    </button>

    <div class="dock-apps">
      <button
        v-for="app in dockApps"
        :key="app.key"
        class="dock-app"
        :class="{ running: isRunning(app), active: isActive(app) }"
        type="button"
        :title="app.label"
        @click="onAppClick(app)"
      >
        <el-icon><component :is="app.icon" /></el-icon>
        <span class="dock-indicator"></span>
      </button>

      <template v-if="extraWindows.length">
        <span class="dock-sep"></span>
        <button
          v-for="win in extraWindows"
          :key="win.id"
          class="dock-chip"
          :class="{ minimized: win.minimized, active: win.z === topZ && !win.minimized }"
          type="button"
          @click="onChipClick(win.id, win.minimized)"
        >
          <span class="chip-dot"></span>
          <span class="chip-title">{{ win.title }}</span>
        </button>
      </template>
    </div>

    <div class="dock-meta">
      <span class="meta-host">{{ desktop.username }}@{{ desktop.host }}</span>
      <span class="clock">{{ clock }}</span>
      <span class="date">{{ dateText }}</span>
    </div>

    <StartMenu v-if="showStart" :desktop="desktop" @close="showStart = false" />
  </footer>
</template>

<style scoped>
.desktop-dock {
  height: 56px;
  flex-shrink: 0;
  margin: auto 10px 8px;
  border-radius: 14px;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 0 10px;
  background: rgba(10, 12, 18, 0.55);
  backdrop-filter: blur(16px);
  border: 1px solid rgba(255, 255, 255, 0.1);
  position: relative;
  z-index: 9999;
}

html:not(.dark) .desktop-dock {
  background: rgba(255, 255, 255, 0.68);
  border-color: rgba(0, 0, 0, 0.08);
}

.start-btn {
  width: 40px;
  height: 40px;
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 10px;
  border: 1px solid transparent;
  background: transparent;
  color: var(--sshgo-text);
  font-size: 20px;
  cursor: pointer;
}

.start-btn:hover,
.start-btn.open {
  background: rgba(127, 127, 127, 0.16);
  border-color: rgba(127, 127, 127, 0.24);
}

.dock-apps {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  overflow-x: auto;
  scrollbar-width: none;
}

.dock-apps::-webkit-scrollbar {
  display: none;
}

.dock-app {
  position: relative;
  width: 42px;
  height: 42px;
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 12px;
  border: 1px solid transparent;
  background: transparent;
  color: var(--sshgo-text-dim);
  font-size: 21px;
  cursor: pointer;
}

.dock-app:hover {
  background: rgba(127, 127, 127, 0.16);
  color: var(--sshgo-text);
}

.dock-app.running {
  color: var(--sshgo-text);
  background: rgba(127, 127, 127, 0.12);
  border-color: rgba(127, 127, 127, 0.2);
}

.dock-app.active {
  border-color: rgba(79, 140, 255, 0.55);
  background: rgba(79, 140, 255, 0.2);
  color: #fff;
}

.dock-indicator {
  position: absolute;
  bottom: 3px;
  left: 50%;
  transform: translateX(-50%);
  width: 4px;
  height: 4px;
  border-radius: 50%;
  background: transparent;
}

.dock-app.running .dock-indicator {
  background: var(--sshgo-accent);
}

.dock-sep {
  width: 1px;
  height: 26px;
  flex-shrink: 0;
  background: rgba(127, 127, 127, 0.28);
}

.dock-chip {
  display: flex;
  align-items: center;
  gap: 7px;
  max-width: 170px;
  flex-shrink: 0;
  padding: 7px 11px;
  border-radius: 9px;
  border: 1px solid transparent;
  background: rgba(127, 127, 127, 0.12);
  color: var(--sshgo-text);
  font-size: 12px;
  cursor: pointer;
  white-space: nowrap;
}

.dock-chip.active {
  border-color: rgba(79, 140, 255, 0.55);
  background: rgba(79, 140, 255, 0.2);
}

.dock-chip.minimized {
  opacity: 0.62;
}

.chip-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--sshgo-accent);
  flex-shrink: 0;
}

.chip-title {
  overflow: hidden;
  text-overflow: ellipsis;
}

.dock-meta {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 12px;
  color: var(--sshgo-text-dim);
}

.meta-host {
  font-family: Consolas, "Courier New", monospace;
  max-width: 190px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.clock {
  font-family: Consolas, "Courier New", monospace;
  font-size: 13px;
  color: var(--sshgo-text);
}

.date {
  font-family: Consolas, "Courier New", monospace;
}
</style>
