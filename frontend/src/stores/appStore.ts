import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { toolRegistry, type ToolDefinition } from '@/registry/tools'

// Access Wails Go bindings safely (works both in Wails desktop and browser dev mode)
function getStorageBinding(): any {
  return (window as any)?.go?.storage?.Service ?? null
}

export const useAppStore = defineStore('app', () => {
  const favorites = ref<string[]>([])
  const recentToolIds = ref<string[]>([])
  const settings = ref<Record<string, string>>({
    theme: 'dark',
    enableHistory: 'true',
    defaultIndent: '2',
    fontSize: '16',
  })

  const sidebarCollapsed = ref(false)
  const searchModalOpen = ref(false)
  const initialized = ref(false)

  const favoriteTools = computed<ToolDefinition[]>(() =>
    favorites.value
      .map((id) => toolRegistry.find((t) => t.id === id))
      .filter((t): t is ToolDefinition => Boolean(t))
  )

  const recentTools = computed<ToolDefinition[]>(() =>
    recentToolIds.value
      .map((id) => toolRegistry.find((t) => t.id === id))
      .filter((t): t is ToolDefinition => Boolean(t))
  )

  function isFavorite(toolId: string): boolean {
    return favorites.value.includes(toolId)
  }

  function applyTheme(theme: string) {
    if (theme === 'light') {
      document.documentElement.setAttribute('data-theme', 'light')
    } else {
      document.documentElement.removeAttribute('data-theme')
    }
  }

  function applyFontSize(sizeStr: string) {
    const parsed = Number(sizeStr)
    const size = Number.isFinite(parsed) ? Math.min(20, Math.max(14, Math.round(parsed))) : 16
    document.documentElement.style.setProperty('--base-font-size', `${size}px`)
    document.documentElement.style.fontSize = `${size}px`
  }

  async function init() {
    if (initialized.value) return
    initialized.value = true

    const binding = getStorageBinding()
    if (binding) {
      try {
        const [favs, recents, cfg] = await Promise.all([
          binding.GetFavorites(),
          binding.GetRecentTools(20),
          binding.GetSettings(),
        ])
        favorites.value = Array.isArray(favs) ? favs : []
        recentToolIds.value = Array.isArray(recents) ? recents : []
        if (cfg && typeof cfg === 'object') {
          settings.value = { ...settings.value, ...cfg }
        }
      } catch (e) {
        console.error('Failed to load storage from Go backend:', e)
      }
    } else {
      try {
        favorites.value = JSON.parse(localStorage.getItem('devbox_favorites') || '[]')
        recentToolIds.value = JSON.parse(localStorage.getItem('devbox_recents') || '[]')
        const savedCfg = localStorage.getItem('devbox_settings')
        if (savedCfg) {
          settings.value = { ...settings.value, ...JSON.parse(savedCfg) }
        }
      } catch {
        // ignore parse errors
      }
    }

    applyTheme(settings.value.theme || 'dark')
    applyFontSize(settings.value.fontSize || '16')
  }

  async function toggleFavorite(toolId: string) {
    const binding = getStorageBinding()
    if (binding) {
      try {
        const added: boolean = await binding.ToggleFavorite(toolId)
        if (added) {
          favorites.value = [toolId, ...favorites.value.filter((id) => id !== toolId)]
        } else {
          favorites.value = favorites.value.filter((id) => id !== toolId)
        }
        return
      } catch (e) {
        console.error('ToggleFavorite error:', e)
      }
    }
    if (favorites.value.includes(toolId)) {
      favorites.value = favorites.value.filter((id) => id !== toolId)
    } else {
      favorites.value = [toolId, ...favorites.value]
    }
    localStorage.setItem('devbox_favorites', JSON.stringify(favorites.value))
  }

  async function recordRecentTool(toolId: string) {
    recentToolIds.value = [toolId, ...recentToolIds.value.filter((id) => id !== toolId)].slice(0, 20)
    const binding = getStorageBinding()
    if (binding) {
      try {
        await binding.RecordRecentTool(toolId)
        return
      } catch (e) {
        console.error('RecordRecentTool error:', e)
      }
    }
    localStorage.setItem('devbox_recents', JSON.stringify(recentToolIds.value))
  }

  async function clearRecentTools() {
    recentToolIds.value = []
    const binding = getStorageBinding()
    if (binding) {
      try {
        await binding.ClearRecentTools()
        return
      } catch (e) {
        console.error('ClearRecentTools error:', e)
      }
    }
    localStorage.removeItem('devbox_recents')
  }

  async function setSetting(key: string, value: string) {
    settings.value[key] = value
    if (key === 'theme') {
      applyTheme(value)
    } else if (key === 'fontSize') {
      applyFontSize(value)
    }
    const binding = getStorageBinding()
    if (binding) {
      try {
        await binding.SetSetting(key, value)
        return
      } catch (e) {
        console.error('SetSetting error:', e)
      }
    }
    localStorage.setItem('devbox_settings', JSON.stringify(settings.value))
  }

  async function clearAllHistory() {
    const binding = getStorageBinding()
    if (binding) {
      try {
        await binding.ClearHistory('')
      } catch (e) {
        console.error('ClearHistory error:', e)
      }
    }
  }

  function toggleSidebar() {
    sidebarCollapsed.value = !sidebarCollapsed.value
  }

  function openSearchModal() {
    searchModalOpen.value = true
  }

  function closeSearchModal() {
    searchModalOpen.value = false
  }

  return {
    favorites,
    recentToolIds,
    settings,
    sidebarCollapsed,
    searchModalOpen,
    favoriteTools,
    recentTools,
    isFavorite,
    init,
    toggleFavorite,
    recordRecentTool,
    clearRecentTools,
    setSetting,
    clearAllHistory,
    toggleSidebar,
    openSearchModal,
    closeSearchModal,
  }
})
