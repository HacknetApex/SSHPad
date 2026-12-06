<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Search, Refresh, VideoPlay, Edit, Delete, Link } from '@element-plus/icons-vue'
import { ConnectionService } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/services'
import type { Connection } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/model/models'
import { connections, openTerminal } from '../store'

const loading = ref(false)
const saving = ref(false)
const testing = ref(false)
const query = ref('')
const dialogVisible = ref(false)
const editing = ref(false)
const testResult = ref<{ ok: boolean; message: string } | null>(null)

const form = reactive({
  id: 0,
  name: '',
  host: '',
  port: 22,
  username: 'root',
  authType: 'password',
  password: '',
  privateKey: '',
  passphrase: '',
})

const filtered = computed(() => {
  const q = query.value.trim().toLowerCase()
  if (!q) return connections
  return connections.filter(
    (c) =>
      c.name.toLowerCase().includes(q) ||
      c.host.toLowerCase().includes(q) ||
      c.username.toLowerCase().includes(q)
  )
})

async function load() {
  loading.value = true
  try {
    const list = (await ConnectionService.ListConnections()) ?? []
    connections.splice(0, connections.length, ...list)
  } catch (e) {
    ElMessage.error('加载连接列表失败：' + (e as Error).message)
  } finally {
    loading.value = false
  }
}

function resetForm() {
  form.id = 0
  form.name = ''
  form.host = ''
  form.port = 22
  form.username = 'root'
  form.authType = 'password'
  form.password = ''
  form.privateKey = ''
  form.passphrase = ''
  testResult.value = null
}

function openCreate() {
  editing.value = false
  resetForm()
  dialogVisible.value = true
}

function openEdit(c: Connection) {
  editing.value = true
  testResult.value = null
  form.id = c.id
  form.name = c.name
  form.host = c.host
  form.port = c.port
  form.username = c.username
  form.authType = c.authType
  form.password = ''
  form.privateKey = ''
  form.passphrase = ''
  dialogVisible.value = true
}

async function testConnection() {
  if (!form.host.trim()) {
    ElMessage.warning('请先填写主机地址')
    return
  }
  testing.value = true
  testResult.value = null
  try {
    const result = await ConnectionService.TestConnectivity(form.host.trim(), form.port)
    testResult.value = { ok: result.ok, message: result.message }
    if (result.ok) ElMessage.success(result.message)
    else ElMessage.error(result.message)
  } catch (e) {
    testResult.value = { ok: false, message: (e as Error).message }
    ElMessage.error('检测失败：' + (e as Error).message)
  } finally {
    testing.value = false
  }
}

async function save() {
  if (!form.name.trim() || !form.host.trim() || !form.username.trim()) {
    ElMessage.warning('请填写连接名称、主机地址和用户名')
    return
  }
  if (form.authType === 'key' && !editing.value && !form.privateKey.trim()) {
    ElMessage.warning('私钥认证需要粘贴私钥内容')
    return
  }
  saving.value = true
  try {
    const payload: Connection = {
      id: form.id,
      name: form.name.trim(),
      host: form.host.trim(),
      port: form.port,
      username: form.username.trim(),
      authType: form.authType,
      password: form.password,
      privateKey: form.privateKey,
      passphrase: form.passphrase,
      createdAt: '',
    }
    if (editing.value) {
      await ConnectionService.UpdateConnection(payload)
      ElMessage.success('连接已更新')
    } else {
      await ConnectionService.SaveConnection(payload)
      ElMessage.success('连接已创建')
    }
    dialogVisible.value = false
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    saving.value = false
  }
}

async function remove(c: Connection) {
  try {
    await ElMessageBox.confirm(`确定删除连接「${c.name}」吗？`, '删除确认', {
      type: 'warning',
      confirmButtonText: '删除',
      cancelButtonText: '取消',
    })
    await ConnectionService.DeleteConnection(c.id)
    ElMessage.success('已删除')
    await load()
  } catch (e) {
    if (e !== 'cancel') ElMessage.error('删除失败：' + (e as Error).message)
  }
}

onMounted(load)
</script>

<template>
  <div class="page">
    <div class="page-header">
      <div>
        <h2 class="page-title">连接管理</h2>
        <p class="page-subtitle">保存与管理 SSH 服务器连接，保存前会自动进行连通性检测</p>
      </div>
      <div style="display: flex; gap: 10px; align-items: center">
        <el-input v-model="query" placeholder="搜索名称 / 主机 / 用户" clearable style="width: 240px">
          <template #prefix><el-icon><Search /></el-icon></template>
        </el-input>
        <el-button :icon="Refresh" circle @click="load" />
        <el-button type="primary" :icon="Plus" @click="openCreate">新建连接</el-button>
      </div>
    </div>

    <div v-loading="loading">
      <div v-if="filtered.length" class="conn-grid">
        <div v-for="c in filtered" :key="c.id" class="conn-card">
          <div class="conn-card-head">
            <span class="conn-name">{{ c.name }}</span>
            <span class="tag" :class="{ key: c.authType === 'key' }">
              {{ c.authType === 'key' ? '私钥' : '密码' }}
            </span>
          </div>
          <div class="conn-addr">{{ c.username }}@{{ c.host }}:{{ c.port }}</div>
          <div class="conn-meta">
            <span class="tag" style="background: rgba(255,255,255,0.05); color: #9aa6ba; border-color: transparent">
              端口 {{ c.port }}
            </span>
          </div>
          <div class="conn-actions">
            <el-button type="primary" size="small" :icon="VideoPlay" @click="openTerminal(c)">连接</el-button>
            <el-button size="small" :icon="Edit" @click="openEdit(c)">编辑</el-button>
            <el-button size="small" type="danger" plain :icon="Delete" @click="remove(c)">删除</el-button>
          </div>
        </div>
      </div>
      <div v-else class="empty-box">
        <p style="font-size: 15px; margin-bottom: 16px">
          {{ query ? '没有匹配的连接' : '还没有保存任何连接' }}
        </p>
        <el-button v-if="!query" type="primary" :icon="Plus" @click="openCreate">新建第一个连接</el-button>
      </div>
    </div>

    <el-dialog
      v-model="dialogVisible"
      :title="editing ? '编辑连接' : '新建连接'"
      width="560px"
      destroy-on-close
    >
      <el-form label-width="88px" label-position="right">
        <el-form-item label="连接名称" required>
          <el-input v-model="form.name" placeholder="例如：生产服务器" maxlength="60" />
        </el-form-item>
        <el-form-item label="主机地址" required>
          <div style="display: flex; gap: 10px; width: 100%">
            <el-input v-model="form.host" placeholder="IP 或域名" style="flex: 1" />
            <el-input-number v-model="form.port" :min="1" :max="65535" controls-position="right" style="width: 120px" />
          </div>
        </el-form-item>
        <el-form-item label="用户名" required>
          <el-input v-model="form.username" placeholder="例如：root" />
        </el-form-item>
        <el-form-item label="认证方式">
          <el-radio-group v-model="form.authType">
            <el-radio-button value="password">密码</el-radio-button>
            <el-radio-button value="key">私钥</el-radio-button>
          </el-radio-group>
        </el-form-item>

        <template v-if="form.authType === 'password'">
          <el-form-item label="密码">
            <el-input
              v-model="form.password"
              type="password"
              show-password
              :placeholder="editing ? '留空表示不修改' : 'SSH 登录密码'"
            />
          </el-form-item>
        </template>
        <template v-else>
          <el-form-item label="私钥内容">
            <el-input
              v-model="form.privateKey"
              type="textarea"
              :rows="7"
              :placeholder="editing ? '留空表示不修改' : '粘贴 PEM 格式私钥内容'"
            />
          </el-form-item>
          <el-form-item label="私钥口令">
            <el-input
              v-model="form.passphrase"
              type="password"
              show-password
              :placeholder="editing ? '留空表示不修改' : '私钥有口令时填写（可选）'"
            />
          </el-form-item>
        </template>

        <el-form-item>
          <el-button :icon="Link" :loading="testing" @click="testConnection">检测连通性</el-button>
          <span v-if="testResult" :style="{ color: testResult.ok ? '#3fdd8f' : '#ff6b6b', fontSize: '12px' }">
            {{ testResult.message }}
          </span>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="save">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>
