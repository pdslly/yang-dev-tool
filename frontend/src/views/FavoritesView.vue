<script setup lang="ts">
import { useRouter } from 'vue-router'
import { useAppStore } from '@/stores/appStore'
import ToolCard from '@/components/ToolCard.vue'
import EmptyState from '@/components/tool/EmptyState.vue'

const router = useRouter()
const appStore = useAppStore()
</script>

<template>
  <div class="h-full overflow-y-auto p-6">
    <div class="mb-5">
      <h1 class="text-xl font-semibold text-[var(--text-primary)]">我的收藏</h1>
      <p class="text-xs text-[var(--text-secondary)] mt-0.5">
        快速访问您最常用的开发者工具
      </p>
    </div>

    <EmptyState
      v-if="appStore.favoriteTools.length === 0"
      icon="Star"
      title="暂无收藏的工具"
      description="您可以在工具卡片右上角或工具页面顶部点击星标收藏常用工具。"
    >
      <template #action>
        <button
          type="button"
          class="h-8 px-4 rounded-md bg-[var(--primary)] hover:bg-[var(--primary-hover)] text-white text-xs font-medium cursor-pointer"
          @click="router.push('/')"
        >
          浏览全部工具
        </button>
      </template>
    </EmptyState>

    <div
      v-else
      class="grid gap-4 grid-cols-1 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 2xl:grid-cols-5"
    >
      <ToolCard
        v-for="tool in appStore.favoriteTools"
        :key="tool.id"
        :tool="tool"
      />
    </div>
  </div>
</template>
