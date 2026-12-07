import { reactive } from 'vue'
import { Events } from '@wailsio/runtime'
import type {
  Connection,
  MonitorUpdate,
  UpdateInfo,
} from '../bindings/github.com/sshgo/sshgo-desktop/internal/model/models'
import { MonitorService, UpdateService } from '../bindings/github.com/sshgo/sshgo-desktop/internal/services'

export interface TerminalTabState {
  id: string
  title: string
  connectionId: number
  sessionId: string
}

export const connections = reactive<Connection[]>([])

export const appInfo = reactive({ name: 'SSHPad', version: '', officialUrl: '' })

export const updateState = reactive<{
  visible: boolean
  info: UpdateInfo | null
  downloading: boolean
  percent: number
  downloaded: number
  total: number
}>({
  visible: false,
  info: null,
  downloading: false,
  percent: 0,
  downloaded: 0,
  total: 0,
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

/** 下载更新包并自动启动安装程序，安装完成后 SSHPad 会自动重新启动。 */
export async function downloadAndInstallUpdate() {
  updateState.downloading = true
  updateState.percent = 0
  updateState.downloaded = 0
  updateState.total = 0
  try {
    const path = await UpdateService.DownloadUpdate()
    await UpdateService.InstallUpdate(path)
    updateState.visible = false
  } finally {
    updateState.downloading = false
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
