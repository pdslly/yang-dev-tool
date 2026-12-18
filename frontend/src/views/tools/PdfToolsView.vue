<script setup lang="ts">
import { ref } from 'vue'
import { PDFDocument } from 'pdf-lib'
import { Upload, FilePlus2, Scissors } from 'lucide-vue-next'
import ToolPage from '@/components/tool/ToolPage.vue'
import ErrorMessage from '@/components/tool/ErrorMessage.vue'
import { pickMultipleFiles } from '@/utils/filePicker'

interface PdfItem {
  name: string
  pages: number
  bytes: ArrayBuffer
}

const files = ref<PdfItem[]>([])
const splitStart = ref(1)
const splitEnd = ref(1)
const statusMsg = ref('')
const errorMsg = ref('')

async function loadFiles(selected: File[]) {
  for (const f of selected) {
    try {
      const buf = await f.arrayBuffer()
      const doc = await PDFDocument.load(buf)
      files.value.push({ name: f.name, pages: doc.getPageCount(), bytes: buf })
    } catch (err: any) {
      errorMsg.value = `加载 ${f.name} 失败: ${String(err?.message || err)}`
    }
  }
}

async function handleSelectFiles() {
  errorMsg.value = ''
  statusMsg.value = ''
  try {
    const selected = await pickMultipleFiles({
      title: '选择 PDF 文件',
      filterDisplay: 'PDF 文件 (*.pdf)',
      filterPattern: '*.pdf',
      accept: 'application/pdf',
    })
    if (selected.length > 0) await loadFiles(selected)
  } catch (err: any) {
    errorMsg.value = String(err?.message || err)
  }
}

function handleDrop(e: DragEvent) {
  const dropped = e.dataTransfer?.files
  if (dropped && dropped.length > 0) {
    loadFiles(Array.from(dropped))
  }
}

function downloadBytes(bytes: Uint8Array, filename: string) {
  const blob = new Blob([bytes.buffer as ArrayBuffer], { type: 'application/pdf' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  a.click()
  URL.revokeObjectURL(url)
}

async function mergeAll() {
  errorMsg.value = ''
  if (files.value.length < 2) {
    errorMsg.value = '请至少选择 2 个 PDF 文件进行合并'
    return
  }
  try {
    const merged = await PDFDocument.create()
    for (const item of files.value) {
      const src = await PDFDocument.load(item.bytes)
      const copied = await merged.copyPages(src, src.getPageIndices())
      copied.forEach((p) => merged.addPage(p))
    }
    const out = await merged.save()
    downloadBytes(out, 'merged.pdf')
    statusMsg.value = `已合并 ${files.value.length} 个文件，共 ${merged.getPageCount()} 页`
  } catch (e: any) {
    errorMsg.value = String(e?.message || e)
  }
}

async function extractPages() {
  errorMsg.value = ''
  if (files.value.length === 0) {
    errorMsg.value = '请先选择一个 PDF 文件'
    return
  }
  const first = files.value[0]
  if (splitStart.value < 1 || splitEnd.value > first.pages || splitStart.value > splitEnd.value) {
    errorMsg.value = `页码范围无效（当前文件共 ${first.pages} 页）`
    return
  }
  try {
    const src = await PDFDocument.load(first.bytes)
    const outDoc = await PDFDocument.create()
    const indices: number[] = []
    for (let i = splitStart.value - 1; i <= splitEnd.value - 1; i++) {
      indices.push(i)
    }
    const copied = await outDoc.copyPages(src, indices)
    copied.forEach((p) => outDoc.addPage(p))
    const out = await outDoc.save()
    downloadBytes(out, `extracted_${splitStart.value}-${splitEnd.value}.pdf`)
    statusMsg.value = `已提取第 ${splitStart.value} ~ ${splitEnd.value} 页`
  } catch (e: any) {
    errorMsg.value = String(e?.message || e)
  }
}
</script>

<template>
  <ToolPage>
    <template #toolbar>
      <button
        type="button"
        class="h-8 px-3 rounded-md bg-[var(--primary)] hover:bg-[var(--primary-hover)] text-white text-xs font-medium flex items-center gap-1.5 cursor-pointer"
        @click="handleSelectFiles"
      >
        <Upload :size="13" />
        <span>添加 PDF 文件</span>
      </button>

      <button
        type="button"
        :disabled="files.length < 2"
        class="h-8 px-3 rounded-md bg-[var(--card-bg)] hover:bg-[var(--card-hover-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] disabled:opacity-40 flex items-center gap-1.5 cursor-pointer"
        @click="mergeAll"
      >
        <FilePlus2 :size="13" />
        <span>合并全部 PDF</span>
      </button>

      <div class="flex items-center gap-1.5 ml-2 text-xs text-[var(--text-secondary)]">
        <span>拆分第</span>
        <input v-model.number="splitStart" type="number" min="1" class="w-14 h-7 px-2 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)]" />
        <span>到</span>
        <input v-model.number="splitEnd" type="number" min="1" class="w-14 h-7 px-2 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)]" />
        <span>页</span>
        <button
          type="button"
          :disabled="files.length === 0"
          class="h-7 px-2.5 rounded bg-[var(--card-bg)] hover:bg-[var(--card-hover-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] disabled:opacity-40 flex items-center gap-1 cursor-pointer"
          @click="extractPages"
        >
          <Scissors :size="12" />
          <span>提取</span>
        </button>
      </div>

      <button
        v-if="files.length > 0"
        type="button"
        class="h-8 px-3 rounded-md border border-[var(--border)] text-xs text-[var(--text-secondary)] hover:text-[var(--danger)] ml-auto cursor-pointer"
        @click="files = []; statusMsg = ''"
      >
        清空列表
      </button>
    </template>

    <div v-if="statusMsg" class="mb-2 text-xs text-[var(--success)]">{{ statusMsg }}</div>
    <ErrorMessage v-if="errorMsg" :message="errorMsg" class="mb-3" />

    <div class="space-y-2">
      <div
        v-for="(f, idx) in files"
        :key="idx"
        class="p-3 rounded-md bg-[var(--card-bg)] border border-[var(--border)] flex items-center justify-between text-xs"
      >
        <span class="font-medium text-[var(--text-primary)]">{{ idx + 1 }}. {{ f.name }}</span>
        <span class="font-mono text-[var(--text-secondary)]">{{ f.pages }} 页</span>
      </div>

      <div
        v-if="files.length === 0"
        class="p-10 rounded-lg border border-dashed border-[var(--border)] text-center text-xs text-[var(--text-muted)]"
        @dragover.prevent
        @drop.prevent="handleDrop"
      >
        在本地离线处理 PDF 文件：支持查看页数、多文件合并以及按页码范围提取拆分
      </div>
    </div>
  </ToolPage>
</template>
