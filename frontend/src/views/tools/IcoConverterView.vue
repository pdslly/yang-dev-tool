<script setup lang="ts">
import { ref, computed, onUnmounted } from 'vue'
import { Upload, Download, CheckSquare } from 'lucide-vue-next'
import ToolPage from '@/components/tool/ToolPage.vue'
import ErrorMessage from '@/components/tool/ErrorMessage.vue'
import { buildIcoFile, renderSquarePng, type FitMode, type RenderedIcon } from '@/utils/ico'
import { pickSingleFile } from '@/utils/filePicker'

const ALL_SIZES = [16, 24, 32, 48, 64, 128, 256]

const PRESETS = [
  { id: 'favicon', label: 'Web Favicon (16/32/48)', sizes: [16, 32, 48] },
  { id: 'windows', label: 'Windows 应用 (全尺寸)', sizes: [16, 24, 32, 48, 64, 128, 256] },
  { id: 'desktop-core', label: '常用桌面 (16/32/48/256)', sizes: [16, 32, 48, 256] },
]

const selectedSizes = ref<number[]>([16, 32, 48, 256])
const fitMode = ref<FitMode>('contain')
const sourceName = ref('')
const sourceDimensions = ref('')
const sourceUrl = ref('')
const renderedIcons = ref<RenderedIcon[]>([])
const errorMsg = ref('')

let loadedImg: HTMLImageElement | null = null

function revokePreviews() {
  for (const item of renderedIcons.value) {
    URL.revokeObjectURL(item.previewUrl)
  }
  renderedIcons.value = []
}

function formatBytes(b: number): string {
  if (b < 1024) return `${b} B`
  return `${(b / 1024).toFixed(1)} KB`
}

const mergedIcoBytes = computed(() => {
  if (renderedIcons.value.length === 0) return null
  return buildIcoFile(renderedIcons.value)
})

async function regeneratePreviews() {
  errorMsg.value = ''
  revokePreviews()
  if (!loadedImg) return
  if (selectedSizes.value.length === 0) return

  const sorted = [...selectedSizes.value].sort((a, b) => a - b)
  try {
    const results: RenderedIcon[] = []
    for (const s of sorted) {
      results.push(await renderSquarePng(loadedImg, s, fitMode.value))
    }
    renderedIcons.value = results
  } catch (e: any) {
    errorMsg.value = String(e?.message || e)
  }
}

function loadFile(file: File) {
  errorMsg.value = ''
  if (sourceUrl.value) URL.revokeObjectURL(sourceUrl.value)
  sourceName.value = file.name
  sourceUrl.value = URL.createObjectURL(file)

  const img = new Image()
  img.onload = () => {
    loadedImg = img
    sourceDimensions.value = `${img.naturalWidth} × ${img.naturalHeight}`
    regeneratePreviews()
  }
  img.onerror = () => {
    errorMsg.value = '无法解析该图片文件，请选择 PNG / JPG / WebP / SVG 等图片'
  }
  img.src = sourceUrl.value
}

async function handleSelectFile() {
  errorMsg.value = ''
  try {
    const file = await pickSingleFile({
      title: '选择要转换的图片',
      filterDisplay: '图片文件 (*.png;*.jpg;*.jpeg;*.webp;*.svg;*.bmp;*.gif)',
      filterPattern: '*.png;*.jpg;*.jpeg;*.webp;*.svg;*.bmp;*.gif',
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

function toggleSize(size: number) {
  if (selectedSizes.value.includes(size)) {
    selectedSizes.value = selectedSizes.value.filter((s) => s !== size)
  } else {
    selectedSizes.value = [...selectedSizes.value, size].sort((a, b) => a - b)
  }
  regeneratePreviews()
}

function applyPreset(sizes: number[]) {
  selectedSizes.value = [...sizes]
  regeneratePreviews()
}

function downloadBlob(bytes: Uint8Array, filename: string) {
  const blob = new Blob([bytes.buffer as ArrayBuffer], { type: 'image/x-icon' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  a.click()
  URL.revokeObjectURL(url)
}

function downloadMergedIco() {
  if (!mergedIcoBytes.value) return
  const base = sourceName.value.replace(/\.[^.]+$/, '') || 'icon'
  downloadBlob(mergedIcoBytes.value, `${base}.ico`)
}

function downloadSingleIco(item: RenderedIcon) {
  const bytes = buildIcoFile([item])
  const base = sourceName.value.replace(/\.[^.]+$/, '') || 'icon'
  downloadBlob(bytes, `${base}_${item.size}x${item.size}.ico`)
}

onUnmounted(() => {
  revokePreviews()
  if (sourceUrl.value) URL.revokeObjectURL(sourceUrl.value)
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

      <label class="flex items-center gap-1.5 text-xs text-[var(--text-secondary)] ml-2">
        <span>比例适配:</span>
        <select
          v-model="fitMode"
          class="h-8 px-2.5 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] outline-none"
          @change="regeneratePreviews"
        >
          <option value="contain">等比留白（透明背景居中）</option>
          <option value="cover">居中裁剪铺满 (Cover)</option>
          <option value="stretch">拉伸填满</option>
        </select>
      </label>

      <button
        type="button"
        :disabled="!mergedIcoBytes"
        class="h-8 px-3 rounded-md bg-[var(--card-bg)] hover:bg-[var(--card-hover-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] disabled:opacity-40 flex items-center gap-1.5 cursor-pointer ml-auto"
        @click="downloadMergedIco"
      >
        <Download :size="13" />
        <span>
          导出合并 .ico
          {{ mergedIcoBytes ? `(${formatBytes(mergedIcoBytes.length)})` : '' }}
        </span>
      </button>
    </template>

    <!-- Presets & Size selector -->
    <div class="p-3.5 rounded-lg bg-[var(--card-bg)] border border-[var(--border)] mb-4 space-y-3">
      <div class="flex flex-wrap items-center gap-2">
        <span class="text-xs text-[var(--text-secondary)] flex items-center gap-1">
          <CheckSquare :size="13" />
          常用预设:
        </span>
        <button
          v-for="p in PRESETS"
          :key="p.id"
          type="button"
          class="h-7 px-2.5 rounded bg-[var(--app-bg)] hover:bg-[var(--card-hover-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] cursor-pointer"
          @click="applyPreset(p.sizes)"
        >
          {{ p.label }}
        </button>
        <span v-if="sourceName" class="text-xs text-[var(--text-muted)] ml-auto">
          原图: {{ sourceName }} ({{ sourceDimensions }})
        </span>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <span class="text-xs text-[var(--text-secondary)]">输出尺寸:</span>
        <button
          v-for="size in ALL_SIZES"
          :key="size"
          type="button"
          class="h-7 px-2.5 rounded font-mono text-xs border transition-colors cursor-pointer"
          :class="
            selectedSizes.includes(size)
              ? 'bg-[var(--primary)]/20 border-[var(--primary)] text-[var(--primary)] font-semibold'
              : 'bg-[var(--input-bg)] border-[var(--border)] text-[var(--text-secondary)] hover:text-[var(--text-primary)]'
          "
          @click="toggleSize(size)"
        >
          {{ size }}×{{ size }}
        </button>
      </div>
    </div>

    <ErrorMessage v-if="errorMsg" :message="errorMsg" class="mb-3" />

    <!-- Preview Grid -->
    <div
      v-if="renderedIcons.length === 0"
      class="flex-1 rounded-lg border border-dashed border-[var(--border)] flex items-center justify-center text-xs text-[var(--text-muted)]"
      @dragover.prevent
      @drop.prevent="handleDrop"
    >
      {{
        sourceName
          ? '请至少勾选一个输出尺寸'
          : '选择 PNG / JPG / WebP / SVG 图片后，将自动生成多尺寸 ICO 图标预览'
      }}
    </div>

    <div
      v-else
      class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-7 gap-3 overflow-y-auto"
    >
      <div
        v-for="item in renderedIcons"
        :key="item.size"
        class="p-3 rounded-lg bg-[var(--card-bg)] border border-[var(--border)] flex flex-col items-center justify-between gap-2.5"
      >
        <div class="text-xs font-mono font-semibold text-[var(--text-primary)]">
          {{ item.size }}×{{ item.size }}
        </div>

        <div
          class="w-20 h-20 rounded border border-[var(--border)] flex items-center justify-center overflow-hidden"
          style="background-image: linear-gradient(45deg, #333 25%, transparent 25%), linear-gradient(-45deg, #333 25%, transparent 25%), linear-gradient(45deg, transparent 75%, #333 75%), linear-gradient(-45deg, transparent 75%, #333 75%); background-size: 12px 12px; background-position: 0 0, 0 6px, 6px -6px, -6px 0;"
        >
          <img
            :src="item.previewUrl"
            :style="{
              width: `${Math.min(item.size, 64)}px`,
              height: `${Math.min(item.size, 64)}px`,
            }"
            class="object-contain"
          />
        </div>

        <div class="text-[11px] font-mono text-[var(--text-muted)]">
          {{ formatBytes(item.pngBytes.length) }}
        </div>

        <button
          type="button"
          class="w-full h-7 rounded bg-[var(--app-bg)] hover:bg-[var(--card-hover-bg)] border border-[var(--border)] text-[11px] text-[var(--text-primary)] flex items-center justify-center gap-1 cursor-pointer"
          @click="downloadSingleIco(item)"
        >
          <Download :size="11" />
          <span>单尺寸 .ico</span>
        </button>
      </div>
    </div>
  </ToolPage>
</template>
