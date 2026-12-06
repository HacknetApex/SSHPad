<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { Dialogs } from '@wailsio/runtime'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Upload,
  Download,
  FolderAdd,
  Delete,
  EditPen,
  Refresh,
  ArrowUp,
  Folder,
  Document,
  VideoPlay,
  CopyDocument,
} from '@element-plus/icons-vue'
import { FileService } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/services'
import { CommandService } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/services'
import { ConnectionService } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/services'
import type {
  FileEntry,
  QuickCommand,
  CommandResult,
} from '../../bindings/github.com/sshgo/sshgo-desktop/internal/model/models'
import { connections } from '../store'

const props = defineProps<{ connectionId?: number }>()

const selectedId = ref<number | null>(props.connectionId ?? null)
const tab = ref('files')
const currentPath = ref('')
const entries = ref<FileEntry[]>([])
const loading = ref(false)
const busy = ref(false)

const commands = ref<QuickCommand[]>([])
const cmdRunning = ref('')
const cmdDialog = ref(false)
const cmdTitle = ref('')
const cmdResult = ref<CommandResult | null>(null)

const mkdirVisible = ref(false)
const mkdirName = ref('')
const renameVisible = ref(false)
const renameTarget = ref<FileEntry | null>(null)
const renameName = ref('')

const segments = computed(() => {
  const parts = currentPath.value.split('/').filter(Boolean)
  const result: Array<{ name: string; path: string }> = [{ name: '/', path: '/' }]
  let acc = ''
  for (const part of parts) {
    acc += '/' + part
    result.push({ name: part, path: acc })
  }
  return result
})

async function loadConnections() {
  if (connections.length) return
  try {
    const list = (await ConnectionService.ListConnections()) ?? []
    connections.splice(0, connections.length, ...list)
  } catch {
    /* 忽略 */
  }
}

async function onServerChange() {
  entries.value = []
  currentPath.value = ''
  if (!selectedId.value) return
  try {
    const home = await FileService.HomeDir(selectedId.value)
    await navigatePath(home || '/')
  } catch (e) {
    ElMessage.error('读取主目录失败：' + (e as Error).message)
  }
  if (!commands.value.length) await loadCommands()
}

async function navigatePath(target: string) {
  if (!selectedId.value) return
  loading.value = true
  try {
    const list = (await FileService.ListDir(selectedId.value, target)) ?? []
    entries.value = list
    currentPath.value = target || '/'
  } catch (e) {
    ElMessage.error('读取目录失败：' + (e as Error).message)
  } finally {
    loading.value = false
  }
}

function up() {
  if (currentPath.value === '/' || !currentPath.value) return
  const trimmed = currentPath.value.replace(/\/+$/, '')
  const idx = trimmed.lastIndexOf('/')
  navigatePath(idx <= 0 ? '/' : trimmed.slice(0, idx))
}

function openEntry(entry: FileEntry) {
  if (entry.isDir) navigatePath(entry.path)
}

async function upload() {
  if (!selectedId.value) return
  try {
    const picked = await Dialogs.OpenFile({
      Title: '选择要上传的文件',
      CanChooseFiles: true,
      CanChooseDirectories: false,
    })
    const localPath = Array.isArray(picked) ? picked[0] : picked
    if (!localPath) return
    busy.value = true
    await FileService.UploadFile(selectedId.value, localPath, currentPath.value)
    ElMessage.success('上传成功')
    await navigatePath(currentPath.value)
  } catch (e) {
    ElMessage.error('上传失败：' + (e as Error).message)
  } finally {
    busy.value = false
  }
}

async function download(entry: FileEntry) {
  if (!selectedId.value) return
  try {
    const localPath = await Dialogs.SaveFile({ Title: '保存文件', Filename: entry.name })
    if (!localPath) return
    busy.value = true
    await FileService.DownloadFile(selectedId.value, entry.path, localPath)
    ElMessage.success('下载完成')
  } catch (e) {
    ElMessage.error('下载失败：' + (e as Error).message)
  } finally {
    busy.value = false
  }
}

function openMkdir() {
  mkdirName.value = ''
  mkdirVisible.value = true
}

async function submitMkdir() {
  if (!selectedId.value) return
  if (!mkdirName.value.trim()) {
    ElMessage.warning('请输入文件夹名称')
    return
  }
  try {
    await FileService.Mkdir(selectedId.value, currentPath.value, mkdirName.value.trim())
    ElMessage.success('文件夹已创建')
    mkdirVisible.value = false
    await navigatePath(currentPath.value)
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

function openRename(entry: FileEntry) {
  renameTarget.value = entry
  renameName.value = entry.name
  renameVisible.value = true
}

async function submitRename() {
  if (!selectedId.value || !renameTarget.value) return
  if (!renameName.value.trim()) {
    ElMessage.warning('请输入新名称')
    return
  }
  try {
    await FileService.Rename(selectedId.value, renameTarget.value.path, renameName.value.trim())
    ElMessage.success('重命名成功')
    renameVisible.value = false
    await navigatePath(currentPath.value)
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function removeEntry(entry: FileEntry) {
  if (!selectedId.value) return
  try {
    await ElMessageBox.confirm(
      `确定删除「${entry.name}」${entry.isDir ? '及其中全部内容' : ''}吗？`,
      '删除确认',
      { type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消' }
    )
    await FileService.Delete(selectedId.value, entry.path)
    ElMessage.success('已删除')
    await navigatePath(currentPath.value)
  } catch (e) {
    if (e !== 'cancel') ElMessage.error('删除失败：' + (e as Error).message)
  }
}

async function loadCommands() {
  try {
    commands.value = (await CommandService.ListQuickCommands()) ?? []
  } catch (e) {
    ElMessage.error('加载快捷命令失败：' + (e as Error).message)
  }
}

async function runCommand(cmd: QuickCommand) {
  if (!selectedId.value) {
    ElMessage.warning('请先选择服务器')
    return
  }
  try {
    await ElMessageBox.confirm(`确定执行「${cmd.name}」吗？\n\n${cmd.command}`, '执行快捷命令', {
      type: 'warning',
      confirmButtonText: '执行',
      cancelButtonText: '取消',
    })
  } catch {
    return
  }
  cmdRunning.value = cmd.id
  try {
    const result = await CommandService.RunQuickCommand(selectedId.value, cmd.id)
    cmdResult.value = result
    cmdTitle.value = cmd.name
    cmdDialog.value = true
  } catch (e) {
    ElMessage.error('执行失败：' + (e as Error).message)
  } finally {
    cmdRunning.value = ''
  }
}

async function copyText(text: string) {
  try {
    await navigator.clipboard.writeText(text)
    ElMessage.success('已复制')
  } catch {
    ElMessage.error('复制失败')
  }
}

function formatSize(entry: FileEntry) {
  if (entry.isDir) return '-'
  const size = entry.size
  if (size >= 1024 * 1024 * 1024) return (size / 1024 / 1024 / 1024).toFixed(2) + ' GB'
  if (size >= 1024 * 1024) return (size / 1024 / 1024).toFixed(1) + ' MB'
  if (size >= 1024) return (size / 1024).toFixed(1) + ' KB'
  return size + ' B'
}

watch(selectedId, onServerChange)

onMounted(async () => {
  await loadConnections()
  if (selectedId.value) await onServerChange()
})
</script>

<template>
  <div class="page">
    <div class="page-header">
      <div>
        <h2 class="page-title">文件管理</h2>
        <p class="page-subtitle">通过 SFTP 浏览与管理远程文件，并提供常用运维快捷命令</p>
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

    <div v-if="!selectedId" class="placeholder" style="height: 55%">
      <div class="big">▤</div>
      <div>请选择一台服务器开始文件管理</div>
    </div>

    <el-tabs v-else v-model="tab">
      <el-tab-pane label="文件浏览" name="files">
        <div class="toolbar">
          <div class="breadcrumb">
            <span
              v-for="(seg, i) in segments"
              :key="seg.path"
              class="crumb"
              @click="navigatePath(seg.path)"
            >
              {{ seg.name }}<span v-if="i < segments.length - 1" class="slash">/</span>
            </span>
          </div>
          <div class="toolbar-actions">
            <el-button size="small" :icon="ArrowUp" :disabled="currentPath === '/'" @click="up">上级</el-button>
            <el-button size="small" :icon="Refresh" @click="navigatePath(currentPath)">刷新</el-button>
            <el-button size="small" :icon="FolderAdd" @click="openMkdir">新建文件夹</el-button>
            <el-button size="small" type="primary" :icon="Upload" :loading="busy" @click="upload">上传</el-button>
          </div>
        </div>

        <el-table :data="entries" v-loading="loading" size="small" height="430" stripe>
          <el-table-column label="名称" min-width="280">
            <template #default="{ row }">
              <span class="entry-name" @click="openEntry(row)">
                <el-icon :color="row.isDir ? '#f5c451' : '#8b95a8'">
                  <Folder v-if="row.isDir" />
                  <Document v-else />
                </el-icon>
                <span>{{ row.name }}</span>
              </span>
            </template>
          </el-table-column>
          <el-table-column label="大小" width="120">
            <template #default="{ row }">{{ formatSize(row) }}</template>
          </el-table-column>
          <el-table-column prop="mode" label="权限" width="130" />
          <el-table-column prop="modTime" label="修改时间" width="160" />
          <el-table-column label="操作" width="230" align="right">
            <template #default="{ row }">
              <el-button
                v-if="!row.isDir"
                size="small"
                :icon="Download"
                @click="download(row)"
              >下载</el-button>
              <el-button size="small" :icon="EditPen" @click="openRename(row)">重命名</el-button>
              <el-button size="small" type="danger" plain :icon="Delete" @click="removeEntry(row)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>

      <el-tab-pane label="快捷命令" name="commands">
        <p class="cmd-tip">预置常用运维命令，点击执行后在此查看输出结果。</p>
        <div class="cmd-grid">
          <div v-for="cmd in commands" :key="cmd.id" class="cmd-card card">
            <div class="cmd-head">
              <span class="cmd-name">{{ cmd.name }}</span>
              <el-tag size="small" effect="plain">{{ cmd.category }}</el-tag>
            </div>
            <div class="cmd-desc">{{ cmd.description }}</div>
            <pre class="cmd-line">{{ cmd.command }}</pre>
            <div class="cmd-actions">
              <el-button size="small" :icon="CopyDocument" @click="copyText(cmd.command)">复制</el-button>
              <el-button
                size="small"
                type="primary"
                :icon="VideoPlay"
                :loading="cmdRunning === cmd.id"
                @click="runCommand(cmd)"
              >执行</el-button>
            </div>
          </div>
        </div>
      </el-tab-pane>
    </el-tabs>

    <el-dialog v-model="mkdirVisible" title="新建文件夹" width="420px">
      <el-input v-model="mkdirName" placeholder="文件夹名称" @keyup.enter="submitMkdir" />
      <template #footer>
        <el-button @click="mkdirVisible = false">取消</el-button>
        <el-button type="primary" @click="submitMkdir">创建</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="renameVisible" title="重命名" width="420px">
      <el-input v-model="renameName" placeholder="新名称" @keyup.enter="submitRename" />
      <template #footer>
        <el-button @click="renameVisible = false">取消</el-button>
        <el-button type="primary" @click="submitRename">确定</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="cmdDialog" :title="'执行结果 · ' + cmdTitle" width="720px">
      <div style="margin-bottom: 10px">
        <el-tag :type="cmdResult && cmdResult.exitCode === 0 ? 'success' : 'danger'" size="small">
          退出码 {{ cmdResult?.exitCode }}
        </el-tag>
      </div>
      <pre class="output-block">{{ cmdResult?.output || '（无输出）' }}</pre>
      <template #footer>
        <el-button @click="cmdDialog = false">关闭</el-button>
        <el-button :icon="CopyDocument" @click="copyText(cmdResult?.output || '')">复制输出</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}

.breadcrumb {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 2px;
  font-size: 13px;
  font-family: Consolas, "Courier New", monospace;
  min-width: 0;
  overflow: hidden;
}

.crumb {
  color: #9cc0ff;
  cursor: pointer;
  padding: 2px 4px;
  border-radius: 4px;
}

.crumb:hover {
  background: rgba(79, 140, 255, 0.12);
}

.slash {
  color: #4f5a70;
  margin-left: 4px;
}

.toolbar-actions {
  display: flex;
  gap: 8px;
  flex-shrink: 0;
}

.entry-name {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  color: #d7dce5;
}

.entry-name:hover {
  color: #4f8cff;
}

.cmd-tip {
  color: #8b95a8;
  font-size: 13px;
  margin: 0 0 14px;
}

.cmd-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 14px;
}

.cmd-card {
  padding: 14px 16px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.cmd-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.cmd-name {
  font-size: 14px;
  font-weight: 600;
}

.cmd-desc {
  font-size: 12px;
  color: #8b95a8;
}

.cmd-line {
  margin: 0;
  padding: 8px 10px;
  background: #0b0e14;
  border: 1px solid #2a3342;
  border-radius: 6px;
  font-family: Consolas, "Courier New", monospace;
  font-size: 11px;
  color: #9cc0ff;
  white-space: pre-wrap;
  word-break: break-all;
  user-select: text;
}

.cmd-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin-top: auto;
}

.output-block {
  margin: 0;
  max-height: 420px;
  overflow: auto;
  padding: 12px 14px;
  background: #0b0e14;
  border: 1px solid #2a3342;
  border-radius: 8px;
  font-family: Consolas, "Courier New", monospace;
  font-size: 12px;
  line-height: 1.6;
  color: #c9d3e3;
  white-space: pre-wrap;
  word-break: break-all;
  user-select: text;
}
</style>
