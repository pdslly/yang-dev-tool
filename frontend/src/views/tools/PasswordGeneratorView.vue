<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { RefreshCw } from 'lucide-vue-next'
import ToolPage from '@/components/tool/ToolPage.vue'
import CopyButton from '@/components/tool/CopyButton.vue'
import ErrorMessage from '@/components/tool/ErrorMessage.vue'

const length = ref(16)
const count = ref(5)
const useUpper = ref(true)
const useLower = ref(true)
const useDigits = ref(true)
const useSymbols = ref(true)
const excludeAmbiguous = ref(true)
const passwords = ref<string[]>([])
const errorMsg = ref('')

const genBinding = () => (window as any)?.go?.generator?.GeneratorService

const strength = computed(() => {
  let pool = 0
  if (useUpper.value) pool += 26
  if (useLower.value) pool += 26
  if (useDigits.value) pool += 10
  if (useSymbols.value) pool += 20
  const entropy = length.value * Math.log2(Math.max(pool, 1))
  if (entropy >= 80) return { label: '极强', color: 'var(--success)', pct: 100 }
  if (entropy >= 60) return { label: '强', color: 'var(--primary)', pct: 75 }
  if (entropy >= 40) return { label: '中等', color: 'var(--warning)', pct: 50 }
  return { label: '弱', color: 'var(--danger)', pct: 25 }
})

async function generate() {
  errorMsg.value = ''
  let charset = ''
  if (useUpper.value) charset += 'ABCDEFGHIJKLMNOPQRSTUVWXYZ'
  if (useLower.value) charset += 'abcdefghijklmnopqrstuvwxyz'
  if (useDigits.value) charset += '0123456789'
  if (useSymbols.value) charset += '!@#$%^&*()-_=+[]{}'
  if (excludeAmbiguous.value) {
    charset = charset.replace(/[0O1lI]/g, '')
  }
  if (!charset) {
    errorMsg.value = '请至少选择一种字符类型'
    return
  }

  const svc = genBinding()
  try {
    if (svc) {
      passwords.value = await svc.GenerateRandomStrings(count.value, length.value, charset)
    } else {
      const list: string[] = []
      for (let i = 0; i < count.value; i++) {
        const arr = new Uint32Array(length.value)
        crypto.getRandomValues(arr)
        list.push(Array.from(arr, (n) => charset[n % charset.length]).join(''))
      }
      passwords.value = list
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
        <span>生成密码</span>
      </button>

      <label class="flex items-center gap-2 text-xs text-[var(--text-secondary)] ml-2">
        <span>长度: {{ length }}</span>
        <input v-model.number="length" type="range" min="6" max="64" class="w-28 accent-[var(--primary)]" @input="generate" />
      </label>

      <label class="flex items-center gap-1 text-xs text-[var(--text-secondary)] cursor-pointer ml-2">
        <input v-model="useUpper" type="checkbox" class="accent-[var(--primary)]" @change="generate" /> 大写
      </label>
      <label class="flex items-center gap-1 text-xs text-[var(--text-secondary)] cursor-pointer">
        <input v-model="useLower" type="checkbox" class="accent-[var(--primary)]" @change="generate" /> 小写
      </label>
      <label class="flex items-center gap-1 text-xs text-[var(--text-secondary)] cursor-pointer">
        <input v-model="useDigits" type="checkbox" class="accent-[var(--primary)]" @change="generate" /> 数字
      </label>
      <label class="flex items-center gap-1 text-xs text-[var(--text-secondary)] cursor-pointer">
        <input v-model="useSymbols" type="checkbox" class="accent-[var(--primary)]" @change="generate" /> 符号
      </label>
      <label class="flex items-center gap-1 text-xs text-[var(--text-secondary)] cursor-pointer">
        <input v-model="excludeAmbiguous" type="checkbox" class="accent-[var(--primary)]" @change="generate" /> 排除易混淆 (0O1lI)
      </label>
    </template>

    <div class="p-3 rounded-md bg-[var(--card-bg)] border border-[var(--border)] mb-4 flex items-center justify-between gap-4">
      <div class="flex items-center gap-3 flex-1">
        <span class="text-xs text-[var(--text-secondary)]">强度评估:</span>
        <div class="w-40 h-2 rounded-full bg-[var(--app-bg)] overflow-hidden">
          <div class="h-full transition-all" :style="{ width: `${strength.pct}%`, backgroundColor: strength.color }" />
        </div>
        <span class="text-xs font-medium" :style="{ color: strength.color }">{{ strength.label }}</span>
      </div>
      <CopyButton :text="passwords.join('\n')" label="复制全部" />
    </div>

    <ErrorMessage v-if="errorMsg" :message="errorMsg" class="mb-3" />

    <div class="space-y-2">
      <div
        v-for="(pwd, idx) in passwords"
        :key="idx"
        class="p-3 rounded-md bg-[var(--card-bg)] border border-[var(--border)] flex items-center justify-between gap-3"
      >
        <span class="font-mono text-sm text-[var(--text-primary)] break-all selectable">{{ pwd }}</span>
        <CopyButton :text="pwd" />
      </div>
    </div>
  </ToolPage>
</template>
