<script setup lang="ts">
import SettingsView from '../views/SettingsView.vue'
import type { DesktopState, WindowState } from '../desktop/types'

defineProps<{ win: WindowState; desktop: DesktopState }>()
</script>

<template>
  <SettingsView />
</template>
