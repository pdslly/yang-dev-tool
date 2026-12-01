<script setup lang="ts">
import { ref, computed } from 'vue'
import { diffLines } from 'diff'
import ToolPage from '@/components/tool/ToolPage.vue'
import SplitPane from '@/components/tool/SplitPane.vue'
import ClearButton from '@/components/tool/ClearButton.vue'

const leftText = ref('server:\n  port: 8080\n  host: 127.0.0.1\n  debug: true')
const rightText = ref('server:\n  port: 9090\n  host: 0.0.0.0\n  debug: false\n  tls: true')
const ignoreWhitespace = ref(false)

const diffResult = computed(() => {
  const parts = diffLines(leftText.value, rightText.value, {
    ignoreWhitespace: ignoreWhitespace.value,
  })
  const lines: { type: 'added' | 'removed' | 'same'; text: string }[] = []
  let added = 0
  let removed = 0
  for (const part of parts) {
    const type = part.added ? 'added' : part.removed ? 'removed' : 'same'
    const rawLines = part.value.replace(/\n$/, '').split('\n')
    for (const l of rawLines) {
      lines.push({ type, text: l })
      if (type === 'added') added++
      if (type === 'removed') removed++
    }
  }
  return { lines, added, removed }
})
</script>

<template>
  <ToolPage>
    <template #toolbar>
      <label class="flex items-center gap-1.5 text-xs text-[var(--text-secondary)] cursor-pointer">
        <input v-model="ignoreWhitespace" type="checkbox" class="accent-[var(--primary)]" />
        <span>忽略空白差异</span>
      </label>

      <div class="flex items-center gap-3 ml-4 text-xs">
        <span class="text-[var(--success)]">+{{ diffResult.added }} 新增</span>
        <span class="text-[var(--danger)]">-{{ diffResult.removed }} 删除</span>
      </div>

      <div class="ml-auto">
        <ClearButton :disabled="!leftText && !rightText" @click="leftText = ''; rightText = ''" />
      </div>
    </template>

    <SplitPane class="max-h-[260px] mb-4">
      <template #left>
        <span class="text-xs font-medium text-[var(--text-secondary)] mb-1">原始文本</span>
        <textarea
          v-model="leftText"
          placeholder="输入原始文本..."
          class="flex-1 w-full p-2.5 rounded-md bg-[var(--input-bg)] border border-[var(--border)] font-mono text-xs resize-none outline-none focus:border-[var(--primary)]"
        />
      </template>
      <template #right>
        <span class="text-xs font-medium text-[var(--text-secondary)] mb-1">对比文本</span>
        <textarea
          v-model="rightText"
          placeholder="输入修改后文本..."
          class="flex-1 w-full p-2.5 rounded-md bg-[var(--input-bg)] border border-[var(--border)] font-mono text-xs resize-none outline-none focus:border-[var(--primary)]"
        />
      </template>
    </SplitPane>

    <div class="flex-1 min-h-0 rounded-md border border-[var(--border)] bg-[var(--input-bg)] overflow-auto font-mono text-xs selectable">
      <div
        v-for="(line, idx) in diffResult.lines"
        :key="idx"
        class="px-3 py-0.5 whitespace-pre-wrap break-all flex gap-3"
        :class="
          line.type === 'added'
            ? 'bg-[var(--success)]/15 text-[var(--success)]'
            : line.type === 'removed'
              ? 'bg-[var(--danger)]/15 text-[var(--danger)]'
              : 'text-[var(--text-secondary)]'
        "
      >
        <span class="w-4 shrink-0 select-none">
          {{ line.type === 'added' ? '+' : line.type === 'removed' ? '-' : ' ' }}
        </span>
        <span>{{ line.text }}</span>
      </div>
    </div>
  </ToolPage>
</template>
