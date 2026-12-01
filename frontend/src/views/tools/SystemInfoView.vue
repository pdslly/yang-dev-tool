<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { RefreshCw, Cpu, HardDrive, Network, Server } from 'lucide-vue-next'
import ToolPage from '@/components/tool/ToolPage.vue'
import ErrorMessage from '@/components/tool/ErrorMessage.vue'

interface SystemInfo {
  hostname: string
  os: string
  platform: string
  kernelArch: string
  uptimeSec: number
  cpuModel: string
  cpuCores: number
  cpuThreads: number
  cpuUsagePct: number
  memTotalGb: number
  memUsedGb: number
  memUsagePct: number
  disks: { mountpoint: string; fstype: string; totalGb: number; usedGb: number; usagePct: number }[]
  netIfaces: { name: string; mac: string; addresses: string[] }[]
}

const info = ref<SystemInfo | null>(null)
const loading = ref(false)
const autoRefresh = ref(false)
const errorMsg = ref('')
let timer: number | null = null

const sysBinding = () => (window as any)?.go?.system?.SystemService

async function loadInfo() {
  const svc = sysBinding()
  if (!svc) {
    errorMsg.value = '需要在 Wails 桌面环境中运行以读取系统硬件与网络信息'
    return
  }
  loading.value = true
  errorMsg.value = ''
  try {
    info.value = await svc.GetSystemInfo()
  } catch (e: any) {
    errorMsg.value = String(e?.message || e)
  } finally {
    loading.value = false
  }
}

function formatUptime(sec: number): string {
  const d = Math.floor(sec / 86400)
  const h = Math.floor((sec % 86400) / 3600)
  const m = Math.floor((sec % 3600) / 60)
  return `${d} 天 ${h} 小时 ${m} 分钟`
}

function toggleAuto() {
  autoRefresh.value = !autoRefresh.value
  if (autoRefresh.value) {
    timer = window.setInterval(loadInfo, 3000)
  } else if (timer) {
    clearInterval(timer)
    timer = null
  }
}

onMounted(loadInfo)
onUnmounted(() => {
  if (timer) clearInterval(timer)
})
</script>

<template>
  <ToolPage>
    <template #toolbar>
      <button
        type="button"
        class="h-8 px-3 rounded-md bg-[var(--primary)] hover:bg-[var(--primary-hover)] text-white text-xs font-medium flex items-center gap-1.5 cursor-pointer"
        @click="loadInfo"
      >
        <RefreshCw :size="13" :class="loading ? 'animate-spin' : ''" />
        <span>刷新</span>
      </button>

      <label class="flex items-center gap-1.5 text-xs text-[var(--text-secondary)] cursor-pointer ml-2">
        <input
          type="checkbox"
          :checked="autoRefresh"
          class="accent-[var(--primary)]"
          @change="toggleAuto"
        />
        <span>实时监控 (3s)</span>
      </label>
    </template>

    <ErrorMessage v-if="errorMsg" :message="errorMsg" class="mb-3" />

    <div v-if="info" class="space-y-4 overflow-y-auto pr-1">
      <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
        <!-- Host -->
        <div class="p-4 rounded-lg bg-[var(--card-bg)] border border-[var(--border)] space-y-2 text-xs">
          <div class="flex items-center gap-2 text-sm font-semibold text-[var(--text-primary)] mb-2">
            <Server :size="16" class="text-[var(--primary)]" />
            <span>主机与系统</span>
          </div>
          <div class="flex justify-between"><span class="text-[var(--text-secondary)]">主机名</span><span class="font-mono selectable">{{ info.hostname }}</span></div>
          <div class="flex justify-between"><span class="text-[var(--text-secondary)]">操作系统</span><span class="font-mono">{{ info.platform }}</span></div>
          <div class="flex justify-between"><span class="text-[var(--text-secondary)]">系统架构</span><span class="font-mono">{{ info.os }} / {{ info.kernelArch }}</span></div>
          <div class="flex justify-between"><span class="text-[var(--text-secondary)]">运行时长</span><span class="font-mono">{{ formatUptime(info.uptimeSec) }}</span></div>
        </div>

        <!-- CPU & Memory -->
        <div class="p-4 rounded-lg bg-[var(--card-bg)] border border-[var(--border)] space-y-3 text-xs">
          <div class="flex items-center gap-2 text-sm font-semibold text-[var(--text-primary)]">
            <Cpu :size="16" class="text-[var(--primary)]" />
            <span>CPU 与内存</span>
          </div>
          <div class="text-[var(--text-secondary)] truncate" :title="info.cpuModel">
            {{ info.cpuModel }} ({{ info.cpuCores }} 核 / {{ info.cpuThreads }} 线程)
          </div>
          <div>
            <div class="flex justify-between mb-1">
              <span class="text-[var(--text-secondary)]">CPU 使用率</span>
              <span class="font-mono">{{ info.cpuUsagePct }}%</span>
            </div>
            <div class="h-2 rounded-full bg-[var(--app-bg)] overflow-hidden">
              <div class="h-full bg-[var(--primary)] transition-all" :style="{ width: `${Math.min(info.cpuUsagePct, 100)}%` }" />
            </div>
          </div>
          <div>
            <div class="flex justify-between mb-1">
              <span class="text-[var(--text-secondary)]">内存使用</span>
              <span class="font-mono">{{ info.memUsedGb }} GB / {{ info.memTotalGb }} GB ({{ info.memUsagePct }}%)</span>
            </div>
            <div class="h-2 rounded-full bg-[var(--app-bg)] overflow-hidden">
              <div class="h-full bg-[var(--success)] transition-all" :style="{ width: `${Math.min(info.memUsagePct, 100)}%` }" />
            </div>
          </div>
        </div>
      </div>

      <!-- Disks -->
      <div class="p-4 rounded-lg bg-[var(--card-bg)] border border-[var(--border)]">
        <div class="flex items-center gap-2 text-sm font-semibold text-[var(--text-primary)] mb-3">
          <HardDrive :size="16" class="text-[var(--primary)]" />
          <span>磁盘分区</span>
        </div>
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-3 text-xs">
          <div
            v-for="d in info.disks"
            :key="d.mountpoint"
            class="p-3 rounded bg-[var(--app-bg)] border border-[var(--border)] space-y-1.5"
          >
            <div class="flex justify-between font-medium">
              <span>{{ d.mountpoint }} ({{ d.fstype }})</span>
              <span class="font-mono">{{ d.usagePct }}%</span>
            </div>
            <div class="h-1.5 rounded-full bg-[var(--card-bg)] overflow-hidden">
              <div
                class="h-full transition-all"
                :class="d.usagePct > 85 ? 'bg-[var(--danger)]' : 'bg-[var(--primary)]'"
                :style="{ width: `${Math.min(d.usagePct, 100)}%` }"
              />
            </div>
            <div class="text-[11px] text-[var(--text-secondary)] font-mono">
              已用 {{ d.usedGb }} GB / 总计 {{ d.totalGb }} GB
            </div>
          </div>
        </div>
      </div>

      <!-- Network -->
      <div class="p-4 rounded-lg bg-[var(--card-bg)] border border-[var(--border)]">
        <div class="flex items-center gap-2 text-sm font-semibold text-[var(--text-primary)] mb-3">
          <Network :size="16" class="text-[var(--primary)]" />
          <span>网络接口</span>
        </div>
        <div class="space-y-2 text-xs">
          <div
            v-for="iface in info.netIfaces"
            :key="iface.name"
            class="p-2.5 rounded bg-[var(--app-bg)] border border-[var(--border)] flex flex-wrap items-center justify-between gap-2"
          >
            <div>
              <span class="font-medium text-[var(--text-primary)]">{{ iface.name }}</span>
              <span v-if="iface.mac" class="ml-2 font-mono text-[var(--text-muted)]">{{ iface.mac }}</span>
            </div>
            <div class="flex flex-wrap gap-1.5">
              <span
                v-for="addr in iface.addresses"
                :key="addr"
                class="px-2 py-0.5 rounded bg-[var(--card-bg)] font-mono text-[11px] selectable"
              >
                {{ addr }}
              </span>
            </div>
          </div>
        </div>
      </div>
    </div>
  </ToolPage>
</template>
