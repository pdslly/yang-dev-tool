<script setup lang="ts">
import { useRouter } from 'vue-router'
import { Star } from 'lucide-vue-next'
import type { ToolDefinition } from '@/registry/tools'
import { useAppStore } from '@/stores/appStore'
import LucideIcon from '@/components/LucideIcon.vue'

const props = defineProps<{
  tool: ToolDefinition
}>()

const router = useRouter()
const appStore = useAppStore()

function openTool() {
  router.push(props.tool.route)
}

function handleToggleFavorite(e: MouseEvent) {
  e.stopPropagation()
  appStore.toggleFavorite(props.tool.id)
}
</script>

<template>
  <div class="tool-card group relative flex flex-col" @click="openTool">
    <button
      type="button"
      :title="appStore.isFavorite(tool.id) ? '取消收藏' : '收藏工具'"
      class="absolute top-2.5 right-2.5 w-7 h-7 rounded flex items-center justify-center transition-opacity cursor-pointer"
      :class="
        appStore.isFavorite(tool.id)
          ? 'opacity-100 text-[var(--warning)]'
          : 'opacity-0 group-hover:opacity-100 text-[var(--text-muted)] hover:text-[var(--text-primary)] hover:bg-[var(--icon-bg)]'
      "
      @click="handleToggleFavorite"
    >
      <Star
        :size="15"
        :class="appStore.isFavorite(tool.id) ? 'fill-[var(--warning)]' : ''"
      />
    </button>

    <div class="flex justify-center mt-2 mb-5">
      <div class="tool-icon-wrapper text-[var(--text-primary)]">
        <LucideIcon :name="tool.icon" :size="38" :stroke-width="1.6" />
      </div>
    </div>

    <div class="text-left">
      <h3 class="text-[14px] font-semibold text-[var(--text-primary)] mb-1.5 truncate">
        {{ tool.name }}
      </h3>
      <p class="text-[12px] leading-[1.45] text-[var(--text-secondary)] line-clamp-3">
        {{ tool.description }}
      </p>
    </div>
  </div>
</template>
