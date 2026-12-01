<script setup lang="ts">
import { useRouter } from 'vue-router'
import { Trash2 } from 'lucide-vue-next'
import { useAppStore } from '@/stores/appStore'
import ToolCard from '@/components/ToolCard.vue'
import EmptyState from '@/components/tool/EmptyState.vue'

const router = useRouter()
const appStore = useAppStore()
</script>

<template>
  <div class="h-full overflow-y-auto p-6">
    <div class="flex items-center justify-between mb-5">
      <div>
        <h1 class="text-xl font-semibold text-[var(--text-primary)]">最近使用</h1>
        <p class="text-xs text-[var(--text-secondary)] mt-0.5">
          按最近打开时间排序（最多保留 20 条记录）
        </p>
      </div>

      <button
        v-if="appStore.recentTools.length > 0"
        type="button"
        class="h-8 px-3 rounded-md border border-[var(--border)] bg-[var(--card-bg)] hover:bg-[var(--card-hover-bg)] text-xs text-[var(--text-secondary)] hover:text-[var(--danger)] flex items-center gap-1.5 cursor-pointer"
        @click="appStore.clearRecentTools"
      >
        <Trash2 :size="13" />
        <span>清空记录</span>
      </button>
    </div>

    <EmptyState
      v-if="appStore.recentTools.length === 0"
      icon="History"
      title="暂无最近使用记录"
      description="打开任意工具后，它会自动出现在这里。"
    >
      <template #action>
        <button
          type="button"
          class="h-8 px-4 rounded-md bg-[var(--primary)] hover:bg-[var(--primary-hover)] text-white text-xs font-medium cursor-pointer"
          @click="router.push('/')"
        >
          去使用工具
        </button>
      </template>
    </EmptyState>

    <div
      v-else
      class="grid gap-4 grid-cols-1 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 2xl:grid-cols-5"
    >
      <ToolCard
        v-for="tool in appStore.recentTools"
        :key="tool.id"
        :tool="tool"
      />
    </div>
  </div>
</template>
