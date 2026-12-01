<script setup lang="ts">
import { ref, onMounted } from "vue";
import { Menu, Minus, Square, Copy, X, Code2 } from "lucide-vue-next";
import { useAppStore } from "@/stores/appStore";
import {
  windowMinimise,
  windowToggleMaximise,
  windowClose,
  windowIsMaximised,
} from "@/utils/wails";

const appStore = useAppStore();
const isMaximised = ref(false);

async function handleToggleMaximise() {
  windowToggleMaximise();
  setTimeout(async () => {
    isMaximised.value = await windowIsMaximised();
  }, 80);
}

onMounted(async () => {
  isMaximised.value = await windowIsMaximised();
});
</script>

<template>
  <header
    class="wails-drag h-9 shrink-0 flex items-center justify-between px-2 select-none border-b border-[var(--border)] bg-[var(--titlebar-bg)]"
    @dblclick="handleToggleMaximise"
  >
    <div class="wails-no-drag flex items-center gap-2">
      <button
        type="button"
        title="折叠/展开侧边栏"
        class="h-7 w-7 flex items-center justify-center rounded hover:bg-[var(--sidebar-hover)] text-[var(--text-secondary)] hover:text-[var(--text-primary)] transition-colors cursor-pointer"
        @click="appStore.toggleSidebar"
      >
        <Menu :size="16" />
      </button>
      <div class="flex items-center gap-2 pl-1">
        <div
          class="w-5 h-5 rounded flex items-center justify-center bg-[var(--primary)] text-white"
        >
          <Code2 :size="13" />
        </div>
        <span
          class="text-[13px] font-semibold tracking-wide text-[var(--text-primary)]"
        >
          阳哥开发工具箱
        </span>
      </div>
    </div>

    <div class="wails-no-drag flex items-center h-full">
      <button
        type="button"
        title="最小化"
        class="h-full w-11 flex items-center justify-center text-[var(--text-secondary)] hover:bg-[var(--sidebar-hover)] hover:text-[var(--text-primary)] transition-colors cursor-pointer"
        @click="windowMinimise"
      >
        <Minus :size="14" />
      </button>
      <button
        type="button"
        :title="isMaximised ? '还原' : '最大化'"
        class="h-full w-11 flex items-center justify-center text-[var(--text-secondary)] hover:bg-[var(--sidebar-hover)] hover:text-[var(--text-primary)] transition-colors cursor-pointer"
        @click="handleToggleMaximise"
      >
        <Copy v-if="isMaximised" :size="12" />
        <Square v-else :size="12" />
      </button>
      <button
        type="button"
        title="关闭"
        class="h-full w-11 flex items-center justify-center text-[var(--text-secondary)] hover:bg-[#c42b1c] hover:text-white transition-colors cursor-pointer"
        @click="windowClose"
      >
        <X :size="15" />
      </button>
    </div>
  </header>
</template>
