<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { RefreshCw } from 'lucide-vue-next'
import ToolPage from '@/components/tool/ToolPage.vue'
import CopyButton from '@/components/tool/CopyButton.vue'
import ClearButton from '@/components/tool/ClearButton.vue'
import ErrorMessage from '@/components/tool/ErrorMessage.vue'

const count = ref(5)
const length = ref(24)
const useUpper = ref(true)
const useLower = ref(true)
const useDigits = ref(true)
const useSymbols = ref(false)
const output = ref('')
const errorMsg = ref('')

const genBinding = () => (window as any)?.go?.generator?.GeneratorService

async function generate() {
  errorMsg.value = ''
  let charset = ''
  if (useUpper.value) charset += 'ABCDEFGHIJKLMNOPQRSTUVWXYZ'
  if (useLower.value) charset += 'abcdefghijklmnopqrstuvwxyz'
  if (useDigits.value) charset += '0123456789'
  if (useSymbols.value) charset += '!@#$%^&*()-_=+[]{}'
  if (!charset) {
    errorMsg.value = '请至少选择一种字符集'
    return
  }

  const svc = genBinding()
  try {
    if (svc) {
      const list: string[] = await svc.GenerateRandomStrings(count.value, length.value, charset)
      output.value = list.join('\n')
    } else {
      const arr = new Uint32Array(length.value)
      const list: string[] = []
      for (let i = 0; i < count.value; i++) {
        crypto.getRandomValues(arr)
        list.push(Array.from(arr, (n) => charset[n % charset.length]).join(''))
      }
      output.value = list.join('\n')
    }
  } catch (e: any) {
    errorMsg.value = String(e?.message || e)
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
        <span>生成</span>
      </button>

      <label class="flex items-center gap-1.5 text-xs text-[var(--text-secondary)] ml-2">
        <span>长度:</span>
        <input v-model.number="length" type="number" min="1" max="512" class="w-16 h-7 px-2 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] outline-none" />
      </label>

      <label class="flex items-center gap-1.5 text-xs text-[var(--text-secondary)] ml-1">
        <span>数量:</span>
        <input v-model.number="count" type="number" min="1" max="100" class="w-16 h-7 px-2 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] outline-none" />
      </label>

      <label class="flex items-center gap-1 text-xs text-[var(--text-secondary)] cursor-pointer ml-2">
        <input v-model="useUpper" type="checkbox" class="accent-[var(--primary)]" /> A-Z
      </label>
      <label class="flex items-center gap-1 text-xs text-[var(--text-secondary)] cursor-pointer">
        <input v-model="useLower" type="checkbox" class="accent-[var(--primary)]" /> a-z
      </label>
      <label class="flex items-center gap-1 text-xs text-[var(--text-secondary)] cursor-pointer">
        <input v-model="useDigits" type="checkbox" class="accent-[var(--primary)]" /> 0-9
      </label>
      <label class="flex items-center gap-1 text-xs text-[var(--text-secondary)] cursor-pointer">
        <input v-model="useSymbols" type="checkbox" class="accent-[var(--primary)]" /> 特殊符号
      </label>

      <div class="ml-auto flex items-center gap-2">
        <CopyButton :text="output" label="复制全部" />
        <ClearButton :disabled="!output" @click="output = ''" />
      </div>
    </template>

    <ErrorMessage v-if="errorMsg" :message="errorMsg" class="mb-3" />

    <textarea
      :value="output"
      readonly
      class="flex-1 w-full p-3 rounded-md bg-[var(--input-bg)] border border-[var(--border)] font-mono text-[13px] leading-6 resize-none outline-none"
    />
  </ToolPage>
</template>
