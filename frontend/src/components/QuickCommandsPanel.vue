<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { CopyDocument, VideoPlay } from '@element-plus/icons-vue'
import { CommandService } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/services'
import type { CommandResult, QuickCommand } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/model/models'

const props = defineProps<{ connectionId: number }>()

const commands = ref<QuickCommand[]>([])
const running = ref('')
const dialogVisible = ref(false)
const resultTitle = ref('')
const result = ref<CommandResult | null>(null)

async function load() {
  try {
    commands.value = (await CommandService.ListQuickCommands()) ?? []
  } catch (e) {
    ElMessage.error('加载快捷命令失败：' + (e as Error).message)
  }
}

async function run(cmd: QuickCommand) {
  try {
    await ElMessageBox.confirm(`确定执行「${cmd.name}」吗？\n\n${cmd.command}`, '执行快捷命令', {
      type: 'warning',
      confirmButtonText: '执行',
      cancelButtonText: '取消',
    })
  } catch {
    return
  }
  running.value = cmd.id
  try {
    const res = await CommandService.RunQuickCommand(props.connectionId, cmd.id)
    result.value = res
    resultTitle.value = cmd.name
    dialogVisible.value = true
  } catch (e) {
    ElMessage.error('执行失败：' + (e as Error).message)
  } finally {
    running.value = ''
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

onMounted(load)
</script>

<template>
  <div class="quick-panel">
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
            :loading="running === cmd.id"
            @click="run(cmd)"
          >执行</el-button>
        </div>
      </div>
    </div>

    <el-dialog v-model="dialogVisible" :title="'执行结果 · ' + resultTitle" width="720px">
      <div style="margin-bottom: 10px">
        <el-tag :type="result && result.exitCode === 0 ? 'success' : 'danger'" size="small">
          退出码 {{ result?.exitCode }}
        </el-tag>
      </div>
      <pre class="output-block">{{ result?.output || '（无输出）' }}</pre>
      <template #footer>
        <el-button @click="dialogVisible = false">关闭</el-button>
        <el-button :icon="CopyDocument" @click="copyText(result?.output || '')">复制输出</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.quick-panel {
  flex: 1;
  min-height: 0;
  overflow: auto;
}

.cmd-tip {
  color: var(--sshgo-text-dim);
  font-size: 13px;
  margin: 0 0 14px;
}

.cmd-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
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
  color: var(--sshgo-text-dim);
}

.cmd-line {
  margin: 0;
  padding: 8px 10px;
  background: var(--sshgo-bg);
  border: 1px solid var(--sshgo-border);
  border-radius: 6px;
  font-family: Consolas, "Courier New", monospace;
  font-size: 11px;
  color: var(--sshgo-primary);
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
  background: var(--sshgo-bg);
  border: 1px solid var(--sshgo-border);
  border-radius: 8px;
  font-family: Consolas, "Courier New", monospace;
  font-size: 12px;
  line-height: 1.6;
  color: var(--sshgo-text);
  white-space: pre-wrap;
  word-break: break-all;
  user-select: text;
}
</style>
