<script setup lang="ts">
import { ref, computed, watch } from "vue";
import {
  FolderOpen,
  RefreshCw,
  Download,
  XCircle,
  RotateCcw,
  Folder,
  FileText,
} from "lucide-vue-next";
import ToolPage from "@/components/tool/ToolPage.vue";
import CodeEditor from "@/components/tool/CodeEditor.vue";
import CopyButton from "@/components/tool/CopyButton.vue";
import ErrorMessage from "@/components/tool/ErrorMessage.vue";
import EmptyState from "@/components/tool/EmptyState.vue";
import {
  SelectDirectory,
  GenerateTree,
  CancelTreeScan,
  ExportText,
  ExportMarkdown,
  ExportJSON,
  SaveExportFile,
} from "../../../wailsjs/go/file/FileService";
import { file as fileModels } from "../../../wailsjs/go/models";

type OutputFormat = "txt" | "markdown" | "json";

const DEFAULT_EXCLUDE_DIRS = [
  "node_modules",
  ".git",
  ".idea",
  ".vscode",
  "dist",
  "build",
  "coverage",
  "__pycache__",
  ".venv",
  "vendor",
].join(", ");

const DEPTH_OPTIONS = [
  { label: "1 层", value: 1 },
  { label: "2 层", value: 2 },
  { label: "3 层", value: 3 },
  { label: "5 层", value: 5 },
  { label: "10 层", value: 10 },
  { label: "不限层级", value: 0 },
];

const rootPath = ref("");
const maxDepth = ref(3);
const includeFiles = ref(true);
const includeDirs = ref(true);
const showHidden = ref(false);
const showSize = ref(false);
const excludeDirsText = ref(DEFAULT_EXCLUDE_DIRS);
const excludeFilesText = ref("");
const outputFormat = ref<OutputFormat>("txt");

const scanning = ref(false);
const errorMsg = ref("");
const saveNotice = ref("");
const treeResult = ref<fileModels.TreeResult | null>(null);
const previewText = ref("");

const editorLanguage = computed<"json" | "plain">(() =>
  outputFormat.value === "json" ? "json" : "plain"
);

function parsePatterns(raw: string): string[] {
  return raw
    .split(/[\n,，]+/)
    .map((s) => s.trim())
    .filter(Boolean);
}

function resetExcludeDirs() {
  excludeDirsText.value = DEFAULT_EXCLUDE_DIRS;
}

async function renderPreview(res: fileModels.TreeResult | null) {
  if (!res) {
    previewText.value = "";
    return;
  }
  if (outputFormat.value === "json") {
    previewText.value = await ExportJSON(res);
  } else if (outputFormat.value === "markdown") {
    previewText.value = await ExportMarkdown(res, showSize.value);
  } else {
    previewText.value = await ExportText(res, showSize.value);
  }
}

async function pickDirectory() {
  errorMsg.value = "";
  saveNotice.value = "";
  try {
    const selected = await SelectDirectory();
    if (selected) {
      rootPath.value = selected;
      await scanDirectory();
    }
  } catch (err) {
    errorMsg.value = err instanceof Error ? err.message : String(err);
  }
}

async function scanDirectory() {
  if (!rootPath.value.trim()) {
    errorMsg.value = "请先选择要扫描的本地文件夹";
    return;
  }

  errorMsg.value = "";
  saveNotice.value = "";
  scanning.value = true;

  try {
    const opts = fileModels.TreeOptions.createFrom({
      rootPath: rootPath.value.trim(),
      maxDepth: maxDepth.value,
      includeFiles: includeFiles.value,
      includeDirs: includeDirs.value,
      showHidden: showHidden.value,
      showSize: showSize.value,
      excludeDirs: parsePatterns(excludeDirsText.value),
      excludeFiles: parsePatterns(excludeFilesText.value),
    });

    const res = await GenerateTree(opts);
    treeResult.value = res;
    await renderPreview(res);
  } catch (err) {
    errorMsg.value = err instanceof Error ? err.message : String(err);
  } finally {
    scanning.value = false;
  }
}

async function cancelScan() {
  try {
    await CancelTreeScan();
  } catch {
    // Ignore cancellation race errors
  }
}

async function exportFile() {
  if (!previewText.value || !treeResult.value) return;
  errorMsg.value = "";
  saveNotice.value = "";

  const ext =
    outputFormat.value === "markdown"
      ? "md"
      : outputFormat.value === "json"
        ? "json"
        : "txt";
  const baseName = treeResult.value.root?.name || "directory-tree";
  const defaultFilename = `${baseName}-tree.${ext}`;

  try {
    const savedPath = await SaveExportFile(
      previewText.value,
      defaultFilename,
      outputFormat.value
    );
    if (savedPath) {
      saveNotice.value = `已导出至 ${savedPath}`;
    }
  } catch (err) {
    errorMsg.value = err instanceof Error ? err.message : String(err);
  }
}

watch(outputFormat, async () => {
  if (treeResult.value) {
    await renderPreview(treeResult.value);
  }
});
</script>

<template>
  <ToolPage
    title="Directory Tree Generator"
    description="Generate a tree view of your directory structure."
  >
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-4 flex-1 min-h-0">
      <!-- 左侧配置面板 -->
      <div
        class="lg:col-span-5 flex flex-col gap-3.5 p-4 rounded-lg bg-[var(--card-bg)] border border-[var(--border)] overflow-y-auto"
      >
        <!-- 1. 文件夹选择器 -->
        <div class="space-y-1.5">
          <label class="block text-xs font-medium text-[var(--text-secondary)]">
            目标文件夹
          </label>
          <div class="flex items-center gap-2">
            <input
              v-model="rootPath"
              type="text"
              placeholder="点击右侧按钮选择本地文件夹"
              class="flex-1 h-8 px-2.5 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs font-mono text-[var(--text-primary)] outline-none focus:border-[var(--primary)]"
              @keyup.enter="scanDirectory"
            />
            <button
              type="button"
              :disabled="scanning"
              class="h-8 px-3 rounded-md bg-[var(--primary)] hover:bg-[var(--primary-hover)] disabled:opacity-50 text-white text-xs font-medium flex items-center gap-1.5 shrink-0 cursor-pointer"
              @click="pickDirectory"
            >
              <FolderOpen :size="13" />
              <span>选择文件夹</span>
            </button>
          </div>
        </div>

        <!-- 2. 最大扫描层级 & 9. 输出格式 -->
        <div class="grid grid-cols-2 gap-3">
          <div class="space-y-1.5">
            <label class="block text-xs font-medium text-[var(--text-secondary)]">
              最大扫描层级
            </label>
            <select
              v-model.number="maxDepth"
              class="w-full h-8 px-2.5 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] outline-none focus:border-[var(--primary)]"
            >
              <option v-for="opt in DEPTH_OPTIONS" :key="opt.value" :value="opt.value">
                {{ opt.label }}
              </option>
            </select>
          </div>

          <div class="space-y-1.5">
            <label class="block text-xs font-medium text-[var(--text-secondary)]">
              输出格式
            </label>
            <select
              v-model="outputFormat"
              class="w-full h-8 px-2.5 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] outline-none focus:border-[var(--primary)]"
            >
              <option value="txt">TXT</option>
              <option value="markdown">Markdown</option>
              <option value="json">JSON</option>
            </select>
          </div>
        </div>

        <!-- 3-6. 扫描选项开关 -->
        <div class="space-y-2 pt-1">
          <span class="block text-xs font-medium text-[var(--text-secondary)]">
            扫描选项
          </span>
          <div class="grid grid-cols-2 gap-2">
            <label
              class="flex items-center gap-2 px-2.5 py-2 rounded bg-[var(--app-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] cursor-pointer select-none"
            >
              <input v-model="includeFiles" type="checkbox" class="accent-[var(--primary)]" />
              <span>包含文件</span>
            </label>
            <label
              class="flex items-center gap-2 px-2.5 py-2 rounded bg-[var(--app-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] cursor-pointer select-none"
            >
              <input v-model="includeDirs" type="checkbox" class="accent-[var(--primary)]" />
              <span>包含文件夹</span>
            </label>
            <label
              class="flex items-center gap-2 px-2.5 py-2 rounded bg-[var(--app-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] cursor-pointer select-none"
            >
              <input v-model="showHidden" type="checkbox" class="accent-[var(--primary)]" />
              <span>显示隐藏文件</span>
            </label>
            <label
              class="flex items-center gap-2 px-2.5 py-2 rounded bg-[var(--app-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] cursor-pointer select-none"
            >
              <input v-model="showSize" type="checkbox" class="accent-[var(--primary)]" />
              <span>显示文件大小</span>
            </label>
          </div>
        </div>

        <!-- 7. 排除目录 -->
        <div class="space-y-1.5">
          <div class="flex items-center justify-between">
            <label class="text-xs font-medium text-[var(--text-secondary)]">
              排除目录（逗号或换行分隔，支持通配符）
            </label>
            <button
              type="button"
              class="text-[11px] text-[var(--text-muted)] hover:text-[var(--text-primary)] flex items-center gap-1 cursor-pointer"
              @click="resetExcludeDirs"
            >
              <RotateCcw :size="11" />
              <span>恢复默认</span>
            </button>
          </div>
          <textarea
            v-model="excludeDirsText"
            rows="3"
            placeholder="例如: node_modules, .git, dist"
            class="w-full p-2.5 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs font-mono text-[var(--text-primary)] outline-none focus:border-[var(--primary)] resize-none"
          />
        </div>

        <!-- 8. 排除文件 -->
        <div class="space-y-1.5">
          <label class="block text-xs font-medium text-[var(--text-secondary)]">
            排除文件（逗号或换行分隔，支持通配符）
          </label>
          <textarea
            v-model="excludeFilesText"
            rows="2"
            placeholder="例如: *.log, *.tmp, .DS_Store"
            class="w-full p-2.5 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs font-mono text-[var(--text-primary)] outline-none focus:border-[var(--primary)] resize-none"
          />
        </div>
      </div>

      <!-- 右侧结果面板 -->
      <div class="lg:col-span-7 flex flex-col min-h-[320px] gap-3">
        <!-- 操作栏与统计 -->
        <div
          class="flex flex-wrap items-center gap-2 p-3 rounded-lg bg-[var(--card-bg)] border border-[var(--border)]"
        >
          <button
            v-if="!scanning"
            type="button"
            :disabled="!rootPath.trim()"
            class="h-8 px-3 rounded-md bg-[var(--primary)] hover:bg-[var(--primary-hover)] disabled:opacity-50 text-white text-xs font-medium flex items-center gap-1.5 cursor-pointer"
            @click="scanDirectory"
          >
            <RefreshCw :size="13" />
            <span>重新扫描</span>
          </button>

          <button
            v-else
            type="button"
            class="h-8 px-3 rounded-md bg-[var(--danger)] hover:opacity-90 text-white text-xs font-medium flex items-center gap-1.5 cursor-pointer"
            @click="cancelScan"
          >
            <XCircle :size="13" />
            <span>取消扫描</span>
          </button>

          <CopyButton :text="previewText" />

          <button
            type="button"
            :disabled="!previewText || scanning"
            class="h-8 px-3 rounded-md bg-[var(--app-bg)] hover:bg-[var(--card-hover-bg)] disabled:opacity-50 border border-[var(--border)] text-xs text-[var(--text-primary)] font-medium flex items-center gap-1.5 cursor-pointer"
            @click="exportFile"
          >
            <Download :size="13" />
            <span>导出文件</span>
          </button>

          <div
            v-if="treeResult"
            class="ml-auto flex items-center gap-3 text-xs text-[var(--text-secondary)]"
          >
            <span class="flex items-center gap-1">
              <Folder :size="13" class="text-[var(--primary)]" />
              目录: <strong class="text-[var(--text-primary)] font-mono">{{ treeResult.dirCount }}</strong>
            </span>
            <span class="flex items-center gap-1">
              <FileText :size="13" class="text-[var(--text-secondary)]" />
              文件: <strong class="text-[var(--text-primary)] font-mono">{{ treeResult.fileCount }}</strong>
            </span>
          </div>
        </div>

        <ErrorMessage :message="errorMsg" />

        <div
          v-if="saveNotice"
          class="px-3 py-2 rounded-md border border-[var(--success)]/40 bg-[var(--success)]/10 text-[var(--success)] text-xs break-all"
        >
          {{ saveNotice }}
        </div>

        <div class="flex-1 min-h-0 flex flex-col">
          <CodeEditor
            v-if="treeResult || scanning"
            v-model="previewText"
            :language="editorLanguage"
            readonly
            :placeholder="scanning ? '正在扫描目录结构...' : '目录为空'"
          />
          <div
            v-else
            class="flex-1 rounded-lg bg-[var(--card-bg)] border border-[var(--border)] flex items-center justify-center"
          >
            <EmptyState
              icon="FolderTree"
              title="尚未扫描目录"
              description="请在左侧选择本地文件夹，配置扫描层级与排除规则后自动生成目录树。"
            />
          </div>
        </div>
      </div>
    </div>
  </ToolPage>
</template>
