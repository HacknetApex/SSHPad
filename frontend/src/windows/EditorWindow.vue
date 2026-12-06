<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { DocumentChecked, Refresh } from '@element-plus/icons-vue'
import { FileService } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/services'
import type { DesktopState, WindowState } from '../desktop/types'

const props = defineProps<{ win: WindowState; desktop: DesktopState }>()

const connectionId = computed(() => Number(props.win.payload?.connectionId || props.desktop.connectionId) || 0)
const remotePath = computed(() => String(props.win.payload?.path || ''))
const fileName = computed(() => String(props.win.payload?.name || remotePath.value.split('/').pop() || '未命名'))

const content = ref('')
const savedContent = ref('')
const loading = ref(false)
const saving = ref(false)

const dirty = computed(() => content.value !== savedContent.value)
const lineCount = computed(() => content.value.split('\n').length)

async function load() {
  if (!connectionId.value || !remotePath.value) return
  loading.value = true
  try {
    const text = await FileService.ReadFileText(connectionId.value, remotePath.value)
    content.value = text ?? ''
    savedContent.value = content.value
  } catch (e) {
    ElMessage.error('读取文件失败：' + (e as Error).message)
  } finally {
    loading.value = false
  }
}

async function save() {
  if (!connectionId.value || !remotePath.value) return
  saving.value = true
  try {
    await FileService.WriteFileText(connectionId.value, remotePath.value, content.value)
    savedContent.value = content.value
    ElMessage.success('已保存')
  } catch (e) {
    ElMessage.error('保存失败：' + (e as Error).message)
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="editor-page" v-loading="loading">
    <div class="editor-toolbar">
      <div class="file-info">
        <span class="file-name">{{ fileName }}</span>
        <span class="file-path">{{ remotePath }}</span>
      </div>
      <div class="editor-actions">
        <span v-if="dirty" class="dirty-tag">未保存</span>
        <el-button size="small" :icon="Refresh" @click="load">重新载入</el-button>
        <el-button
          type="primary"
          size="small"
          :icon="DocumentChecked"
          :loading="saving"
          :disabled="!dirty"
          @click="save"
        >
          保存
        </el-button>
      </div>
    </div>

    <textarea
      v-model="content"
      class="editor-body"
      spellcheck="false"
      wrap="off"
      @keydown.ctrl.s.prevent="save"
      @keydown.meta.s.prevent="save"
    ></textarea>

    <div class="editor-status">
      <span>行 {{ lineCount }} · 字符 {{ content.length }}</span>
      <span>{{ dirty ? '已修改，Ctrl+S 保存' : '已保存' }}</span>
    </div>
  </div>
</template>

<style scoped>
.editor-page {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  background: #0b0e14;
}

html:not(.dark) .editor-page {
  background: #10151d;
}

.editor-toolbar {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 8px 12px;
  border-bottom: 1px solid var(--sshgo-border);
  background: var(--sshgo-panel);
}

.file-info {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.file-name {
  font-size: 13px;
  font-weight: 600;
  color: var(--sshgo-text);
}

.file-path {
  font-size: 10px;
  font-family: Consolas, "Courier New", monospace;
  color: var(--sshgo-text-dim);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.editor-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.dirty-tag {
  font-size: 11px;
  color: #f5c451;
  padding: 2px 8px;
  border-radius: 999px;
  background: rgba(245, 196, 81, 0.12);
}

.editor-body {
  flex: 1;
  min-height: 0;
  width: 100%;
  resize: none;
  border: none;
  outline: none;
  padding: 12px 14px;
  background: transparent;
  color: #d7dee8;
  font-family: Consolas, "Courier New", monospace;
  font-size: 13px;
  line-height: 1.7;
  tab-size: 4;
  white-space: pre;
  overflow: auto;
}

.editor-status {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 5px 12px;
  border-top: 1px solid var(--sshgo-border);
  background: var(--sshgo-panel);
  font-size: 11px;
  color: var(--sshgo-text-dim);
  font-family: Consolas, "Courier New", monospace;
}
</style>
