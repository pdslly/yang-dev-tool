<script setup lang="ts">
import { ref } from 'vue'
import ToolPage from '@/components/tool/ToolPage.vue'
import CopyButton from '@/components/tool/CopyButton.vue'
import ClearButton from '@/components/tool/ClearButton.vue'
import ErrorMessage from '@/components/tool/ErrorMessage.vue'

const dec = ref('255')
const bin = ref('11111111')
const oct = ref('377')
const hex = ref('FF')
const errorMsg = ref('')

const convBinding = () => (window as any)?.go?.converter?.ConverterService

async function updateFrom(val: string, base: 2 | 8 | 10 | 16) {
  errorMsg.value = ''
  if (base === 2) bin.value = val
  if (base === 8) oct.value = val
  if (base === 10) dec.value = val
  if (base === 16) hex.value = val

  if (!val.trim()) {
    bin.value = oct.value = dec.value = hex.value = ''
    return
  }

  const svc = convBinding()
  try {
    if (svc) {
      const res = await svc.ConvertNumberBase(val, base)
      if (base !== 2) bin.value = res.binary
      if (base !== 8) oct.value = res.octal
      if (base !== 10) dec.value = res.decimal
      if (base !== 16) hex.value = res.hex
    } else {
      const parsed = BigInt(
        base === 16 ? `0x${val}` : base === 8 ? `0o${val}` : base === 2 ? `0b${val}` : val
      )
      if (base !== 2) bin.value = parsed.toString(2)
      if (base !== 8) oct.value = parsed.toString(8)
      if (base !== 10) dec.value = parsed.toString(10)
      if (base !== 16) hex.value = parsed.toString(16).toUpperCase()
    }
  } catch (e: any) {
    errorMsg.value = String(e?.message || e)
  }
}

function clearAll() {
  bin.value = oct.value = dec.value = hex.value = ''
  errorMsg.value = ''
}
</script>

<template>
  <ToolPage>
    <template #toolbar>
      <ClearButton :disabled="!dec && !bin && !oct && !hex" @click="clearAll" />
      <span class="text-xs text-[var(--text-muted)] ml-2">
        支持任意精度大整数实时互转
      </span>
    </template>

    <ErrorMessage v-if="errorMsg" :message="errorMsg" class="mb-3" />

    <div class="max-w-2xl space-y-4">
      <div
        v-for="field in [
          { label: '十进制 (Decimal, Base 10)', value: dec, base: 10 as const, placeholder: '例如 255' },
          { label: '十六进制 (Hexadecimal, Base 16)', value: hex, base: 16 as const, placeholder: '例如 FF' },
          { label: '八进制 (Octal, Base 8)', value: oct, base: 8 as const, placeholder: '例如 377' },
          { label: '二进制 (Binary, Base 2)', value: bin, base: 2 as const, placeholder: '例如 11111111' },
        ]"
        :key="field.base"
        class="p-3.5 rounded-lg bg-[var(--card-bg)] border border-[var(--border)]"
      >
        <div class="flex items-center justify-between mb-2">
          <label class="text-xs font-medium text-[var(--text-secondary)]">{{ field.label }}</label>
          <CopyButton :text="field.value" />
        </div>
        <input
          :value="field.value"
          type="text"
          :placeholder="field.placeholder"
          class="w-full h-9 px-3 rounded bg-[var(--input-bg)] border border-[var(--border)] font-mono text-sm text-[var(--text-primary)] outline-none focus:border-[var(--primary)]"
          @input="updateFrom(($event.target as HTMLInputElement).value, field.base)"
        />
      </div>
    </div>
  </ToolPage>
</template>
