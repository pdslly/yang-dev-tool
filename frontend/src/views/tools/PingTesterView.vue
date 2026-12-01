<script setup lang="ts">
import { ref } from "vue";
import { Play } from "lucide-vue-next";
import ToolPage from "@/components/tool/ToolPage.vue";
import ErrorMessage from "@/components/tool/ErrorMessage.vue";

const host = ref("127.0.0.1");
const count = ref(4);
const loading = ref(false);
const output = ref("");
const success = ref<boolean | null>(null);
const latencyMs = ref(0);
const errorMsg = ref("");

const netBinding = () => (window as any)?.go?.network?.NetworkService;

async function runPing() {
  errorMsg.value = "";
  const svc = netBinding();
  if (!svc) {
    errorMsg.value = "需要在 Wails 桌面环境中运行以执行本地 Ping";
    return;
  }
  loading.value = true;
  try {
    const res = await svc.PingHost(host.value, count.value);
    output.value = res.output;
    success.value = res.success;
    latencyMs.value = res.latencyMs;
  } catch (e: any) {
    errorMsg.value = String(e?.message || e);
  } finally {
    loading.value = false;
  }
}
</script>

<template>
  <ToolPage>
    <template #toolbar>
      <input
        v-model="host"
        type="text"
        placeholder="输入主机名或 IP（如 1.1.1.1 或 example.com）"
        class="h-8 px-3 w-72 rounded-md bg-[var(--input-bg)] border border-[var(--border)] font-mono text-xs text-[var(--text-primary)] outline-none focus:border-[var(--primary)]"
        @keyup.enter="runPing"
      />
      <label
        class="flex items-center gap-1.5 text-xs text-[var(--text-secondary)]"
      >
        <span>次数:</span>
        <input
          v-model.number="count"
          type="number"
          min="1"
          max="10"
          class="w-14 h-8 px-2 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] outline-none"
        />
      </label>
      <button
        type="button"
        :disabled="loading"
        class="h-8 px-4 rounded-md bg-[var(--primary)] hover:bg-[var(--primary-hover)] disabled:opacity-50 text-white text-xs font-medium flex items-center gap-1.5 cursor-pointer"
        @click="runPing"
      >
        <Play :size="13" />
        <span>{{ loading ? "测试中..." : "开始 Ping" }}</span>
      </button>

      <span
        v-if="success !== null"
        class="text-xs ml-2"
        :class="success ? 'text-[var(--success)]' : 'text-[var(--danger)]'"
      >
        {{ success ? `连通正常 (总耗时 ${latencyMs} ms)` : "请求超时或不可达" }}
      </span>
    </template>

    <ErrorMessage v-if="errorMsg" :message="errorMsg" class="mb-3" />

    <pre
      class="flex-1 p-4 rounded-md bg-[var(--input-bg)] border border-[var(--border)] font-mono text-xs text-[var(--text-primary)] overflow-auto whitespace-pre-wrap selectable"
      >{{ output || "点击“开始 Ping”查看实时输出..." }}</pre
    >
  </ToolPage>
</template>
