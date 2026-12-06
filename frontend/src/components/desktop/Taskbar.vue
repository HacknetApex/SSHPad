<script setup lang="ts">
import { computed } from 'vue'
import { focusWindow, minimizeWindow } from '../../desktop/desktopStore'
import type { DesktopState } from '../../desktop/types'

const props = defineProps<{ desktop: DesktopState }>()

const topZ = computed(() => Math.max(0, ...props.desktop.windows.map((w) => w.z)))

function onChipClick(windowId: string, minimized: boolean) {
  if (minimized) {
    focusWindow(props.desktop.id, windowId)
  } else {
    const win = props.desktop.windows.find((w) => w.id === windowId)
    if (win && win.z === topZ.value) {
      minimizeWindow(props.desktop.id, windowId)
    } else {
      focusWindow(props.desktop.id, windowId)
    }
  }
}
</script>

<template>
  <footer class="desktop-taskbar">
    <div class="taskbar-windows">
      <button
        v-for="win in desktop.windows"
        :key="win.id"
        class="taskbar-item"
        :class="{ minimized: win.minimized, active: win.z === topZ && !win.minimized }"
        type="button"
        @click="onChipClick(win.id, win.minimized)"
      >
        <span class="dot"></span>
        <span class="taskbar-title">{{ win.title }}</span>
      </button>
    </div>
    <div class="taskbar-meta">
      <span v-if="desktop.connectionId">{{ desktop.username }}@{{ desktop.host }}</span>
      <span v-else>主控桌面</span>
    </div>
  </footer>
</template>

<style scoped>
.desktop-taskbar {
  height: 46px;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 0 12px;
  background: rgba(10, 12, 18, 0.55);
  backdrop-filter: blur(16px);
  border-top: 1px solid rgba(255, 255, 255, 0.1);
  position: relative;
  z-index: 9999;
}

html:not(.dark) .desktop-taskbar {
  background: rgba(255, 255, 255, 0.62);
  border-top-color: rgba(0, 0, 0, 0.08);
}

.taskbar-windows {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 6px;
  overflow-x: auto;
  scrollbar-width: none;
}

.taskbar-windows::-webkit-scrollbar {
  display: none;
}

.taskbar-item {
  display: flex;
  align-items: center;
  gap: 7px;
  max-width: 190px;
  padding: 6px 12px;
  border-radius: 8px;
  border: 1px solid transparent;
  background: rgba(255, 255, 255, 0.08);
  color: var(--sshgo-text);
  font-size: 12px;
  cursor: pointer;
  white-space: nowrap;
}

html:not(.dark) .taskbar-item {
  background: rgba(0, 0, 0, 0.05);
}

.taskbar-item:hover {
  background: rgba(255, 255, 255, 0.16);
}

.taskbar-item.active {
  border-color: rgba(79, 140, 255, 0.55);
  background: rgba(79, 140, 255, 0.2);
}

.taskbar-item.minimized {
  opacity: 0.6;
}

.taskbar-item .dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--sshgo-accent);
  flex-shrink: 0;
}

.taskbar-title {
  overflow: hidden;
  text-overflow: ellipsis;
}

.taskbar-meta {
  flex-shrink: 0;
  font-size: 12px;
  color: var(--sshgo-text-dim);
  font-family: Consolas, "Courier New", monospace;
}
</style>
