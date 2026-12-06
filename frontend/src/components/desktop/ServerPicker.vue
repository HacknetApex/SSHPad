<script setup lang="ts">
import { Connection } from '@element-plus/icons-vue'
import type { Connection as ConnectionModel } from '../../../bindings/github.com/sshgo/sshgo-desktop/internal/model/models'
import { connections, monitorState } from '../../store'

const props = defineProps<{ modelValue: boolean }>()
const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'select', conn: ConnectionModel): void
}>()

function close() {
  emit('update:modelValue', false)
}

function choose(conn: ConnectionModel) {
  emit('select', conn)
  close()
}

function isOnline(id: number) {
  return monitorState.updates[id]?.online === true
}
</script>

<template>
  <el-dialog
    :model-value="modelValue"
    title="打开服务器桌面"
    width="560px"
    @update:model-value="emit('update:modelValue', $event)"
  >
    <p class="picker-tip">一个服务器只允许打开一个会话桌面，重复选择会直接切换到已有桌面。</p>
    <div v-if="connections.length" class="picker-list">
      <button
        v-for="c in connections"
        :key="c.id"
        class="picker-item"
        type="button"
        @click="choose(c)"
      >
        <span class="picker-icon"><el-icon><Connection /></el-icon></span>
        <span class="picker-main">
          <span class="picker-name">{{ c.name }}</span>
          <span class="picker-host">{{ c.username }}@{{ c.host }}:{{ c.port }}</span>
        </span>
        <span class="status-tag" :class="{ online: isOnline(c.id) }">
          {{ isOnline(c.id) ? '在线' : '离线' }}
        </span>
      </button>
    </div>
    <div v-else class="empty-box" style="padding: 32px 10px">
      还没有保存任何连接，请先在主控桌面打开「连接管理」新建连接。
    </div>
    <template #footer>
      <el-button @click="close">取消</el-button>
    </template>
  </el-dialog>
</template>

<style scoped>
.picker-tip {
  margin: 0 0 12px;
  font-size: 12px;
  color: var(--sshgo-text-dim);
}

.picker-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-height: 420px;
  overflow: auto;
}

.picker-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 12px;
  border-radius: 10px;
  border: 1px solid var(--sshgo-border);
  background: var(--sshgo-panel-soft);
  color: var(--sshgo-text);
  cursor: pointer;
  text-align: left;
}

.picker-item:hover {
  border-color: var(--sshgo-primary);
}

.picker-icon {
  width: 34px;
  height: 34px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 9px;
  background: rgba(79, 140, 255, 0.16);
  color: var(--sshgo-primary);
  font-size: 18px;
  flex-shrink: 0;
}

.picker-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.picker-name {
  font-size: 14px;
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.picker-host {
  font-size: 12px;
  color: var(--sshgo-text-dim);
  font-family: Consolas, "Courier New", monospace;
}

.status-tag {
  flex-shrink: 0;
  font-size: 11px;
  padding: 2px 9px;
  border-radius: 999px;
  color: var(--sshgo-text-dim);
  background: rgba(127, 127, 127, 0.14);
}

.status-tag.online {
  color: #3fdd8f;
  background: rgba(63, 221, 143, 0.14);
}
</style>
