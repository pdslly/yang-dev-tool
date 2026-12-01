<script setup lang="ts">
import { ref, computed } from 'vue'
import { toolRegistry, toolCategories } from '@/registry/tools'
import ToolCard from '@/components/ToolCard.vue'

const selectedCategory = ref<string>('all')

const filteredTools = computed(() => {
  if (selectedCategory.value === 'all') return toolRegistry
  return toolRegistry.filter((t) => t.category === selectedCategory.value)
})
</script>

<template>
  <div class="h-full overflow-y-auto p-6">
    <div class="flex flex-wrap items-center justify-between gap-3 mb-5">
      <div>
        <h1 class="text-xl font-semibold text-[var(--text-primary)]">全部工具</h1>
        <p class="text-xs text-[var(--text-secondary)] mt-0.5">
          共 {{ toolRegistry.length }} 个本地开发者工具，所有数据均在本地处理
        </p>
      </div>

      <div class="flex flex-wrap items-center gap-1.5">
        <button
          type="button"
          class="h-7 px-2.5 rounded-md text-xs transition-colors cursor-pointer"
          :class="
            selectedCategory === 'all'
              ? 'bg-[var(--primary)] text-white font-medium'
              : 'bg-[var(--card-bg)] text-[var(--text-secondary)] hover:text-[var(--text-primary)] hover:bg-[var(--card-hover-bg)]'
          "
          @click="selectedCategory = 'all'"
        >
          全部
        </button>
        <button
          v-for="cat in toolCategories"
          :key="cat.id"
          type="button"
          class="h-7 px-2.5 rounded-md text-xs transition-colors cursor-pointer"
          :class="
            selectedCategory === cat.id
              ? 'bg-[var(--primary)] text-white font-medium'
              : 'bg-[var(--card-bg)] text-[var(--text-secondary)] hover:text-[var(--text-primary)] hover:bg-[var(--card-hover-bg)]'
          "
          @click="selectedCategory = cat.id"
        >
          {{ cat.name }}
        </button>
      </div>
    </div>

    <div
      class="grid gap-4 grid-cols-1 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 2xl:grid-cols-5"
    >
      <ToolCard v-for="tool in filteredTools" :key="tool.id" :tool="tool" />
    </div>
  </div>
</template>
