import { reactive } from 'vue'
import type { Connection } from '../bindings/github.com/sshgo/sshgo-desktop/internal/model/models'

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
