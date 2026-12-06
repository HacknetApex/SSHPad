<script setup lang="ts">
import { computed } from 'vue'
import FilesView from '../views/FilesView.vue'
import type { DesktopState, WindowState } from '../desktop/types'

const props = defineProps<{ win: WindowState; desktop: DesktopState }>()

const connectionId = computed(() => Number(props.win.payload?.connectionId || props.desktop.connectionId) || undefined)
const initialPath = computed(() => (props.win.payload?.path as string | undefined) || undefined)
const pathKey = computed(() => initialPath.value || 'home')
</script>

<template>
  <FilesView :key="pathKey" :connection-id="connectionId" :initial-path="initialPath" />
</template>
