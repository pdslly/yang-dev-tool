<script setup lang="ts">
import { ref, onUnmounted } from 'vue'
import UPNG from 'upng-js'
import { Upload, Download } from 'lucide-vue-next'
import ToolPage from '@/components/tool/ToolPage.vue'
import ErrorMessage from '@/components/tool/ErrorMessage.vue'
import { pickSingleFile } from '@/utils/filePicker'

const sourceUrl = ref('')
const sourceName = ref('')
const sourceMime = ref('image/png')
const sourceExt = ref('png')
const sourceSize = ref(0)
const quality = ref(75)
const maxWidth = ref(0)
const outputUrl = ref('')
const outputSize = ref(0)
const errorMsg = ref('')

function formatBytes(b: number): string {
  if (b < 1024) return `${b} B`
  if (b < 1024 * 1024) return `${(b / 1024).toFixed(1)} KB`
  return `${(b / (1024 * 1024)).toFixed(2)} MB`
}

function resolveOutputFormat(file: File): { mime: string; ext: string } {
  const mime = file.type.toLowerCase()
  const extMatch = file.name.toLowerCase().match(/\.([^.]+)$/)
  const ext = extMatch ? extMatch[1] : ''

  if (mime === 'image/jpeg' || ext === 'jpg' || ext === 'jpeg') {
    return { mime: 'image/jpeg', ext: ext === 'jpeg' ? 'jpeg' : 'jpg' }
  }
  if (mime === 'image/webp' || ext === 'webp') {
    return { mime: 'image/webp', ext: 'webp' }
  }
  return { mime: 'image/png', ext: 'png' }
}

function loadFile(file: File) {
  errorMsg.value = ''
  if (sourceUrl.value) URL.revokeObjectURL(sourceUrl.value)
  sourceName.value = file.name
  sourceSize.value = file.size
  const fmt = resolveOutputFormat(file)
  sourceMime.value = fmt.mime
  sourceExt.value = fmt.ext
  sourceUrl.value = URL.createObjectURL(file)
  compress()
}

async function handleSelectFile() {
  errorMsg.value = ''
  try {
    const file = await pickSingleFile({
      title: '选择要压缩的图片',
      filterDisplay: '图片文件 (*.png;*.jpg;*.jpeg;*.webp;*.bmp;*.gif)',
      filterPattern: '*.png;*.jpg;*.jpeg;*.webp;*.bmp;*.gif',
      accept: 'image/*',
    })
    if (file) loadFile(file)
  } catch (err: any) {
    errorMsg.value = String(err?.message || err)
  }
}

function handleDrop(e: DragEvent) {
  const file = e.dataTransfer?.files?.[0]
  if (file) loadFile(file)
}

function setOutputBlob(blob: Blob) {
  if (outputUrl.value) URL.revokeObjectURL(outputUrl.value)
  outputSize.value = blob.size
  outputUrl.value = URL.createObjectURL(blob)
}

function compress() {
  if (!sourceUrl.value) return
  const img = new Image()
  img.onload = () => {
    let w = img.naturalWidth
    let h = img.naturalHeight
    if (maxWidth.value > 0 && w > maxWidth.value) {
      h = Math.round((h * maxWidth.value) / w)
      w = maxWidth.value
    }

    const canvas = document.createElement('canvas')
    canvas.width = w
    canvas.height = h
    const ctx = canvas.getContext('2d')
    if (!ctx) return

    ctx.clearRect(0, 0, w, h)
    if (sourceMime.value === 'image/jpeg') {
      ctx.fillStyle = '#ffffff'
      ctx.fillRect(0, 0, w, h)
    }
    ctx.drawImage(img, 0, 0, w, h)

    if (sourceMime.value === 'image/png') {
      try {
        const imageData = ctx.getImageData(0, 0, w, h)
        // Map quality 10..99 -> 16..256 palette colors (preserves RGBA alpha); 100 -> lossless (0)
        const cnum = quality.value >= 100 ? 0 : Math.max(16, Math.round((quality.value / 100) * 256))
        const encoded = UPNG.encode([imageData.data.buffer], w, h, cnum)
        setOutputBlob(new Blob([encoded], { type: 'image/png' }))
      } catch (err: any) {
        errorMsg.value = `PNG 压缩失败: ${String(err?.message || err)}`
      }
      return
    }

    canvas.toBlob(
      (blob) => {
        if (!blob) {
          errorMsg.value = '压缩失败'
          return
        }
        setOutputBlob(blob)
      },
      sourceMime.value,
      quality.value / 100
    )
  }
  img.src = sourceUrl.value
}

function downloadOutput() {
  if (!outputUrl.value) return
  const base = sourceName.value.replace(/\.[^.]+$/, '') || 'compressed'
  const a = document.createElement('a')
  a.href = outputUrl.value
  a.download = `${base}_compressed.${sourceExt.value}`
  a.click()
}

onUnmounted(() => {
  if (sourceUrl.value) URL.revokeObjectURL(sourceUrl.value)
  if (outputUrl.value) URL.revokeObjectURL(outputUrl.value)
})
</script>

<template>
  <ToolPage>
    <template #toolbar>
      <button
        type="button"
        class="h-8 px-3 rounded-md bg-[var(--primary)] hover:bg-[var(--primary-hover)] text-white text-xs font-medium flex items-center gap-1.5 cursor-pointer"
        @click="handleSelectFile"
      >
        <Upload :size="13" />
        <span>选择图片</span>
      </button>

      <label class="flex items-center gap-2 text-xs text-[var(--text-secondary)] ml-2">
        <span>压缩质量: {{ quality }}%</span>
        <input
          v-model.number="quality"
          type="range"
          min="10"
          max="100"
          class="w-28 accent-[var(--primary)]"
          @change="compress"
        />
      </label>

      <label class="flex items-center gap-1.5 text-xs text-[var(--text-secondary)] ml-2">
        <span>最大宽度 (0=不限):</span>
        <input
          v-model.number="maxWidth"
          type="number"
          min="0"
          step="100"
          class="w-20 h-7 px-2 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] outline-none"
          @change="compress"
        />
      </label>

      <button
        type="button"
        :disabled="!outputUrl"
        class="h-8 px-3 rounded-md bg-[var(--card-bg)] hover:bg-[var(--card-hover-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] disabled:opacity-40 flex items-center gap-1.5 cursor-pointer ml-auto"
        @click="downloadOutput"
      >
        <Download :size="13" />
        <span>下载压缩图 (.{{ sourceExt }})</span>
      </button>
    </template>

    <ErrorMessage v-if="errorMsg" :message="errorMsg" class="mb-3" />

    <div
      v-if="sourceSize && outputSize"
      class="mb-3 p-3 rounded-md bg-[var(--card-bg)] border border-[var(--border)] flex flex-wrap items-center gap-6 text-xs"
    >
      <span>输出格式: <strong class="font-mono uppercase text-[var(--text-primary)]">{{ sourceExt }}</strong></span>
      <span>原始体积: <strong class="font-mono">{{ formatBytes(sourceSize) }}</strong></span>
      <span>压缩后: <strong class="font-mono text-[var(--success)]">{{ formatBytes(outputSize) }}</strong></span>
      <span>
        节省:
        <strong class="font-mono text-[var(--primary)]">
          {{ Math.max(0, Math.round((1 - outputSize / sourceSize) * 100)) }}%
        </strong>
      </span>
    </div>

    <div
      class="flex-1 min-h-0 p-4 rounded-lg bg-[var(--card-bg)] border border-[var(--border)] flex items-center justify-center overflow-hidden"
      style="background-image: linear-gradient(45deg, rgba(128,128,128,0.12) 25%, transparent 25%), linear-gradient(-45deg, rgba(128,128,128,0.12) 25%, transparent 25%), linear-gradient(45deg, transparent 75%, rgba(128,128,128,0.12) 75%), linear-gradient(-45deg, transparent 75%, rgba(128,128,128,0.12) 75%); background-size: 16px 16px; background-position: 0 0, 0 8px, 8px -8px, -8px 0;"
      @dragover.prevent
      @drop.prevent="handleDrop"
    >
      <img v-if="outputUrl" :src="outputUrl" class="max-h-full max-w-full object-contain rounded" />
      <span v-else class="text-xs text-[var(--text-muted)]">
        点击“选择图片”或将图片拖拽到此处，将保持原格式（PNG/WebP 保留透明通道）进行本地压缩
      </span>
    </div>
  </ToolPage>
</template>
