<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import ToolPage from '@/components/tool/ToolPage.vue'
import CopyButton from '@/components/tool/CopyButton.vue'

const now = ref(new Date())
let timer: number | null = null

const ZONES = [
  { id: 'Asia/Shanghai', label: '中国标准时间 (北京/上海)' },
  { id: 'UTC', label: '协调世界时 (UTC)' },
  { id: 'Asia/Tokyo', label: '日本标准时间 (东京)' },
  { id: 'Asia/Singapore', label: '新加坡时间' },
  { id: 'America/New_York', label: '美国东部时间 (纽约)' },
  { id: 'America/Los_Angeles', label: '美国太平洋时间 (洛杉矶)' },
  { id: 'Europe/London', label: '英国时间 (伦敦)' },
  { id: 'Europe/Berlin', label: '中欧时间 (柏林/巴黎)' },
  { id: 'Australia/Sydney', label: '澳大利亚东部时间 (悉尼)' },
]

function formatInZone(date: Date, tz: string): string {
  return new Intl.DateTimeFormat('zh-CN', {
    timeZone: tz,
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    hour12: false,
  }).format(date)
}

onMounted(() => {
  timer = window.setInterval(() => {
    now.value = new Date()
  }, 1000)
})

onUnmounted(() => {
  if (timer) clearInterval(timer)
})
</script>

<template>
  <ToolPage>
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-3">
      <div
        v-for="z in ZONES"
        :key="z.id"
        class="p-4 rounded-lg bg-[var(--card-bg)] border border-[var(--border)] flex flex-col justify-between gap-2"
      >
        <div class="flex items-center justify-between">
          <span class="text-xs font-medium text-[var(--text-primary)]">{{ z.label }}</span>
          <CopyButton :text="formatInZone(now, z.id)" label="" />
        </div>
        <div class="text-lg font-mono font-semibold text-[var(--primary)] selectable">
          {{ formatInZone(now, z.id) }}
        </div>
        <div class="text-[11px] font-mono text-[var(--text-muted)]">{{ z.id }}</div>
      </div>
    </div>
  </ToolPage>
</template>
