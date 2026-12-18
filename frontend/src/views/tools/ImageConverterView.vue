<script setup lang="ts">
import { ref } from 'vue'
import { Upload, Download } from 'lucide-vue-next'
import ToolPage from '@/components/tool/ToolPage.vue'
import ErrorMessage from '@/components/tool/ErrorMessage.vue'
import { pickSingleFile } from '@/utils/filePicker'

const sourceUrl = ref('')
const sourceName = ref('')
const sourceSize = ref(0)
const targetFormat = ref<'image/png' | 'image/jpeg' | 'image/webp'>('image/webp')
const outputUrl = ref('')
const outputSize = ref(0)
const errorMsg = ref('')

function formatBytes(b: number): string {
  if (b < 1024) return `${b} B`
  if (b < 1024 * 1024) return `${(b / 1024).toFixed(1)} KB`
  return `${(b / (1024 * 1024)).toFixed(2)} MB`
}

function loadFile(file: File) {
  errorMsg.value = ''
  if (sourceUrl.value) URL.revokeObjectURL(sourceUrl.value)
  sourceName.value = file.name
  sourceSize.value = file.size
  sourceUrl.value = URL.createObjectURL(file)
  convertImage()
}

async function handleSelectFile() {
  errorMsg.value = ''
  try {
    const file = await pickSingleFile({
      title: '选择要转换的图片',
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

function convertImage() {
  if (!sourceUrl.value) return
  const img = new Image()
  img.onload = () => {
    const canvas = document.createElement('canvas')
    canvas.width = img.naturalWidth
    canvas.height = img.naturalHeight
    const ctx = canvas.getContext('2d')
    if (!ctx) return
    if (targetFormat.value === 'image/jpeg') {
      ctx.fillStyle = '#ffffff'
      ctx.fillRect(0, 0, canvas.width, canvas.height)
    }
    ctx.drawImage(img, 0, 0)
    canvas.toBlob(
      (blob) => {
        if (!blob) {
          errorMsg.value = '图片转换失败'
          return
        }
        outputSize.value = blob.size
        outputUrl.value = URL.createObjectURL(blob)
      },
      targetFormat.value,
      0.92
    )
  }
  img.onerror = () => {
    errorMsg.value = '无法加载该图片文件'
  }
  img.src = sourceUrl.value
}

function downloadOutput() {
  if (!outputUrl.value) return
  const ext = targetFormat.value.split('/')[1]
  const base = sourceName.value.replace(/\.[^.]+$/, '') || 'converted'
  const a = document.createElement('a')
  a.href = outputUrl.value
  a.download = `${base}.${ext}`
  a.click()
}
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
        <span>选择本地图片</span>
      </button>

      <label class="flex items-center gap-1.5 text-xs text-[var(--text-secondary)] ml-2">
        <span>目标格式:</span>
        <select
          v-model="targetFormat"
          class="h-8 px-2.5 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] outline-none"
          @change="convertImage"
        >
          <option value="image/png">PNG</option>
          <option value="image/jpeg">JPEG</option>
          <option value="image/webp">WebP</option>
        </select>
      </label>

      <button
        type="button"
        :disabled="!outputUrl"
        class="h-8 px-3 rounded-md bg-[var(--card-bg)] hover:bg-[var(--card-hover-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] disabled:opacity-40 flex items-center gap-1.5 cursor-pointer ml-auto"
        @click="downloadOutput"
      >
        <Download :size="13" />
        <span>下载转换结果</span>
      </button>
    </template>

    <ErrorMessage v-if="errorMsg" :message="errorMsg" class="mb-3" />

    <div
      class="grid grid-cols-1 md:grid-cols-2 gap-4 flex-1 min-h-0"
      @dragover.prevent
      @drop.prevent="handleDrop"
    >
      <div class="p-4 rounded-lg bg-[var(--card-bg)] border border-[var(--border)] flex flex-col items-center justify-center overflow-hidden">
        <div class="text-xs text-[var(--text-secondary)] mb-2 self-start">
          原图 {{ sourceName ? `(${sourceName} · ${formatBytes(sourceSize)})` : '' }}
        </div>
        <img v-if="sourceUrl" :src="sourceUrl" class="max-h-full max-w-full object-contain rounded" />
        <span v-else class="text-xs text-[var(--text-muted)]">请选择 PNG / JPG / WebP / BMP / GIF 图片</span>
      </div>

      <div class="p-4 rounded-lg bg-[var(--card-bg)] border border-[var(--border)] flex flex-col items-center justify-center overflow-hidden">
        <div class="text-xs text-[var(--text-secondary)] mb-2 self-start">
          转换结果 {{ outputSize ? `(${formatBytes(outputSize)})` : '' }}
        </div>
        <img v-if="outputUrl" :src="outputUrl" class="max-h-full max-w-full object-contain rounded" />
        <span v-else class="text-xs text-[var(--text-muted)]">转换预览将显示在这里</span>
      </div>
    </div>
  </ToolPage>
</template>
