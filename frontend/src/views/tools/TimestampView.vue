<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { Play, Pause, ArrowRight } from 'lucide-vue-next'
import ToolPage from '@/components/tool/ToolPage.vue'
import CopyButton from '@/components/tool/CopyButton.vue'
import ErrorMessage from '@/components/tool/ErrorMessage.vue'

interface TimestampResult {
  unixSec: number
  unixMilli: number
  localTime: string
  targetTime: string
  iso8601: string
  utc: string
}

const nowSec = ref(Math.floor(Date.now() / 1000))
const nowMs = ref(Date.now())
const paused = ref(false)
let timer: number | null = null

const tsInput = ref(String(Math.floor(Date.now() / 1000)))
const tsUnit = ref<'s' | 'ms'>('s')
const dateInput = ref('')
const timezone = ref('Asia/Shanghai')
const timezones = ref<string[]>([
  'Local',
  'UTC',
  'Asia/Shanghai',
  'Asia/Tokyo',
  'America/New_York',
  'Europe/London',
])

const tsResult = ref<TimestampResult | null>(null)
const dateResult = ref<TimestampResult | null>(null)
const errorMsg = ref('')

const timeBinding = () => (window as any)?.go?.timeutil?.TimeService

function pad(n: number) {
  return String(n).padStart(2, '0')
}

function formatNowLocal() {
  const d = new Date()
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

async function convertTimestamp() {
  errorMsg.value = ''
  const num = Number(tsInput.value.trim())
  if (!tsInput.value.trim() || Number.isNaN(num)) {
    errorMsg.value = '请输入有效的数字时间戳'
    return
  }
  const svc = timeBinding()
  try {
    if (svc) {
      tsResult.value = await svc.FromTimestamp(num, tsUnit.value, timezone.value)
    } else {
      const ms = tsUnit.value === 'ms' ? num : num * 1000
      const d = new Date(ms)
      tsResult.value = {
        unixSec: Math.floor(ms / 1000),
        unixMilli: ms,
        localTime: d.toLocaleString(),
        targetTime: d.toLocaleString(),
        iso8601: d.toISOString(),
        utc: d.toUTCString(),
      }
    }
  } catch (e: any) {
    errorMsg.value = String(e?.message || e)
  }
}

async function convertDate() {
  errorMsg.value = ''
  const svc = timeBinding()
  try {
    if (svc) {
      dateResult.value = await svc.FromDateString(dateInput.value, timezone.value)
    } else {
      const d = new Date(dateInput.value)
      if (Number.isNaN(d.getTime())) throw new Error('日期格式无效')
      dateResult.value = {
        unixSec: Math.floor(d.getTime() / 1000),
        unixMilli: d.getTime(),
        localTime: d.toLocaleString(),
        targetTime: d.toLocaleString(),
        iso8601: d.toISOString(),
        utc: d.toUTCString(),
      }
    }
  } catch (e: any) {
    errorMsg.value = String(e?.message || e)
  }
}

function useNow() {
  tsInput.value = tsUnit.value === 'ms' ? String(nowMs.value) : String(nowSec.value)
  convertTimestamp()
}

onMounted(async () => {
  dateInput.value = formatNowLocal()
  const svc = timeBinding()
  if (svc) {
    try {
      const list = await svc.CommonTimezones()
      if (Array.isArray(list) && list.length > 0) timezones.value = list
    } catch {
      // ignore
    }
  }
  convertTimestamp()
  convertDate()

  timer = window.setInterval(() => {
    if (!paused.value) {
      nowMs.value = Date.now()
      nowSec.value = Math.floor(nowMs.value / 1000)
    }
  }, 1000)
})

onUnmounted(() => {
  if (timer) clearInterval(timer)
})
</script>

<template>
  <ToolPage>
    <template #toolbar>
      <label class="flex items-center gap-2 text-xs text-[var(--text-secondary)]">
        <span>目标时区:</span>
        <select
          v-model="timezone"
          class="h-8 px-2.5 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] outline-none"
          @change="convertTimestamp(); convertDate()"
        >
          <option v-for="tz in timezones" :key="tz" :value="tz">{{ tz }}</option>
        </select>
      </label>
    </template>

    <!-- Live clock banner -->
    <div class="p-4 rounded-lg bg-[var(--card-bg)] border border-[var(--border)] mb-4 flex flex-wrap items-center justify-between gap-4">
      <div class="flex flex-wrap items-center gap-6">
        <div>
          <div class="text-[11px] text-[var(--text-secondary)]">当前时间戳 (秒)</div>
          <div class="flex items-center gap-2 mt-0.5">
            <span class="text-lg font-mono font-semibold text-[var(--primary)] selectable">
              {{ nowSec }}
            </span>
            <CopyButton :text="String(nowSec)" label="" />
          </div>
        </div>
        <div>
          <div class="text-[11px] text-[var(--text-secondary)]">当前时间戳 (毫秒)</div>
          <div class="flex items-center gap-2 mt-0.5">
            <span class="text-lg font-mono font-semibold text-[var(--text-primary)] selectable">
              {{ nowMs }}
            </span>
            <CopyButton :text="String(nowMs)" label="" />
          </div>
        </div>
      </div>

      <div class="flex items-center gap-2">
        <button
          type="button"
          class="h-8 px-3 rounded-md bg-[var(--input-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] flex items-center gap-1.5 cursor-pointer"
          @click="paused = !paused"
        >
          <Play v-if="paused" :size="13" />
          <Pause v-else :size="13" />
          <span>{{ paused ? '继续' : '暂停' }}</span>
        </button>
        <button
          type="button"
          class="h-8 px-3 rounded-md bg-[var(--primary)] hover:bg-[var(--primary-hover)] text-white text-xs font-medium cursor-pointer"
          @click="useNow"
        >
          填入当前时间
        </button>
      </div>
    </div>

    <ErrorMessage v-if="errorMsg" :message="errorMsg" class="mb-3" />

    <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
      <!-- Timestamp -> Date -->
      <div class="p-4 rounded-lg bg-[var(--card-bg)] border border-[var(--border)] space-y-3">
        <h2 class="text-sm font-medium text-[var(--text-primary)]">时间戳 → 日期时间</h2>
        <div class="flex gap-2">
          <input
            v-model="tsInput"
            type="text"
            placeholder="输入时间戳..."
            class="flex-1 h-8 px-3 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs font-mono text-[var(--text-primary)] outline-none focus:border-[var(--primary)]"
          />
          <select
            v-model="tsUnit"
            class="h-8 px-2 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] outline-none"
          >
            <option value="s">秒 (s)</option>
            <option value="ms">毫秒 (ms)</option>
          </select>
          <button
            type="button"
            class="h-8 px-3 rounded bg-[var(--primary)] hover:bg-[var(--primary-hover)] text-white text-xs flex items-center gap-1 cursor-pointer"
            @click="convertTimestamp"
          >
            <span>转换</span>
            <ArrowRight :size="13" />
          </button>
        </div>

        <div v-if="tsResult" class="space-y-2 pt-2 border-t border-[var(--border)] text-xs">
          <div class="flex items-center justify-between">
            <span class="text-[var(--text-secondary)]">目标时区</span>
            <div class="flex items-center gap-2">
              <span class="font-mono text-[var(--text-primary)] selectable">{{ tsResult.targetTime }}</span>
              <CopyButton :text="tsResult.targetTime" label="" />
            </div>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-[var(--text-secondary)]">ISO 8601</span>
            <div class="flex items-center gap-2">
              <span class="font-mono text-[var(--text-primary)] selectable">{{ tsResult.iso8601 }}</span>
              <CopyButton :text="tsResult.iso8601" label="" />
            </div>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-[var(--text-secondary)]">UTC 时间</span>
            <div class="flex items-center gap-2">
              <span class="font-mono text-[var(--text-primary)] selectable">{{ tsResult.utc }}</span>
              <CopyButton :text="tsResult.utc" label="" />
            </div>
          </div>
        </div>
      </div>

      <!-- Date -> Timestamp -->
      <div class="p-4 rounded-lg bg-[var(--card-bg)] border border-[var(--border)] space-y-3">
        <h2 class="text-sm font-medium text-[var(--text-primary)]">日期时间 → 时间戳</h2>
        <div class="flex gap-2">
          <input
            v-model="dateInput"
            type="text"
            placeholder="例如 2026-12-01 12:00:00"
            class="flex-1 h-8 px-3 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs font-mono text-[var(--text-primary)] outline-none focus:border-[var(--primary)]"
          />
          <button
            type="button"
            class="h-8 px-3 rounded bg-[var(--primary)] hover:bg-[var(--primary-hover)] text-white text-xs flex items-center gap-1 cursor-pointer"
            @click="convertDate"
          >
            <span>转换</span>
            <ArrowRight :size="13" />
          </button>
        </div>

        <div v-if="dateResult" class="space-y-2 pt-2 border-t border-[var(--border)] text-xs">
          <div class="flex items-center justify-between">
            <span class="text-[var(--text-secondary)]">秒级时间戳 (s)</span>
            <div class="flex items-center gap-2">
              <span class="font-mono text-[var(--primary)] selectable">{{ dateResult.unixSec }}</span>
              <CopyButton :text="String(dateResult.unixSec)" label="" />
            </div>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-[var(--text-secondary)]">毫秒时间戳 (ms)</span>
            <div class="flex items-center gap-2">
              <span class="font-mono text-[var(--text-primary)] selectable">{{ dateResult.unixMilli }}</span>
              <CopyButton :text="String(dateResult.unixMilli)" label="" />
            </div>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-[var(--text-secondary)]">ISO 8601</span>
            <div class="flex items-center gap-2">
              <span class="font-mono text-[var(--text-primary)] selectable">{{ dateResult.iso8601 }}</span>
              <CopyButton :text="dateResult.iso8601" label="" />
            </div>
          </div>
        </div>
      </div>
    </div>
  </ToolPage>
</template>
