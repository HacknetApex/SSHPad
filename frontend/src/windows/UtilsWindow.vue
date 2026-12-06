<script setup lang="ts">
import { computed, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Tools } from '@element-plus/icons-vue'
import { UtilsService } from '../../bindings/github.com/sshgo/sshgo-desktop/internal/services'
import type { DesktopState, WindowState } from '../desktop/types'

const props = defineProps<{ win: WindowState; desktop: DesktopState }>()

const connectionId = computed(() => Number(props.win.payload?.connectionId || props.desktop.connectionId) || 0)

interface ToolItem {
  key: string
  label: string
  desc: string
  confirm?: boolean
}

const tools: ToolItem[] = [
  { key: 'disk', label: '磁盘使用', desc: '查看各分区容量与使用率' },
  { key: 'memory', label: '内存使用', desc: '查看内存与交换分区' },
  { key: 'topdirs', label: '目录占用 Top 15', desc: '统计 /var、/opt、/home 占用' },
  { key: 'processes', label: 'CPU 进程 Top 15', desc: '按 CPU 排序的进程' },
  { key: 'network', label: '网络接口', desc: '查看网卡与地址' },
  { key: 'updates', label: '系统更新检查', desc: '列出可升级的软件包' },
  { key: 'date', label: '时间与时区', desc: '查看系统时间与同步状态' },
  { key: 'cleancache', label: '清理软件包缓存', desc: '需要 Root 权限', confirm: true },
]

const runningKey = ref('')
const outputTitle = ref('输出')
const output = ref('请在左侧选择一个工具开始')
const hasOutput = ref(false)

async function run(tool: ToolItem) {
  if (!connectionId.value || runningKey.value) return
  if (tool.confirm) {
    try {
      await ElMessageBox.confirm(`确定执行「${tool.label}」吗？该操作会修改远端系统。`, tool.label, {
        type: 'warning',
        confirmButtonText: '执行',
        cancelButtonText: '取消',
      })
    } catch {
      return
    }
  }
  runningKey.value = tool.key
  outputTitle.value = tool.label
  output.value = '执行中…'
  hasOutput.value = true
  try {
    const result = await UtilsService.RunTool(connectionId.value, tool.key)
    output.value = result.output || '（无输出）'
    if (result.exitCode !== 0 && result.exitCode !== -1) {
      output.value += `\n\n退出码：${result.exitCode}`
    }
  } catch (e) {
    output.value = '执行失败：' + (e as Error).message
    ElMessage.error('执行失败：' + (e as Error).message)
  } finally {
    runningKey.value = ''
  }
}
</script>

<template>
  <div class="utils-page">
    <aside class="utils-side">
      <div class="utils-title">
        <el-icon><Tools /></el-icon>
        <span>实用工具</span>
      </div>
      <button
        v-for="tool in tools"
        :key="tool.key"
        class="tool-item"
        :class="{ active: outputTitle === tool.label && hasOutput }"
        type="button"
        :disabled="runningKey === tool.key"
        @click="run(tool)"
      >
        <span class="tool-label">{{ tool.label }}</span>
        <span class="tool-desc">{{ tool.desc }}</span>
        <span v-if="runningKey === tool.key" class="tool-loading">执行中…</span>
      </button>
    </aside>

    <section class="utils-main">
      <div class="output-head">
        <span>{{ outputTitle }}</span>
        <span class="output-host">{{ desktop.username }}@{{ desktop.host }}</span>
      </div>
      <pre class="output-box">{{ output }}</pre>
    </section>
  </div>
</template>

<style scoped>
.utils-page {
  flex: 1;
  min-height: 0;
  display: flex;
  overflow: hidden;
}

.utils-side {
  width: 220px;
  flex-shrink: 0;
  border-right: 1px solid var(--sshgo-border);
  background: var(--sshgo-sidebar);
  padding: 12px 10px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.utils-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  font-weight: 700;
  padding: 4px 8px 10px;
  color: var(--sshgo-text);
}

.tool-item {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 8px 10px;
  border-radius: 8px;
  border: 1px solid transparent;
  background: transparent;
  color: var(--sshgo-text);
  text-align: left;
  cursor: pointer;
}

.tool-item:hover {
  background: rgba(127, 127, 127, 0.12);
}

.tool-item.active {
  background: rgba(79, 140, 255, 0.16);
  border-color: rgba(79, 140, 255, 0.35);
}

.tool-item:disabled {
  opacity: 0.6;
  cursor: wait;
}

.tool-label {
  font-size: 13px;
}

.tool-desc {
  font-size: 10px;
  color: var(--sshgo-text-dim);
}

.tool-loading {
  font-size: 10px;
  color: var(--sshgo-primary);
}

.utils-main {
  flex: 1;
  min-width: 0;
  min-height: 0;
  display: flex;
  flex-direction: column;
  padding: 12px 14px;
  gap: 8px;
}

.output-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 12px;
  font-weight: 600;
  flex-shrink: 0;
}

.output-host {
  font-weight: 400;
  color: var(--sshgo-text-dim);
  font-family: Consolas, "Courier New", monospace;
}

.output-box {
  flex: 1;
  min-height: 0;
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

html:not(.dark) .output-box {
  background: #10151d;
}
</style>
