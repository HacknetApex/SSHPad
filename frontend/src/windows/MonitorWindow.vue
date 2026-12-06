<script setup lang="ts">
import { computed } from 'vue'
import PanelView from '../views/PanelView.vue'
import type { DesktopState, WindowState } from '../desktop/types'

const props = defineProps<{ win: WindowState; desktop: DesktopState }>()

const connectionId = computed(() => Number(props.win.payload?.connectionId || props.desktop.connectionId) || undefined)
</script>

<template>
  <PanelView :connection-id="connectionId" />
</template>
