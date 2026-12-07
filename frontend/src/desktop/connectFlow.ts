import { reactive } from 'vue'
import type { Connection } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/model/models'
import {
  MonitorService,
  SessionService,
} from '../../bindings/github.com/sshgo/sshgo-desktop/internal/services'
import { appInfo, loadAppInfo } from '../store'
import { openDesktop } from './desktopStore'

export type ConnectLogLevel = 'info' | 'ok' | 'error'

export interface ConnectLog {
  time: string
  text: string
  level: ConnectLogLevel
}

/** 打开服务器桌面前的真实加载流程状态。 */
export const connectFlow = reactive({
  visible: false,
  connection: null as Connection | null,
  logs: [] as ConnectLog[],
  running: false,
  done: false,
  error: '',
})

function push(text: string, level: ConnectLogLevel = 'info') {
  connectFlow.logs.push({
    time: new Date().toLocaleTimeString('zh-CN', { hour12: false }),
    text,
    level,
  })
}

async function prepare(conn: Connection) {
  connectFlow.running = true
  connectFlow.done = false
  connectFlow.error = ''
  try {
    push('正在建立 SSH 连接...')
    const session = await SessionService.Connect(conn.id)
    push(`SSH 连接成功（延迟 ${session.latencyMs} ms）`, 'ok')

    push('正在初始化桌面...')
    push('开始基础初始化...')
    const info = await MonitorService.GetSystemInfo(conn.id)
    const systemText = [info.hostname || conn.host, info.os, info.kernel, info.arch]
      .filter(Boolean)
      .join(' · ')
    push(`基础初始化完成：${systemText}`, 'ok')

    push('检查代理状态…')
    const proxy = await SessionService.ProxyStatus(conn.id)
    push(proxy.enabled ? `检测到代理：${proxy.detail}` : '未检测到代理配置', 'ok')

    push('检查 SSHPad 版本...')
    await loadAppInfo()
    push(`SSHPad v${appInfo.version || '未知'}`, 'ok')

    push('获取端口…')
    const ports = (await SessionService.ListeningPorts(conn.id)) ?? []
    const preview = ports
      .slice(0, 6)
      .map((p) => `${p.port}/${p.protocol}`)
      .join('、')
    push(
      ports.length
        ? `发现 ${ports.length} 个监听端口：${preview}${ports.length > 6 ? ' 等' : ''}`
        : '未发现监听端口',
      'ok'
    )

    push('正在进入桌面...', 'ok')
    connectFlow.done = true
    await new Promise((resolve) => window.setTimeout(resolve, 320))
    connectFlow.visible = false
    openDesktop(conn)
  } catch (e) {
    connectFlow.error = (e as Error).message || '连接失败'
    push('连接失败：' + connectFlow.error, 'error')
  } finally {
    connectFlow.running = false
  }
}

/** 打开某台机器的加载日志并开始真实探测。 */
export async function startConnect(conn: Connection) {
  connectFlow.connection = conn
  connectFlow.logs = []
  connectFlow.visible = true
  await prepare(conn)
}

/** 失败后重试当前机器。 */
export async function retryConnect() {
  if (!connectFlow.connection) return
  connectFlow.logs = []
  await prepare(connectFlow.connection)
}

export function closeConnectFlow() {
  if (connectFlow.running) return
  connectFlow.visible = false
}
