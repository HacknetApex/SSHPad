<script setup lang="ts">
import { computed } from 'vue'
import FilesView from '../views/FilesView.vue'
import type { DesktopState, WindowState } from '../desktop/types'

const props = defineProps<{ win: WindowState; desktop: DesktopState }>()

const connectionId = computed(() => Number(props.win.payload?.connectionId || props.desktop.connectionId) || undefined)
</script>

<template>
  <FilesView :connection-id="connectionId" />
</template>
