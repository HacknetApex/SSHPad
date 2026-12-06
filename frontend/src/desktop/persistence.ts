import type { DesktopState, WindowState } from './types'

const STORAGE_KEY = 'sshgo-desktops-v1'

export interface SavedWindow extends Omit<WindowState, 'disconnected'> {
  disconnected?: boolean
}

export interface SavedDesktop {
  connectionId: number
  windows: SavedWindow[]
}

export interface SavedLayout {
  desktops: SavedDesktop[]
  activeId: string
  /** 上次是否停留在首页。旧版本没有该字段时按 activeId 推断。 */
  home?: boolean
}

function sanitizeWindow(win: WindowState): SavedWindow {
  const payload = win.payload ? { ...win.payload } : undefined
  if (payload) delete payload.sessionId
  return {
    id: win.id,
    kind: win.kind,
    title: win.title,
    x: win.x,
    y: win.y,
    w: win.w,
    h: win.h,
    z: win.z,
    minimized: win.minimized,
    maximized: win.maximized,
    prevRect: win.prevRect,
    payload,
    disconnected: win.kind === 'terminal' ? true : win.disconnected,
  }
}

export function saveLayout(desktops: DesktopState[], activeId: string, home: boolean) {
  const data: SavedLayout = {
    activeId,
    home,
    desktops: desktops.map((d) => ({
      connectionId: d.connectionId,
      windows: d.windows.map(sanitizeWindow),
    })),
  }
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(data))
  } catch {
    /* 存储失败时静默忽略，不影响使用 */
  }
}

export function readLayout(): SavedLayout | null {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (!raw) return null
    const parsed = JSON.parse(raw) as SavedLayout
    if (!parsed || !Array.isArray(parsed.desktops)) return null
    return parsed
  } catch {
    return null
  }
}

export function clearLayout() {
  localStorage.removeItem(STORAGE_KEY)
}
