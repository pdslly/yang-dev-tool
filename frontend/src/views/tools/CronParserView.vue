<script setup lang="ts">
import { ref, computed } from 'vue'
import cronstrue from 'cronstrue/i18n'
import { CronExpressionParser } from 'cron-parser'
import ToolPage from '@/components/tool/ToolPage.vue'
import ErrorMessage from '@/components/tool/ErrorMessage.vue'

const expression = ref('0 9 * * 1-5')

const PRESETS = [
  { label: '每分钟', expr: '* * * * *' },
  { label: '每小时整点', expr: '0 * * * *' },
  { label: '每天 00:00', expr: '0 0 * * *' },
  { label: '工作日 09:00', expr: '0 9 * * 1-5' },
  { label: '每周日 02:00', expr: '0 2 * * 0' },
  { label: '每月 1 日 00:00', expr: '0 0 1 * *' },
]

const parsed = computed(() => {
  if (!expression.value.trim()) {
    return { description: '', nextRuns: [] as string[], error: '' }
  }
  try {
    const desc = cronstrue.toString(expression.value.trim(), { locale: 'zh_CN' })
    const interval = CronExpressionParser.parse(expression.value.trim())
    const nextRuns: string[] = []
    for (let i = 0; i < 8; i++) {
      const next = interval.next().toDate()
      nextRuns.push(next.toLocaleString('zh-CN', { hour12: false }))
    }
    return { description: desc, nextRuns, error: '' }
  } catch (e: any) {
    return { description: '', nextRuns: [], error: String(e?.message || e) }
  }
})
</script>

<template>
  <ToolPage>
    <template #toolbar>
      <div class="flex flex-wrap items-center gap-1.5">
        <span class="text-xs text-[var(--text-secondary)]">常用预设:</span>
        <button
          v-for="p in PRESETS"
          :key="p.label"
          type="button"
          class="h-7 px-2.5 rounded bg-[var(--card-bg)] hover:bg-[var(--card-hover-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] cursor-pointer"
          @click="expression = p.expr"
        >
          {{ p.label }}
        </button>
      </div>
    </template>

    <div class="mb-4">
      <label class="block text-xs font-medium text-[var(--text-secondary)] mb-1.5">
        Cron 表达式 (分 时 日 月 周)
      </label>
      <input
        v-model="expression"
        type="text"
        placeholder="* * * * *"
        class="w-full h-11 px-4 rounded-md bg-[var(--input-bg)] border border-[var(--border)] font-mono text-base text-[var(--text-primary)] outline-none focus:border-[var(--primary)]"
      />
    </div>

    <ErrorMessage v-if="parsed.error" :message="parsed.error" class="mb-3" />

    <div v-if="parsed.description" class="space-y-4">
      <div class="p-4 rounded-lg bg-[var(--card-bg)] border border-[var(--border)]">
        <div class="text-xs text-[var(--text-secondary)] mb-1">语义解析</div>
        <div class="text-base font-semibold text-[var(--primary)]">{{ parsed.description }}</div>
      </div>

      <div class="p-4 rounded-lg bg-[var(--card-bg)] border border-[var(--border)]">
        <div class="text-xs font-medium text-[var(--text-secondary)] mb-2">未来 8 次预计执行时间</div>
        <ul class="space-y-1.5 font-mono text-xs text-[var(--text-primary)] selectable">
          <li v-for="(t, idx) in parsed.nextRuns" :key="idx" class="flex items-center gap-3">
            <span class="text-[var(--text-muted)] w-5">{{ idx + 1 }}.</span>
            <span>{{ t }}</span>
          </li>
        </ul>
      </div>
    </div>
  </ToolPage>
</template>
