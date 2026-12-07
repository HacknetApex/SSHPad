<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { Refresh } from '@element-plus/icons-vue'
import { AppService } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/services'
import type { AuthItem } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/model/models'
import type { DesktopState, WindowState } from '../desktop/types'

const props = defineProps<{ win: WindowState; desktop: DesktopState }>()

const connectionId = computed(() => Number(props.win.payload?.connectionId || props.desktop.connectionId) || 0)

const items = ref<AuthItem[]>([])
const loading = ref(false)

async function load() {
  if (!connectionId.value) return
  loading.value = true
  try {
    items.value = (await AppService.GetAuthorization(connectionId.value)) ?? []
  } catch (e) {
    ElMessage.error('读取授权信息失败：' + (e as Error).message)
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="page licenses-page" v-loading="loading">
    <div class="page-header">
      <div>
        <h2 class="page-title">授权应用</h2>
        <p class="page-subtitle">{{ desktop.username }}@{{ desktop.host }} 的系统授权与登录策略</p>
      </div>
      <el-button size="small" :icon="Refresh" @click="load">刷新</el-button>
    </div>

    <div class="auth-list">
      <div v-for="item in items" :key="item.label" class="auth-card card">
        <div class="auth-head">
          <span class="auth-label">{{ item.label }}</span>
          <span class="auth-state" :class="{ ok: item.ok }">{{ item.ok ? '正常' : '注意' }}</span>
        </div>
        <div class="auth-value">{{ item.value }}</div>
      </div>
    </div>

    <div class="free-note card">
      <strong>免费开源说明</strong>
      <p>
        SSHPad 完全免费开源，不需要账号登录、授权码、社区版或升级弹窗。
        此页仅展示远端服务器的系统授权与 SSH 登录策略，不涉及任何商业授权校验。
      </p>
    </div>
  </div>
</template>

<style scoped>
.licenses-page {
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.licenses-page .page-header {
  flex-shrink: 0;
}

.auth-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 12px;
  margin-bottom: 14px;
}

.auth-card {
  padding: 13px 15px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.auth-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.auth-label {
  font-size: 13px;
  font-weight: 600;
}

.auth-state {
  font-size: 11px;
  padding: 2px 9px;
  border-radius: 999px;
  color: #f5c451;
  background: rgba(245, 196, 81, 0.12);
}

.auth-state.ok {
  color: #3fdd8f;
  background: rgba(63, 221, 143, 0.12);
}

.auth-value {
  font-size: 12px;
  line-height: 1.7;
  color: var(--sshgo-text-dim);
  font-family: Consolas, "Courier New", monospace;
  white-space: pre-wrap;
  word-break: break-all;
  max-height: 120px;
  overflow: auto;
  user-select: text;
}

.free-note {
  padding: 14px 16px;
  font-size: 12px;
  line-height: 1.8;
  color: var(--sshgo-text-dim);
}

.free-note strong {
  color: var(--sshgo-text);
  font-size: 13px;
}

.free-note p {
  margin: 6px 0 0;
}
</style>
