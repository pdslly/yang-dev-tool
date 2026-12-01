<script setup lang="ts">
import { ref, computed } from 'vue'
import ToolPage from '@/components/tool/ToolPage.vue'
import CopyButton from '@/components/tool/CopyButton.vue'

const amount = ref(1)
const unit = ref<'B' | 'KB' | 'MB' | 'GB' | 'TB' | 'KiB' | 'MiB' | 'GiB'>('GB')

const MULTIPLIERS: Record<string, number> = {
  Bit: 1 / 8,
  B: 1,
  KB: 1e3,
  MB: 1e6,
  GB: 1e9,
  TB: 1e12,
  KiB: 1024,
  MiB: 1024 ** 2,
  GiB: 1024 ** 3,
  TiB: 1024 ** 4,
}

const results = computed(() => {
  const bytes = (Number(amount.value) || 0) * (MULTIPLIERS[unit.value] || 1)
  return Object.entries(MULTIPLIERS).map(([name, mult]) => {
    const val = bytes / mult
    const formatted = Number.isInteger(val) ? String(val) : val.toPrecision(8).replace(/\.?0+$/, '')
    return { name, value: formatted }
  })
})
</script>

<template>
  <ToolPage>
    <div class="flex items-center gap-2 mb-5 max-w-md">
      <input
        v-model.number="amount"
        type="number"
        min="0"
        step="any"
        class="flex-1 h-9 px-3 rounded-md bg-[var(--input-bg)] border border-[var(--border)] font-mono text-sm text-[var(--text-primary)] outline-none focus:border-[var(--primary)]"
      />
      <select
        v-model="unit"
        class="h-9 px-3 rounded-md bg-[var(--card-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] outline-none"
      >
        <option v-for="k in Object.keys(MULTIPLIERS)" :key="k" :value="k">{{ k }}</option>
      </select>
    </div>

    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
      <div
        v-for="r in results"
        :key="r.name"
        class="p-3.5 rounded-lg bg-[var(--card-bg)] border border-[var(--border)] flex items-center justify-between gap-2"
      >
        <div class="min-w-0">
          <div class="text-[11px] text-[var(--text-secondary)]">{{ r.name }}</div>
          <div class="font-mono text-sm font-semibold text-[var(--text-primary)] mt-0.5 truncate selectable">
            {{ r.value }}
          </div>
        </div>
        <CopyButton :text="r.value" label="" />
      </div>
    </div>
  </ToolPage>
</template>
