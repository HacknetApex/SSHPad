<script setup lang="ts">
import type { Component } from 'vue'

defineProps<{ label: string; icon: Component; disabled?: boolean }>()
const emit = defineEmits<{ (e: 'open'): void }>()
</script>

<template>
  <button
    class="desktop-icon"
    :class="{ disabled }"
    :disabled="disabled"
    type="button"
    @click="emit('open')"
  >
    <span class="icon-tile">
      <el-icon><component :is="icon" /></el-icon>
    </span>
    <span class="icon-label">{{ label }}</span>
  </button>
</template>

<style scoped>
.desktop-icon {
  width: 92px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  padding: 10px 4px 12px;
  border: 1px solid transparent;
  border-radius: 12px;
  background: transparent;
  color: var(--sshgo-text);
  cursor: pointer;
  transition: background 0.15s, border-color 0.15s, transform 0.15s;
}

.desktop-icon:hover {
  background: rgba(127, 127, 127, 0.14);
  border-color: rgba(127, 127, 127, 0.2);
  transform: translateY(-1px);
}

.desktop-icon:disabled {
  opacity: 0.45;
  cursor: not-allowed;
  transform: none;
}

.icon-tile {
  width: 54px;
  height: 54px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 14px;
  background: linear-gradient(145deg, rgba(255, 255, 255, 0.16), rgba(255, 255, 255, 0.04));
  border: 1px solid rgba(255, 255, 255, 0.16);
  box-shadow: 0 8px 18px rgba(0, 0, 0, 0.22);
  color: #fff;
  font-size: 26px;
}

html:not(.dark) .icon-tile {
  background: linear-gradient(145deg, #ffffff, #eef2f8);
  border-color: rgba(0, 0, 0, 0.08);
  color: var(--sshgo-primary);
  box-shadow: 0 8px 18px rgba(30, 60, 110, 0.14);
}

.icon-label {
  font-size: 12px;
  text-shadow: 0 1px 3px rgba(0, 0, 0, 0.45);
  white-space: nowrap;
}

html:not(.dark) .icon-label {
  text-shadow: none;
  color: var(--sshgo-text);
}
</style>
