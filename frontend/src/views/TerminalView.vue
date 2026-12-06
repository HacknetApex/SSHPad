<script setup lang="ts">
import { Close } from '@element-plus/icons-vue'
import { appState, activateTab, closeTab, navigate, tabs } from '../store'
import TerminalTab from '../components/TerminalTab.vue'

function onExit(tabId: string) {
  closeTab(tabId)
}
</script>

<template>
  <div class="terminal-view">
    <div v-if="tabs.length" class="tab-bar">
      <div
        v-for="tab in tabs"
        :key="tab.id"
        class="tab-item"
        :class="{ active: appState.activeTabId === tab.id }"
        @click="activateTab(tab.id)"
      >
        <span class="tab-title">{{ tab.title }}</span>
        <el-icon class="close" @click.stop="closeTab(tab.id)"><Close /></el-icon>
      </div>
    </div>

    <div v-if="tabs.length" class="terminal-stack">
      <div
        v-for="tab in tabs"
        v-show="appState.activeTabId === tab.id"
        :key="tab.id"
        class="terminal-pane"
      >
        <TerminalTab :tab="tab" @exit="onExit(tab.id)" />
      </div>
    </div>

    <div v-else class="placeholder" style="flex: 1">
      <div class="big">▷</div>
      <div>还没有打开的终端</div>
      <el-button type="primary" style="margin-top: 12px" @click="navigate('connections')">
        前往连接管理
      </el-button>
    </div>
  </div>
</template>
