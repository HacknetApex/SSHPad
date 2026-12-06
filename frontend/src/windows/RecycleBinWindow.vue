<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Delete, Refresh, RefreshLeft } from '@element-plus/icons-vue'
import { FileService } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/services'
import type { TrashItem } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/model/models'
import type { DesktopState, WindowState } from '../desktop/types'

const props = defineProps<{ win: WindowState; desktop: DesktopState }>()

const connectionId = computed(() => Number(props.win.payload?.connectionId || props.desktop.connectionId) || 0)
const items = ref<TrashItem[]>([])
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    items.value = (await FileService.ListTrash(connectionId.value)) ?? []
  } catch (e) {
    ElMessage.error('读取回收站失败：' + (e as Error).message)
  } finally {
    loading.value = false
  }
}

async function restore(item: TrashItem) {
  try {
    await FileService.RestoreTrash(connectionId.value, item.name)
    ElMessage.success(`已恢复到 ${item.originalPath}`)
    await load()
  } catch (e) {
    ElMessage.error('恢复失败：' + (e as Error).message)
  }
}

async function purge(item: TrashItem) {
  try {
    await ElMessageBox.confirm(
      `彻底删除「${item.baseName}」后无法恢复，确定继续吗？`,
      '彻底删除',
      { type: 'warning', confirmButtonText: '彻底删除', cancelButtonText: '取消' }
    )
    await FileService.PurgeTrash(connectionId.value, item.name)
    ElMessage.success('已彻底删除')
    await load()
  } catch (e) {
    if (e !== 'cancel') ElMessage.error('删除失败：' + (e as Error).message)
  }
}

async function empty() {
  try {
    await ElMessageBox.confirm('清空回收站后所有文件将无法恢复，确定继续吗？', '清空回收站', {
      type: 'warning',
      confirmButtonText: '清空',
      cancelButtonText: '取消',
    })
    await FileService.EmptyTrash(connectionId.value)
    ElMessage.success('回收站已清空')
    await load()
  } catch (e) {
    if (e !== 'cancel') ElMessage.error('清空失败：' + (e as Error).message)
  }
}

function formatSize(kb: number) {
  if (kb >= 1024 * 1024) return (kb / 1024 / 1024).toFixed(2) + ' GB'
  if (kb >= 1024) return (kb / 1024).toFixed(1) + ' MB'
  return kb + ' KB'
}

onMounted(load)
</script>

<template>
  <div class="page recycle-page">
    <div class="page-header">
      <div>
        <h2 class="page-title">回收站 · {{ desktop.title }}</h2>
        <p class="page-subtitle">删除的文件先进入远端 ~/.sshgo-trash，可恢复或彻底删除</p>
      </div>
      <div style="display: flex; gap: 8px">
        <el-button size="small" :icon="Refresh" @click="load">刷新</el-button>
        <el-button size="small" type="danger" plain :icon="Delete" :disabled="!items.length" @click="empty">
          清空回收站
        </el-button>
      </div>
    </div>

    <el-table :data="items" v-loading="loading" size="small" height="100%" stripe>
      <el-table-column prop="baseName" label="名称" min-width="180" show-overflow-tooltip />
      <el-table-column prop="originalPath" label="原位置" min-width="240" show-overflow-tooltip />
      <el-table-column label="大小" width="110">
        <template #default="{ row }">{{ row.isDir ? '-' : formatSize(row.sizeKb) }}</template>
      </el-table-column>
      <el-table-column prop="deletedAt" label="删除时间" width="150" />
      <el-table-column label="操作" width="200" align="right">
        <template #default="{ row }">
          <el-button size="small" :icon="RefreshLeft" @click="restore(row)">恢复</el-button>
          <el-button size="small" type="danger" plain :icon="Delete" @click="purge(row)">彻底删除</el-button>
        </template>
      </el-table-column>
    </el-table>
  </div>
</template>

<style scoped>
.recycle-page {
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.recycle-page .page-header {
  flex-shrink: 0;
}
</style>
