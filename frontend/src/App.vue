<script setup lang="ts">
import { onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAppStore } from '@/stores/appStore'
import TitleBar from '@/components/TitleBar.vue'
import Sidebar from '@/components/Sidebar.vue'
import GlobalSearchModal from '@/components/GlobalSearchModal.vue'

const route = useRoute()
const router = useRouter()
const appStore = useAppStore()

function handleGlobalKeydown(e: KeyboardEvent) {
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
    e.preventDefault()
    if (appStore.searchModalOpen) {
      appStore.closeSearchModal()
    } else {
      appStore.openSearchModal()
    }
    return
  }

  if ((e.ctrlKey || e.metaKey) && e.key === ',') {
    e.preventDefault()
    router.push('/settings')
    return
  }

  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'd') {
    const toolId = route.meta.toolId as string | undefined
    if (toolId) {
      e.preventDefault()
      appStore.toggleFavorite(toolId)
    }
  }
}

onMounted(() => {
  appStore.init()
  window.addEventListener('keydown', handleGlobalKeydown)
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleGlobalKeydown)
})
</script>

<template>
  <div class="h-screen w-screen flex flex-col overflow-hidden bg-[var(--app-bg)] text-[var(--text-primary)]">
    <TitleBar />
    <div class="flex-1 min-h-0 flex overflow-hidden">
      <Sidebar />
      <main class="flex-1 min-w-0 h-full overflow-hidden bg-[var(--content-bg)]">
        <router-view />
      </main>
    </div>
    <GlobalSearchModal />
  </div>
</template>
