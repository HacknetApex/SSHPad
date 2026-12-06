import { defineAsyncComponent, type Component } from 'vue'
import type { WindowKind } from './types'
import PlaceholderWindow from '../windows/PlaceholderWindow.vue'

/** 窗口内容异步加载，避免未打开功能的代码进入首包。 */
export const windowRegistry: Partial<Record<WindowKind, Component>> = {
  connections: defineAsyncComponent(() => import('../windows/ConnectionsWindow.vue')),
  settings: defineAsyncComponent(() => import('../windows/SettingsWindow.vue')),
  terminal: defineAsyncComponent(() => import('../windows/TerminalWindow.vue')),
  monitor: defineAsyncComponent(() => import('../windows/MonitorWindow.vue')),
  files: defineAsyncComponent(() => import('../windows/FilesWindow.vue')),
  thispc: defineAsyncComponent(() => import('../windows/ThisPcWindow.vue')),
  recycle: defineAsyncComponent(() => import('../windows/RecycleBinWindow.vue')),
  quickcommands: defineAsyncComponent(() => import('../windows/QuickCommandsWindow.vue')),
  website: defineAsyncComponent(() => import('../windows/WebsiteWindow.vue')),
  docker: defineAsyncComponent(() => import('../windows/DockerWindow.vue')),
  appcenter: defineAsyncComponent(() => import('../windows/AppCenterWindow.vue')),
  editor: defineAsyncComponent(() => import('../windows/EditorWindow.vue')),
  licenses: defineAsyncComponent(() => import('../windows/LicensesWindow.vue')),
  database: defineAsyncComponent(() => import('../windows/DatabaseWindow.vue')),
  utils: defineAsyncComponent(() => import('../windows/UtilsWindow.vue')),
  taskmanager: defineAsyncComponent(() => import('../windows/TaskManagerWindow.vue')),
}

export function windowComponent(kind: WindowKind): Component {
  return windowRegistry[kind] ?? PlaceholderWindow
}
