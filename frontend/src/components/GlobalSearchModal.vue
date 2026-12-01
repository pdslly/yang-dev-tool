<script setup lang="ts">
import { ref, computed, watch, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { Search, X, CornerDownLeft } from 'lucide-vue-next'
import { searchTools, getCategoryById } from '@/registry/tools'
import { useAppStore } from '@/stores/appStore'
import LucideIcon from '@/components/LucideIcon.vue'

const router = useRouter()
const appStore = useAppStore()

const query = ref('')
const selectedIndex = ref(0)
const inputRef = ref<HTMLInputElement | null>(null)
const listRef = ref<HTMLDivElement | null>(null)

const results = computed(() => searchTools(query.value))

watch(
  () => appStore.searchModalOpen,
  async (open) => {
    if (open) {
      query.value = ''
      selectedIndex.value = 0
      await nextTick()
      inputRef.value?.focus()
    }
  }
)

watch(query, () => {
  selectedIndex.value = 0
})

function openSelected() {
  const tool = results.value[selectedIndex.value]
  if (tool) {
    appStore.closeSearchModal()
    router.push(tool.route)
  }
}

function handleKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') {
    e.preventDefault()
    appStore.closeSearchModal()
    return
  }
  if (e.key === 'ArrowDown') {
    e.preventDefault()
    if (results.value.length > 0) {
      selectedIndex.value = (selectedIndex.value + 1) % results.value.length
      scrollActiveIntoView()
    }
    return
  }
  if (e.key === 'ArrowUp') {
    e.preventDefault()
    if (results.value.length > 0) {
      selectedIndex.value =
        (selectedIndex.value - 1 + results.value.length) % results.value.length
      scrollActiveIntoView()
    }
    return
  }
  if (e.key === 'Enter') {
    e.preventDefault()
    openSelected()
  }
}

function scrollActiveIntoView() {
  nextTick(() => {
    const el = listRef.value?.children[selectedIndex.value] as HTMLElement | undefined
    el?.scrollIntoView({ block: 'nearest' })
  })
}

function escapeHtml(text: string): string {
  return text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
}

function highlightMatch(text: string): string {
  const q = query.value.trim()
  const safeText = escapeHtml(text)
  if (!q) return safeText
  const escapedQ = q.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
  const regex = new RegExp(`(${escapedQ})`, 'gi')
  return safeText.replace(
    regex,
    '<mark class="bg-[var(--primary)]/35 text-[var(--text-primary)] rounded px-0.5">$1</mark>'
  )
}
</script>

<template>
  <Teleport to="body">
    <div
      v-if="appStore.searchModalOpen"
      class="fixed inset-0 z-50 flex items-start justify-center pt-[12vh] bg-black/55"
      @mousedown.self="appStore.closeSearchModal"
      @keydown="handleKeydown"
    >
      <div
        class="w-full max-w-[600px] mx-4 rounded-lg bg-[var(--card-bg)] border border-[var(--border)] shadow-2xl overflow-hidden flex flex-col"
      >
        <!-- Search input -->
        <div class="flex items-center gap-2.5 px-4 h-12 border-b border-[var(--border)]">
          <Search :size="17" class="text-[var(--text-secondary)] shrink-0" />
          <input
            ref="inputRef"
            v-model="query"
            type="text"
            placeholder="搜索工具名称、描述、分类或关键词（支持中英文）..."
            class="flex-1 bg-transparent text-[14px] text-[var(--text-primary)] placeholder-[var(--text-muted)] outline-none"
          />
          <button
            v-if="query"
            type="button"
            class="p-1 rounded text-[var(--text-muted)] hover:text-[var(--text-primary)] cursor-pointer"
            @click="query = ''"
          >
            <X :size="15" />
          </button>
          <kbd
            class="px-1.5 py-0.5 text-[10px] rounded bg-[var(--app-bg)] text-[var(--text-muted)] border border-[var(--border)]"
          >
            ESC
          </kbd>
        </div>

        <!-- Results -->
        <div ref="listRef" class="max-h-[380px] overflow-y-auto p-2">
          <div
            v-if="results.length === 0"
            class="py-10 text-center text-sm text-[var(--text-muted)]"
          >
            未找到匹配 "{{ query }}" 的工具
          </div>

          <button
            v-for="(tool, idx) in results"
            :key="tool.id"
            type="button"
            class="w-full px-3 py-2.5 rounded-md flex items-center justify-between text-left transition-colors cursor-pointer"
            :class="
              idx === selectedIndex
                ? 'bg-[var(--primary)]/20 border border-[var(--primary)]/50'
                : 'border border-transparent hover:bg-[var(--card-hover-bg)]'
            "
            @mouseenter="selectedIndex = idx"
            @click="openSelected"
          >
            <div class="flex items-center gap-3 min-w-0">
              <div
                class="w-9 h-9 rounded-md bg-[var(--icon-bg)] flex items-center justify-center shrink-0 text-[var(--text-primary)]"
              >
                <LucideIcon :name="tool.icon" :size="18" />
              </div>
              <div class="min-w-0">
                <div class="flex items-center gap-2">
                  <span
                    class="text-[13.5px] font-medium text-[var(--text-primary)] truncate"
                    v-html="highlightMatch(tool.name)"
                  />
                  <span
                    class="text-[11px] px-1.5 py-0.5 rounded bg-[var(--app-bg)] text-[var(--text-secondary)] shrink-0"
                  >
                    {{ getCategoryById(tool.category)?.name }}
                  </span>
                </div>
                <p
                  class="text-xs text-[var(--text-secondary)] truncate mt-0.5"
                  v-html="highlightMatch(tool.description)"
                />
              </div>
            </div>

            <CornerDownLeft
              v-if="idx === selectedIndex"
              :size="14"
              class="text-[var(--primary)] shrink-0 ml-2"
            />
          </button>
        </div>

        <!-- Footer hints -->
        <div
          class="px-4 py-2 border-t border-[var(--border)] bg-[var(--app-bg)]/60 flex items-center justify-between text-[11px] text-[var(--text-muted)]"
        >
          <div class="flex items-center gap-4">
            <span>↑↓ 选择</span>
            <span>Enter 打开</span>
            <span>Esc 关闭</span>
          </div>
          <span>共 {{ results.length }} 个结果</span>
        </div>
      </div>
    </div>
  </Teleport>
</template>
