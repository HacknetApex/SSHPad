<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { Refresh } from '@element-plus/icons-vue'
import {
  MonitorService,
  PrivilegeService,
  SystemService,
} from '../../bindings/github.com/sshgo/sshgo-desktop/internal/services'
import type { PrivilegeInfo, SystemInfo } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/model/models'
import { applyTheme, themeState, themes } from '../themes'

const props = defineProps<{ connectionId: number }>()

const tab = ref<'system' | 'auth' | 'logs' | 'dns' | 'timezone' | 'theme'>('system')

const info = ref<SystemInfo | null>(null)
const privilege = ref<PrivilegeInfo | null>(null)
const logs = ref<string[]>([])
const dnsServers = ref<string[]>([])
const dnsInput = ref('')
const timezone = ref('')
const timezoneInput = ref('')
const loading = ref(false)
const saving = ref(false)
const logsLoading = ref(false)

const canManage = computed(() => privilege.value?.canManage === true)

async function loadSystem() {
  if (!props.connectionId) return
  loading.value = true
  try {
    const [sys, priv] = await Promise.all([
      MonitorService.GetSystemInfo(props.connectionId),
      PrivilegeService.GetPrivilege(props.connectionId),
    ])
    info.value = sys
    privilege.value = priv
  } catch (e) {
    ElMessage.error('读取系统信息失败：' + (e as Error).message)
  } finally {
    loading.value = false
  }
}

async function loadLogs() {
  if (!props.connectionId) return
  logsLoading.value = true
  try {
    logs.value = (await SystemService.GetLogs(props.connectionId, 200)) ?? []
  } catch (e) {
    ElMessage.error('读取系统日志失败：' + (e as Error).message)
  } finally {
    logsLoading.value = false
  }
}

async function loadDNS() {
  if (!props.connectionId) return
  try {
    dnsServers.value = (await SystemService.GetDNS(props.connectionId)) ?? []
    dnsInput.value = dnsServers.value.join(', ')
  } catch (e) {
    ElMessage.error('读取 DNS 失败：' + (e as Error).message)
  }
}

async function loadTimezone() {
  if (!props.connectionId) return
  try {
    timezone.value = await SystemService.GetTimezone(props.connectionId)
    timezoneInput.value = timezone.value
  } catch (e) {
    ElMessage.error('读取时区失败：' + (e as Error).message)
  }
}

async function saveDNS() {
  const servers = dnsInput.value
    .split(/[,，\s]+/)
    .map((s) => s.trim())
    .filter(Boolean)
  if (!servers.length) {
    ElMessage.warning('请填写至少一个 DNS 地址')
    return
  }
  saving.value = true
  try {
    const message = await SystemService.SetDNS(props.connectionId, servers)
    ElMessage.success('DNS 已更新：' + message)
    await loadDNS()
  } catch (e) {
    ElMessage.error('保存 DNS 失败：' + (e as Error).message)
  } finally {
    saving.value = false
  }
}

async function saveTimezone() {
  if (!timezoneInput.value.trim()) {
    ElMessage.warning('请输入时区，例如 Asia/Shanghai')
    return
  }
  saving.value = true
  try {
    const message = await SystemService.SetTimezone(props.connectionId, timezoneInput.value.trim())
    ElMessage.success(message)
    await loadTimezone()
  } catch (e) {
    ElMessage.error('保存时区失败：' + (e as Error).message)
  } finally {
    saving.value = false
  }
}

function formatUptime(sec: number) {
  if (!sec) return '-'
  const d = Math.floor(sec / 86400)
  const h = Math.floor((sec % 86400) / 3600)
  const m = Math.floor((sec % 3600) / 60)
  if (d > 0) return `${d} 天 ${h} 小时`
  if (h > 0) return `${h} 小时 ${m} 分`
  return `${m} 分钟`
}

onMounted(async () => {
  await loadSystem()
  await Promise.all([loadLogs(), loadDNS(), loadTimezone()])
})
</script>

<template>
  <div class="page server-settings" v-loading="loading">
    <div class="page-header">
      <div>
        <h2 class="page-title">设置中心</h2>
        <p class="page-subtitle">系统信息、授权、日志、DNS、时区与外观</p>
      </div>
      <el-button :icon="Refresh" size="small" @click="loadSystem">刷新</el-button>
    </div>

    <el-tabs v-model="tab" class="settings-tabs">
      <el-tab-pane label="系统信息" name="system">
        <div class="info-grid">
          <div class="info-row"><span>主机名</span><strong>{{ info?.hostname || '-' }}</strong></div>
          <div class="info-row"><span>操作系统</span><strong>{{ info?.os || '-' }}</strong></div>
          <div class="info-row"><span>内核版本</span><strong>{{ info?.kernel || '-' }}</strong></div>
          <div class="info-row"><span>架构</span><strong>{{ info?.arch || '-' }}</strong></div>
          <div class="info-row"><span>运行时间</span><strong>{{ info ? formatUptime(info.uptimeSeconds) : '-' }}</strong></div>
          <div class="info-row">
            <span>负载</span>
            <strong>{{ info ? `${info.load1.toFixed(2)} / ${info.load5.toFixed(2)} / ${info.load15.toFixed(2)}` : '-' }}</strong>
          </div>
        </div>
      </el-tab-pane>

      <el-tab-pane label="系统授权" name="auth">
        <div class="auth-box">
          <div class="auth-row">
            <span>当前账号</span>
            <strong>{{ privilege?.user || '-' }}</strong>
          </div>
          <div class="auth-row">
            <span>Root 账号</span>
            <el-tag :type="privilege?.isRoot ? 'success' : 'info'" size="small">
              {{ privilege?.isRoot ? '是' : '否' }}
            </el-tag>
          </div>
          <div class="auth-row">
            <span>免密 sudo</span>
            <el-tag :type="privilege?.canSudo ? 'success' : 'info'" size="small">
              {{ privilege?.canSudo ? '可用' : '不可用' }}
            </el-tag>
          </div>
          <div class="auth-row">
            <span>系统管理权限</span>
            <el-tag :type="canManage ? 'success' : 'warning'" size="small">
              {{ canManage ? '可管理' : '只读' }}
            </el-tag>
          </div>
          <div v-if="!canManage" class="auth-tip">
            当前账号没有 Root 或免密 sudo 权限，网站、数据库、DNS 与时区等系统级操作将被锁定。
          </div>
          <div v-else class="auth-tip ok">
            当前账号具备系统管理权限，可执行网站、数据库、DNS 与时区等操作。
          </div>
        </div>
      </el-tab-pane>

      <el-tab-pane label="系统日志" name="logs">
        <div class="logs-head">
          <span>最近 200 条系统日志</span>
          <el-button size="small" :icon="Refresh" :loading="logsLoading" @click="loadLogs">刷新</el-button>
        </div>
        <div class="logs-box" v-loading="logsLoading">
          <div v-for="(line, i) in logs" :key="i" class="log-line">{{ line }}</div>
          <div v-if="!logs.length" class="empty-box" style="padding: 20px">暂无日志</div>
        </div>
      </el-tab-pane>

      <el-tab-pane label="DNS" name="dns">
        <div class="form-card">
          <div class="form-label">DNS 服务器</div>
          <el-input
            v-model="dnsInput"
            type="textarea"
            :rows="3"
            placeholder="多个 DNS 用逗号或空格分隔，例如 223.5.5.5, 1.1.1.1"
          />
          <div class="form-hint">
            当前：{{ dnsServers.length ? dnsServers.join('、') : '未读取到' }}。保存会备份原
            /etc/resolv.conf 并覆盖写入。
          </div>
          <el-button type="primary" :loading="saving" @click="saveDNS">保存 DNS</el-button>
        </div>
      </el-tab-pane>

      <el-tab-pane label="时区" name="timezone">
        <div class="form-card">
          <div class="form-label">系统时区</div>
          <el-input v-model="timezoneInput" placeholder="例如 Asia/Shanghai" />
          <div class="form-hint">当前时区：{{ timezone || '未读取到' }}。修改需要 Root 或免密 sudo 权限。</div>
          <el-button type="primary" :loading="saving" @click="saveTimezone">保存时区</el-button>
        </div>
      </el-tab-pane>

      <el-tab-pane label="个性化" name="theme">
        <div class="theme-grid">
          <button
            v-for="t in themes"
            :key="t.key"
            type="button"
            class="theme-card"
            :class="{ active: themeState.current === t.key }"
            @click="applyTheme(t.key)"
          >
            <span class="theme-preview" :style="{ background: t.wallpaper }">
              <span class="swatch" :style="{ background: t.vars['--sshgo-panel'] }"></span>
              <span class="swatch primary" :style="{ background: t.vars['--sshgo-primary'] }"></span>
            </span>
            <span class="theme-name">{{ t.name }}</span>
          </button>
        </div>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<style scoped>
.server-settings {
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.server-settings .page-header {
  flex-shrink: 0;
}

.settings-tabs {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
}

.settings-tabs :deep(.el-tabs__content) {
  flex: 1;
  min-height: 0;
}

.settings-tabs :deep(.el-tab-pane) {
  height: 100%;
}

.info-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(220px, 1fr));
  gap: 10px 24px;
  padding: 4px;
}

.info-row,
.auth-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 12px;
  border-radius: 9px;
  background: var(--sshgo-panel);
  border: 1px solid var(--sshgo-border);
  font-size: 13px;
}

.info-row span,
.auth-row span {
  color: var(--sshgo-text-dim);
}

.info-row strong,
.auth-row strong {
  color: var(--sshgo-text);
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.auth-box {
  display: flex;
  flex-direction: column;
  gap: 10px;
  max-width: 560px;
}

.auth-tip {
  font-size: 12px;
  line-height: 1.7;
  color: #f5c451;
  background: rgba(245, 196, 81, 0.1);
  border: 1px solid rgba(245, 196, 81, 0.28);
  border-radius: 9px;
  padding: 10px 12px;
}

.auth-tip.ok {
  color: #3fdd8f;
  background: rgba(63, 221, 143, 0.1);
  border-color: rgba(63, 221, 143, 0.28);
}

.logs-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 12px;
  color: var(--sshgo-text-dim);
  padding-bottom: 8px;
}

.logs-box {
  height: calc(100% - 34px);
  overflow: auto;
  padding: 12px 14px;
  border-radius: 10px;
  background: #0b0e14;
  border: 1px solid var(--sshgo-border);
  font-family: Consolas, "Courier New", monospace;
  font-size: 12px;
  line-height: 1.75;
  user-select: text;
}

html:not(.dark) .logs-box {
  background: #10151d;
}

.log-line {
  color: #c3cad6;
  white-space: pre-wrap;
  word-break: break-all;
}

.form-card {
  display: flex;
  flex-direction: column;
  gap: 10px;
  max-width: 560px;
}

.form-label {
  font-size: 13px;
  font-weight: 600;
}

.form-hint {
  font-size: 12px;
  color: var(--sshgo-text-dim);
  line-height: 1.7;
}

.theme-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(120px, 1fr));
  gap: 12px;
}

.theme-card {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 8px;
  border-radius: 10px;
  border: 1px solid var(--sshgo-border);
  background: var(--sshgo-panel-soft);
  cursor: pointer;
  color: var(--sshgo-text);
}

.theme-card.active {
  border-color: var(--sshgo-primary);
  box-shadow: inset 0 0 0 1px var(--sshgo-primary);
}

.theme-preview {
  position: relative;
  display: block;
  height: 62px;
  border-radius: 7px;
  overflow: hidden;
  border: 1px solid rgba(127, 127, 127, 0.2);
}

.theme-preview .swatch {
  position: absolute;
  left: 10px;
  top: 12px;
  width: 46px;
  height: 28px;
  border-radius: 5px;
  border: 1px solid rgba(127, 127, 127, 0.28);
}

.theme-preview .swatch.primary {
  left: 24px;
  top: 26px;
  width: 30px;
  height: 18px;
}

.theme-name {
  font-size: 12px;
  text-align: center;
}
</style>
