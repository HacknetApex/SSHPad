<script setup lang="ts">
import ConnectionsView from '../views/ConnectionsView.vue'
import type { DesktopState, WindowState } from '../desktop/types'

defineProps<{ win: WindowState; desktop: DesktopState }>()
</script>

<template>
  <ConnectionsView />
</template>
