<script setup lang="ts">
import LucideIcon from '@/components/LucideIcon.vue'

withDefaults(
  defineProps<{
    icon?: string
    title: string
    description?: string
  }>(),
  {
    icon: 'Inbox',
    description: '',
  }
)
</script>

<template>
  <div class="flex flex-col items-center justify-center py-16 text-center">
    <div
      class="w-14 h-14 rounded-xl bg-[var(--card-bg)] border border-[var(--border)] flex items-center justify-center text-[var(--text-muted)] mb-3"
    >
      <LucideIcon :name="icon" :size="26" />
    </div>
    <p class="text-sm font-medium text-[var(--text-primary)]">{{ title }}</p>
    <p v-if="description" class="text-xs text-[var(--text-secondary)] mt-1 max-w-sm">
      {{ description }}
    </p>
    <div v-if="$slots.action" class="mt-4">
      <slot name="action" />
    </div>
  </div>
</template>
