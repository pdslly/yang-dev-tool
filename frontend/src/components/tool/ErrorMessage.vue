<script setup lang="ts">
import { AlertCircle } from 'lucide-vue-next'

defineProps<{
  message: string
}>()
</script>

<template>
  <div
    v-if="message"
    class="px-3 py-2 rounded-md border border-[var(--danger)]/40 bg-[var(--danger)]/10 text-[var(--danger)] text-xs flex items-start gap-2"
  >
    <AlertCircle :size="15" class="shrink-0 mt-0.5" />
    <span class="break-all selectable">{{ message }}</span>
  </div>
</template>
