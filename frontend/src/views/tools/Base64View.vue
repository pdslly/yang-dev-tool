<script setup lang="ts">
import { ref, watch } from 'vue'
import { ArrowRightLeft } from 'lucide-vue-next'
import ToolPage from '@/components/tool/ToolPage.vue'
import SplitPane from '@/components/tool/SplitPane.vue'
import CopyButton from '@/components/tool/CopyButton.vue'
import ClearButton from '@/components/tool/ClearButton.vue'
import ErrorMessage from '@/components/tool/ErrorMessage.vue'

type Mode = 'auto' | 'encode' | 'decode'

const mode = ref<Mode>('auto')
const urlSafe = ref(false)
const input = ref('')
const output = ref('')
const detectedAction = ref('')
const errorMsg = ref('')

const encBinding = () => (window as any)?.go?.encoding?.EncodingService

function looksLikeBase64(str: string): boolean {
  const s = str.trim()
  if (s.length < 4 || s.length % 4 !== 0) return false
  return /^[A-Za-z0-9+/_-]+={0,2}$/.test(s)
}

async function convert() {
  errorMsg.value = ''
  detectedAction.value = ''
  if (!input.value) {
    output.value = ''
    return
  }
  const svc = encBinding()

  let action: 'encode' | 'decode' = mode.value === 'auto'
    ? (looksLikeBase64(input.value) ? 'decode' : 'encode')
    : mode.value

  try {
    if (action === 'encode') {
      detectedAction.value = '编码 (Encode)'
      if (svc) {
        output.value = await svc.Base64Encode(input.value, urlSafe.value)
      } else {
        const bytes = new TextEncoder().encode(input.value)
        const bin = Array.from(bytes, (b) => String.fromCharCode(b)).join('')
        output.value = btoa(bin)
      }
    } else {
      detectedAction.value = '解码 (Decode)'
      if (svc) {
        output.value = await svc.Base64Decode(input.value)
      } else {
        const bin = atob(input.value.trim())
        const bytes = Uint8Array.from(bin, (c) => c.charCodeAt(0))
        output.value = new TextDecoder('utf-8', { fatal: true }).decode(bytes)
      }
    }
  } catch (e: any) {
    if (mode.value === 'auto' && action === 'decode') {
      // Fallback to encode if auto-detected decode failed
      detectedAction.value = '编码 (Encode)'
      if (svc) {
        output.value = await svc.Base64Encode(input.value, urlSafe.value)
      }
      return
    }
    output.value = ''
    errorMsg.value = String(e?.message || e)
  }
}

watch([input, mode, urlSafe], convert)

function swap() {
  if (!output.value) return
  input.value = output.value
}

function clearAll() {
  input.value = ''
  output.value = ''
  errorMsg.value = ''
  detectedAction.value = ''
}
</script>

<template>
  <ToolPage>
    <template #toolbar>
      <div class="flex rounded-md overflow-hidden border border-[var(--border)]">
        <button
          v-for="m in [
            { id: 'auto', label: '自动识别' },
            { id: 'encode', label: '编码 (Encode)' },
            { id: 'decode', label: '解码 (Decode)' },
          ]"
          :key="m.id"
          type="button"
          class="h-8 px-3 text-xs transition-colors cursor-pointer"
          :class="
            mode === m.id
              ? 'bg-[var(--primary)] text-white font-medium'
              : 'bg-[var(--card-bg)] text-[var(--text-secondary)] hover:text-[var(--text-primary)]'
          "
          @click="mode = m.id as Mode"
        >
          {{ m.label }}
        </button>
      </div>

      <label class="flex items-center gap-1.5 text-xs text-[var(--text-secondary)] cursor-pointer ml-2">
        <input v-model="urlSafe" type="checkbox" class="accent-[var(--primary)]" />
        <span>URL 安全字符集</span>
      </label>

      <button
        type="button"
        :disabled="!output"
        class="h-8 px-3 rounded-md bg-[var(--card-bg)] hover:bg-[var(--card-hover-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] disabled:opacity-40 flex items-center gap-1.5 cursor-pointer ml-auto"
        @click="swap"
      >
        <ArrowRightLeft :size="13" />
        <span>结果填入输入</span>
      </button>
    </template>

    <ErrorMessage v-if="errorMsg" :message="errorMsg" class="mb-3" />

    <SplitPane>
      <template #left>
        <div class="flex items-center justify-between mb-1.5">
          <span class="text-xs font-medium text-[var(--text-secondary)]">输入文本</span>
          <ClearButton :disabled="!input" @click="clearAll" />
        </div>
        <textarea
          v-model="input"
          placeholder="输入普通文本或 Base64 字符串..."
          class="flex-1 w-full p-3 rounded-md bg-[var(--input-bg)] border border-[var(--border)] text-[var(--text-primary)] font-mono text-[13px] resize-none outline-none focus:border-[var(--primary)]"
        />
      </template>

      <template #right>
        <div class="flex items-center justify-between mb-1.5">
          <span class="text-xs font-medium text-[var(--text-secondary)]">
            输出结果
            <span v-if="detectedAction" class="text-[var(--primary)] ml-1">· {{ detectedAction }}</span>
          </span>
          <CopyButton :text="output" />
        </div>
        <textarea
          :value="output"
          readonly
          placeholder="转换结果将实时显示在这里..."
          class="flex-1 w-full p-3 rounded-md bg-[var(--input-bg)] border border-[var(--border)] text-[var(--text-primary)] font-mono text-[13px] resize-none outline-none"
        />
      </template>
    </SplitPane>
  </ToolPage>
</template>
