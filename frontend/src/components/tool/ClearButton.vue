<script setup lang="ts">
import { Trash2 } from 'lucide-vue-next'

withDefaults(
  defineProps<{
    label?: string
    disabled?: boolean
  }>(),
  {
    label: '清空',
    disabled: false,
  }
)

defineEmits<{
  click: []
}>()
</script>

<template>
  <button
    type="button"
    :disabled="disabled"
    class="h-7 px-2.5 rounded border border-[var(--border)] bg-[var(--card-bg)] hover:bg-[var(--card-hover-bg)] disabled:opacity-40 disabled:cursor-not-allowed flex items-center gap-1.5 text-xs text-[var(--text-secondary)] hover:text-[var(--danger)] transition-colors cursor-pointer"
    @click="$emit('click')"
  >
    <Trash2 :size="13" />
    <span>{{ label }}</span>
  </button>
</template>
