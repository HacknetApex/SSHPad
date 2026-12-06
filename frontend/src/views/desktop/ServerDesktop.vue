<script setup lang="ts">
import Desktop from '../../components/desktop/Desktop.vue'
import type { DesktopState } from '../../desktop/types'

defineProps<{ desktop: DesktopState }>()
</script>

<template>
  <Desktop :desktop="desktop" />
</template>
