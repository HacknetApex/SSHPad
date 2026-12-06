<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ConnectionService } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/services'
import { connections } from '../store'
import FileBrowser from '../components/FileBrowser.vue'

const props = defineProps<{ connectionId?: number; initialPath?: string }>()

const selectedId = ref<number | null>(props.connectionId ?? null)

async function loadConnections() {
  if (connections.length) return
  try {
    const list = (await ConnectionService.ListConnections()) ?? []
    connections.splice(0, connections.length, ...list)
  } catch {
    /* 忽略 */
  }
}

onMounted(loadConnections)
</script>

<template>
  <div class="page files-page">
    <div class="page-header">
      <div>
        <h2 class="page-title">文件管理</h2>
        <p class="page-subtitle">通过 SFTP 浏览与管理远程文件，删除操作会先移入回收站</p>
      </div>
      <el-select
        v-if="!connectionId"
        v-model="selectedId"
        placeholder="选择服务器"
        style="width: 260px"
        clearable
        filterable
      >
        <el-option v-for="c in connections" :key="c.id" :label="`${c.name}（${c.host}）`" :value="c.id" />
      </el-select>
    </div>

    <div v-if="!selectedId" class="placeholder" style="flex: 1">
      <div class="big">▤</div>
      <div>请选择一台服务器开始文件管理</div>
    </div>
    <FileBrowser v-else :connection-id="selectedId" :initial-path="initialPath" />
  </div>
</template>

<style scoped>
.files-page {
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.files-page .page-header {
  flex-shrink: 0;
}
</style>
