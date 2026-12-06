<script setup lang="ts">
import { ref } from 'vue'
import { Close, Minus, FullScreen } from '@element-plus/icons-vue'
import {
  closeWindow,
  commitRect,
  focusWindow,
  minimizeWindow,
  toggleMaximize,
  uiFlags,
} from '../../desktop/desktopStore'
import type { DesktopState, WindowState } from '../../desktop/types'

const props = defineProps<{ win: WindowState; desktop: DesktopState }>()

const root = ref<HTMLDivElement>()
const MIN_W = 380
const MIN_H = 240

type Direction = 'n' | 's' | 'e' | 'w' | 'ne' | 'nw' | 'se' | 'sw'
const handles: Direction[] = ['n', 's', 'e', 'w', 'ne', 'nw', 'se', 'sw']

function focus() {
  focusWindow(props.desktop.id, props.win.id)
}

function endInteraction() {
  uiFlags.interacting = false
  window.dispatchEvent(new Event('sshgo:window-interact-end'))
}

function parentSize() {
  const parent = root.value?.parentElement
  return {
    w: parent?.clientWidth ?? window.innerWidth,
    h: parent?.clientHeight ?? window.innerHeight,
  }
}

function startDrag(ev: PointerEvent) {
  if (ev.button !== 0 || props.win.maximized) return
  const el = root.value
  if (!el) return
  ev.preventDefault()
  focus()
  uiFlags.interacting = true
  const startX = ev.clientX
  const startY = ev.clientY
  const originX = props.win.x
  const originY = props.win.y
  const { w: maxW, h: maxH } = parentSize()

  function onMove(e: PointerEvent) {
    const maxX = Math.max(0, maxW - props.win.w)
    const maxY = Math.max(0, maxH - props.win.h)
    const x = Math.min(Math.max(originX + e.clientX - startX, 0), maxX)
    const y = Math.min(Math.max(originY + e.clientY - startY, 0), maxY)
    el!.style.left = `${x}px`
    el!.style.top = `${y}px`
  }

  function onUp(e: PointerEvent) {
    window.removeEventListener('pointermove', onMove)
    window.removeEventListener('pointerup', onUp)
    const maxX = Math.max(0, maxW - props.win.w)
    const maxY = Math.max(0, maxH - props.win.h)
    const x = Math.min(Math.max(originX + e.clientX - startX, 0), maxX)
    const y = Math.min(Math.max(originY + e.clientY - startY, 0), maxY)
    commitRect(props.desktop.id, props.win.id, { x, y, w: props.win.w, h: props.win.h })
    endInteraction()
  }

  window.addEventListener('pointermove', onMove)
  window.addEventListener('pointerup', onUp)
}

function startResize(ev: PointerEvent, dir: Direction) {
  if (ev.button !== 0 || props.win.maximized) return
  const el = root.value
  if (!el) return
  ev.preventDefault()
  ev.stopPropagation()
  focus()
  uiFlags.interacting = true
  const startX = ev.clientX
  const startY = ev.clientY
  const origin = { x: props.win.x, y: props.win.y, w: props.win.w, h: props.win.h }
  const { w: maxW, h: maxH } = parentSize()

  function onMove(e: PointerEvent) {
    const dx = e.clientX - startX
    const dy = e.clientY - startY
    let { x, y, w, h } = origin

    if (dir.includes('e')) w = origin.w + dx
    if (dir.includes('s')) h = origin.h + dy
    if (dir.includes('w')) {
      w = origin.w - dx
      x = origin.x + dx
    }
    if (dir.includes('n')) {
      h = origin.h - dy
      y = origin.y + dy
    }

    if (w < MIN_W) {
      if (dir.includes('w')) x = origin.x + origin.w - MIN_W
      w = MIN_W
    }
    if (h < MIN_H) {
      if (dir.includes('n')) y = origin.y + origin.h - MIN_H
      h = MIN_H
    }
    if (x < 0) {
      w += x
      x = 0
    }
    if (y < 0) {
      h += y
      y = 0
    }
    w = Math.min(w, maxW - x)
    h = Math.min(h, maxH - y)

    el!.style.left = `${x}px`
    el!.style.top = `${y}px`
    el!.style.width = `${w}px`
    el!.style.height = `${h}px`
  }

  function onUp(e: PointerEvent) {
    window.removeEventListener('pointermove', onMove)
    window.removeEventListener('pointerup', onUp)
    const rect = {
      x: parseFloat(el!.style.left) || props.win.x,
      y: parseFloat(el!.style.top) || props.win.y,
      w: parseFloat(el!.style.width) || props.win.w,
      h: parseFloat(el!.style.height) || props.win.h,
    }
    commitRect(props.desktop.id, props.win.id, rect)
    endInteraction()
    void e
  }

  window.addEventListener('pointermove', onMove)
  window.addEventListener('pointerup', onUp)
}

function onHeadDoubleClick() {
  toggleMaximize(props.desktop.id, props.win.id)
}
</script>

<template>
  <div
    ref="root"
    class="window-frame"
    :style="{
      left: win.maximized ? '0px' : win.x + 'px',
      top: win.maximized ? '0px' : win.y + 'px',
      width: win.maximized ? '100%' : win.w + 'px',
      height: win.maximized ? '100%' : win.h + 'px',
      zIndex: win.z,
    }"
    @pointerdown="focus"
  >
    <div class="window-head" @pointerdown="startDrag" @dblclick="onHeadDoubleClick">
      <span class="window-title">{{ win.title }}</span>
      <div class="window-actions">
        <button class="win-btn" title="最小化" @pointerdown.stop @click.stop="minimizeWindow(desktop.id, win.id)">
          <el-icon><Minus /></el-icon>
        </button>
        <button
          class="win-btn"
          :title="win.maximized ? '还原' : '最大化'"
          @pointerdown.stop
          @click.stop="toggleMaximize(desktop.id, win.id)"
        >
          <el-icon><FullScreen /></el-icon>
        </button>
        <button
          class="win-btn close"
          title="关闭"
          @pointerdown.stop
          @click.stop="closeWindow(desktop.id, win.id)"
        >
          <el-icon><Close /></el-icon>
        </button>
      </div>
    </div>

    <div class="window-body">
      <slot />
    </div>

    <template v-if="!win.maximized">
      <div
        v-for="dir in handles"
        :key="dir"
        class="resize-handle"
        :class="'rh-' + dir"
        @pointerdown="startResize($event, dir)"
      ></div>
    </template>
  </div>
</template>

<style scoped>
.window-frame {
  position: absolute;
  display: flex;
  flex-direction: column;
  min-width: 380px;
  min-height: 240px;
  background: var(--sshgo-panel);
  border: 1px solid var(--sshgo-border);
  border-radius: 12px;
  box-shadow: var(--sshgo-shadow);
  overflow: hidden;
  color: var(--sshgo-text);
}

.window-head {
  height: 38px;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 0 8px 0 14px;
  background: var(--sshgo-window-head);
  border-bottom: 1px solid var(--sshgo-border);
  cursor: move;
  user-select: none;
}

.window-title {
  font-size: 13px;
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.window-actions {
  display: flex;
  gap: 2px;
  flex-shrink: 0;
}

.win-btn {
  width: 30px;
  height: 26px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: var(--sshgo-text-dim);
  cursor: pointer;
  font-size: 13px;
}

.win-btn:hover {
  background: rgba(127, 127, 127, 0.16);
  color: var(--sshgo-text);
}

.win-btn.close:hover {
  background: #e5484d;
  color: #fff;
}

.window-body {
  flex: 1;
  min-height: 0;
  display: flex;
  overflow: hidden;
}

.window-body > :deep(*) {
  flex: 1;
  min-width: 0;
  min-height: 0;
}

.resize-handle {
  position: absolute;
  z-index: 3;
}

.rh-n,
.rh-s {
  left: 8px;
  right: 8px;
  height: 6px;
  cursor: ns-resize;
}

.rh-n {
  top: 0;
}

.rh-s {
  bottom: 0;
}

.rh-e,
.rh-w {
  top: 8px;
  bottom: 8px;
  width: 6px;
  cursor: ew-resize;
}

.rh-e {
  right: 0;
}

.rh-w {
  left: 0;
}

.rh-ne,
.rh-nw,
.rh-se,
.rh-sw {
  width: 12px;
  height: 12px;
}

.rh-ne {
  top: 0;
  right: 0;
  cursor: nesw-resize;
}

.rh-nw {
  top: 0;
  left: 0;
  cursor: nwse-resize;
}

.rh-se {
  bottom: 0;
  right: 0;
  cursor: nwse-resize;
}

.rh-sw {
  bottom: 0;
  left: 0;
  cursor: nesw-resize;
}
</style>
