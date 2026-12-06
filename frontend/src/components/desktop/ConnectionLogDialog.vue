<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'
import { connectFlow, closeConnectFlow, retryConnect } from '../../desktop/connectFlow'

const listRef = ref<HTMLDivElement>()

watch(
  () => connectFlow.logs.length,
  async () => {
    await nextTick()
    listRef.value?.scrollTo({ top: listRef.value.scrollHeight })
  }
)
</script>

<template>
  <el-dialog
    :model-value="connectFlow.visible"
    :show-close="!connectFlow.running"
    :close-on-click-modal="false"
    width="540px"
    class="connect-log-dialog"
    @close="closeConnectFlow"
  >
    <template #header>
      <div class="log-head">
        <span class="pulse" :class="{ running: connectFlow.running }"></span>
        <span class="log-title">
          {{ connectFlow.running ? '正在连接' : connectFlow.error ? '连接失败' : '连接完成' }}
          {{ connectFlow.connection?.name }}
        </span>
        <span class="log-host">
          {{ connectFlow.connection?.username }}@{{ connectFlow.connection?.host }}
        </span>
      </div>
    </template>

    <div ref="listRef" class="log-list">
      <div v-for="(log, i) in connectFlow.logs" :key="i" class="log-line" :class="log.level">
        <span class="log-time">{{ log.time }}</span>
        <span class="log-text">{{ log.text }}</span>
      </div>
      <div v-if="connectFlow.running" class="log-line running">
        <span class="spinner"></span>
        <span class="log-text">处理中…</span>
      </div>
    </div>

    <template #footer>
      <el-button v-if="connectFlow.error" type="primary" @click="retryConnect">重试</el-button>
      <el-button :disabled="connectFlow.running" @click="closeConnectFlow">
        {{ connectFlow.error ? '关闭' : '取消' }}
      </el-button>
    </template>
  </el-dialog>
</template>

<style scoped>
.log-head {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 14px;
  font-weight: 600;
}

.pulse {
  width: 9px;
  height: 9px;
  border-radius: 50%;
  background: #3fdd8f;
}

.pulse.running {
  background: var(--sshgo-primary);
  animation: pulse 1.1s ease-in-out infinite;
}

@keyframes pulse {
  0%,
  100% {
    opacity: 0.35;
    transform: scale(0.85);
  }
  50% {
    opacity: 1;
    transform: scale(1.15);
  }
}

.log-title {
  color: var(--sshgo-text);
}

.log-host {
  margin-left: auto;
  font-size: 12px;
  font-weight: 400;
  color: var(--sshgo-text-dim);
  font-family: Consolas, "Courier New", monospace;
}

.log-list {
  height: 248px;
  overflow: auto;
  padding: 12px 14px;
  border-radius: 10px;
  background: #0b0e14;
  border: 1px solid var(--sshgo-border);
  font-family: Consolas, "Courier New", monospace;
  font-size: 12.5px;
  line-height: 1.9;
  user-select: text;
}

html:not(.dark) .log-list {
  background: #10151d;
}

.log-line {
  display: flex;
  gap: 12px;
  color: #c3cad6;
}

.log-line.ok .log-text {
  color: #3fdd8f;
}

.log-line.error .log-text {
  color: #ff6b6b;
}

.log-time {
  flex-shrink: 0;
  color: #5b6578;
}

.log-text {
  word-break: break-word;
}

.log-line.running {
  color: var(--sshgo-primary);
  align-items: center;
}

.spinner {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  border: 2px solid rgba(79, 140, 255, 0.3);
  border-top-color: var(--sshgo-primary);
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}
</style>
