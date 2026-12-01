<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { RefreshCw, Search, Skull } from 'lucide-vue-next'
import ToolPage from '@/components/tool/ToolPage.vue'
import ErrorMessage from '@/components/tool/ErrorMessage.vue'
import ConfirmDialog from '@/components/tool/ConfirmDialog.vue'

interface ProcessEntry {
  pid: number
  ppid: number
  name: string
  path: string
  threads: number
  memoryMb: number
}

const processes = ref<ProcessEntry[]>([])
const loading = ref(false)
const searchQuery = ref('')
const sortBy = ref<'memory' | 'pid' | 'name'>('memory')
const autoRefresh = ref(false)
const selectedPids = ref<Set<number>>(new Set())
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

async function loadProcesses() {
  const svc = sysBinding()
  if (!svc) {
    errorMsg.value = '需要在 Wails 桌面环境中运行以读取系统进程'
    return
  }
  loading.value = true
  errorMsg.value = ''
  try {
    const res = await svc.ListProcesses()
    processes.value = Array.isArray(res) ? res : []
  } catch (e: any) {
    errorMsg.value = String(e?.message || e)
  } finally {
    loading.value = false
  }
}

const filteredProcesses = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  const list = q
    ? processes.value.filter(
        (p) =>
          String(p.pid).includes(q) ||
          p.name.toLowerCase().includes(q) ||
          p.path.toLowerCase().includes(q)
      )
    : [...processes.value]

  list.sort((a, b) => {
    if (sortBy.value === 'memory') return b.memoryMb - a.memoryMb
    if (sortBy.value === 'pid') return a.pid - b.pid
    return a.name.localeCompare(b.name)
  })
  return list
})

function toggleAutoRefresh() {
  autoRefresh.value = !autoRefresh.value
  if (autoRefresh.value) {
    refreshTimer = window.setInterval(loadProcesses, 3000)
  } else if (refreshTimer) {
    clearInterval(refreshTimer)
    refreshTimer = null
  }
}

function toggleSelect(pid: number) {
  if (pid <= 4) return
  const next = new Set(selectedPids.value)
  if (next.has(pid)) next.delete(pid)
  else next.add(pid)
  selectedPids.value = next
}

function askKill(p: ProcessEntry) {
  confirmState.value = {
    open: true,
    title: '确认结束进程',
    message: `确定要强制结束进程 ${p.name} (PID: ${p.pid}) 吗？`,
    confirmText: '结束进程',
    onConfirm: async () => {
      confirmState.value.open = false
      try {
        await sysBinding().KillProcess(p.pid)
        statusMsg.value = `已结束进程 ${p.name} (PID ${p.pid})`
        selectedPids.value.delete(p.pid)
        await loadProcesses()
      } catch (e: any) {
        errorMsg.value = String(e?.message || e)
      }
    },
  }
}

function askBatchKill() {
  const pids = Array.from(selectedPids.value)
  if (!pids.length) return
  confirmState.value = {
    open: true,
    title: '确认批量结束进程',
    message: `确定要结束选中的 ${pids.length} 个进程吗？`,
    confirmText: `结束 ${pids.length} 个进程`,
    onConfirm: async () => {
      confirmState.value.open = false
      try {
        const count = await sysBinding().KillProcesses(pids)
        statusMsg.value = `已成功结束 ${count} 个进程`
        selectedPids.value = new Set()
        await loadProcesses()
      } catch (e: any) {
        errorMsg.value = String(e?.message || e)
      }
    },
  }
}

onMounted(loadProcesses)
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
        @click="loadProcesses"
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
          placeholder="搜索 PID、进程名或路径..."
          class="h-8 pl-8 pr-3 w-56 rounded-md bg-[var(--input-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] outline-none focus:border-[var(--primary)]"
        />
      </div>

      <label class="flex items-center gap-1.5 text-xs text-[var(--text-secondary)] ml-2">
        <span>排序:</span>
        <select
          v-model="sortBy"
          class="h-8 px-2 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] outline-none"
        >
          <option value="memory">内存占用</option>
          <option value="pid">PID</option>
          <option value="name">进程名</option>
        </select>
      </label>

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
            <th class="px-3 py-2 font-medium">PID</th>
            <th class="px-3 py-2 font-medium">Process Name</th>
            <th class="px-3 py-2 font-medium">Threads</th>
            <th class="px-3 py-2 font-medium">Memory</th>
            <th class="px-3 py-2 font-medium">Path</th>
            <th class="px-3 py-2 font-medium text-right">Action</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-[var(--border)]">
          <tr
            v-for="p in filteredProcesses"
            :key="p.pid"
            class="hover:bg-[var(--card-hover-bg)]"
          >
            <td class="px-3 py-2">
              <input
                type="checkbox"
                :disabled="p.pid <= 4"
                :checked="selectedPids.has(p.pid)"
                class="accent-[var(--primary)]"
                @change="toggleSelect(p.pid)"
              />
            </td>
            <td class="px-3 py-2 font-mono text-[var(--primary)]">{{ p.pid }}</td>
            <td class="px-3 py-2 font-medium text-[var(--text-primary)]">{{ p.name }}</td>
            <td class="px-3 py-2 font-mono text-[var(--text-secondary)]">{{ p.threads }}</td>
            <td class="px-3 py-2 font-mono">{{ p.memoryMb.toFixed(1) }} MB</td>
            <td class="px-3 py-2 font-mono text-[var(--text-secondary)] max-w-[260px] truncate" :title="p.path">
              {{ p.path || '-' }}
            </td>
            <td class="px-3 py-2 text-right">
              <button
                v-if="p.pid > 4"
                type="button"
                class="px-2 py-0.5 rounded bg-[var(--danger)]/15 text-[var(--danger)] hover:bg-[var(--danger)]/25 text-[11px] inline-flex items-center gap-1 cursor-pointer"
                @click="askKill(p)"
              >
                <Skull :size="11" />
                <span>结束</span>
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <div class="mt-2 text-[11px] text-[var(--text-muted)]">
      共 {{ filteredProcesses.length }} 个进程
    </div>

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
