import { reactive } from 'vue'
import { Events } from '@wailsio/runtime'
import type {
  Connection,
  MonitorUpdate,
  UpdateInfo,
} from '../bindings/github.com/sshgo/sshgo-desktop/internal/model/models'
import { MonitorService, UpdateService } from '../bindings/github.com/sshgo/sshgo-desktop/internal/services'

export type ViewKey = 'connections' | 'terminal' | 'panel' | 'files' | 'settings'

export interface TerminalTabState {
  id: string
  title: string
  connectionId: number
  sessionId: string
}

export const appState = reactive({
  view: 'connections' as ViewKey,
  dark: true,
  activeTabId: '',
})

export const connections = reactive<Connection[]>([])
export const tabs = reactive<TerminalTabState[]>([])

let tabSeq = 0

export function navigate(view: ViewKey) {
  appState.view = view
}

export function openTerminal(conn: Connection) {
  const id = `tab-${++tabSeq}`
  tabs.push({
    id,
    title: conn.name || conn.host,
    connectionId: conn.id,
    sessionId: '',
  })
  appState.activeTabId = id
  navigate('terminal')
  return id
}

export function closeTab(id: string) {
  const index = tabs.findIndex((t) => t.id === id)
  if (index < 0) return
  tabs.splice(index, 1)
  if (appState.activeTabId === id) {
    appState.activeTabId = tabs.length ? tabs[tabs.length - 1].id : ''
  }
}

export function activateTab(id: string) {
  appState.activeTabId = id
}

export const appInfo = reactive({ name: 'sshGO', version: '', officialUrl: '' })

export const updateState = reactive<{ visible: boolean; info: UpdateInfo | null }>({
  visible: false,
  info: null,
})

let appInfoLoaded = false

export async function loadAppInfo() {
  if (appInfoLoaded) return
  try {
    const info = await UpdateService.GetAppInfo()
    appInfo.name = info.name
    appInfo.version = info.version
    appInfo.officialUrl = info.officialUrl
    appInfoLoaded = true
  } catch {
    /* 忽略 */
  }
}

export async function checkUpdate(): Promise<{ ok: boolean; hasUpdate: boolean; message?: string }> {
  try {
    const info = await UpdateService.CheckUpdate()
    if (info.hasUpdate) {
      updateState.info = info
      updateState.visible = true
    }
    return { ok: true, hasUpdate: info.hasUpdate }
  } catch (e) {
    return { ok: false, hasUpdate: false, message: (e as Error).message }
  }
}

export async function openOfficialPage() {
  try {
    await UpdateService.OpenOfficialPage()
  } catch {
    /* 忽略，浏览器打开失败不打扰用户 */
  }
}

// 监控状态：由后端按「监控刷新频率」定时采集并通过 monitor:metrics 事件推送。
export const monitorState = reactive<{
  interval: number
  updates: Record<number, MonitorUpdate>
}>({
  interval: 3,
  updates: {},
})

let monitorUnsub: (() => void) | null = null

export function startMonitorListener() {
  if (monitorUnsub) return
  monitorUnsub = Events.On('monitor:metrics', (ev: any) => {
    const update = ev.data as MonitorUpdate
    if (!update) return
    monitorState.updates[update.connectionId] = update
  })
}

export function stopMonitorListener() {
  monitorUnsub?.()
  monitorUnsub = null
}

export async function loadMonitorInterval() {
  try {
    monitorState.interval = await MonitorService.GetMonitorInterval()
  } catch {
    /* 读取失败时保留默认 3 秒 */
  }
}

export async function setMonitorInterval(seconds: number) {
  await MonitorService.SetMonitorInterval(seconds)
  monitorState.interval = seconds
}
