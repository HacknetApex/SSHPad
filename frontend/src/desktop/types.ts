export type WindowKind =
  | 'terminal'
  | 'monitor'
  | 'files'
  | 'connections'
  | 'settings'
  | 'quickcommands'
  | 'thispc'
  | 'recycle'
  | 'website'
  | 'docker'
  | 'appcenter'
  | 'editor'
  | 'licenses'
  | 'database'
  | 'utils'
  | 'taskmanager'

export interface Rect {
  x: number
  y: number
  w: number
  h: number
}

export interface WindowState extends Rect {
  id: string
  kind: WindowKind
  title: string
  z: number
  minimized: boolean
  maximized: boolean
  prevRect?: Rect
  payload?: Record<string, any>
  /** 终端窗口恢复时标记为断开，不自动重连。 */
  disconnected?: boolean
}

export interface DesktopState {
  id: string
  /** 0 表示主控桌面。 */
  connectionId: number
  title: string
  host: string
  username: string
  windows: WindowState[]
}
