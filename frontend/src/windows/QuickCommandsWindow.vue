<script setup lang="ts">
import { computed } from 'vue'
import QuickCommandsPanel from '../components/QuickCommandsPanel.vue'
import type { DesktopState, WindowState } from '../desktop/types'

const props = defineProps<{ win: WindowState; desktop: DesktopState }>()

const connectionId = computed(() => Number(props.win.payload?.connectionId || props.desktop.connectionId) || 0)
</script>

<template>
  <div class="page quick-page">
    <div class="page-header">
      <div>
        <h2 class="page-title">快捷命令</h2>
        <p class="page-subtitle">预置常用运维命令，执行结果直接查看</p>
      </div>
    </div>
    <QuickCommandsPanel :connection-id="connectionId" />
  </div>
</template>

<style scoped>
.quick-page {
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.quick-page .page-header {
  flex-shrink: 0;
}
</style>
