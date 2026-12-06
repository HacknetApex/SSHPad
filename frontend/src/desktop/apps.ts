import type { Component } from 'vue'
import {
  Box,
  Coin,
  DataLine,
  Delete,
  FolderOpened,
  Grid,
  Key,
  Monitor,
  Operation,
  Platform,
  Promotion,
  Setting,
  Tools,
} from '@element-plus/icons-vue'
import type { WindowKind } from './types'

export interface DesktopApp {
  key: WindowKind
  label: string
  icon: Component
  /** 是否已实现，未实现的窗口显示占位内容。 */
  ready: boolean
}

/** 桌面图标，按 GMSSH 桌面顺序排列。 */
export const desktopApps: DesktopApp[] = [
  { key: 'thispc', label: '此电脑', icon: Monitor, ready: true },
  { key: 'appcenter', label: '应用中心', icon: Grid, ready: false },
  { key: 'terminal', label: '终端', icon: Platform, ready: true },
  { key: 'website', label: '网站搭建', icon: Promotion, ready: true },
  { key: 'recycle', label: '回收站', icon: Delete, ready: true },
  { key: 'licenses', label: '授权应用', icon: Key, ready: false },
  { key: 'files', label: '文件', icon: FolderOpened, ready: true },
  { key: 'database', label: '数据库', icon: Coin, ready: false },
  { key: 'settings', label: '设置', icon: Setting, ready: true },
  { key: 'utils', label: '实用工具', icon: Tools, ready: false },
  { key: 'taskmanager', label: '任务管理器', icon: DataLine, ready: false },
]

/** 未出现在桌面图标中、但已实现的功能入口。 */
export const extraApps: DesktopApp[] = [
  { key: 'monitor', label: '服务器监控', icon: DataLine, ready: true },
  { key: 'quickcommands', label: '快捷命令', icon: Operation, ready: true },
  { key: 'docker', label: 'Docker', icon: Box, ready: true },
]

/** Dock 上的固定快捷启动项。 */
export const dockApps: DesktopApp[] = [
  desktopApps.find((a) => a.key === 'terminal')!,
  desktopApps.find((a) => a.key === 'files')!,
  extraApps.find((a) => a.key === 'monitor')!,
  extraApps.find((a) => a.key === 'docker')!,
  desktopApps.find((a) => a.key === 'settings')!,
]
