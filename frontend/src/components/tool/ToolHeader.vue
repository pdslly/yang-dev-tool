<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { Star } from 'lucide-vue-next'
import { getToolById, getCategoryById } from '@/registry/tools'
import { useAppStore } from '@/stores/appStore'
import LucideIcon from '@/components/LucideIcon.vue'

const props = defineProps<{
  toolId?: string
  title?: string
  description?: string
}>()

const route = useRoute()
const appStore = useAppStore()

const resolvedToolId = computed(
  () => props.toolId || (route.meta.toolId as string | undefined) || ''
)

const tool = computed(() =>
  resolvedToolId.value ? getToolById(resolvedToolId.value) : undefined
)

const displayTitle = computed(() => props.title || tool.value?.name || '')
const displayDesc = computed(() => props.description || tool.value?.description || '')
const categoryName = computed(() =>
  tool.value ? getCategoryById(tool.value.category)?.name : ''
)

onMounted(() => {
  if (resolvedToolId.value) {
    appStore.recordRecentTool(resolvedToolId.value)
  }
})
</script>

<template>
  <div class="flex items-start justify-between gap-4 pb-4 mb-4 border-b border-[var(--border)]">
    <div class="flex items-center gap-3 min-w-0">
      <div
        v-if="tool"
        class="w-10 h-10 rounded-lg bg-[var(--icon-bg)] flex items-center justify-center shrink-0 text-[var(--text-primary)]"
      >
        <LucideIcon :name="tool.icon" :size="20" />
      </div>
      <div class="min-w-0">
        <div class="flex items-center gap-2">
          <h1 class="text-lg font-semibold text-[var(--text-primary)] truncate">
            {{ displayTitle }}
          </h1>
          <span
            v-if="categoryName"
            class="text-[11px] px-2 py-0.5 rounded bg-[var(--card-bg)] text-[var(--text-secondary)] border border-[var(--border)] shrink-0"
          >
            {{ categoryName }}
          </span>
        </div>
        <p class="text-xs text-[var(--text-secondary)] mt-0.5 truncate">
          {{ displayDesc }}
        </p>
      </div>
    </div>

    <div class="flex items-center gap-2 shrink-0">
      <slot name="actions" />
      <button
        v-if="resolvedToolId"
        type="button"
        :title="appStore.isFavorite(resolvedToolId) ? '取消收藏 (Ctrl+D)' : '收藏工具 (Ctrl+D)'"
        class="h-8 px-3 rounded-md border border-[var(--border)] bg-[var(--card-bg)] hover:bg-[var(--card-hover-bg)] flex items-center gap-1.5 text-xs transition-colors cursor-pointer"
        :class="
          appStore.isFavorite(resolvedToolId)
            ? 'text-[var(--warning)] border-[var(--warning)]/40'
            : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)]'
        "
        @click="appStore.toggleFavorite(resolvedToolId)"
      >
        <Star
          :size="14"
          :class="appStore.isFavorite(resolvedToolId) ? 'fill-[var(--warning)]' : ''"
        />
        <span>{{ appStore.isFavorite(resolvedToolId) ? '已收藏' : '收藏' }}</span>
      </button>
    </div>
  </div>
</template>
