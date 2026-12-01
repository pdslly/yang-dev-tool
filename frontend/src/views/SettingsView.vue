<script setup lang="ts">
import { ref, onMounted } from "vue";
import { useAppStore } from "@/stores/appStore";

const appStore = useAppStore();
const appInfo = ref<Record<string, string>>({
  name: "阳哥开发工具箱",
  version: "1.0.0",
  os: "windows",
  arch: "amd64",
});
const clearedMsg = ref("");

onMounted(async () => {
  const fn = (window as any)?.go?.main?.App?.GetAppInfo;
  if (typeof fn === "function") {
    try {
      appInfo.value = await fn();
    } catch {
      // ignore
    }
  }
});

async function handleClearHistory() {
  await appStore.clearAllHistory();
  clearedMsg.value = "已清理所有本地历史记录";
  setTimeout(() => (clearedMsg.value = ""), 2500);
}
</script>

<template>
  <div class="h-full overflow-y-auto p-6 max-w-3xl">
    <div class="mb-6">
      <h1 class="text-xl font-semibold text-[var(--text-primary)]">设置</h1>
      <p class="text-xs text-[var(--text-secondary)] mt-0.5">
        配置外观主题、本地历史记录与快捷键说明
      </p>
    </div>

    <div class="space-y-4">
      <!-- Theme -->
      <section
        class="p-4 rounded-lg bg-[var(--card-bg)] border border-[var(--border)]"
      >
        <div class="flex items-center justify-between">
          <div>
            <h2 class="text-sm font-medium text-[var(--text-primary)]">
              界面主题
            </h2>
            <p class="text-xs text-[var(--text-secondary)] mt-0.5">
              默认采用低饱和度深色开发者主题
            </p>
          </div>
          <select
            :value="appStore.settings.theme || 'dark'"
            class="h-8 px-2.5 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] outline-none"
            @change="
              appStore.setSetting(
                'theme',
                ($event.target as HTMLSelectElement).value,
              )
            "
          >
            <option value="dark">深色主题 (Dark)</option>
            <option value="light">浅色主题 (Light)</option>
          </select>
        </div>
      </section>

      <!-- Font Size -->
      <section class="p-4 rounded-lg bg-[var(--card-bg)] border border-[var(--border)]">
        <div class="flex items-center justify-between gap-4">
          <div>
            <h2 class="text-sm font-medium text-[var(--text-primary)]">页面字体大小</h2>
            <p class="text-xs text-[var(--text-secondary)] mt-0.5">
              选择全局界面与代码编辑器基准字号（默认 16px）
            </p>
          </div>
          <select
            :value="appStore.settings.fontSize || '16'"
            class="h-8 px-2.5 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] outline-none"
            @change="appStore.setSetting('fontSize', ($event.target as HTMLSelectElement).value)"
          >
            <option value="14">14px（偏小）</option>
            <option value="15">15px（紧凑）</option>
            <option value="16">16px（默认）</option>
            <option value="17">17px（适中）</option>
            <option value="18">18px（偏大）</option>
            <option value="19">19px（大号）</option>
            <option value="20">20px（超大）</option>
          </select>
        </div>
      </section>

      <!-- History -->
      <section
        class="p-4 rounded-lg bg-[var(--card-bg)] border border-[var(--border)] space-y-3"
      >
        <div class="flex items-center justify-between">
          <div>
            <h2 class="text-sm font-medium text-[var(--text-primary)]">
              本地历史记录
            </h2>
            <p class="text-xs text-[var(--text-secondary)] mt-0.5">
              仅保存在本地 SQLite 数据库，绝不上传至任何服务器
            </p>
          </div>
          <label
            class="flex items-center gap-2 text-xs text-[var(--text-primary)] cursor-pointer"
          >
            <input
              type="checkbox"
              :checked="appStore.settings.enableHistory !== 'false'"
              class="accent-[var(--primary)]"
              @change="
                appStore.setSetting(
                  'enableHistory',
                  ($event.target as HTMLInputElement).checked
                    ? 'true'
                    : 'false',
                )
              "
            />
            <span>启用历史记录</span>
          </label>
        </div>

        <div
          class="pt-2 border-t border-[var(--border)] flex items-center justify-between"
        >
          <span class="text-xs text-[var(--success)]">{{ clearedMsg }}</span>
          <button
            type="button"
            class="h-7 px-3 rounded border border-[var(--danger)]/50 text-xs text-[var(--danger)] hover:bg-[var(--danger)]/10 cursor-pointer"
            @click="handleClearHistory"
          >
            清理历史记录
          </button>
        </div>
      </section>

      <!-- Shortcuts -->
      <section
        class="p-4 rounded-lg bg-[var(--card-bg)] border border-[var(--border)]"
      >
        <h2 class="text-sm font-medium text-[var(--text-primary)] mb-3">
          全局快捷键
        </h2>
        <div class="grid grid-cols-2 gap-2 text-xs">
          <div class="flex items-center justify-between py-1">
            <span class="text-[var(--text-secondary)]">全局搜索</span>
            <kbd
              class="px-2 py-0.5 rounded bg-[var(--app-bg)] border border-[var(--border)]"
              >Ctrl + K</kbd
            >
          </div>
          <div class="flex items-center justify-between py-1">
            <span class="text-[var(--text-secondary)]">收藏当前工具</span>
            <kbd
              class="px-2 py-0.5 rounded bg-[var(--app-bg)] border border-[var(--border)]"
              >Ctrl + D</kbd
            >
          </div>
          <div class="flex items-center justify-between py-1">
            <span class="text-[var(--text-secondary)]">打开设置</span>
            <kbd
              class="px-2 py-0.5 rounded bg-[var(--app-bg)] border border-[var(--border)]"
              >Ctrl + ,</kbd
            >
          </div>
          <div class="flex items-center justify-between py-1">
            <span class="text-[var(--text-secondary)]">关闭弹窗</span>
            <kbd
              class="px-2 py-0.5 rounded bg-[var(--app-bg)] border border-[var(--border)]"
              >Esc</kbd
            >
          </div>
        </div>
      </section>

      <!-- About -->
      <section
        class="p-4 rounded-lg bg-[var(--card-bg)] border border-[var(--border)]"
      >
        <h2 class="text-sm font-medium text-[var(--text-primary)] mb-2">
          关于
        </h2>
        <div class="text-xs text-[var(--text-secondary)] space-y-1">
          <p>版本: v{{ appInfo.version }}</p>
          <p>运行环境: {{ appInfo.os }} / {{ appInfo.arch }}</p>
        </div>
      </section>
    </div>
  </div>
</template>
