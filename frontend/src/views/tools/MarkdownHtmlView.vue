<script setup lang="ts">
import { ref, computed } from "vue";
import { Eye, Code2, Download, Sparkles } from "lucide-vue-next";
import ToolPage from "@/components/tool/ToolPage.vue";
import SplitPane from "@/components/tool/SplitPane.vue";
import CodeEditor from "@/components/tool/CodeEditor.vue";
import CopyButton from "@/components/tool/CopyButton.vue";
import ClearButton from "@/components/tool/ClearButton.vue";
import EmptyState from "@/components/tool/EmptyState.vue";
import { renderMarkdownToHtml, SAMPLE_MARKDOWN } from "@/utils/markdown";

const input = ref("");
const viewMode = ref<"preview" | "source">("preview");
const gfm = ref(true);
const breaks = ref(true);
const fullDocument = ref(false);
const saveNotice = ref("");

const previewHtml = computed(() =>
  renderMarkdownToHtml(input.value, {
    gfm: gfm.value,
    breaks: breaks.value,
    fullDocument: false,
  })
);

const outputHtml = computed(() =>
  renderMarkdownToHtml(input.value, {
    gfm: gfm.value,
    breaks: breaks.value,
    fullDocument: fullDocument.value,
  })
);

const lineCount = computed(() =>
  input.value ? input.value.split("\n").length : 0
);

function loadSample() {
  input.value = SAMPLE_MARKDOWN;
  saveNotice.value = "";
}

function clearAll() {
  input.value = "";
  saveNotice.value = "";
}

function downloadInBrowser(content: string, filename: string) {
  const blob = new Blob([content], { type: "text/html;charset=utf-8" });
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = filename;
  a.click();
  URL.revokeObjectURL(url);
}

async function exportHtml() {
  if (!outputHtml.value) return;
  saveNotice.value = "";

  const fileService = (window as any)?.go?.file?.FileService;
  if (fileService?.SaveExportFile) {
    try {
      const savedPath = await fileService.SaveExportFile(
        outputHtml.value,
        "markdown-export.html",
        "html"
      );
      if (savedPath) {
        saveNotice.value = `已导出至 ${savedPath}`;
      }
      return;
    } catch {
      // Fall back to browser download if native dialog is unavailable
    }
  }
  downloadInBrowser(outputHtml.value, "markdown-export.html");
}
</script>

<template>
  <ToolPage>
    <template #toolbar>
      <button
        type="button"
        class="h-8 px-3 rounded-md bg-[var(--primary)] hover:bg-[var(--primary-hover)] text-white text-xs font-medium flex items-center gap-1.5 cursor-pointer"
        @click="loadSample"
      >
        <Sparkles :size="13" />
        <span>加载示例</span>
      </button>

      <button
        type="button"
        :disabled="!outputHtml"
        class="h-8 px-3 rounded-md bg-[var(--card-bg)] hover:bg-[var(--card-hover-bg)] disabled:opacity-50 border border-[var(--border)] text-xs text-[var(--text-primary)] font-medium flex items-center gap-1.5 cursor-pointer"
        @click="exportHtml"
      >
        <Download :size="13" />
        <span>导出 HTML</span>
      </button>

      <label
        class="flex items-center gap-1.5 text-xs text-[var(--text-secondary)] ml-2 cursor-pointer select-none"
      >
        <input v-model="gfm" type="checkbox" class="accent-[var(--primary)]" />
        <span>GFM 语法</span>
      </label>

      <label
        class="flex items-center gap-1.5 text-xs text-[var(--text-secondary)] cursor-pointer select-none"
      >
        <input v-model="breaks" type="checkbox" class="accent-[var(--primary)]" />
        <span>单回车换行</span>
      </label>

      <label
        class="flex items-center gap-1.5 text-xs text-[var(--text-secondary)] cursor-pointer select-none"
      >
        <input
          v-model="fullDocument"
          type="checkbox"
          class="accent-[var(--primary)]"
        />
        <span>完整 HTML 文档</span>
      </label>

      <div class="ml-auto flex items-center gap-1 bg-[var(--card-bg)] p-0.5 rounded-md border border-[var(--border)]">
        <button
          type="button"
          class="h-7 px-2.5 rounded text-xs font-medium flex items-center gap-1.5 cursor-pointer transition-colors"
          :class="
            viewMode === 'preview'
              ? 'bg-[var(--primary)] text-white'
              : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)]'
          "
          @click="viewMode = 'preview'"
        >
          <Eye :size="13" />
          <span>渲染预览</span>
        </button>
        <button
          type="button"
          class="h-7 px-2.5 rounded text-xs font-medium flex items-center gap-1.5 cursor-pointer transition-colors"
          :class="
            viewMode === 'source'
              ? 'bg-[var(--primary)] text-white'
              : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)]'
          "
          @click="viewMode = 'source'"
        >
          <Code2 :size="13" />
          <span>HTML 源码</span>
        </button>
      </div>
    </template>

    <div
      v-if="saveNotice"
      class="mb-3 px-3 py-2 rounded-md border border-[var(--success)]/40 bg-[var(--success)]/10 text-[var(--success)] text-xs break-all"
    >
      {{ saveNotice }}
    </div>

    <SplitPane>
      <template #left>
        <div class="flex items-center justify-between mb-1.5">
          <span class="text-xs font-medium text-[var(--text-secondary)]">
            Markdown 输入（{{ lineCount }} 行 / {{ input.length }} 字符）
          </span>
          <ClearButton :disabled="!input" @click="clearAll" />
        </div>
        <div class="flex-1 min-h-0">
          <CodeEditor
            v-model="input"
            language="plain"
            placeholder="在此输入或粘贴 Markdown 内容..."
          />
        </div>
      </template>

      <template #right>
        <div class="flex items-center justify-between mb-1.5">
          <span class="text-xs font-medium text-[var(--text-secondary)]">
            {{
              viewMode === "preview"
                ? "HTML 实时预览"
                : fullDocument
                  ? "HTML 源码（完整文档）"
                  : "HTML 源码（片段）"
            }}
          </span>
          <CopyButton :text="outputHtml" label="复制 HTML" />
        </div>

        <div class="flex-1 min-h-0 flex flex-col">
          <div
            v-if="viewMode === 'preview'"
            class="flex-1 min-h-0 overflow-y-auto rounded-md border border-[var(--border)] bg-[var(--input-bg)] p-4"
          >
            <div
              v-if="previewHtml"
              class="markdown-preview selectable"
              v-html="previewHtml"
            />
            <EmptyState
              v-else
              icon="FileCode"
              title="暂无预览内容"
              description="在左侧输入 Markdown 文本，或点击上方「加载示例」查看渲染效果。"
            />
          </div>

          <CodeEditor
            v-else
            :model-value="outputHtml"
            language="xml"
            readonly
            placeholder="转换后的 HTML 源码将显示在这里..."
          />
        </div>
      </template>
    </SplitPane>
  </ToolPage>
</template>

<style scoped>
.markdown-preview {
  color: var(--text-primary);
  font-size: 0.875rem;
  line-height: 1.7;
  word-break: break-word;
}

.markdown-preview :deep(h1),
.markdown-preview :deep(h2),
.markdown-preview :deep(h3),
.markdown-preview :deep(h4) {
  color: var(--text-primary);
  font-weight: 600;
  margin-top: 1.25em;
  margin-bottom: 0.5em;
  line-height: 1.35;
}

.markdown-preview :deep(h1:first-child),
.markdown-preview :deep(h2:first-child),
.markdown-preview :deep(h3:first-child) {
  margin-top: 0;
}

.markdown-preview :deep(h1) {
  font-size: 1.5rem;
  padding-bottom: 0.3em;
  border-bottom: 1px solid var(--border);
}

.markdown-preview :deep(h2) {
  font-size: 1.25rem;
  padding-bottom: 0.25em;
  border-bottom: 1px solid var(--border);
}

.markdown-preview :deep(h3) {
  font-size: 1.075rem;
}

.markdown-preview :deep(p) {
  margin: 0.65em 0;
}

.markdown-preview :deep(a) {
  color: var(--primary);
  text-decoration: underline;
}

.markdown-preview :deep(ul),
.markdown-preview :deep(ol) {
  margin: 0.65em 0;
  padding-left: 1.5em;
}

.markdown-preview :deep(ul) {
  list-style-type: disc;
}

.markdown-preview :deep(ol) {
  list-style-type: decimal;
}

.markdown-preview :deep(li) {
  margin: 0.25em 0;
}

.markdown-preview :deep(blockquote) {
  margin: 0.85em 0;
  padding: 0.25em 0.9em;
  color: var(--text-secondary);
  border-left: 3px solid var(--primary);
  background: var(--card-bg);
  border-radius: 0 4px 4px 0;
}

.markdown-preview :deep(code) {
  font-family: "Cascadia Code", "JetBrains Mono", Consolas, monospace;
  font-size: 0.825em;
  background: var(--card-bg);
  border: 1px solid var(--border);
  padding: 0.1em 0.35em;
  border-radius: 4px;
}

.markdown-preview :deep(pre) {
  margin: 0.85em 0;
  padding: 0.85rem 1rem;
  background: var(--card-bg);
  border: 1px solid var(--border);
  border-radius: 6px;
  overflow-x: auto;
}

.markdown-preview :deep(pre code) {
  background: transparent;
  border: none;
  padding: 0;
  font-size: 0.825rem;
}

.markdown-preview :deep(table) {
  width: 100%;
  border-collapse: collapse;
  margin: 0.85em 0;
  font-size: 0.825rem;
}

.markdown-preview :deep(th),
.markdown-preview :deep(td) {
  border: 1px solid var(--border);
  padding: 0.45em 0.75em;
}

.markdown-preview :deep(th) {
  background: var(--card-bg);
  font-weight: 600;
}

.markdown-preview :deep(hr) {
  border: none;
  border-top: 1px solid var(--border);
  margin: 1.25em 0;
}

.markdown-preview :deep(img) {
  max-width: 100%;
  border-radius: 6px;
}
</style>
