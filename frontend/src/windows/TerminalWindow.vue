<script setup lang="ts">
import { reactive, ref } from 'vue'
import TerminalTab from '../components/TerminalTab.vue'
import type { TerminalTabState } from '../store'
import type { DesktopState, WindowState } from '../desktop/types'

const props = defineProps<{ win: WindowState; desktop: DesktopState }>()

const tab = reactive<TerminalTabState>({
  id: props.win.id,
  title: props.win.title,
  connectionId: Number(props.win.payload?.connectionId || props.desktop.connectionId) || 0,
  sessionId: '',
})

const disconnected = ref(!!props.win.disconnected)

function reconnect() {
  disconnected.value = false
}

function onExit() {
  tab.sessionId = ''
  disconnected.value = true
}
</script>

<template>
  <div class="terminal-window">
    <div v-if="disconnected" class="window-placeholder">
      <div class="big">▷</div>
      <p>终端未连接</p>
      <el-button type="primary" @click="reconnect">重新连接</el-button>
    </div>
    <TerminalTab v-else :tab="tab" @exit="onExit" />
  </div>
</template>

<style scoped>
.terminal-window {
  height: 100%;
  width: 100%;
  background: #0b0e14;
  overflow: hidden;
}
</style>
