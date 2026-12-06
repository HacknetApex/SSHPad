<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { Terminal } from '@xterm/xterm'
import { FitAddon } from '@xterm/addon-fit'
import { Events } from '@wailsio/runtime'
import { ElMessage } from 'element-plus'
import { TerminalService } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/services'
import type { TerminalTabState } from '../store'
import { uiFlags } from '../desktop/desktopStore'
import { currentTheme, themeState } from '../themes'

const props = defineProps<{ tab: TerminalTabState }>()
const emit = defineEmits<{ (e: 'exit'): void }>()

const host = ref<HTMLDivElement>()

let term: Terminal | null = null
let fitAddon: FitAddon | null = null
let unsubData: (() => void) | null = null
let unsubExit: (() => void) | null = null
let resizeObserver: ResizeObserver | null = null
let resizeTimer: number | undefined
const pending: Array<{ sessionId: string; data: string }> = []

function theme() {
  return currentTheme().terminal
}

function handleResize() {
  if (!fitAddon) return
  // 拖拽/缩放窗口期间禁止 fit，避免内容错位与卡顿。
  if (uiFlags.interacting) return
  window.clearTimeout(resizeTimer)
  resizeTimer = window.setTimeout(() => {
    fitAddon?.fit()
  }, 80)
}

async function connect() {
  if (!term || !fitAddon) return
  fitAddon.fit()
  try {
    const sessionId = await TerminalService.Connect(props.tab.connectionId, term.cols, term.rows)
    props.tab.sessionId = sessionId
    // 回放连接建立前已到达的输出
    for (const item of pending) {
      if (item.sessionId === sessionId) term.write(item.data)
    }
    pending.length = 0
    term.focus()
  } catch (e) {
    const message = (e as Error).message || '未知错误'
    term.writeln('')
    term.writeln('\x1b[31m连接失败：' + message + '\x1b[0m')
    ElMessage.error('连接失败：' + message)
  }
}

function setupClipboard() {
  term?.attachCustomKeyEventHandler((ev: KeyboardEvent) => {
    if (ev.type === 'keydown' && ev.ctrlKey && ev.shiftKey && ev.key.toLowerCase() === 'c') {
      const selection = term?.getSelection()
      if (selection) navigator.clipboard.writeText(selection).catch(() => {})
      return false
    }
    if (ev.type === 'keydown' && ev.ctrlKey && ev.shiftKey && ev.key.toLowerCase() === 'v') {
      navigator.clipboard
        .readText()
        .then((text) => {
          if (text) term?.paste(text)
        })
        .catch(() => {})
      return false
    }
    return true
  })
}

onMounted(() => {
  term = new Terminal({
    cursorBlink: true,
    fontSize: 13,
    fontFamily: 'Consolas, "Cascadia Mono", "Courier New", monospace',
    scrollback: 8000,
    theme: theme(),
    convertEol: true,
  })
  fitAddon = new FitAddon()
  term.loadAddon(fitAddon)
  if (host.value) term.open(host.value)

  unsubData = Events.On('terminal:data', (ev: any) => {
    const payload = ev.data as { sessionId: string; data: string }
    if (!payload) return
    if (!props.tab.sessionId) {
      pending.push(payload)
      return
    }
    if (payload.sessionId === props.tab.sessionId) term?.write(payload.data)
  })

  unsubExit = Events.On('terminal:exit', (ev: any) => {
    const payload = ev.data as { sessionId: string }
    if (!payload || payload.sessionId !== props.tab.sessionId) return
    emit('exit')
  })

  term.onData((data) => {
    if (props.tab.sessionId) TerminalService.Write(props.tab.sessionId, data).catch(() => {})
  })

  term.onResize(({ cols, rows }) => {
    if (props.tab.sessionId) TerminalService.Resize(props.tab.sessionId, cols, rows).catch(() => {})
  })

  setupClipboard()
  window.addEventListener('resize', handleResize)
  window.addEventListener('sshgo:window-interact-end', handleResize)
  resizeObserver = new ResizeObserver(handleResize)
  if (host.value) resizeObserver.observe(host.value)

  watch(themeState, () => {
    if (term) term.options.theme = theme()
  })

  requestAnimationFrame(() => {
    fitAddon?.fit()
    connect()
  })
})

onBeforeUnmount(() => {
  window.clearTimeout(resizeTimer)
  window.removeEventListener('resize', handleResize)
  window.removeEventListener('sshgo:window-interact-end', handleResize)
  resizeObserver?.disconnect()
  unsubData?.()
  unsubExit?.()
  if (props.tab.sessionId) {
    TerminalService.Disconnect(props.tab.sessionId).catch(() => {})
    props.tab.sessionId = ''
  }
  term?.dispose()
  term = null
})
</script>

<template>
  <div ref="host" style="height: 100%; width: 100%"></div>
</template>
