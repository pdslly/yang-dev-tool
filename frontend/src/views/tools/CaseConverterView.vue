<script setup lang="ts">
import { ref, computed } from 'vue'
import ToolPage from '@/components/tool/ToolPage.vue'
import CopyButton from '@/components/tool/CopyButton.vue'
import ClearButton from '@/components/tool/ClearButton.vue'

const input = ref('helloWorld_example-text')

function splitWords(str: string): string[] {
  return str
    .replace(/([a-z0-9])([A-Z])/g, '$1 $2')
    .replace(/[_\-]+/g, ' ')
    .trim()
    .split(/\s+/)
    .filter(Boolean)
}

const conversions = computed(() => {
  const words = splitWords(input.value).map((w) => w.toLowerCase())
  if (words.length === 0) return []
  const cap = (w: string) => w.charAt(0).toUpperCase() + w.slice(1)
  return [
    { label: 'camelCase (小驼峰)', value: words[0] + words.slice(1).map(cap).join('') },
    { label: 'PascalCase (大驼峰)', value: words.map(cap).join('') },
    { label: 'snake_case (蛇形小写)', value: words.join('_') },
    { label: 'SCREAMING_SNAKE_CASE (常量)', value: words.join('_').toUpperCase() },
    { label: 'kebab-case (短横线)', value: words.join('-') },
    { label: 'Title Case (标题格式)', value: words.map(cap).join(' ') },
    { label: 'UPPERCASE (全大写)', value: input.value.toUpperCase() },
    { label: 'lowercase (全小写)', value: input.value.toLowerCase() },
  ]
})
</script>

<template>
  <ToolPage>
    <div class="mb-4">
      <div class="flex items-center justify-between mb-1.5">
        <label class="text-xs font-medium text-[var(--text-secondary)]">输入变量名或文本</label>
        <ClearButton :disabled="!input" @click="input = ''" />
      </div>
      <input
        v-model="input"
        type="text"
        placeholder="输入如 userProfileId 或 user_profile_id..."
        class="w-full h-10 px-3 rounded-md bg-[var(--input-bg)] border border-[var(--border)] font-mono text-sm text-[var(--text-primary)] outline-none focus:border-[var(--primary)]"
      />
    </div>

    <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
      <div
        v-for="item in conversions"
        :key="item.label"
        class="p-3 rounded-lg bg-[var(--card-bg)] border border-[var(--border)] flex items-center justify-between gap-3"
      >
        <div class="min-w-0">
          <div class="text-[11px] text-[var(--text-secondary)]">{{ item.label }}</div>
          <div class="font-mono text-sm text-[var(--text-primary)] mt-0.5 truncate selectable">
            {{ item.value }}
          </div>
        </div>
        <CopyButton :text="item.value" />
      </div>
    </div>
  </ToolPage>
</template>
