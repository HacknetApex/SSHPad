<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Delete, Plus, Refresh, View } from '@element-plus/icons-vue'
import { WebsiteService } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/services'
import type {
  SiteInfo,
  SiteSpec,
  WebServerInfo,
} from '../../bindings/github.com/sshgo/sshgo-desktop/internal/model/models'
import type { DesktopState, WindowState } from '../desktop/types'

const props = defineProps<{ win: WindowState; desktop: DesktopState }>()

const connectionId = computed(() => Number(props.win.payload?.connectionId || props.desktop.connectionId) || 0)

const info = ref<WebServerInfo | null>(null)
const sites = ref<SiteInfo[]>([])
const loading = ref(false)
const acting = ref(false)
const canManage = computed(() => info.value?.privilege.canManage === true)

const createVisible = ref(false)
const configVisible = ref(false)
const configContent = ref('')
const configTitle = ref('')

const form = reactive<SiteSpec>({
  domain: '',
  rootPath: '',
  phpVersion: '',
  enableSSL: false,
  email: '',
  createDatabase: false,
  dbName: '',
  dbUser: '',
  dbPassword: '',
})

async function load() {
  loading.value = true
  try {
    info.value = await WebsiteService.Detect(connectionId.value)
    sites.value = (await WebsiteService.ListSites(connectionId.value)) ?? []
  } catch (e) {
    ElMessage.error('探测网站环境失败：' + (e as Error).message)
  } finally {
    loading.value = false
  }
}

function openCreate() {
  form.domain = ''
  form.rootPath = ''
  form.phpVersion = ''
  form.enableSSL = false
  form.email = ''
  form.createDatabase = false
  form.dbName = ''
  form.dbUser = ''
  form.dbPassword = ''
  createVisible.value = true
}

function autoFillFromDomain() {
  if (!form.rootPath && form.domain) {
    form.rootPath = '/var/www/' + form.domain.trim()
  }
  if (!form.dbName && form.domain) {
    form.dbName = form.domain.trim().toLowerCase().replace(/[^a-z0-9_]/g, '_').slice(0, 32)
  }
  if (!form.dbUser && form.dbName) {
    form.dbUser = form.dbName.slice(0, 24)
  }
}

async function submitCreate() {
  autoFillFromDomain()
  if (!form.domain.trim()) {
    ElMessage.warning('请填写域名')
    return
  }
  if (form.enableSSL && !form.email.includes('@')) {
    ElMessage.warning('申请 SSL 需要填写有效邮箱')
    return
  }
  acting.value = true
  try {
    const res = await WebsiteService.CreateSite(connectionId.value, { ...form })
    ElMessage.success('站点创建成功')
    createVisible.value = false
    if (res?.output) {
      configContent.value = res.output
      configTitle.value = '创建结果'
      configVisible.value = true
    }
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    acting.value = false
  }
}

async function viewConfig(site: SiteInfo) {
  try {
    configContent.value = await WebsiteService.GetSiteConfig(connectionId.value, site.configPath)
    configTitle.value = site.configPath
    configVisible.value = true
  } catch (e) {
    ElMessage.error('读取配置失败：' + (e as Error).message)
  }
}

async function removeSite(site: SiteInfo) {
  try {
    await ElMessageBox.confirm(`确定删除站点「${site.name}」的 Nginx 配置吗？站点文件不会被删除。`, '删除站点', {
      type: 'warning',
      confirmButtonText: '删除',
      cancelButtonText: '取消',
    })
    await WebsiteService.DeleteSite(connectionId.value, site.configPath)
    ElMessage.success('站点已删除')
    await load()
  } catch (e) {
    if (e !== 'cancel') ElMessage.error((e as Error).message)
  }
}

async function reloadNginx() {
  acting.value = true
  try {
    await WebsiteService.ReloadNginx(connectionId.value)
    ElMessage.success('Nginx 已重载')
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    acting.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="page website-page" v-loading="loading">
    <div class="page-header">
      <div>
        <h2 class="page-title">网站管理 · {{ desktop.title }}</h2>
        <p class="page-subtitle">通过 SSH 管理远端 Nginx 站点、PHP-FPM、SSL 与数据库</p>
      </div>
      <div style="display: flex; gap: 8px">
        <el-button size="small" :icon="Refresh" @click="load">刷新</el-button>
        <el-button size="small" :disabled="!canManage" :loading="acting" @click="reloadNginx">重载 Nginx</el-button>
        <el-button size="small" type="primary" :icon="Plus" :disabled="!canManage || !info?.nginxInstalled" @click="openCreate">
          新建站点
        </el-button>
      </div>
    </div>

    <el-alert
      v-if="info && !info.privilege.canManage"
      type="warning"
      :closable="false"
      show-icon
      title="需要 Root 权限"
      :description="`当前账号 ${info.privilege.user || '-'} 不是 root 且未配置免密 sudo，网站管理功能已锁定。请使用 root 账号或配置 NOPASSWD。`"
      style="margin-bottom: 14px"
    />
    <el-alert
      v-if="info && !info.nginxInstalled"
      type="info"
      :closable="false"
      show-icon
      title="未检测到 Nginx"
      description="网站管理目前基于 Nginx，请先在服务器安装 Nginx 后再使用。"
      style="margin-bottom: 14px"
    />

    <div class="env-card card">
      <div class="env-item"><span class="label">账号</span><span>{{ info?.privilege.user || '-' }}</span></div>
      <div class="env-item"><span class="label">权限</span>
        <span>{{ info?.privilege.isRoot ? 'root' : info?.privilege.canSudo ? '免密 sudo' : '受限' }}</span>
      </div>
      <div class="env-item"><span class="label">Nginx</span><span>{{ info?.nginxInstalled ? (info.nginxVersion || '已安装') : '未安装' }}</span></div>
      <div class="env-item"><span class="label">PHP</span><span>{{ info?.phpVersions?.length ? info.phpVersions.join(' / ') : '未安装' }}</span></div>
      <div class="env-item"><span class="label">MySQL</span><span>{{ info?.mysqlInstalled ? '已安装' : '未安装' }}</span></div>
      <div class="env-item"><span class="label">Certbot</span><span>{{ info?.certbotInstalled ? '已安装' : '未安装' }}</span></div>
    </div>

    <el-table :data="sites" size="small" height="100%" stripe>
      <el-table-column label="站点" min-width="160">
        <template #default="{ row }">
          <div class="site-name">{{ row.name }}</div>
          <div class="site-domains">{{ (row.domains ?? []).join(', ') || '-' }}</div>
        </template>
      </el-table-column>
      <el-table-column prop="root" label="根目录" min-width="200" show-overflow-tooltip />
      <el-table-column label="SSL" width="80">
        <template #default="{ row }">
          <el-tag size="small" :type="row.ssl ? 'success' : 'info'" effect="plain">{{ row.ssl ? '已启用' : '未启用' }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="来源" width="90">
        <template #default="{ row }">
          <el-tag size="small" :type="row.managed ? 'primary' : 'info'" effect="plain">
            {{ row.managed ? 'SSHPad' : '系统' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="210" align="right">
        <template #default="{ row }">
          <el-button size="small" :icon="View" @click="viewConfig(row)">配置</el-button>
          <el-button
            v-if="row.managed"
            size="small"
            type="danger"
            plain
            :icon="Delete"
            :disabled="!canManage"
            @click="removeSite(row)"
          >删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="createVisible" title="新建站点" width="620px">
      <el-form label-width="96px" label-position="right">
        <el-form-item label="域名" required>
          <el-input v-model="form.domain" placeholder="example.com" @blur="autoFillFromDomain" />
        </el-form-item>
        <el-form-item label="根目录">
          <el-input v-model="form.rootPath" placeholder="留空则使用 /var/www/域名" />
        </el-form-item>
        <el-form-item label="PHP 版本">
          <el-select v-model="form.phpVersion" placeholder="静态站点（不启用 PHP）" style="width: 100%" clearable>
            <el-option v-for="v in info?.phpVersions ?? []" :key="v" :label="`PHP ${v}`" :value="v" />
          </el-select>
        </el-form-item>
        <el-form-item label="Let's Encrypt">
          <el-switch v-model="form.enableSSL" :disabled="!info?.certbotInstalled" />
          <span v-if="!info?.certbotInstalled" class="form-hint">未安装 certbot，无法申请 SSL</span>
        </el-form-item>
        <el-form-item v-if="form.enableSSL" label="邮箱">
          <el-input v-model="form.email" placeholder="用于证书通知的邮箱" />
        </el-form-item>
        <el-form-item label="创建数据库">
          <el-switch v-model="form.createDatabase" :disabled="!info?.mysqlInstalled" />
          <span v-if="!info?.mysqlInstalled" class="form-hint">未安装 MySQL</span>
        </el-form-item>
        <template v-if="form.createDatabase">
          <el-form-item label="数据库名">
            <el-input v-model="form.dbName" placeholder="仅字母数字下划线" />
          </el-form-item>
          <el-form-item label="数据库用户">
            <el-input v-model="form.dbUser" placeholder="仅字母数字下划线" />
          </el-form-item>
          <el-form-item label="数据库密码">
            <el-input v-model="form.dbPassword" type="password" show-password placeholder="不能包含引号或反斜杠" />
          </el-form-item>
        </template>
      </el-form>
      <template #footer>
        <el-button @click="createVisible = false">取消</el-button>
        <el-button type="primary" :loading="acting" @click="submitCreate">创建站点</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="configVisible" :title="configTitle" width="760px">
      <pre class="config-block">{{ configContent }}</pre>
      <template #footer>
        <el-button @click="configVisible = false">关闭</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.website-page {
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.website-page .page-header {
  flex-shrink: 0;
}

.website-page :deep(.el-table) {
  flex: 1;
  min-height: 0;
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
}

.env-item .label {
  color: var(--sshgo-text-dim);
  flex-shrink: 0;
}

.site-name {
  font-weight: 600;
  font-size: 13px;
}

.site-domains {
  font-size: 11px;
  color: var(--sshgo-text-dim);
  font-family: Consolas, "Courier New", monospace;
}

.form-hint {
  margin-left: 10px;
  font-size: 12px;
  color: var(--sshgo-text-dim);
}

.config-block {
  margin: 0;
  max-height: 480px;
  overflow: auto;
  padding: 12px 14px;
  background: var(--sshgo-bg);
  border: 1px solid var(--sshgo-border);
  border-radius: 8px;
  font-family: Consolas, "Courier New", monospace;
  font-size: 12px;
  line-height: 1.6;
  white-space: pre-wrap;
  user-select: text;
}
</style>
