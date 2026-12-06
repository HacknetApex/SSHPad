<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { Events } from '@wailsio/runtime'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Delete, Download, Refresh, VideoPlay } from '@element-plus/icons-vue'
import { DockerService } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/services'
import type {
  ComposeProject,
  ContainerInfo,
  DockerInfo,
  ImageInfo,
  NetworkInfo,
  StreamEvent,
  VolumeInfo,
} from '../../bindings/github.com/sshgo/sshgo-desktop/internal/model/models'
import type { DesktopState, WindowState } from '../desktop/types'

const props = defineProps<{ win: WindowState; desktop: DesktopState }>()

const connectionId = computed(() => Number(props.win.payload?.connectionId || props.desktop.connectionId) || 0)

const activeTab = ref('overview')
const info = ref<DockerInfo | null>(null)
const loading = ref(false)
const acting = ref(false)
const mirrorsText = ref('https://docker.1ms.run')

const containers = ref<ContainerInfo[]>([])
const images = ref<ImageInfo[]>([])
const networks = ref<NetworkInfo[]>([])
const volumes = ref<VolumeInfo[]>([])
const projects = ref<ComposeProject[]>([])
const showAll = ref(true)

const pullRef = ref('')
const pullOutput = ref('')
const pulling = ref(false)
let pullStreamId = ''

const logVisible = ref(false)
const logTitle = ref('')
const logContent = ref('')
let logStreamId = ''

const networkDialog = ref(false)
const networkForm = reactive({ name: '', driver: 'bridge' })
const volumeDialog = ref(false)
const volumeName = ref('')

const composeForm = reactive({ name: '', content: 'services:\n  web:\n    image: nginx:alpine\n    ports:\n      - "8080:80"\n' })

const resultVisible = ref(false)
const resultTitle = ref('')
const resultOutput = ref('')

const canManage = computed(() => info.value?.privilege.canManage === true)
const daemonOk = computed(() => info.value?.daemonRunning === true)

async function loadInfo() {
  loading.value = true
  try {
    info.value = await DockerService.Detect(connectionId.value)
    if (info.value.registryMirrors?.length) {
      mirrorsText.value = info.value.registryMirrors.join('\n')
    }
  } catch (e) {
    ElMessage.error('探测 Docker 失败：' + (e as Error).message)
  } finally {
    loading.value = false
  }
}

async function loadContainers() {
  try {
    containers.value = (await DockerService.ListContainers(connectionId.value, showAll.value)) ?? []
  } catch (e) {
    ElMessage.error('读取容器失败：' + (e as Error).message)
  }
}

async function loadImages() {
  try {
    images.value = (await DockerService.ListImages(connectionId.value)) ?? []
  } catch (e) {
    ElMessage.error('读取镜像失败：' + (e as Error).message)
  }
}

async function loadNetworks() {
  try {
    networks.value = (await DockerService.ListNetworks(connectionId.value)) ?? []
  } catch (e) {
    ElMessage.error('读取网络失败：' + (e as Error).message)
  }
}

async function loadVolumes() {
  try {
    volumes.value = (await DockerService.ListVolumes(connectionId.value)) ?? []
  } catch (e) {
    ElMessage.error('读取数据卷失败：' + (e as Error).message)
  }
}

async function loadProjects() {
  try {
    projects.value = (await DockerService.ListComposeProjects(connectionId.value)) ?? []
  } catch {
    projects.value = []
  }
}

async function onTabChange(name: string) {
  activeTab.value = name
  if (name === 'containers') await loadContainers()
  if (name === 'images') await loadImages()
  if (name === 'networks') await loadNetworks()
  if (name === 'volumes') await loadVolumes()
  if (name === 'compose') await loadProjects()
}

function showResult(title: string, output: string) {
  resultTitle.value = title
  resultOutput.value = output || '（无输出）'
  resultVisible.value = true
}

async function installDocker() {
  acting.value = true
  try {
    const res = await DockerService.Install(connectionId.value)
    showResult('安装 Docker', res.output)
    await loadInfo()
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    acting.value = false
  }
}

async function saveMirrors() {
  const mirrors = mirrorsText.value
    .split('\n')
    .map((s) => s.trim())
    .filter(Boolean)
  acting.value = true
  try {
    const res = await DockerService.ConfigureMirrors(connectionId.value, mirrors)
    showResult('配置镜像加速', res.output)
    await loadInfo()
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    acting.value = false
  }
}

async function containerAction(row: ContainerInfo, action: string) {
  if (action === 'remove') {
    try {
      await ElMessageBox.confirm(`删除容器「${row.name}」后无法恢复，确定继续吗？`, '删除容器', {
        type: 'warning',
        confirmButtonText: '删除',
        cancelButtonText: '取消',
      })
    } catch {
      return
    }
  }
  acting.value = true
  try {
    await DockerService.ContainerAction(connectionId.value, row.id, action)
    ElMessage.success('操作成功')
    await loadContainers()
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    acting.value = false
  }
}

async function openLogs(row: ContainerInfo) {
  logTitle.value = '日志 · ' + row.name
  logContent.value = ''
  logVisible.value = true
  try {
    logStreamId = await DockerService.StartStream(connectionId.value, 'log', row.id)
  } catch (e) {
    ElMessage.error('打开日志失败：' + (e as Error).message)
  }
}

function closeLogs() {
  if (logStreamId) {
    DockerService.StopStream(logStreamId)
    logStreamId = ''
  }
}

async function pullImage() {
  const ref = pullRef.value.trim()
  if (!ref) {
    ElMessage.warning('请输入镜像名称')
    return
  }
  pullOutput.value = ''
  pulling.value = true
  try {
    pullStreamId = await DockerService.PullImage(connectionId.value, ref)
  } catch (e) {
    pulling.value = false
    ElMessage.error((e as Error).message)
  }
}

async function removeImage(row: ImageInfo) {
  try {
    await ElMessageBox.confirm(`删除镜像「${row.repository}:${row.tag}」？`, '删除镜像', {
      type: 'warning',
      confirmButtonText: '删除',
      cancelButtonText: '取消',
    })
    await DockerService.RemoveImage(connectionId.value, row.id)
    ElMessage.success('镜像已删除')
    await loadImages()
  } catch (e) {
    if (e !== 'cancel') ElMessage.error((e as Error).message)
  }
}

async function createNetwork() {
  try {
    await DockerService.CreateNetwork(connectionId.value, networkForm.name.trim(), networkForm.driver)
    ElMessage.success('网络已创建')
    networkDialog.value = false
    networkForm.name = ''
    await loadNetworks()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function removeNetwork(row: NetworkInfo) {
  try {
    await ElMessageBox.confirm(`删除网络「${row.name}」？`, '删除网络', {
      type: 'warning',
      confirmButtonText: '删除',
      cancelButtonText: '取消',
    })
    await DockerService.RemoveNetwork(connectionId.value, row.id)
    ElMessage.success('网络已删除')
    await loadNetworks()
  } catch (e) {
    if (e !== 'cancel') ElMessage.error((e as Error).message)
  }
}

async function createVolume() {
  try {
    await DockerService.CreateVolume(connectionId.value, volumeName.value.trim())
    ElMessage.success('数据卷已创建')
    volumeDialog.value = false
    volumeName.value = ''
    await loadVolumes()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function removeVolume(row: VolumeInfo) {
  try {
    await ElMessageBox.confirm(`删除数据卷「${row.name}」？`, '删除数据卷', {
      type: 'warning',
      confirmButtonText: '删除',
      cancelButtonText: '取消',
    })
    await DockerService.RemoveVolume(connectionId.value, row.name)
    ElMessage.success('数据卷已删除')
    await loadVolumes()
  } catch (e) {
    if (e !== 'cancel') ElMessage.error((e as Error).message)
  }
}

async function composeUp() {
  acting.value = true
  try {
    const res = await DockerService.ComposeUp(connectionId.value, { ...composeForm })
    showResult('Compose 部署', res.output)
    await loadProjects()
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    acting.value = false
  }
}

async function composeDown(row: ComposeProject) {
  try {
    await ElMessageBox.confirm(`停止并移除 Compose 项目「${row.name}」？`, '停止 Compose', {
      type: 'warning',
      confirmButtonText: '停止',
      cancelButtonText: '取消',
    })
    await DockerService.ComposeDown(connectionId.value, row.name)
    ElMessage.success('已停止')
    await loadProjects()
  } catch (e) {
    if (e !== 'cancel') ElMessage.error((e as Error).message)
  }
}

let unsubscribe: (() => void) | null = null

onMounted(async () => {
  await loadInfo()
  await loadContainers()
  unsubscribe = Events.On('docker:stream', (ev: any) => {
    const event = ev.data as StreamEvent
    if (!event) return
    if (event.streamId === pullStreamId) {
      pullOutput.value += event.data || ''
      if (event.done) {
        pulling.value = false
        pullStreamId = ''
        if (event.error) ElMessage.error('拉取失败：' + event.error)
        else ElMessage.success('镜像拉取完成')
        loadImages()
      }
    }
    if (event.streamId === logStreamId) {
      logContent.value += event.data || ''
      if (event.done && event.error) logContent.value += `\n[流已结束] ${event.error}\n`
    }
  })
})

onBeforeUnmount(() => {
  unsubscribe?.()
  if (logStreamId) DockerService.StopStream(logStreamId)
  if (pullStreamId) DockerService.StopStream(pullStreamId)
})
</script>

<template>
  <div class="page docker-page" v-loading="loading">
    <div class="page-header">
      <div>
        <h2 class="page-title">Docker · {{ desktop.title }}</h2>
        <p class="page-subtitle">安装 Docker、配置 1ms 镜像加速并管理容器、镜像、网络、卷与 Compose</p>
      </div>
      <el-button size="small" :icon="Refresh" @click="loadInfo">刷新</el-button>
    </div>

    <el-tabs v-model="activeTab" class="docker-tabs" @tab-change="onTabChange">
      <el-tab-pane label="概览" name="overview">
        <el-alert
          v-if="info && !info.privilege.canManage"
          type="warning"
          :closable="false"
          show-icon
          title="需要 Root 权限"
          :description="`当前账号 ${info.privilege.user || '-'} 不是 root 且未配置免密 sudo，安装 Docker 与镜像加速功能已锁定。`"
          style="margin-bottom: 14px"
        />
        <div class="env-card card">
          <div class="env-item"><span class="label">Docker</span><span>{{ info?.installed ? (info.version || '已安装') : '未安装' }}</span></div>
          <div class="env-item"><span class="label">守护进程</span><span>{{ info?.daemonRunning ? '运行中' : '未运行/无权限' }}</span></div>
          <div class="env-item"><span class="label">Compose</span><span>{{ info?.composeInstalled ? '已安装' : '未安装' }}</span></div>
          <div class="env-item"><span class="label">账号</span><span>{{ info?.privilege.user || '-' }}</span></div>
          <div class="env-item"><span class="label">权限</span><span>{{ info?.privilege.isRoot ? 'root' : info?.privilege.canSudo ? '免密 sudo' : '受限' }}</span></div>
          <div class="env-item"><span class="label">镜像加速</span><span>{{ info?.registryMirrors?.length ? info.registryMirrors.join(', ') : '未配置' }}</span></div>
        </div>

        <div class="card section-card">
          <div class="section-head">
            <div>
              <div class="row-label">安装 Docker</div>
              <div class="row-desc">使用官方脚本安装并设置开机自启，需要 Root 或免密 sudo</div>
            </div>
            <el-button type="primary" :disabled="!canManage || info?.installed" :loading="acting" @click="installDocker">
              {{ info?.installed ? '已安装' : '一键安装' }}
            </el-button>
          </div>
        </div>

        <div class="card section-card">
          <div class="section-head">
            <div>
              <div class="row-label">镜像加速</div>
              <div class="row-desc">每行一个地址，默认使用 1ms 镜像；保存后会合并写入 daemon.json 并重启 Docker</div>
            </div>
            <el-button type="primary" :disabled="!canManage" :loading="acting" @click="saveMirrors">保存并重启</el-button>
          </div>
          <el-input v-model="mirrorsText" type="textarea" :rows="4" class="mirror-input" />
        </div>
      </el-tab-pane>

      <el-tab-pane label="容器" name="containers">
        <div class="toolbar">
          <el-switch v-model="showAll" active-text="显示全部" @change="loadContainers" />
          <el-button size="small" :icon="Refresh" @click="loadContainers">刷新</el-button>
        </div>
        <el-table :data="containers" size="small" height="100%" stripe>
          <el-table-column prop="name" label="名称" min-width="150" />
          <el-table-column prop="image" label="镜像" min-width="180" show-overflow-tooltip />
          <el-table-column prop="state" label="状态" width="100">
            <template #default="{ row }">
              <el-tag size="small" :type="row.state === 'running' ? 'success' : 'info'" effect="plain">{{ row.state }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="ports" label="端口" min-width="150" show-overflow-tooltip />
          <el-table-column label="操作" width="290" align="right">
            <template #default="{ row }">
              <el-button size="small" :icon="VideoPlay" @click="openLogs(row)">日志</el-button>
              <el-button v-if="row.state !== 'running'" size="small" @click="containerAction(row, 'start')">启动</el-button>
              <el-button v-else size="small" @click="containerAction(row, 'stop')">停止</el-button>
              <el-button size="small" @click="containerAction(row, 'restart')">重启</el-button>
              <el-button size="small" type="danger" plain :icon="Delete" @click="containerAction(row, 'remove')">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>

      <el-tab-pane label="镜像" name="images">
        <div class="toolbar">
          <el-input v-model="pullRef" placeholder="镜像名称，如 nginx:alpine" style="max-width: 320px" @keyup.enter="pullImage" />
          <el-button type="primary" :icon="Download" :loading="pulling" :disabled="!daemonOk" @click="pullImage">拉取镜像</el-button>
          <el-button size="small" :icon="Refresh" @click="loadImages">刷新</el-button>
        </div>
        <pre v-if="pullOutput" class="stream-block">{{ pullOutput }}</pre>
        <el-table :data="images" size="small" height="100%" stripe>
          <el-table-column prop="repository" label="仓库" min-width="180" show-overflow-tooltip />
          <el-table-column prop="tag" label="标签" width="120" />
          <el-table-column prop="size" label="大小" width="110" />
          <el-table-column prop="created" label="创建时间" min-width="140" />
          <el-table-column label="操作" width="110" align="right">
            <template #default="{ row }">
              <el-button size="small" type="danger" plain :icon="Delete" @click="removeImage(row)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>

      <el-tab-pane label="网络" name="networks">
        <div class="toolbar">
          <el-button type="primary" @click="networkDialog = true">新建网络</el-button>
          <el-button size="small" :icon="Refresh" @click="loadNetworks">刷新</el-button>
        </div>
        <el-table :data="networks" size="small" height="100%" stripe>
          <el-table-column prop="name" label="名称" min-width="180" />
          <el-table-column prop="driver" label="驱动" width="120" />
          <el-table-column prop="scope" label="作用域" width="120" />
          <el-table-column label="操作" width="110" align="right">
            <template #default="{ row }">
              <el-button size="small" type="danger" plain :icon="Delete" @click="removeNetwork(row)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>

      <el-tab-pane label="数据卷" name="volumes">
        <div class="toolbar">
          <el-button type="primary" @click="volumeDialog = true">新建数据卷</el-button>
          <el-button size="small" :icon="Refresh" @click="loadVolumes">刷新</el-button>
        </div>
        <el-table :data="volumes" size="small" height="100%" stripe>
          <el-table-column prop="name" label="名称" min-width="200" />
          <el-table-column prop="driver" label="驱动" width="120" />
          <el-table-column prop="mountpoint" label="挂载点" min-width="240" show-overflow-tooltip />
          <el-table-column label="操作" width="110" align="right">
            <template #default="{ row }">
              <el-button size="small" type="danger" plain :icon="Delete" @click="removeVolume(row)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>

      <el-tab-pane label="Compose" name="compose">
        <div class="compose-layout">
          <div class="compose-editor card">
            <div class="row-label">Compose 部署</div>
            <el-input v-model="composeForm.name" placeholder="项目名称，仅字母数字下划线" style="margin: 10px 0" />
            <el-input v-model="composeForm.content" type="textarea" :rows="14" class="yaml-input" />
            <el-button type="primary" :disabled="!canManage" :loading="acting" style="margin-top: 10px" @click="composeUp">
              部署
            </el-button>
          </div>
          <div class="compose-list card">
            <div class="section-head">
              <div class="row-label">Compose 项目</div>
              <el-button size="small" :icon="Refresh" @click="loadProjects">刷新</el-button>
            </div>
            <el-table :data="projects" size="small" height="100%" stripe>
              <el-table-column prop="name" label="项目" min-width="140" />
              <el-table-column prop="status" label="状态" min-width="140" show-overflow-tooltip />
              <el-table-column label="操作" width="100" align="right">
                <template #default="{ row }">
                  <el-button size="small" type="danger" plain :disabled="!canManage" @click="composeDown(row)">停止</el-button>
                </template>
              </el-table-column>
            </el-table>
          </div>
        </div>
      </el-tab-pane>
    </el-tabs>

    <el-drawer v-model="logVisible" :title="logTitle" size="60%" @close="closeLogs">
      <pre class="log-block">{{ logContent || '等待日志输出…' }}</pre>
    </el-drawer>

    <el-dialog v-model="networkDialog" title="新建网络" width="420px">
      <el-form label-width="70px">
        <el-form-item label="名称"><el-input v-model="networkForm.name" /></el-form-item>
        <el-form-item label="驱动">
          <el-select v-model="networkForm.driver" style="width: 100%">
            <el-option label="bridge" value="bridge" />
            <el-option label="overlay" value="overlay" />
            <el-option label="macvlan" value="macvlan" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="networkDialog = false">取消</el-button>
        <el-button type="primary" @click="createNetwork">创建</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="volumeDialog" title="新建数据卷" width="420px">
      <el-input v-model="volumeName" placeholder="数据卷名称" @keyup.enter="createVolume" />
      <template #footer>
        <el-button @click="volumeDialog = false">取消</el-button>
        <el-button type="primary" @click="createVolume">创建</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="resultVisible" :title="resultTitle" width="720px">
      <pre class="result-block">{{ resultOutput }}</pre>
      <template #footer>
        <el-button @click="resultVisible = false">关闭</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.docker-page {
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.docker-page .page-header {
  flex-shrink: 0;
}

.docker-tabs {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
}

.docker-tabs :deep(.el-tabs__content) {
  flex: 1;
  min-height: 0;
  overflow: hidden;
}

.docker-tabs :deep(.el-tab-pane) {
  height: 100%;
  display: flex;
  flex-direction: column;
  min-height: 0;
  overflow: auto;
}

.env-card {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 10px 24px;
  padding: 14px 18px;
  margin-bottom: 14px;
}

.env-item {
  display: flex;
  gap: 10px;
  font-size: 13px;
  min-width: 0;
}

.env-item .label {
  color: var(--sshgo-text-dim);
  flex-shrink: 0;
}

.section-card {
  padding: 16px 18px;
  margin-bottom: 14px;
}

.section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 10px;
}

.row-label {
  font-size: 14px;
  font-weight: 600;
}

.row-desc {
  font-size: 12px;
  color: var(--sshgo-text-dim);
  margin-top: 3px;
}

.mirror-input :deep(.el-textarea__inner),
.yaml-input :deep(.el-textarea__inner) {
  font-family: Consolas, "Courier New", monospace;
  font-size: 12px;
}

.toolbar {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 10px;
  flex-shrink: 0;
}

.compose-layout {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: minmax(340px, 1fr) minmax(320px, 1fr);
  gap: 14px;
}

.compose-editor,
.compose-list {
  padding: 16px;
  display: flex;
  flex-direction: column;
  min-height: 0;
  overflow: hidden;
}

.stream-block,
.result-block,
.log-block {
  margin: 0 0 10px;
  padding: 10px 12px;
  background: var(--sshgo-bg);
  border: 1px solid var(--sshgo-border);
  border-radius: 8px;
  font-family: Consolas, "Courier New", monospace;
  font-size: 12px;
  line-height: 1.55;
  white-space: pre-wrap;
  word-break: break-all;
  user-select: text;
}

.stream-block {
  max-height: 150px;
  overflow: auto;
  flex-shrink: 0;
}

.result-block {
  max-height: 460px;
  overflow: auto;
}

.log-block {
  height: 100%;
  overflow: auto;
}
</style>
