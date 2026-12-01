<script setup lang="ts">
import { ref } from 'vue'
import { Copy, Check } from 'lucide-vue-next'

const props = withDefaults(
  defineProps<{
    text: string
    label?: string
    disabled?: boolean
  }>(),
  {
    label: '复制',
    disabled: false,
  }
)

const copied = ref(false)

async function handleCopy() {
  if (!props.text || props.disabled) return
  try {
    await navigator.clipboard.writeText(props.text)
    copied.value = true
    setTimeout(() => {
      copied.value = false
    }, 1600)
  } catch (e) {
    console.error('Copy failed:', e)
  }
}
</script>

<template>
  <button
    type="button"
    :disabled="disabled || !text"
    class="h-7 px-2.5 rounded border border-[var(--border)] bg-[var(--card-bg)] hover:bg-[var(--card-hover-bg)] disabled:opacity-40 disabled:cursor-not-allowed flex items-center gap-1.5 text-xs text-[var(--text-primary)] transition-colors cursor-pointer"
    @click="handleCopy"
  >
    <Check v-if="copied" :size="13" class="text-[var(--success)]" />
    <Copy v-else :size="13" class="text-[var(--text-secondary)]" />
    <span>{{ copied ? '已复制' : label }}</span>
  </button>
</template>
