<script setup lang="ts">
import { ref, watch } from 'vue'
import ToolPage from '@/components/tool/ToolPage.vue'
import SplitPane from '@/components/tool/SplitPane.vue'
import CopyButton from '@/components/tool/CopyButton.vue'
import ClearButton from '@/components/tool/ClearButton.vue'
import ErrorMessage from '@/components/tool/ErrorMessage.vue'

const mode = ref<'encode' | 'decode'>('encode')
const encodeAscii = ref(false)
const input = ref('')
const output = ref('')
const errorMsg = ref('')

const encBinding = () => (window as any)?.go?.encoding?.EncodingService

async function process() {
  errorMsg.value = ''
  if (!input.value) {
    output.value = ''
    return
  }
  const svc = encBinding()
  try {
    if (svc) {
      output.value =
        mode.value === 'encode'
          ? await svc.UnicodeEncode(input.value, encodeAscii.value)
          : await svc.UnicodeDecode(input.value)
    } else if (mode.value === 'encode') {
      output.value = Array.from(input.value)
        .map((ch) => {
          const code = ch.charCodeAt(0)
          return code < 128 && !encodeAscii.value
            ? ch
            : `\\u${code.toString(16).padStart(4, '0')}`
        })
        .join('')
    } else {
      output.value = input.value.replace(/\\u([0-9a-fA-F]{4})/g, (_, g) =>
        String.fromCharCode(parseInt(g, 16))
      )
    }
  } catch (e: any) {
    errorMsg.value = String(e?.message || e)
  }
}

watch([input, mode, encodeAscii], process)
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
          中文 → Unicode
        </button>
        <button
          type="button"
          class="h-8 px-3 text-xs cursor-pointer"
          :class="mode === 'decode' ? 'bg-[var(--primary)] text-white font-medium' : 'bg-[var(--card-bg)] text-[var(--text-secondary)]'"
          @click="mode = 'decode'"
        >
          Unicode → 中文
        </button>
      </div>

      <label v-if="mode === 'encode'" class="flex items-center gap-1.5 text-xs text-[var(--text-secondary)] cursor-pointer ml-2">
        <input v-model="encodeAscii" type="checkbox" class="accent-[var(--primary)]" />
        <span>同时转义 ASCII 字符</span>
      </label>
    </template>

    <ErrorMessage v-if="errorMsg" :message="errorMsg" class="mb-3" />

    <SplitPane>
      <template #left>
        <div class="flex items-center justify-between mb-1.5">
          <span class="text-xs font-medium text-[var(--text-secondary)]">输入</span>
          <ClearButton :disabled="!input" @click="input = ''" />
        </div>
        <textarea
          v-model="input"
          placeholder="输入中文或 \u4e2d\u6587..."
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
