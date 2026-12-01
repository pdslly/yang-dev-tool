<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { RefreshCw, Search, Skull, Unlock, Copy, Info } from 'lucide-vue-next'
import ToolPage from '@/components/tool/ToolPage.vue'
import ErrorMessage from '@/components/tool/ErrorMessage.vue'
import ConfirmDialog from '@/components/tool/ConfirmDialog.vue'

interface PortEntry {
  port: number
  protocol: string
  pid: number
  processName: string
  processPath: string
  address: string
  remoteAddr: string
  state: string
}

const ports = ref<PortEntry[]>([])
const loading = ref(false)
const searchQuery = ref('')
const portFilter = ref('')
const protoFilter = ref<'ALL' | 'LISTEN' | 'TCP' | 'UDP'>('ALL')
const autoRefresh = ref(false)
const selectedPids = ref<Set<number>>(new Set())
const detailEntry = ref<PortEntry | null>(null)
const errorMsg = ref('')
const statusMsg = ref('')

const confirmState = ref<{
  open: boolean
  title: string
  message: string
  confirmText: string
  onConfirm: () => Promise<void>
}>({
  open: false,
  title: '',
  message: '',
  confirmText: '确认',
  onConfirm: async () => {},
})

let refreshTimer: number | null = null

const sysBinding = () => (window as any)?.go?.system?.SystemService

async function loadPorts() {
  const svc = sysBinding()
  if (!svc) {
    errorMsg.value = '需要在 Wails 桌面环境中运行以调用 Windows API 获取端口信息'
    return
  }
  loading.value = true
  errorMsg.value = ''
  try {
    const res = await svc.ListPorts()
    ports.value = Array.isArray(res) ? res : []
  } catch (e: any) {
    errorMsg.value = String(e?.message || e)
  } finally {
    loading.value = false
  }
}

const filteredPorts = computed(() => {
  return ports.value.filter((p) => {
    if (protoFilter.value === 'LISTEN' && p.state !== 'LISTEN') return false
    if (protoFilter.value === 'TCP' && !p.protocol.startsWith('TCP')) return false
    if (protoFilter.value === 'UDP' && !p.protocol.startsWith('UDP')) return false

    if (portFilter.value.trim()) {
      if (String(p.port) !== portFilter.value.trim()) return false
    }

    const q = searchQuery.value.trim().toLowerCase()
    if (!q) return true
    return (
      String(p.port).includes(q) ||
      String(p.pid).includes(q) ||
      p.processName.toLowerCase().includes(q) ||
      p.address.toLowerCase().includes(q) ||
      p.state.toLowerCase().includes(q)
    )
  })
})

function toggleAutoRefresh() {
  autoRefresh.value = !autoRefresh.value
  if (autoRefresh.value) {
    refreshTimer = window.setInterval(loadPorts, 3000)
  } else if (refreshTimer) {
    clearInterval(refreshTimer)
    refreshTimer = null
  }
}

function toggleSelectPid(pid: number) {
  if (pid <= 4) return
  const next = new Set(selectedPids.value)
  if (next.has(pid)) next.delete(pid)
  else next.add(pid)
  selectedPids.value = next
}

function askKillProcess(entry: PortEntry) {
  confirmState.value = {
    open: true,
    title: '确认结束进程',
    message: `确定要强制结束进程 ${entry.processName} (PID: ${entry.pid}) 吗？\n此操作可能导致该进程未保存的数据丢失。`,
    confirmText: '结束进程',
    onConfirm: async () => {
      confirmState.value.open = false
      try {
        await sysBinding().KillProcess(entry.pid)
        statusMsg.value = `已结束进程 ${entry.processName} (PID ${entry.pid})`
        selectedPids.value.delete(entry.pid)
        await loadPorts()
      } catch (e: any) {
        errorMsg.value = String(e?.message || e)
      }
    },
  }
}

function askReleasePort(entry: PortEntry) {
  confirmState.value = {
    open: true,
    title: '确认释放端口',
    message: `确定要释放端口 ${entry.port} 吗？\n将终止所有占用该端口的进程（如 ${entry.processName} / PID ${entry.pid}）。`,
    confirmText: '一键释放端口',
    onConfirm: async () => {
      confirmState.value.open = false
      try {
        const count = await sysBinding().ReleasePort(entry.port)
        statusMsg.value = `已释放端口 ${entry.port}（终止 ${count} 个进程）`
        await loadPorts()
      } catch (e: any) {
        errorMsg.value = String(e?.message || e)
      }
    },
  }
}

function askBatchKill() {
  const pids = Array.from(selectedPids.value)
  if (pids.length === 0) return
  confirmState.value = {
    open: true,
    title: '确认批量结束进程',
    message: `确定要结束选中的 ${pids.length} 个进程 (PID: ${pids.join(', ')}) 吗？`,
    confirmText: `结束 ${pids.length} 个进程`,
    onConfirm: async () => {
      confirmState.value.open = false
      try {
        const count = await sysBinding().KillProcesses(pids)
        statusMsg.value = `已成功结束 ${count} 个进程`
        selectedPids.value = new Set()
        await loadPorts()
      } catch (e: any) {
        errorMsg.value = String(e?.message || e)
      }
    },
  }
}

async function copyText(val: string | number, label: string) {
  await navigator.clipboard.writeText(String(val))
  statusMsg.value = `已复制${label}: ${val}`
  setTimeout(() => (statusMsg.value = ''), 1800)
}

onMounted(loadPorts)
onUnmounted(() => {
  if (refreshTimer) clearInterval(refreshTimer)
})
</script>

<template>
  <ToolPage>
    <template #toolbar>
      <button
        type="button"
        class="h-8 px-3 rounded-md bg-[var(--primary)] hover:bg-[var(--primary-hover)] text-white text-xs font-medium flex items-center gap-1.5 cursor-pointer"
        @click="loadPorts"
      >
        <RefreshCw :size="13" :class="loading ? 'animate-spin' : ''" />
        <span>刷新</span>
      </button>

      <label class="flex items-center gap-1.5 text-xs text-[var(--text-secondary)] cursor-pointer ml-1">
        <input
          type="checkbox"
          :checked="autoRefresh"
          class="accent-[var(--primary)]"
          @change="toggleAutoRefresh"
        />
        <span>自动刷新 (3s)</span>
      </label>

      <div class="relative ml-2">
        <Search :size="13" class="absolute left-2.5 top-1/2 -translate-y-1/2 text-[var(--text-muted)]" />
        <input
          v-model="searchQuery"
          type="text"
          placeholder="搜索端口、PID、进程名..."
          class="h-8 pl-8 pr-3 w-52 rounded-md bg-[var(--input-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] outline-none focus:border-[var(--primary)]"
        />
      </div>

      <input
        v-model="portFilter"
        type="text"
        placeholder="指定端口"
        class="h-8 px-2.5 w-24 rounded-md bg-[var(--input-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] outline-none focus:border-[var(--primary)]"
      />

      <div class="flex rounded-md overflow-hidden border border-[var(--border)]">
        <button
          v-for="f in ['ALL', 'LISTEN', 'TCP', 'UDP']"
          :key="f"
          type="button"
          class="h-8 px-2.5 text-xs cursor-pointer"
          :class="
            protoFilter === f
              ? 'bg-[var(--primary)] text-white font-medium'
              : 'bg-[var(--card-bg)] text-[var(--text-secondary)] hover:text-[var(--text-primary)]'
          "
          @click="protoFilter = f as any"
        >
          {{ f }}
        </button>
      </div>

      <button
        v-if="selectedPids.size > 0"
        type="button"
        class="h-8 px-3 rounded-md bg-[#d32f2f] hover:bg-[#b71c1c] text-white text-xs font-medium flex items-center gap-1.5 cursor-pointer ml-auto"
        @click="askBatchKill"
      >
        <Skull :size="13" />
        <span>批量结束 ({{ selectedPids.size }})</span>
      </button>
    </template>

    <div v-if="statusMsg" class="mb-2 text-xs text-[var(--success)]">{{ statusMsg }}</div>
    <ErrorMessage v-if="errorMsg" :message="errorMsg" class="mb-3" />

    <div class="flex-1 min-h-0 rounded-md border border-[var(--border)] bg-[var(--card-bg)] overflow-auto">
      <table class="w-full text-xs text-left border-collapse">
        <thead class="sticky top-0 bg-[var(--app-bg)] text-[var(--text-secondary)] border-b border-[var(--border)] z-10">
          <tr>
            <th class="px-3 py-2 w-8"></th>
            <th class="px-3 py-2 font-medium">Port</th>
            <th class="px-3 py-2 font-medium">Protocol</th>
            <th class="px-3 py-2 font-medium">PID</th>
            <th class="px-3 py-2 font-medium">Process Name</th>
            <th class="px-3 py-2 font-medium">Address</th>
            <th class="px-3 py-2 font-medium">State</th>
            <th class="px-3 py-2 font-medium text-right">Action</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-[var(--border)]">
          <tr
            v-for="(item, idx) in filteredPorts"
            :key="`${item.protocol}-${item.address}-${item.port}-${item.pid}-${idx}`"
            class="hover:bg-[var(--card-hover-bg)]"
          >
            <td class="px-3 py-2">
              <input
                type="checkbox"
                :disabled="item.pid <= 4"
                :checked="selectedPids.has(item.pid)"
                class="accent-[var(--primary)]"
                @change="toggleSelectPid(item.pid)"
              />
            </td>
            <td class="px-3 py-2 font-mono font-semibold text-[var(--primary)]">
              <button
                type="button"
                title="点击复制端口"
                class="hover:underline cursor-pointer"
                @click="copyText(item.port, '端口')"
              >
                {{ item.port }}
              </button>
            </td>
            <td class="px-3 py-2 font-mono">{{ item.protocol }}</td>
            <td class="px-3 py-2 font-mono">
              <button
                type="button"
                title="点击复制 PID"
                class="hover:underline cursor-pointer"
                @click="copyText(item.pid, 'PID')"
              >
                {{ item.pid }}
              </button>
            </td>
            <td class="px-3 py-2 font-medium text-[var(--text-primary)] max-w-[180px] truncate" :title="item.processPath || item.processName">
              {{ item.processName }}
            </td>
            <td class="px-3 py-2 font-mono text-[var(--text-secondary)]">{{ item.address }}</td>
            <td class="px-3 py-2">
              <span
                class="px-1.5 py-0.5 rounded text-[11px]"
                :class="
                  item.state === 'LISTEN'
                    ? 'bg-[var(--success)]/15 text-[var(--success)]'
                    : 'bg-[var(--app-bg)] text-[var(--text-secondary)]'
                "
              >
                {{ item.state }}
              </span>
            </td>
            <td class="px-3 py-2 text-right">
              <div class="inline-flex items-center gap-1">
                <button
                  type="button"
                  title="进程详情"
                  class="p-1 rounded hover:bg-[var(--icon-bg)] text-[var(--text-secondary)] hover:text-[var(--text-primary)] cursor-pointer"
                  @click="detailEntry = item"
                >
                  <Info :size="13" />
                </button>
                <button
                  type="button"
                  title="复制 PID"
                  class="p-1 rounded hover:bg-[var(--icon-bg)] text-[var(--text-secondary)] hover:text-[var(--text-primary)] cursor-pointer"
                  @click="copyText(item.pid, 'PID')"
                >
                  <Copy :size="13" />
                </button>
                <button
                  v-if="item.pid > 4"
                  type="button"
                  title="一键释放端口"
                  class="px-2 py-0.5 rounded bg-[var(--warning)]/15 text-[var(--warning)] hover:bg-[var(--warning)]/25 text-[11px] flex items-center gap-1 cursor-pointer"
                  @click="askReleasePort(item)"
                >
                  <Unlock :size="11" />
                  <span>释放</span>
                </button>
                <button
                  v-if="item.pid > 4"
                  type="button"
                  title="结束进程"
                  class="px-2 py-0.5 rounded bg-[var(--danger)]/15 text-[var(--danger)] hover:bg-[var(--danger)]/25 text-[11px] flex items-center gap-1 cursor-pointer"
                  @click="askKillProcess(item)"
                >
                  <Skull :size="11" />
                  <span>结束</span>
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <div class="mt-2 text-[11px] text-[var(--text-muted)]">
      共显示 {{ filteredPorts.length }} 条记录（总计 {{ ports.length }} 条）
    </div>

    <!-- Detail modal -->
    <Teleport to="body">
      <div
        v-if="detailEntry"
        class="fixed inset-0 z-50 flex items-center justify-center bg-black/55"
        @mousedown.self="detailEntry = null"
      >
        <div class="w-full max-w-lg mx-4 p-5 rounded-lg bg-[var(--card-bg)] border border-[var(--border)] space-y-2.5 text-xs">
          <h3 class="text-sm font-semibold text-[var(--text-primary)] mb-2">端口与进程详情</h3>
          <div class="flex justify-between"><span class="text-[var(--text-secondary)]">进程名称</span><span class="font-medium">{{ detailEntry.processName }}</span></div>
          <div class="flex justify-between"><span class="text-[var(--text-secondary)]">PID</span><span class="font-mono">{{ detailEntry.pid }}</span></div>
          <div class="flex justify-between"><span class="text-[var(--text-secondary)]">协议 / 状态</span><span class="font-mono">{{ detailEntry.protocol }} / {{ detailEntry.state }}</span></div>
          <div class="flex justify-between"><span class="text-[var(--text-secondary)]">本地地址</span><span class="font-mono">{{ detailEntry.address }}:{{ detailEntry.port }}</span></div>
          <div v-if="detailEntry.remoteAddr" class="flex justify-between"><span class="text-[var(--text-secondary)]">远端地址</span><span class="font-mono">{{ detailEntry.remoteAddr }}</span></div>
          <div>
            <span class="text-[var(--text-secondary)] block mb-1">可执行文件路径</span>
            <p class="p-2 rounded bg-[var(--input-bg)] font-mono break-all selectable">
              {{ detailEntry.processPath || '无法读取路径（系统进程或权限不足）' }}
            </p>
          </div>
          <div class="pt-2 flex justify-end">
            <button
              type="button"
              class="h-8 px-4 rounded bg-[var(--primary)] text-white cursor-pointer"
              @click="detailEntry = null"
            >
              关闭
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <ConfirmDialog
      :open="confirmState.open"
      :title="confirmState.title"
      :message="confirmState.message"
      :confirm-text="confirmState.confirmText"
      danger
      @confirm="confirmState.onConfirm"
      @cancel="confirmState.open = false"
    />
  </ToolPage>
</template>
