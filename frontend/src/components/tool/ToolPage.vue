<script setup lang="ts">
import ToolHeader from '@/components/tool/ToolHeader.vue'

defineProps<{
  toolId?: string
  title?: string
  description?: string
}>()
</script>

<template>
  <div class="h-full flex flex-col p-5 overflow-y-auto">
    <ToolHeader :tool-id="toolId" :title="title" :description="description">
      <template #actions>
        <slot name="header-actions" />
      </template>
    </ToolHeader>

    <div v-if="$slots.toolbar" class="flex flex-wrap items-center gap-2 mb-4">
      <slot name="toolbar" />
    </div>

    <div class="flex-1 min-h-0 flex flex-col">
      <slot />
    </div>
  </div>
</template>
