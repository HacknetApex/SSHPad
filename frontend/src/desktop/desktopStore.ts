import { reactive, watch } from 'vue'
import type { Connection } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/model/models'
import type { DesktopState, Rect, WindowKind, WindowState } from './types'
import { readLayout, saveLayout } from './persistence'

export const desktopState = reactive({
  desktops: [] as DesktopState[],
  activeId: 'master',
  z: 30,
})

/** 窗口拖拽/缩放期间置为 true，终端等组件据此暂停 fit。 */
export const uiFlags = reactive({ interacting: false })

let seq = 0
function nextWindowId() {
  return `win-${++seq}`
}

function nextDesktopZ() {
  desktopState.z += 1
  return desktopState.z
}

const defaults: Record<WindowKind, { title: string; w: number; h: number }> = {
  terminal: { title: '终端', w: 760, h: 460 },
  monitor: { title: '服务器监控', w: 920, h: 620 },
  files: { title: '文件管理', w: 920, h: 620 },
  connections: { title: '连接管理', w: 980, h: 640 },
  settings: { title: '设置', w: 780, h: 620 },
  quickcommands: { title: '快捷命令', w: 820, h: 560 },
  thispc: { title: '此电脑', w: 900, h: 620 },
  recycle: { title: '回收站', w: 840, h: 560 },
  website: { title: '网站管理', w: 1000, h: 660 },
  docker: { title: 'Docker', w: 1020, h: 680 },
}

export function masterDesktop(): DesktopState {
  ensureMaster()
  return desktopState.desktops[0]
}

export function ensureMaster() {
  if (desktopState.desktops.some((d) => d.connectionId === 0)) return
  desktopState.desktops.unshift({
    id: 'master',
    connectionId: 0,
    title: '主控桌面',
    host: '本地',
    username: '',
    windows: [],
  })
}

export function openDesktop(conn: Connection): DesktopState {
  ensureMaster()
  const existing = desktopState.desktops.find((d) => d.connectionId === conn.id)
  if (existing) {
    desktopState.activeId = existing.id
    return existing
  }
  const desktop: DesktopState = {
    id: `desk-${conn.id}`,
    connectionId: conn.id,
    title: conn.name || conn.host,
    host: conn.host,
    username: conn.username,
    windows: [],
  }
  desktopState.desktops.push(desktop)
  desktopState.activeId = desktop.id
  return desktop
}

export function closeDesktop(id: string) {
  if (id === 'master') return
  const index = desktopState.desktops.findIndex((d) => d.id === id)
  if (index < 0) return
  desktopState.desktops.splice(index, 1)
  if (desktopState.activeId === id) {
    const neighbor = desktopState.desktops[index - 1] ?? desktopState.desktops[index]
    desktopState.activeId = neighbor ? neighbor.id : 'master'
  }
}

export function activateDesktop(id: string) {
  if (desktopState.desktops.some((d) => d.id === id)) {
    desktopState.activeId = id
  }
}

export function activeDesktop(): DesktopState {
  ensureMaster()
  return desktopState.desktops.find((d) => d.id === desktopState.activeId) ?? desktopState.desktops[0]
}

function clampRect(rect: Rect): Rect {
  const maxW = Math.max(420, window.innerWidth - 40)
  const maxH = Math.max(320, window.innerHeight - 120)
  return {
    x: Math.min(Math.max(rect.x, 8), Math.max(8, window.innerWidth - rect.w - 8)),
    y: Math.min(Math.max(rect.y, 8), Math.max(8, window.innerHeight - rect.h - 56)),
    w: Math.min(rect.w, maxW),
    h: Math.min(rect.h, maxH),
  }
}

export function openWindow(
  desktopId: string,
  kind: WindowKind,
  options?: { payload?: Record<string, any>; title?: string }
): WindowState | null {
  const desktop = desktopState.desktops.find((d) => d.id === desktopId)
  if (!desktop) return null
  const def = defaults[kind]
  const count = desktop.windows.length
  const rect = clampRect({
    x: 86 + (count % 8) * 30,
    y: 64 + (count % 8) * 26,
    w: Math.min(def.w, window.innerWidth - 120),
    h: Math.min(def.h, window.innerHeight - 140),
  })
  const win: WindowState = {
    id: nextWindowId(),
    kind,
    title: options?.title ?? def.title,
    ...rect,
    z: nextDesktopZ(),
    minimized: false,
    maximized: false,
    payload: options?.payload,
  }
  desktop.windows.push(win)
  return win
}

export function closeWindow(desktopId: string, windowId: string) {
  const desktop = desktopState.desktops.find((d) => d.id === desktopId)
  if (!desktop) return
  const index = desktop.windows.findIndex((w) => w.id === windowId)
  if (index >= 0) desktop.windows.splice(index, 1)
}

export function focusWindow(desktopId: string, windowId: string) {
  const desktop = desktopState.desktops.find((d) => d.id === desktopId)
  const win = desktop?.windows.find((w) => w.id === windowId)
  if (!win) return
  win.z = nextDesktopZ()
  if (win.minimized) win.minimized = false
}

export function minimizeWindow(desktopId: string, windowId: string) {
  const desktop = desktopState.desktops.find((d) => d.id === desktopId)
  const win = desktop?.windows.find((w) => w.id === windowId)
  if (win) win.minimized = true
}

export function toggleMaximize(desktopId: string, windowId: string) {
  const desktop = desktopState.desktops.find((d) => d.id === desktopId)
  const win = desktop?.windows.find((w) => w.id === windowId)
  if (!win) return
  if (win.maximized) {
    if (win.prevRect) {
      win.x = win.prevRect.x
      win.y = win.prevRect.y
      win.w = win.prevRect.w
      win.h = win.prevRect.h
    }
    win.maximized = false
    win.prevRect = undefined
  } else {
    win.prevRect = { x: win.x, y: win.y, w: win.w, h: win.h }
    win.maximized = true
  }
  win.z = nextDesktopZ()
}

export function commitRect(desktopId: string, windowId: string, rect: Rect) {
  const desktop = desktopState.desktops.find((d) => d.id === desktopId)
  const win = desktop?.windows.find((w) => w.id === windowId)
  if (!win) return
  win.x = rect.x
  win.y = rect.y
  win.w = rect.w
  win.h = rect.h
}

export function restoreDesktops(connections: Connection[]): number {
  ensureMaster()
  const saved = readLayout()
  if (!saved) return 0
  const byId = new Map(connections.map((c) => [c.id, c]))
  let skipped = 0
  for (const savedDesktop of saved.desktops) {
    let desktop: DesktopState | undefined
    if (savedDesktop.connectionId === 0) {
      desktop = desktopState.desktops.find((d) => d.id === 'master')
    } else {
      const conn = byId.get(savedDesktop.connectionId)
      if (!conn) {
        skipped++
        continue
      }
      desktop = openDesktop(conn)
    }
    if (!desktop) continue
    desktop.windows = savedDesktop.windows.map((w) => ({
      ...w,
      id: nextWindowId(),
      z: nextDesktopZ(),
      disconnected: w.kind === 'terminal' ? true : w.disconnected,
      payload: w.payload,
    }))
  }
  const target = saved.activeId
    ? desktopState.desktops.find((d) => d.id === saved.activeId)
    : undefined
  desktopState.activeId = target ? target.id : 'master'
  if (!desktopState.desktops.some((d) => d.id === desktopState.activeId)) {
    desktopState.activeId = 'master'
  }
  saveLayout(desktopState.desktops, desktopState.activeId)
  return skipped
}

let stopWatch: (() => void) | null = null
let saveTimer: number | undefined

export function startPersistence() {
  if (stopWatch) return
  stopWatch = watch(
    desktopState,
    () => {
      window.clearTimeout(saveTimer)
      saveTimer = window.setTimeout(() => {
        saveLayout(desktopState.desktops, desktopState.activeId)
      }, 300)
    },
    { deep: true }
  )
}

export function stopPersistence() {
  stopWatch?.()
  stopWatch = null
  window.clearTimeout(saveTimer)
}
