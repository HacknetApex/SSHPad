<script setup lang="ts">
import type { DesktopState, WindowState } from '../desktop/types'

defineProps<{ win: WindowState; desktop: DesktopState }>()
</script>

<template>
  <div class="placeholder" style="height: 100%">
    <div class="big">◌</div>
    <div>{{ win.title }} 功能正在开发中</div>
  </div>
</template>
