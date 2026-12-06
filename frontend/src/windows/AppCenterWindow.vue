<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Delete, Download, Refresh, Search } from '@element-plus/icons-vue'
import { AppService } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/services'
import type { ManagedApp } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/model/models'
import type { DesktopState, WindowState } from '../desktop/types'

const props = defineProps<{ win: WindowState; desktop: DesktopState }>()

const connectionId = computed(() => Number(props.win.payload?.connectionId || props.desktop.connectionId) || 0)

const apps = ref<ManagedApp[]>([])
const loading = ref(false)
const busyKey = ref('')
const query = ref('')
const outputVisible = ref(false)
const outputTitle = ref('')
const output = ref('')

const privilege = computed(() => apps.value[0]?.privilege)
const canManage = computed(() => privilege.value?.canManage === true)

const filtered = computed(() => {
  const q = query.value.trim().toLowerCase()
  if (!q) return apps.value
  return apps.value.filter(
    (a) =>
      a.name.toLowerCase().includes(q) ||
      a.category.toLowerCase().includes(q) ||
      a.description.toLowerCase().includes(q)
  )
})

async function load() {
  if (!connectionId.value) return
  loading.value = true
  try {
    apps.value = (await AppService.ListApps(connectionId.value)) ?? []
  } catch (e) {
    ElMessage.error('读取应用列表失败：' + (e as Error).message)
  } finally {
    loading.value = false
  }
}

async function install(app: ManagedApp) {
  if (!canManage.value) {
    ElMessage.warning('当前账号没有 Root 或免密 sudo 权限')
    return
  }
  try {
    await ElMessageBox.confirm(
      app.panel
        ? `将在远端服务器安装「${app.name}」，面板安装脚本耗时较长，确定继续吗？`
        : `将在远端服务器安装「${app.name}」，确定继续吗？`,
      '安装应用',
      { type: 'warning', confirmButtonText: '开始安装', cancelButtonText: '取消' }
    )
    busyKey.value = app.key
    const result = await AppService.Install(connectionId.value, app.key)
    outputTitle.value = `${app.name} 安装输出`
    output.value = result.output || '安装完成'
    outputVisible.value = true
    ElMessage.success(`${app.name} 安装完成`)
    await load()
  } catch (e) {
    if (e !== 'cancel') ElMessage.error('安装失败：' + (e as Error).message)
  } finally {
    busyKey.value = ''
  }
}

async function uninstall(app: ManagedApp) {
  try {
    await ElMessageBox.confirm(
      `确定卸载「${app.name}」吗？卸载使用远端包管理器执行，可能影响正在运行的服务。`,
      '卸载应用',
      { type: 'warning', confirmButtonText: '卸载', cancelButtonText: '取消' }
    )
    busyKey.value = app.key
    const result = await AppService.Uninstall(connectionId.value, app.key)
    outputTitle.value = `${app.name} 卸载输出`
    output.value = result.output || '卸载完成'
    outputVisible.value = true
    ElMessage.success(`${app.name} 已卸载`)
    await load()
  } catch (e) {
    if (e !== 'cancel') ElMessage.error('卸载失败：' + (e as Error).message)
  } finally {
    busyKey.value = ''
  }
}

onMounted(load)
</script>

<template>
  <div class="page app-center" v-loading="loading">
    <div class="page-header">
      <div>
        <h2 class="page-title">应用中心</h2>
        <p class="page-subtitle">常用应用与面板，安装命令全部在远端服务器执行</p>
      </div>
      <div class="head-actions">
        <el-input v-model="query" placeholder="搜索应用" clearable style="width: 180px">
          <template #prefix><el-icon><Search /></el-icon></template>
        </el-input>
        <el-button size="small" :icon="Refresh" @click="load">刷新</el-button>
      </div>
    </div>

    <div v-if="!canManage" class="lock-banner">
      当前账号没有 Root 或免密 sudo 权限，安装与卸载已锁定。可查看检测结果，但无法执行安装。
    </div>

    <div class="app-grid">
      <div v-for="app in filtered" :key="app.key" class="app-card card">
        <div class="app-head">
          <span class="app-tile">{{ app.name.slice(0, 1) }}</span>
          <div class="app-title">
            <span class="app-name">{{ app.name }}</span>
            <span class="app-category">{{ app.category }}</span>
          </div>
          <span class="app-state" :class="{ installed: app.installed }">
            {{ app.installed ? '已安装' : '未安装' }}
          </span>
        </div>
        <p class="app-desc">{{ app.description }}</p>
        <p v-if="app.installed && app.version" class="app-version">{{ app.version }}</p>
        <div class="app-actions">
          <el-button
            v-if="!app.installed"
            type="primary"
            size="small"
            :icon="Download"
            :disabled="!canManage"
            :loading="busyKey === app.key"
            @click="install(app)"
          >
            安装
          </el-button>
          <el-button
            v-else-if="app.canUninstall"
            type="danger"
            plain
            size="small"
            :icon="Delete"
            :disabled="!canManage"
            :loading="busyKey === app.key"
            @click="uninstall(app)"
          >
            卸载
          </el-button>
          <span v-else class="installed-tip">{{ app.panel ? '面板应用，请通过面板自身维护' : '已安装' }}</span>
        </div>
      </div>
    </div>

    <el-dialog v-model="outputVisible" :title="outputTitle" width="720px">
      <pre class="output-box">{{ output }}</pre>
      <template #footer>
        <el-button type="primary" @click="outputVisible = false">关闭</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.app-center {
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.app-center .page-header {
  flex-shrink: 0;
}

.head-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.lock-banner {
  flex-shrink: 0;
  margin-bottom: 12px;
  padding: 10px 12px;
  border-radius: 9px;
  font-size: 12px;
  color: #f5c451;
  background: rgba(245, 196, 81, 0.1);
  border: 1px solid rgba(245, 196, 81, 0.28);
}

.app-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 12px;
  overflow-y: auto;
  align-content: start;
}

.app-card {
  padding: 14px 16px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.app-head {
  display: flex;
  align-items: center;
  gap: 10px;
}

.app-tile {
  width: 40px;
  height: 40px;
  flex-shrink: 0;
  border-radius: 11px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 18px;
  font-weight: 700;
  color: #fff;
  background: linear-gradient(135deg, var(--sshgo-primary), var(--sshgo-accent));
}

.app-title {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.app-name {
  font-size: 14px;
  font-weight: 600;
}

.app-category {
  font-size: 11px;
  color: var(--sshgo-text-dim);
}

.app-state {
  flex-shrink: 0;
  font-size: 11px;
  padding: 2px 9px;
  border-radius: 999px;
  color: var(--sshgo-text-dim);
  background: rgba(127, 127, 127, 0.14);
}

.app-state.installed {
  color: #3fdd8f;
  background: rgba(63, 221, 143, 0.14);
}

.app-desc {
  margin: 0;
  font-size: 12px;
  line-height: 1.7;
  color: var(--sshgo-text-dim);
}

.app-version {
  margin: 0;
  font-size: 11px;
  font-family: Consolas, "Courier New", monospace;
  color: var(--sshgo-text-dim);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.app-actions {
  margin-top: auto;
  display: flex;
  align-items: center;
}

.installed-tip {
  font-size: 11px;
  color: var(--sshgo-text-dim);
}

.output-box {
  max-height: 420px;
  overflow: auto;
  margin: 0;
  padding: 12px 14px;
  border-radius: 10px;
  background: #0b0e14;
  border: 1px solid var(--sshgo-border);
  color: #c3cad6;
  font-family: Consolas, "Courier New", monospace;
  font-size: 12px;
  line-height: 1.7;
  white-space: pre-wrap;
  word-break: break-all;
  user-select: text;
}
</style>
