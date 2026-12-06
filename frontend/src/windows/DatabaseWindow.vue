<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Delete, Plus, Refresh } from '@element-plus/icons-vue'
import { WebsiteService } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/services'
import type { WebServerInfo } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/model/models'
import type { DesktopState, WindowState } from '../desktop/types'

const props = defineProps<{ win: WindowState; desktop: DesktopState }>()

const connectionId = computed(() => Number(props.win.payload?.connectionId || props.desktop.connectionId) || 0)

const env = ref<WebServerInfo | null>(null)
const databases = ref<string[]>([])
const loading = ref(false)
const creating = ref(false)
const dialogVisible = ref(false)
const showSystem = ref(false)

const form = reactive({ name: '', user: '', password: '' })

const systemDatabases = ['information_schema', 'performance_schema', 'mysql', 'sys']
const canManage = computed(() => env.value?.privilege?.canManage === true)
const ready = computed(() => canManage.value && env.value?.mysqlInstalled === true)

const visibleDatabases = computed(() =>
  showSystem.value ? databases.value : databases.value.filter((name) => !systemDatabases.includes(name))
)

async function load() {
  if (!connectionId.value) return
  loading.value = true
  try {
    env.value = await WebsiteService.Detect(connectionId.value)
    if (canManage.value && env.value?.mysqlInstalled) {
      databases.value = (await WebsiteService.ListDatabases(connectionId.value)) ?? []
    } else {
      databases.value = []
    }
  } catch (e) {
    ElMessage.error('读取数据库环境失败：' + (e as Error).message)
  } finally {
    loading.value = false
  }
}

function openCreate() {
  form.name = ''
  form.user = ''
  form.password = ''
  dialogVisible.value = true
}

async function submitCreate() {
  if (!form.name.trim() || !form.user.trim() || !form.password) {
    ElMessage.warning('请填写数据库名、用户名和密码')
    return
  }
  creating.value = true
  try {
    const out = await WebsiteService.CreateDatabase(connectionId.value, {
      name: form.name.trim(),
      user: form.user.trim(),
      password: form.password,
    })
    if (out && out.trim()) {
      ElMessage.success('数据库创建成功')
    } else {
      ElMessage.success('数据库创建成功')
    }
    dialogVisible.value = false
    await load()
  } catch (e) {
    ElMessage.error('创建数据库失败：' + (e as Error).message)
  } finally {
    creating.value = false
  }
}

async function dropDatabase(name: string) {
  try {
    await ElMessageBox.confirm(
      `确定删除数据库「${name}」吗？该操作不可恢复。`,
      '删除数据库',
      { type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消' }
    )
    await WebsiteService.DropDatabase(connectionId.value, name)
    ElMessage.success(`数据库 ${name} 已删除`)
    await load()
  } catch (e) {
    if (e !== 'cancel') ElMessage.error('删除数据库失败：' + (e as Error).message)
  }
}

onMounted(load)
</script>

<template>
  <div class="page database-page" v-loading="loading">
    <div class="page-header">
      <div>
        <h2 class="page-title">数据库</h2>
        <p class="page-subtitle">{{ desktop.username }}@{{ desktop.host }} 的 MySQL / MariaDB 管理</p>
      </div>
      <div class="db-actions">
        <el-button size="small" :icon="Refresh" @click="load">刷新</el-button>
        <el-button size="small" type="primary" :icon="Plus" :disabled="!ready" @click="openCreate">
          新建数据库
        </el-button>
      </div>
    </div>

    <div class="db-status">
      <span class="status-chip" :class="{ ok: env?.mysqlInstalled }">
        {{ env?.mysqlInstalled ? 'MySQL / MariaDB 已安装' : '未检测到 MySQL / MariaDB' }}
      </span>
      <span class="status-chip" :class="{ ok: canManage }">
        {{ canManage ? '具备系统管理权限' : '当前账号只读' }}
      </span>
      <el-checkbox v-model="showSystem" label="显示系统数据库" />
    </div>

    <div v-if="!ready" class="empty-box">
      <p style="margin-bottom: 8px">
        {{ !env?.mysqlInstalled ? '远端未安装 MySQL / MariaDB，请先安装后再使用数据库管理。' : '当前 SSH 账号没有 Root 或免密 sudo 权限，数据库管理已锁定。' }}
      </p>
      <p style="font-size: 12px; opacity: 0.8">安装与账号授权均在远端服务器执行，不会在本机安装任何内容。</p>
    </div>

    <el-table v-else :data="visibleDatabases" size="small" height="100%" stripe>
      <el-table-column label="数据库名" min-width="220">
        <template #default="{ row }">
          <span class="db-name">{{ row }}</span>
          <span v-if="systemDatabases.includes(row)" class="sys-tag">系统</span>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="120" align="right">
        <template #default="{ row }">
          <el-button
            size="small"
            type="danger"
            plain
            :icon="Delete"
            :disabled="systemDatabases.includes(row)"
            @click="dropDatabase(row)"
          >
            删除
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="dialogVisible" title="新建数据库" width="480px" destroy-on-close>
      <el-form label-width="96px">
        <el-form-item label="数据库名" required>
          <el-input v-model="form.name" placeholder="仅字母、数字、下划线" />
        </el-form-item>
        <el-form-item label="用户名" required>
          <el-input v-model="form.user" placeholder="仅字母、数字、下划线" />
        </el-form-item>
        <el-form-item label="密码" required>
          <el-input v-model="form.password" type="password" show-password placeholder="不能包含引号或反斜杠" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="creating" @click="submitCreate">创建</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.database-page {
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.database-page .page-header {
  flex-shrink: 0;
}

.db-actions {
  display: flex;
  gap: 8px;
}

.db-status {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  margin-bottom: 12px;
  flex-shrink: 0;
}

.status-chip {
  font-size: 11px;
  padding: 3px 10px;
  border-radius: 999px;
  color: var(--sshgo-text-dim);
  background: rgba(127, 127, 127, 0.14);
}

.status-chip.ok {
  color: #3fdd8f;
  background: rgba(63, 221, 143, 0.14);
}

.db-name {
  font-family: Consolas, "Courier New", monospace;
  color: var(--sshgo-text);
}

.sys-tag {
  margin-left: 8px;
  font-size: 10px;
  padding: 1px 7px;
  border-radius: 999px;
  color: var(--sshgo-text-dim);
  background: rgba(127, 127, 127, 0.16);
}
</style>
