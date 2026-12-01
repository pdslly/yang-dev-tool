<script setup lang="ts">
import { ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  Search,
  Home,
  Star,
  History,
  Settings,
  ChevronRight,
  ChevronDown,
} from 'lucide-vue-next'
import { toolCategories, getToolsByCategory } from '@/registry/tools'
import { useAppStore } from '@/stores/appStore'
import LucideIcon from '@/components/LucideIcon.vue'

const route = useRoute()
const router = useRouter()
const appStore = useAppStore()

const expandedCategories = ref<Record<string, boolean>>({
  [toolCategories[0].id]: true,
})

function toggleCategory(id: string) {
  expandedCategories.value[id] = !expandedCategories.value[id]
}

watch(
  () => route.meta.category,
  (cat) => {
    if (typeof cat === 'string' && cat) {
      expandedCategories.value[cat] = true
    }
  },
  { immediate: true }
)

function navigateTo(path: string) {
  router.push(path)
}
</script>

<template>
  <aside
    v-show="!appStore.sidebarCollapsed"
    class="w-[240px] shrink-0 h-full flex flex-col bg-[var(--sidebar-bg)] border-r border-[var(--border)] select-none"
  >
    <!-- Search trigger -->
    <div class="p-3 pb-2">
      <button
        type="button"
        class="w-full h-8 px-2.5 flex items-center justify-between rounded-md bg-[var(--input-bg)] border border-[var(--border)] text-[var(--text-secondary)] hover:border-[var(--primary)] transition-colors cursor-pointer"
        @click="appStore.openSearchModal"
      >
        <span class="flex items-center gap-2 text-xs">
          <Search :size="14" />
          <span>搜索工具...</span>
        </span>
        <kbd
          class="px-1.5 py-0.5 text-[10px] rounded bg-[var(--card-bg)] text-[var(--text-muted)] border border-[var(--border)]"
        >
          Ctrl+K
        </kbd>
      </button>
    </div>

    <!-- Primary nav -->
    <nav class="px-2 space-y-0.5">
      <button
        type="button"
        class="w-full h-8 px-2.5 flex items-center gap-2.5 rounded-md text-[13px] transition-colors cursor-pointer"
        :class="
          route.path === '/'
            ? 'bg-[var(--primary)] text-white font-medium'
            : 'text-[var(--text-primary)] hover:bg-[var(--sidebar-hover)]'
        "
        @click="navigateTo('/')"
      >
        <Home :size="15" />
        <span>全部工具</span>
      </button>

      <button
        type="button"
        class="w-full h-8 px-2.5 flex items-center justify-between rounded-md text-[13px] transition-colors cursor-pointer"
        :class="
          route.path === '/favorites'
            ? 'bg-[var(--primary)] text-white font-medium'
            : 'text-[var(--text-primary)] hover:bg-[var(--sidebar-hover)]'
        "
        @click="navigateTo('/favorites')"
      >
        <span class="flex items-center gap-2.5">
          <Star :size="15" />
          <span>我的收藏</span>
        </span>
        <span
          v-if="appStore.favoriteTools.length > 0"
          class="text-[11px] px-1.5 rounded-full"
          :class="
            route.path === '/favorites'
              ? 'bg-white/20 text-white'
              : 'bg-[var(--card-bg)] text-[var(--text-secondary)]'
          "
        >
          {{ appStore.favoriteTools.length }}
        </span>
      </button>

      <button
        type="button"
        class="w-full h-8 px-2.5 flex items-center justify-between rounded-md text-[13px] transition-colors cursor-pointer"
        :class="
          route.path === '/recent'
            ? 'bg-[var(--primary)] text-white font-medium'
            : 'text-[var(--text-primary)] hover:bg-[var(--sidebar-hover)]'
        "
        @click="navigateTo('/recent')"
      >
        <span class="flex items-center gap-2.5">
          <History :size="15" />
          <span>最近使用</span>
        </span>
        <span
          v-if="appStore.recentTools.length > 0"
          class="text-[11px] px-1.5 rounded-full"
          :class="
            route.path === '/recent'
              ? 'bg-white/20 text-white'
              : 'bg-[var(--card-bg)] text-[var(--text-secondary)]'
          "
        >
          {{ appStore.recentTools.length }}
        </span>
      </button>
    </nav>

    <div class="my-2 mx-3 border-t border-[var(--border)]" />

    <!-- Scrollable categories -->
    <div class="flex-1 overflow-y-auto px-2 pb-2 space-y-1">
      <div v-for="category in toolCategories" :key="category.id">
        <button
          type="button"
          class="w-full h-7 px-2 flex items-center gap-1.5 rounded text-xs font-medium text-[var(--text-secondary)] hover:text-[var(--text-primary)] hover:bg-[var(--sidebar-hover)] transition-colors cursor-pointer"
          @click="toggleCategory(category.id)"
        >
          <ChevronDown v-if="expandedCategories[category.id]" :size="14" class="shrink-0" />
          <ChevronRight v-else :size="14" class="shrink-0" />
          <LucideIcon :name="category.icon" :size="14" class="shrink-0" />
          <span class="truncate">{{ category.name }}</span>
        </button>

        <div
          v-show="expandedCategories[category.id]"
          class="mt-0.5 pl-4 space-y-0.5"
        >
          <button
            v-for="tool in getToolsByCategory(category.id)"
            :key="tool.id"
            type="button"
            class="w-full h-7 px-2.5 flex items-center justify-between rounded-md text-[12.5px] transition-colors cursor-pointer"
            :class="
              route.path === tool.route
                ? 'bg-[var(--primary)] text-white font-medium'
                : 'text-[var(--text-primary)] hover:bg-[var(--sidebar-hover)]'
            "
            @click="navigateTo(tool.route)"
          >
            <span class="flex items-center gap-2 min-w-0">
              <LucideIcon :name="tool.icon" :size="14" class="shrink-0" />
              <span class="truncate">{{ tool.name }}</span>
            </span>
            <Star
              v-if="appStore.isFavorite(tool.id)"
              :size="11"
              class="shrink-0 ml-1"
              :class="route.path === tool.route ? 'text-white fill-white' : 'text-[var(--warning)] fill-[var(--warning)]'"
            />
          </button>
        </div>
      </div>
    </div>

    <!-- Bottom settings -->
    <div class="p-2 border-t border-[var(--border)]">
      <button
        type="button"
        class="w-full h-8 px-2.5 flex items-center gap-2.5 rounded-md text-[13px] transition-colors cursor-pointer"
        :class="
          route.path === '/settings'
            ? 'bg-[var(--primary)] text-white font-medium'
            : 'text-[var(--text-primary)] hover:bg-[var(--sidebar-hover)]'
        "
        @click="navigateTo('/settings')"
      >
        <Settings :size="15" />
        <span>设置</span>
      </button>
    </div>
  </aside>
</template>
