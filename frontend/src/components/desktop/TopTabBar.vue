<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { ElMessageBox } from 'element-plus'
import { Close, Plus, Setting } from '@element-plus/icons-vue'
import { themeState, themes, applyTheme } from '../../themes'
import { monitorState } from '../../store'
import {
  activateDesktop,
  closeDesktop,
  desktopState,
  goHome,
  homeState,
  setHomeSection,
} from '../../desktop/desktopStore'
import ServerPicker from './ServerPicker.vue'
import { startConnect } from '../../desktop/connectFlow'
import type { Connection as ConnectionModel } from '../../../bindings/github.com/sshgo/sshgo-desktop/internal/model/models'

const pickerVisible = ref(false)

function onPick(conn: ConnectionModel) {
  startConnect(conn)
}

function onThemeChange(key: string) {
  applyTheme(key)
}

function isOnline(connectionId: number) {
  if (!connectionId) return false
  return monitorState.updates[connectionId]?.online === true
}

async function onClose(id: string, title: string) {
  try {
    await ElMessageBox.confirm(`关闭「${title}」桌面会断开该桌面内的终端会话，确定关闭吗？`, '关闭桌面', {
      type: 'warning',
      confirmButtonText: '关闭',
      cancelButtonText: '取消',
    })
    closeDesktop(id)
  } catch {
    /* 取消 */
  }
}

function openSettings() {
  setHomeSection('settings')
}

function cycleDesktop(dir: number) {
  const list = desktopState.desktops
  if (list.length < 2) return
  let index = list.findIndex((d) => d.id === desktopState.activeId)
  if (index < 0) index = dir > 0 ? -1 : 0
  activateDesktop(list[(index + dir + list.length) % list.length].id)
}

function onKeydown(e: KeyboardEvent) {
  if (!(e.ctrlKey || e.metaKey)) return
  const key = e.key.toLowerCase()
  if (key === 't') {
    e.preventDefault()
    pickerVisible.value = true
  } else if (key === 'w') {
    e.preventDefault()
    if (homeState.active) return
    const active = desktopState.desktops.find((d) => d.id === desktopState.activeId)
    if (active) onClose(active.id, active.title)
  } else if (key === 'tab') {
    e.preventDefault()
    cycleDesktop(e.shiftKey ? -1 : 1)
  }
}

onMounted(() => window.addEventListener('keydown', onKeydown))
onBeforeUnmount(() => window.removeEventListener('keydown', onKeydown))
</script>

<template>
  <header class="top-bar">
    <div class="brand" title="sshGO">
      <span class="logo"><span class="ssh">ssh</span><span class="go">GO</span></span>
    </div>

    <div class="tab-strip">
      <button
        class="session-tab home-tab"
        :class="{ active: homeState.active }"
        type="button"
        @click="goHome('machines')"
      >
        <span class="session-dot home"></span>
        <span class="session-title">sshGO 首页</span>
      </button>
      <button
        v-for="desk in desktopState.desktops"
        :key="desk.id"
        class="session-tab"
        :class="{ active: !homeState.active && desk.id === desktopState.activeId }"
        type="button"
        @click="activateDesktop(desk.id)"
      >
        <span class="session-dot" :class="{ online: isOnline(desk.connectionId) }"></span>
        <span class="session-title">{{ desk.title }}</span>
        <span class="session-close" title="关闭桌面" @click.stop="onClose(desk.id, desk.title)">
          <el-icon><Close /></el-icon>
        </span>
      </button>
      <button class="new-session" type="button" title="打开服务器桌面" @click="pickerVisible = true">
        <el-icon><Plus /></el-icon>
      </button>
    </div>

    <div class="top-actions">
      <el-select
        :model-value="themeState.current"
        size="small"
        class="theme-select"
        @update:model-value="onThemeChange"
      >
        <el-option v-for="t in themes" :key="t.key" :label="t.name" :value="t.key" />
      </el-select>
      <button class="top-btn" type="button" title="设置" @click="openSettings">
        <el-icon><Setting /></el-icon>
      </button>
    </div>

    <ServerPicker v-model="pickerVisible" @select="onPick" />
  </header>
</template>

<style scoped>
.top-bar {
  height: 52px;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 0 12px 0 16px;
  background: var(--sshgo-sidebar);
  border-bottom: 1px solid var(--sshgo-border);
  position: relative;
  z-index: 10000;
}

.brand .logo {
  font-size: 22px;
  font-weight: 800;
  letter-spacing: 0.5px;
  line-height: 1;
}

.brand .ssh {
  color: var(--sshgo-text);
}

.brand .go {
  background: linear-gradient(135deg, var(--sshgo-primary), var(--sshgo-accent));
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
}

.tab-strip {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 4px;
  overflow-x: auto;
  scrollbar-width: none;
  padding: 0 4px;
}

.tab-strip::-webkit-scrollbar {
  display: none;
}

.session-tab {
  display: flex;
  align-items: center;
  gap: 7px;
  max-width: 220px;
  height: 34px;
  padding: 0 10px;
  border-radius: 8px;
  border: 1px solid transparent;
  background: transparent;
  color: var(--sshgo-text-dim);
  font-size: 12px;
  cursor: pointer;
  white-space: nowrap;
  flex-shrink: 0;
}

.session-tab:hover {
  background: rgba(127, 127, 127, 0.12);
  color: var(--sshgo-text);
}

.session-tab.active {
  background: var(--sshgo-panel);
  border-color: var(--sshgo-border);
  color: var(--sshgo-text);
}

.session-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #7b8494;
  flex-shrink: 0;
}

.session-dot.online {
  background: #3fdd8f;
  box-shadow: 0 0 7px rgba(63, 221, 143, 0.7);
}

.session-dot.home {
  background: var(--sshgo-primary);
}

.session-title {
  overflow: hidden;
  text-overflow: ellipsis;
}

.session-close {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 18px;
  height: 18px;
  border-radius: 5px;
  font-size: 11px;
}

.session-close:hover {
  background: rgba(127, 127, 127, 0.25);
}

.new-session,
.top-btn {
  width: 32px;
  height: 32px;
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 8px;
  border: 1px solid var(--sshgo-border);
  background: transparent;
  color: var(--sshgo-text-dim);
  cursor: pointer;
  font-size: 15px;
}

.new-session:hover,
.top-btn:hover {
  color: var(--sshgo-text);
  background: rgba(127, 127, 127, 0.14);
}

.top-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.theme-select {
  width: 104px;
}
</style>
