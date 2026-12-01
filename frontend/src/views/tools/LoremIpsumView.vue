<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { RefreshCw } from 'lucide-vue-next'
import ToolPage from '@/components/tool/ToolPage.vue'
import CopyButton from '@/components/tool/CopyButton.vue'

const lang = ref<'en' | 'zh'>('en')
const unit = ref<'paragraphs' | 'sentences'>('paragraphs')
const count = ref(3)
const output = ref('')

const EN_SENTENCES = [
  'Lorem ipsum dolor sit amet, consectetur adipiscing elit.',
  'Sed do eiusmod tempor incididunt ut labore et dolore magna aliqua.',
  'Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat.',
  'Duis aute irure dolor in reprehenderit in voluptate velit esse cillum dolore eu fugiat nulla pariatur.',
  'Excepteur sint occaecat cupidatat non proident, sunt in culpa qui officia deserunt mollit anim id est laborum.',
  'Curabitur pretium tincidunt lacus, nulla gravida orci a odio.',
  'Nullam varius, turpis et commodo pharetra, est eros bibendum elit.',
  'Integer in mauris eu nibh euismod gravida.',
]

const ZH_SENTENCES = [
  '敏捷的开发者工具箱能够显著减少日常编码过程中的上下文切换成本。',
  '在本地离线环境中处理敏感配置与数据格式转换，可以有效保障信息安全。',
  '良好的模块化架构设计让每个小工具都能独立演进并保持一致的交互体验。',
  '合理的排版间距与低饱和度深色主题有助于长时间专注工作而不易视觉疲劳。',
  '通过统一的工具注册表与全局快捷键搜索，可以快速定位并启动所需功能。',
  '每一项工程实践都应当以可维护性、稳定性与真实可用性为核心标准。',
]

function generate() {
  const pool = lang.value === 'en' ? EN_SENTENCES : ZH_SENTENCES
  const n = Math.min(Math.max(count.value, 1), 30)
  if (unit.value === 'sentences') {
    const res: string[] = []
    for (let i = 0; i < n; i++) {
      res.push(pool[i % pool.length])
    }
    output.value = res.join(lang.value === 'en' ? ' ' : '')
  } else {
    const paras: string[] = []
    for (let p = 0; p < n; p++) {
      const sCount = 3 + (p % 2)
      const lines: string[] = []
      for (let j = 0; j < sCount; j++) {
        lines.push(pool[(p * 2 + j) % pool.length])
      }
      paras.push(lines.join(lang.value === 'en' ? ' ' : ''))
    }
    output.value = paras.join('\n\n')
  }
}

onMounted(generate)
</script>

<template>
  <ToolPage>
    <template #toolbar>
      <button
        type="button"
        class="h-8 px-3 rounded-md bg-[var(--primary)] hover:bg-[var(--primary-hover)] text-white text-xs font-medium flex items-center gap-1.5 cursor-pointer"
        @click="generate"
      >
        <RefreshCw :size="13" />
        <span>生成文本</span>
      </button>

      <select
        v-model="lang"
        class="h-8 px-2.5 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] outline-none"
        @change="generate"
      >
        <option value="en">英文 (Lorem Ipsum)</option>
        <option value="zh">中文占位文本</option>
      </select>

      <select
        v-model="unit"
        class="h-8 px-2.5 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] outline-none"
        @change="generate"
      >
        <option value="paragraphs">段落</option>
        <option value="sentences">句子</option>
      </select>

      <label class="flex items-center gap-1.5 text-xs text-[var(--text-secondary)]">
        <span>数量:</span>
        <input
          v-model.number="count"
          type="number"
          min="1"
          max="30"
          class="w-16 h-8 px-2 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] outline-none"
          @change="generate"
        />
      </label>

      <div class="ml-auto">
        <CopyButton :text="output" />
      </div>
    </template>

    <textarea
      :value="output"
      readonly
      class="flex-1 w-full p-4 rounded-md bg-[var(--input-bg)] border border-[var(--border)] text-sm leading-7 text-[var(--text-primary)] resize-none outline-none"
    />
  </ToolPage>
</template>
