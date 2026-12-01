<script setup lang="ts">
import { ref, watch } from 'vue'
import ToolPage from '@/components/tool/ToolPage.vue'
import SplitPane from '@/components/tool/SplitPane.vue'
import CopyButton from '@/components/tool/CopyButton.vue'
import ClearButton from '@/components/tool/ClearButton.vue'

const mode = ref<'encode' | 'decode'>('encode')
const input = ref('')
const output = ref('')

const encBinding = () => (window as any)?.go?.encoding?.EncodingService

async function process() {
  if (!input.value) {
    output.value = ''
    return
  }
  const svc = encBinding()
  if (svc) {
    output.value =
      mode.value === 'encode'
        ? await svc.HTMLEncode(input.value)
        : await svc.HTMLDecode(input.value)
  } else {
    const el = document.createElement('textarea')
    if (mode.value === 'encode') {
      el.textContent = input.value
      output.value = el.innerHTML
    } else {
      el.innerHTML = input.value
      output.value = el.value
    }
  }
}

watch([input, mode], process)
</script>

<template>
  <ToolPage>
    <template #toolbar>
      <div class="flex rounded-md overflow-hidden border border-[var(--border)]">
        <button
          type="button"
          class="h-8 px-3 text-xs cursor-pointer"
          :class="mode === 'encode' ? 'bg-[var(--primary)] text-white font-medium' : 'bg-[var(--card-bg)] text-[var(--text-secondary)]'"
          @click="mode = 'encode'"
        >
          HTML 编码
        </button>
        <button
          type="button"
          class="h-8 px-3 text-xs cursor-pointer"
          :class="mode === 'decode' ? 'bg-[var(--primary)] text-white font-medium' : 'bg-[var(--card-bg)] text-[var(--text-secondary)]'"
          @click="mode = 'decode'"
        >
          HTML 解码
        </button>
      </div>
    </template>

    <SplitPane>
      <template #left>
        <div class="flex items-center justify-between mb-1.5">
          <span class="text-xs font-medium text-[var(--text-secondary)]">输入</span>
          <ClearButton :disabled="!input" @click="input = ''" />
        </div>
        <textarea
          v-model="input"
          placeholder="输入 HTML 或文本..."
          class="flex-1 w-full p-3 rounded-md bg-[var(--input-bg)] border border-[var(--border)] font-mono text-[13px] resize-none outline-none focus:border-[var(--primary)]"
        />
      </template>
      <template #right>
        <div class="flex items-center justify-between mb-1.5">
          <span class="text-xs font-medium text-[var(--text-secondary)]">输出</span>
          <CopyButton :text="output" />
        </div>
        <textarea
          :value="output"
          readonly
          class="flex-1 w-full p-3 rounded-md bg-[var(--input-bg)] border border-[var(--border)] font-mono text-[13px] resize-none outline-none"
        />
      </template>
    </SplitPane>
  </ToolPage>
</template>
