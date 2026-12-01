<script setup lang="ts">
import { AlertTriangle } from 'lucide-vue-next'

defineProps<{
  open: boolean
  title: string
  message: string
  confirmText?: string
  danger?: boolean
}>()

defineEmits<{
  confirm: []
  cancel: []
}>()
</script>

<template>
  <Teleport to="body">
    <div
      v-if="open"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/60"
      @mousedown.self="$emit('cancel')"
    >
      <div class="w-full max-w-md mx-4 p-5 rounded-lg bg-[var(--card-bg)] border border-[var(--border)] shadow-2xl">
        <div class="flex items-start gap-3">
          <div
            class="w-9 h-9 rounded-lg flex items-center justify-center shrink-0"
            :class="danger ? 'bg-[var(--danger)]/15 text-[var(--danger)]' : 'bg-[var(--warning)]/15 text-[var(--warning)]'"
          >
            <AlertTriangle :size="18" />
          </div>
          <div class="min-w-0 flex-1">
            <h3 class="text-sm font-semibold text-[var(--text-primary)]">{{ title }}</h3>
            <p class="text-xs text-[var(--text-secondary)] mt-1.5 leading-relaxed whitespace-pre-line">
              {{ message }}
            </p>
          </div>
        </div>

        <div class="flex justify-end gap-2 mt-5">
          <button
            type="button"
            class="h-8 px-3 rounded-md border border-[var(--border)] bg-[var(--app-bg)] hover:bg-[var(--card-hover-bg)] text-xs text-[var(--text-primary)] cursor-pointer"
            @click="$emit('cancel')"
          >
            取消
          </button>
          <button
            type="button"
            class="h-8 px-3 rounded-md text-xs font-medium text-white cursor-pointer"
            :class="danger ? 'bg-[#d32f2f] hover:bg-[#b71c1c]' : 'bg-[var(--primary)] hover:bg-[var(--primary-hover)]'"
            @click="$emit('confirm')"
          >
            {{ confirmText || '确认执行' }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>
