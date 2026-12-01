<script setup lang="ts">
import { ref, computed } from 'vue'
import ToolPage from '@/components/tool/ToolPage.vue'
import ClearButton from '@/components/tool/ClearButton.vue'

const input = ref('')

const stats = computed(() => {
  const text = input.value
  const chars = Array.from(text).length
  const charsNoSpace = Array.from(text.replace(/\s/g, '')).length
  const bytes = new TextEncoder().encode(text).length
  const lines = text ? text.split(/\r\n|\r|\n/).length : 0
  const cjk = (text.match(/[\u4e00-\u9fa5]/g) || []).length
  const words = text.trim() ? text.trim().split(/\s+/).length : 0
  return { chars, charsNoSpace, bytes, lines, cjk, words }
})
</script>

<template>
  <ToolPage>
    <template #toolbar>
      <ClearButton :disabled="!input" @click="input = ''" />
    </template>

    <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6 gap-3 mb-4">
      <div
        v-for="card in [
          { label: '总字符数', val: stats.chars },
          { label: '非空白字符', val: stats.charsNoSpace },
          { label: '词数 (空白分隔)', val: stats.words },
          { label: '中文汉字', val: stats.cjk },
          { label: '行数', val: stats.lines },
          { label: 'UTF-8 字节', val: stats.bytes },
        ]"
        :key="card.label"
        class="p-3 rounded-lg bg-[var(--card-bg)] border border-[var(--border)]"
      >
        <div class="text-[11px] text-[var(--text-secondary)]">{{ card.label }}</div>
        <div class="text-xl font-mono font-semibold text-[var(--primary)] mt-1">
          {{ card.val }}
        </div>
      </div>
    </div>

    <textarea
      v-model="input"
      placeholder="在此输入或粘贴需要统计的文本..."
      class="flex-1 w-full p-4 rounded-md bg-[var(--input-bg)] border border-[var(--border)] text-sm leading-6 resize-none outline-none focus:border-[var(--primary)]"
    />
  </ToolPage>
</template>
