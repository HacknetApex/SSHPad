<script setup lang="ts">
import { computed } from 'vue'
import ServerSettingsView from '../views/ServerSettingsView.vue'
import type { DesktopState, WindowState } from '../desktop/types'

const props = defineProps<{ win: WindowState; desktop: DesktopState }>()

const connectionId = computed(() => Number(props.win.payload?.connectionId || props.desktop.connectionId) || 0)
</script>

<template>
  <ServerSettingsView :connection-id="connectionId" />
</template>
