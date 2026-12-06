<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { Dialogs } from '@wailsio/runtime'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  ArrowUp,
  Delete,
  Document,
  DocumentAdd,
  Download,
  EditPen,
  Folder,
  FolderAdd,
  Refresh,
  Upload,
} from '@element-plus/icons-vue'
import { FileService } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/services'
import type { FileEntry } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/model/models'
import { activeDesktop, openWindow } from '../desktop/desktopStore'

const props = defineProps<{ connectionId: number; initialPath?: string }>()

const currentPath = ref('')
const entries = ref<FileEntry[]>([])
const loading = ref(false)
const busy = ref(false)

const mkdirVisible = ref(false)
const mkdirName = ref('')
const renameVisible = ref(false)
const renameTarget = ref<FileEntry | null>(null)
const renameName = ref('')

const menuVisible = ref(false)
const menuX = ref(0)
const menuY = ref(0)
const menuTarget = ref<FileEntry | null>(null)

const blankMenuVisible = ref(false)
const blankMenuX = ref(0)
const blankMenuY = ref(0)
const newDocVisible = ref(false)
const newDocName = ref('')

function onBlankContextMenu(event: MouseEvent) {
  const target = event.target as HTMLElement
  if (target.closest('.el-table__row') || target.closest('.toolbar')) return
  event.preventDefault()
  closeMenu()
  blankMenuX.value = Math.min(event.clientX, window.innerWidth - 200)
  blankMenuY.value = Math.min(event.clientY, window.innerHeight - 200)
  blankMenuVisible.value = true
}

function closeBlankMenu() {
  blankMenuVisible.value = false
}

function joinPath(dir: string, name: string) {
  const base = dir.replace(/\/+$/, '')
  return base ? `${base}/${name}` : `/${name}`
}

function openEditor(path: string, name: string) {
  const desk = activeDesktop()
  if (!desk) {
    ElMessage.warning('请先打开服务器桌面')
    return
  }
  openWindow(desk.id, 'editor', {
    title: `文本编辑器 - ${name}`,
    payload: { connectionId: props.connectionId, path, name },
  })
}

function openNewDoc() {
  blankMenuVisible.value = false
  newDocName.value = ''
  newDocVisible.value = true
}

async function submitNewDoc() {
  const name = newDocName.value.trim()
  if (!name) {
    ElMessage.warning('请输入文档名称')
    return
  }
  if (name.includes('/')) {
    ElMessage.warning('文档名称不能包含斜杠')
    return
  }
  const target = joinPath(currentPath.value, name)
  try {
    await FileService.WriteFileText(props.connectionId, target, '')
    newDocVisible.value = false
    openEditor(target, name)
    await navigatePath(currentPath.value)
  } catch (e) {
    ElMessage.error('新建文档失败：' + (e as Error).message)
  }
}

function blankMenuAction(action: 'newdoc' | 'newfolder' | 'upload' | 'refresh') {
  blankMenuVisible.value = false
  if (action === 'newdoc') openNewDoc()
  else if (action === 'newfolder') openMkdir()
  else if (action === 'upload') upload()
  else navigatePath(currentPath.value)
}

function openContextMenu(row: FileEntry, _column: unknown, event: Event) {
  event.preventDefault()
  const mouse = event as MouseEvent
  menuTarget.value = row
  menuX.value = Math.min(mouse.clientX, window.innerWidth - 200)
  menuY.value = Math.min(mouse.clientY, window.innerHeight - 220)
  menuVisible.value = true
}

function closeMenu() {
  menuVisible.value = false
}

async function runMenu(action: 'open' | 'edit' | 'download' | 'rename' | 'delete' | 'copy') {
  const row = menuTarget.value
  closeMenu()
  if (!row) return
  if (action === 'open') {
    if (row.isDir) openEntry(row)
    return
  }
  if (action === 'edit') {
    openEditor(row.path, row.name)
    return
  }
  if (action === 'download') {
    await download(row)
    return
  }
  if (action === 'rename') {
    openRename(row)
    return
  }
  if (action === 'delete') {
    await removeEntry(row)
    return
  }
  try {
    await navigator.clipboard.writeText(row.path)
    ElMessage.success('路径已复制')
  } catch {
    ElMessage.info(row.path)
  }
}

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

async function navigatePath(target: string) {
  if (!props.connectionId) return
  loading.value = true
  try {
    const list = (await FileService.ListDir(props.connectionId, target)) ?? []
    entries.value = list
    currentPath.value = target || '/'
  } catch (e) {
    ElMessage.error('读取目录失败：' + (e as Error).message)
  } finally {
    loading.value = false
  }
}

async function loadInitial() {
  if (props.initialPath) {
    await navigatePath(props.initialPath)
    return
  }
  try {
    const home = await FileService.HomeDir(props.connectionId)
    await navigatePath(home || '/')
  } catch (e) {
    ElMessage.error('读取主目录失败：' + (e as Error).message)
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

function onRowDblClick(row: FileEntry) {
  if (row.isDir) openEntry(row)
  else openEditor(row.path, row.name)
}

function onEntryDblClick(row: FileEntry) {
  if (row.isDir) openEntry(row)
  else openEditor(row.path, row.name)
}

async function upload() {
  try {
    const picked = await Dialogs.OpenFile({
      Title: '选择要上传的文件',
      CanChooseFiles: true,
      CanChooseDirectories: false,
    })
    const localPath = Array.isArray(picked) ? picked[0] : picked
    if (!localPath) return
    busy.value = true
    await FileService.UploadFile(props.connectionId, localPath, currentPath.value)
    ElMessage.success('上传成功')
    await navigatePath(currentPath.value)
  } catch (e) {
    ElMessage.error('上传失败：' + (e as Error).message)
  } finally {
    busy.value = false
  }
}

async function download(entry: FileEntry) {
  try {
    const localPath = await Dialogs.SaveFile({ Title: '保存文件', Filename: entry.name })
    if (!localPath) return
    busy.value = true
    await FileService.DownloadFile(props.connectionId, entry.path, localPath)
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
  if (!mkdirName.value.trim()) {
    ElMessage.warning('请输入文件夹名称')
    return
  }
  try {
    await FileService.Mkdir(props.connectionId, currentPath.value, mkdirName.value.trim())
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
  if (!renameTarget.value) return
  if (!renameName.value.trim()) {
    ElMessage.warning('请输入新名称')
    return
  }
  try {
    await FileService.Rename(props.connectionId, renameTarget.value.path, renameName.value.trim())
    ElMessage.success('重命名成功')
    renameVisible.value = false
    await navigatePath(currentPath.value)
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function removeEntry(entry: FileEntry) {
  const big = !entry.isDir && entry.size > 100 * 1024 * 1024
  const sizeText = formatSize(entry)
  const message = big
    ? `「${entry.name}」大小约 ${sizeText}，移入回收站可能较慢，建议稍后在回收站中彻底删除。仍要移入回收站吗？`
    : `确定将「${entry.name}」${entry.isDir ? '及其中全部内容' : ''}移入回收站吗？`
  try {
    await ElMessageBox.confirm(message, '移入回收站', {
      type: big ? 'warning' : 'info',
      confirmButtonText: '移入回收站',
      cancelButtonText: '取消',
    })
    await FileService.MoveToTrash(props.connectionId, entry.path)
    ElMessage.success('已移入回收站')
    await navigatePath(currentPath.value)
  } catch (e) {
    if (e !== 'cancel') ElMessage.error('删除失败：' + (e as Error).message)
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

onMounted(loadInitial)
</script>

<template>
  <div class="file-browser" @contextmenu="onBlankContextMenu">
    <div class="toolbar">
      <div class="breadcrumb">
        <span v-for="(seg, i) in segments" :key="seg.path" class="crumb" @click="navigatePath(seg.path)">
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

    <el-table
      :data="entries"
      v-loading="loading"
      size="small"
      height="100%"
      stripe
      class="file-table"
      @row-contextmenu="openContextMenu"
      @row-dblclick="onRowDblClick"
    >
      <el-table-column label="名称" min-width="260">
        <template #default="{ row }">
          <span class="entry-name" @dblclick.stop="onEntryDblClick(row)">
            <el-icon :color="row.isDir ? '#f5c451' : '#8b95a8'">
              <Folder v-if="row.isDir" />
              <Document v-else />
            </el-icon>
            <span>{{ row.name }}</span>
          </span>
        </template>
      </el-table-column>
      <el-table-column label="大小" width="110">
        <template #default="{ row }">{{ formatSize(row) }}</template>
      </el-table-column>
      <el-table-column prop="mode" label="权限" width="120" />
      <el-table-column prop="modTime" label="修改时间" width="150" />
    </el-table>

    <teleport to="body">
      <div v-if="menuVisible" class="ctx-backdrop" @click="closeMenu" @contextmenu.prevent="closeMenu"></div>
      <div v-if="menuVisible" class="ctx-menu" :style="{ left: menuX + 'px', top: menuY + 'px' }">
        <div class="ctx-title" :title="menuTarget?.name">{{ menuTarget?.name }}</div>
        <button v-if="menuTarget?.isDir" class="ctx-item" type="button" @click="runMenu('open')">
          <el-icon><Folder /></el-icon>
          <span>打开</span>
        </button>
        <button v-if="menuTarget && !menuTarget.isDir" class="ctx-item" type="button" @click="runMenu('edit')">
          <el-icon><EditPen /></el-icon>
          <span>编辑</span>
        </button>
        <button v-if="menuTarget && !menuTarget.isDir" class="ctx-item" type="button" @click="runMenu('download')">
          <el-icon><Download /></el-icon>
          <span>下载</span>
        </button>
        <button class="ctx-item" type="button" @click="runMenu('rename')">
          <el-icon><EditPen /></el-icon>
          <span>重命名</span>
        </button>
        <button class="ctx-item" type="button" @click="runMenu('copy')">
          <el-icon><Document /></el-icon>
          <span>复制路径</span>
        </button>
        <div class="ctx-sep"></div>
        <button class="ctx-item danger" type="button" @click="runMenu('delete')">
          <el-icon><Delete /></el-icon>
          <span>删除（移入回收站）</span>
        </button>
      </div>
    </teleport>

    <teleport to="body">
      <div
        v-if="blankMenuVisible"
        class="ctx-backdrop"
        @click="closeBlankMenu"
        @contextmenu.prevent="closeBlankMenu"
      ></div>
      <div v-if="blankMenuVisible" class="ctx-menu" :style="{ left: blankMenuX + 'px', top: blankMenuY + 'px' }">
        <div class="ctx-title" :title="currentPath">{{ currentPath || '/' }}</div>
        <button class="ctx-item" type="button" @click="blankMenuAction('newdoc')">
          <el-icon><DocumentAdd /></el-icon>
          <span>新建文档</span>
        </button>
        <button class="ctx-item" type="button" @click="blankMenuAction('newfolder')">
          <el-icon><FolderAdd /></el-icon>
          <span>新建文件夹</span>
        </button>
        <div class="ctx-sep"></div>
        <button class="ctx-item" type="button" @click="blankMenuAction('upload')">
          <el-icon><Upload /></el-icon>
          <span>上传文件</span>
        </button>
        <button class="ctx-item" type="button" @click="blankMenuAction('refresh')">
          <el-icon><Refresh /></el-icon>
          <span>刷新</span>
        </button>
      </div>
    </teleport>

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

    <el-dialog v-model="newDocVisible" title="新建文档" width="420px">
      <el-input v-model="newDocName" placeholder="例如 index.html、notes.txt" @keyup.enter="submitNewDoc" />
      <template #footer>
        <el-button @click="newDocVisible = false">取消</el-button>
        <el-button type="primary" @click="submitNewDoc">创建并编辑</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.file-browser {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-shrink: 0;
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
  color: var(--sshgo-primary);
  cursor: pointer;
  padding: 2px 4px;
  border-radius: 4px;
}

.crumb:hover {
  background: rgba(79, 140, 255, 0.12);
}

.slash {
  color: var(--sshgo-text-dim);
  margin-left: 4px;
}

.toolbar-actions {
  display: flex;
  gap: 8px;
  flex-shrink: 0;
}

.file-table {
  flex: 1;
  min-height: 0;
}

.ctx-backdrop {
  position: fixed;
  inset: 0;
  z-index: 10050;
}

.ctx-menu {
  position: fixed;
  z-index: 10051;
  width: 190px;
  padding: 6px;
  border-radius: 10px;
  background: var(--sshgo-sidebar);
  border: 1px solid var(--sshgo-border);
  box-shadow: var(--sshgo-shadow);
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.ctx-title {
  padding: 6px 8px 8px;
  margin-bottom: 4px;
  border-bottom: 1px solid var(--sshgo-border);
  font-size: 12px;
  color: var(--sshgo-text-dim);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ctx-item {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 7px 9px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: var(--sshgo-text);
  font-size: 13px;
  text-align: left;
  cursor: pointer;
}

.ctx-item:hover {
  background: rgba(127, 127, 127, 0.14);
}

.ctx-item.danger {
  color: #ff6b6b;
}

.ctx-sep {
  height: 1px;
  margin: 4px 2px;
  background: var(--sshgo-border);
}

.entry-name {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  color: var(--sshgo-text);
}

.entry-name:hover {
  color: var(--sshgo-primary);
}
</style>
