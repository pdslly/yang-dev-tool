<script setup lang="ts">
import { ref, computed } from 'vue'
import { diffLines } from 'diff'
import { Upload } from 'lucide-vue-next'
import ToolPage from '@/components/tool/ToolPage.vue'
import { pickSingleFile } from '@/utils/filePicker'

interface FileMeta {
  name: string
  size: number
  sha256: string
  text: string
}

const fileA = ref<FileMeta | null>(null)
const fileB = ref<FileMeta | null>(null)

async function loadFile(f: File, target: 'a' | 'b') {
  const buf = await f.arrayBuffer()
  const hashBuf = await crypto.subtle.digest('SHA-256', buf)
  const sha256 = Array.from(new Uint8Array(hashBuf), (b) => b.toString(16).padStart(2, '0')).join('')
  const text = new TextDecoder('utf-8', { fatal: false }).decode(buf.slice(0, 512 * 1024))
  const meta: FileMeta = { name: f.name, size: f.size, sha256, text }
  if (target === 'a') fileA.value = meta
  else fileB.value = meta
}

async function selectFile(target: 'a' | 'b') {
  const f = await pickSingleFile({ title: target === 'a' ? '选择文件 A' : '选择文件 B' })
  if (f) await loadFile(f, target)
}

const identical = computed(
  () => Boolean(fileA.value && fileB.value && fileA.value.sha256 === fileB.value.sha256)
)

const diffParts = computed(() => {
  if (!fileA.value || !fileB.value || identical.value) return []
  const parts = diffLines(fileA.value.text, fileB.value.text)
  const lines: { type: 'added' | 'removed' | 'same'; text: string }[] = []
  for (const part of parts) {
    const type = part.added ? 'added' : part.removed ? 'removed' : 'same'
    for (const l of part.value.replace(/\n$/, '').split('\n')) {
      lines.push({ type, text: l })
    }
  }
  return lines.slice(0, 500)
})
</script>

<template>
  <ToolPage>
    <div class="grid grid-cols-1 md:grid-cols-2 gap-4 mb-4">
      <div class="p-4 rounded-lg bg-[var(--card-bg)] border border-[var(--border)] space-y-2">
        <button
          type="button"
          class="h-8 px-3 rounded-md bg-[var(--primary)] hover:bg-[var(--primary-hover)] text-white text-xs font-medium inline-flex items-center gap-1.5 cursor-pointer"
          @click="selectFile('a')"
        >
          <Upload :size="13" />
          <span>选择文件 A</span>
        </button>
        <div v-if="fileA" class="text-xs space-y-1">
          <div class="font-medium">{{ fileA.name }} ({{ fileA.size }} B)</div>
          <div class="font-mono text-[11px] text-[var(--text-secondary)] break-all">SHA-256: {{ fileA.sha256 }}</div>
        </div>
      </div>

      <div class="p-4 rounded-lg bg-[var(--card-bg)] border border-[var(--border)] space-y-2">
        <button
          type="button"
          class="h-8 px-3 rounded-md bg-[var(--primary)] hover:bg-[var(--primary-hover)] text-white text-xs font-medium inline-flex items-center gap-1.5 cursor-pointer"
          @click="selectFile('b')"
        >
          <Upload :size="13" />
          <span>选择文件 B</span>
        </button>
        <div v-if="fileB" class="text-xs space-y-1">
          <div class="font-medium">{{ fileB.name }} ({{ fileB.size }} B)</div>
          <div class="font-mono text-[11px] text-[var(--text-secondary)] break-all">SHA-256: {{ fileB.sha256 }}</div>
        </div>
      </div>
    </div>

    <div
      v-if="fileA && fileB"
      class="p-3 rounded-md border mb-3 text-xs font-medium"
      :class="
        identical
          ? 'bg-[var(--success)]/15 border-[var(--success)]/40 text-[var(--success)]'
          : 'bg-[var(--warning)]/15 border-[var(--warning)]/40 text-[var(--warning)]'
      "
    >
      {{ identical ? '两个文件的 SHA-256 完全一致（内容相同）' : '文件内容存在差异，下方显示文本差异预览：' }}
    </div>

    <div
      v-if="diffParts.length > 0"
      class="flex-1 min-h-0 rounded-md border border-[var(--border)] bg-[var(--input-bg)] overflow-auto font-mono text-xs selectable"
    >
      <div
        v-for="(line, idx) in diffParts"
        :key="idx"
        class="px-3 py-0.5 whitespace-pre-wrap break-all flex gap-3"
        :class="
          line.type === 'added'
            ? 'bg-[var(--success)]/15 text-[var(--success)]'
            : line.type === 'removed'
              ? 'bg-[var(--danger)]/15 text-[var(--danger)]'
              : 'text-[var(--text-secondary)]'
        "
      >
        <span class="w-4 shrink-0 select-none">
          {{ line.type === 'added' ? '+' : line.type === 'removed' ? '-' : ' ' }}
        </span>
        <span>{{ line.text }}</span>
      </div>
    </div>
  </ToolPage>
</template>
