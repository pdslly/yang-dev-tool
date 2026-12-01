<script setup lang="ts">
import { ref } from "vue";
import { Sparkles, Minimize2, CheckCircle2, FileJson } from "lucide-vue-next";
import ToolPage from "@/components/tool/ToolPage.vue";
import SplitPane from "@/components/tool/SplitPane.vue";
import CodeEditor from "@/components/tool/CodeEditor.vue";
import CopyButton from "@/components/tool/CopyButton.vue";
import ClearButton from "@/components/tool/ClearButton.vue";
import ErrorMessage from "@/components/tool/ErrorMessage.vue";

const input = ref("");
const output = ref("");
const indent = ref(2);
const sortKeys = ref(false);
const errorMsg = ref("");
const statusMsg = ref("");

const jsonBinding = () => (window as any)?.go?.formatter?.JSONService;

const SAMPLE_JSON = `{
  "app": "阳哥开发工具箱",
  "version": "1.0.0",
  "features": ["JSON Formatter", "Port Manager", "JWT Decoder"],
  "config": {
    "theme": "dark",
    "localOnly": true,
    "port": 8080
  }
}`;

async function handleFormat() {
  errorMsg.value = "";
  statusMsg.value = "";
  const svc = jsonBinding();
  try {
    if (svc) {
      output.value = await svc.Format(
        input.value,
        indent.value,
        sortKeys.value,
      );
    } else {
      const parsed = JSON.parse(input.value);
      output.value = JSON.stringify(parsed, null, indent.value);
    }
    if (output.value) statusMsg.value = "格式化成功";
  } catch (e: any) {
    errorMsg.value = String(e?.message || e);
  }
}

async function handleMinify() {
  errorMsg.value = "";
  statusMsg.value = "";
  const svc = jsonBinding();
  try {
    if (svc) {
      output.value = await svc.Minify(input.value);
    } else {
      output.value = JSON.stringify(JSON.parse(input.value));
    }
    if (output.value) statusMsg.value = "压缩成功";
  } catch (e: any) {
    errorMsg.value = String(e?.message || e);
  }
}

async function handleValidate() {
  errorMsg.value = "";
  statusMsg.value = "";
  const svc = jsonBinding();
  try {
    if (svc) {
      statusMsg.value = await svc.Validate(input.value);
    } else {
      JSON.parse(input.value);
      statusMsg.value = "JSON 语法校验通过";
    }
  } catch (e: any) {
    errorMsg.value = String(e?.message || e);
  }
}

function loadSample() {
  input.value = SAMPLE_JSON;
  handleFormat();
}

function handleClear() {
  input.value = "";
  output.value = "";
  errorMsg.value = "";
  statusMsg.value = "";
}
</script>

<template>
  <ToolPage>
    <template #toolbar>
      <button
        type="button"
        class="h-8 px-3 rounded-md bg-[var(--primary)] hover:bg-[var(--primary-hover)] text-white text-xs font-medium flex items-center gap-1.5 cursor-pointer"
        @click="handleFormat"
      >
        <Sparkles :size="14" />
        <span>格式化</span>
      </button>
      <button
        type="button"
        class="h-8 px-3 rounded-md bg-[var(--card-bg)] hover:bg-[var(--card-hover-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] flex items-center gap-1.5 cursor-pointer"
        @click="handleMinify"
      >
        <Minimize2 :size="14" />
        <span>压缩</span>
      </button>
      <button
        type="button"
        class="h-8 px-3 rounded-md bg-[var(--card-bg)] hover:bg-[var(--card-hover-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] flex items-center gap-1.5 cursor-pointer"
        @click="handleValidate"
      >
        <CheckCircle2 :size="14" />
        <span>校验</span>
      </button>
      <button
        type="button"
        class="h-8 px-3 rounded-md bg-[var(--card-bg)] hover:bg-[var(--card-hover-bg)] border border-[var(--border)] text-xs text-[var(--text-secondary)] hover:text-[var(--text-primary)] flex items-center gap-1.5 cursor-pointer"
        @click="loadSample"
      >
        <FileJson :size="14" />
        <span>示例</span>
      </button>

      <div class="h-5 w-px bg-[var(--border)] mx-1" />

      <label
        class="flex items-center gap-1.5 text-xs text-[var(--text-secondary)]"
      >
        <span>缩进:</span>
        <select
          v-model.number="indent"
          class="h-7 px-2 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] outline-none"
        >
          <option :value="2">2 空格</option>
          <option :value="4">4 空格</option>
        </select>
      </label>

      <label
        class="flex items-center gap-1.5 text-xs text-[var(--text-secondary)] cursor-pointer ml-1"
      >
        <input
          v-model="sortKeys"
          type="checkbox"
          class="accent-[var(--primary)]"
        />
        <span>按 Key 排序</span>
      </label>

      <span v-if="statusMsg" class="text-xs text-[var(--success)] ml-2">{{
        statusMsg
      }}</span>
    </template>

    <ErrorMessage v-if="errorMsg" :message="errorMsg" class="mb-3" />

    <SplitPane>
      <template #left>
        <div class="flex items-center justify-between mb-1.5">
          <span class="text-xs font-medium text-[var(--text-secondary)]"
            >输入 JSON</span
          >
          <ClearButton :disabled="!input && !output" @click="handleClear" />
        </div>
        <div class="flex-1 min-h-0">
          <CodeEditor
            v-model="input"
            language="json"
            placeholder="在此粘贴或输入 JSON 数据..."
          />
        </div>
      </template>

      <template #right>
        <div class="flex items-center justify-between mb-1.5">
          <span class="text-xs font-medium text-[var(--text-secondary)]"
            >输出结果</span
          >
          <CopyButton :text="output" />
        </div>
        <div class="flex-1 min-h-0">
          <CodeEditor
            v-model="output"
            language="json"
            readonly
            placeholder="格式化或压缩后的结果将显示在这里..."
          />
        </div>
      </template>
    </SplitPane>
  </ToolPage>
</template>
