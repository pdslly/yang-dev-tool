<script setup lang="ts">
import { ref, watch, onMounted, nextTick } from 'vue'
import QRCode from 'qrcode'
import {
  Download,
  Copy,
  Check,
  Upload,
  Trash2,
  Image as ImageIcon,
} from 'lucide-vue-next'
import ToolPage from '@/components/tool/ToolPage.vue'
import ClearButton from '@/components/tool/ClearButton.vue'
import ErrorMessage from '@/components/tool/ErrorMessage.vue'
import EmptyState from '@/components/tool/EmptyState.vue'

type ErrorCorrectionLevel = 'L' | 'M' | 'Q' | 'H'
type LogoBgMode = 'white' | 'match' | 'none'

interface ColorPreset {
  name: string
  fg: string
  bg: string
}

const colorPresets: ColorPreset[] = [
  { name: '经典黑白', fg: '#000000', bg: '#ffffff' },
  { name: '深海蓝', fg: '#1d4ed8', bg: '#eff6ff' },
  { name: '森林绿', fg: '#15803d', bg: '#f0fdf4' },
  { name: '暗夜紫', fg: '#6d28d9', bg: '#f5f3ff' },
  { name: '珊瑚红', fg: '#be123c', bg: '#fff1f2' },
]

const sizePresets = [256, 512, 1024]
const eccLevels: ErrorCorrectionLevel[] = ['L', 'M', 'Q', 'H']
const logoBgOptions: { value: LogoBgMode; label: string }[] = [
  { value: 'white', label: '白色' },
  { value: 'match', label: '随背景' },
  { value: 'none', label: '无' },
]

const content = ref('')
const size = ref(256)
const margin = ref(2)
const errorCorrectionLevel = ref<ErrorCorrectionLevel>('M')
const fgColor = ref('#000000')
const bgColor = ref('#ffffff')
const transparentBg = ref(false)

const logoDataUrl = ref('')
const logoName = ref('')
const logoScale = ref(22)
const logoRadius = ref(16)
const logoPadding = ref(6)
const logoBgMode = ref<LogoBgMode>('white')
const isDraggingLogo = ref(false)
const autoSwitchedEcc = ref(false)

const canvasRef = ref<HTMLCanvasElement | null>(null)
const errorMsg = ref('')
const copiedImage = ref(false)
const hasGenerated = ref(false)

let renderToken = 0

function applyColorPreset(preset: ColorPreset) {
  fgColor.value = preset.fg
  bgColor.value = preset.bg
  transparentBg.value = false
}

function handleLogoFile(file: File | undefined) {
  if (!file) return
  if (!file.type.startsWith('image/')) {
    errorMsg.value = '请选择有效的图片文件作为 LOGO'
    return
  }
  errorMsg.value = ''
  const reader = new FileReader()
  reader.onload = () => {
    logoDataUrl.value = String(reader.result || '')
    logoName.value = file.name
    if (errorCorrectionLevel.value !== 'H') {
      errorCorrectionLevel.value = 'H'
      autoSwitchedEcc.value = true
    }
  }
  reader.onerror = () => {
    errorMsg.value = '读取 LOGO 图片失败'
  }
  reader.readAsDataURL(file)
}

function onLogoInputChange(e: Event) {
  const input = e.target as HTMLInputElement
  handleLogoFile(input.files?.[0])
  input.value = ''
}

function onLogoDrop(e: DragEvent) {
  isDraggingLogo.value = false
  const file = e.dataTransfer?.files?.[0]
  handleLogoFile(file)
}

function removeLogo() {
  logoDataUrl.value = ''
  logoName.value = ''
  autoSwitchedEcc.value = false
}

function drawRoundedRectPath(
  ctx: CanvasRenderingContext2D,
  x: number,
  y: number,
  w: number,
  h: number,
  r: number
) {
  const radius = Math.min(r, w / 2, h / 2)
  ctx.beginPath()
  ctx.moveTo(x + radius, y)
  ctx.arcTo(x + w, y, x + w, y + h, radius)
  ctx.arcTo(x + w, y + h, x, y + h, radius)
  ctx.arcTo(x, y + h, x, y, radius)
  ctx.arcTo(x, y, x + w, y, radius)
  ctx.closePath()
}

function loadImage(src: string): Promise<HTMLImageElement> {
  return new Promise((resolve, reject) => {
    const img = new Image()
    img.onload = () => resolve(img)
    img.onerror = () => reject(new Error('LOGO 图片加载失败'))
    img.src = src
  })
}

async function renderQrCode() {
  const currentToken = ++renderToken
  errorMsg.value = ''
  const text = content.value.trim()
  if (!text) {
    hasGenerated.value = false
    return
  }

  hasGenerated.value = true
  await nextTick()
  const canvas = canvasRef.value
  if (!canvas || currentToken !== renderToken) return

  const lightColor = transparentBg.value ? '#00000000' : bgColor.value

  try {
    await QRCode.toCanvas(canvas, text, {
      width: size.value,
      margin: margin.value,
      errorCorrectionLevel: errorCorrectionLevel.value,
      color: {
        dark: fgColor.value,
        light: lightColor,
      },
    })

    if (currentToken !== renderToken) return

    if (logoDataUrl.value) {
      const ctx = canvas.getContext('2d')
      if (!ctx) return
      const img = await loadImage(logoDataUrl.value)
      if (currentToken !== renderToken) return

      const qrWidth = canvas.width
      const boxSize = Math.round(qrWidth * (logoScale.value / 100))
      const pad = logoBgMode.value === 'none' ? 0 : Math.round((logoPadding.value * qrWidth) / 256)
      const totalSize = boxSize + pad * 2
      const boxX = (qrWidth - totalSize) / 2
      const boxY = (qrWidth - totalSize) / 2
      const outerRadius = (totalSize * logoRadius.value) / 100
      const innerRadius = (boxSize * logoRadius.value) / 100

      if (logoBgMode.value !== 'none') {
        ctx.save()
        drawRoundedRectPath(ctx, boxX, boxY, totalSize, totalSize, outerRadius)
        ctx.fillStyle = logoBgMode.value === 'white' ? '#ffffff' : bgColor.value
        ctx.fill()
        ctx.restore()
      }

      const imgX = (qrWidth - boxSize) / 2
      const imgY = (qrWidth - boxSize) / 2
      ctx.save()
      drawRoundedRectPath(ctx, imgX, imgY, boxSize, boxSize, innerRadius)
      ctx.clip()
      ctx.drawImage(img, imgX, imgY, boxSize, boxSize)
      ctx.restore()
    }
  } catch (e: any) {
    if (currentToken === renderToken) {
      hasGenerated.value = false
      errorMsg.value = String(e?.message || e || '二维码生成失败')
    }
  }
}

function downloadPng() {
  const canvas = canvasRef.value
  if (!canvas || !hasGenerated.value) return
  canvas.toBlob((blob) => {
    if (!blob) {
      errorMsg.value = '导出 PNG 失败'
      return
    }
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `qrcode-${size.value}x${size.value}.png`
    a.click()
    URL.revokeObjectURL(url)
  }, 'image/png')
}

async function downloadSvg() {
  const text = content.value.trim()
  if (!text) return
  try {
    const lightColor = transparentBg.value ? '#00000000' : bgColor.value
    let svg = await QRCode.toString(text, {
      type: 'svg',
      width: size.value,
      margin: margin.value,
      errorCorrectionLevel: errorCorrectionLevel.value,
      color: {
        dark: fgColor.value,
        light: lightColor,
      },
    })

    if (logoDataUrl.value) {
      const vbMatch = svg.match(/viewBox="0 0 (\d+(?:\.\d+)?) (\d+(?:\.\d+)?)"/)
      const vbSize = vbMatch ? Number(vbMatch[1]) : 100
      const boxSize = vbSize * (logoScale.value / 100)
      const pad = logoBgMode.value === 'none' ? 0 : (logoPadding.value / 256) * vbSize
      const totalSize = boxSize + pad * 2
      const boxX = (vbSize - totalSize) / 2
      const boxY = (vbSize - totalSize) / 2
      const imgX = (vbSize - boxSize) / 2
      const imgY = (vbSize - boxSize) / 2
      const outerRadius = (totalSize * logoRadius.value) / 100
      const innerRadius = (boxSize * logoRadius.value) / 100
      const padFill = logoBgMode.value === 'white' ? '#ffffff' : bgColor.value

      const bgRect =
        logoBgMode.value !== 'none'
          ? `<rect x="${boxX.toFixed(3)}" y="${boxY.toFixed(3)}" width="${totalSize.toFixed(3)}" height="${totalSize.toFixed(3)}" rx="${outerRadius.toFixed(3)}" ry="${outerRadius.toFixed(3)}" fill="${padFill}"/>`
          : ''

      const logoLayer = `
  <defs>
    <clipPath id="qr-logo-clip">
      <rect x="${imgX.toFixed(3)}" y="${imgY.toFixed(3)}" width="${boxSize.toFixed(3)}" height="${boxSize.toFixed(3)}" rx="${innerRadius.toFixed(3)}" ry="${innerRadius.toFixed(3)}"/>
    </clipPath>
  </defs>
  ${bgRect}
  <image href="${logoDataUrl.value}" x="${imgX.toFixed(3)}" y="${imgY.toFixed(3)}" width="${boxSize.toFixed(3)}" height="${boxSize.toFixed(3)}" preserveAspectRatio="xMidYMid slice" clip-path="url(#qr-logo-clip)"/>`

      svg = svg.replace('</svg>', `${logoLayer}\n</svg>`)
    }

    const blob = new Blob([svg], { type: 'image/svg+xml;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `qrcode-${size.value}x${size.value}.svg`
    a.click()
    URL.revokeObjectURL(url)
  } catch (e: any) {
    errorMsg.value = String(e?.message || e || '导出 SVG 失败')
  }
}

async function copyImage() {
  const canvas = canvasRef.value
  if (!canvas || !hasGenerated.value) return
  try {
    const blob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/png'))
    if (!blob) {
      errorMsg.value = '复制图片失败'
      return
    }
    await navigator.clipboard.write([new ClipboardItem({ 'image/png': blob })])
    copiedImage.value = true
    setTimeout(() => {
      copiedImage.value = false
    }, 1500)
  } catch (e: any) {
    errorMsg.value = '当前环境不支持复制图片到剪贴板，请使用导出 PNG'
  }
}

function clearAll() {
  content.value = ''
  errorMsg.value = ''
}

watch(
  [
    content,
    size,
    margin,
    errorCorrectionLevel,
    fgColor,
    bgColor,
    transparentBg,
    logoDataUrl,
    logoScale,
    logoRadius,
    logoPadding,
    logoBgMode,
  ],
  () => {
    renderQrCode()
  }
)

onMounted(() => {
  renderQrCode()
})
</script>

<template>
  <ToolPage>
    <template #toolbar>
      <button
        type="button"
        :disabled="!hasGenerated"
        class="h-8 px-3 rounded-md bg-[var(--primary)] hover:bg-[var(--primary-hover)] text-white text-xs font-medium disabled:opacity-40 flex items-center gap-1.5 cursor-pointer"
        @click="downloadPng"
      >
        <Download :size="13" />
        <span>下载 PNG</span>
      </button>

      <button
        type="button"
        :disabled="!hasGenerated"
        class="h-8 px-3 rounded-md bg-[var(--card-bg)] hover:bg-[var(--card-hover-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] disabled:opacity-40 flex items-center gap-1.5 cursor-pointer"
        @click="downloadSvg"
      >
        <Download :size="13" />
        <span>下载 SVG</span>
      </button>

      <button
        type="button"
        :disabled="!hasGenerated"
        class="h-8 px-3 rounded-md bg-[var(--card-bg)] hover:bg-[var(--card-hover-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] disabled:opacity-40 flex items-center gap-1.5 cursor-pointer"
        @click="copyImage"
      >
        <Check v-if="copiedImage" :size="13" class="text-emerald-400" />
        <Copy v-else :size="13" />
        <span>{{ copiedImage ? '已复制图片' : '复制图片' }}</span>
      </button>

      <div class="ml-auto flex items-center gap-2">
        <ClearButton :disabled="!content" @click="clearAll" />
      </div>
    </template>

    <ErrorMessage v-if="errorMsg" :message="errorMsg" class="mb-3" />

    <div class="grid grid-cols-1 lg:grid-cols-12 gap-4 flex-1 min-h-0">
      <!-- 左侧：输入与参数配置 -->
      <div class="lg:col-span-7 flex flex-col gap-3 overflow-y-auto pr-1">
        <!-- 内容输入 -->
        <div class="p-3.5 rounded-lg bg-[var(--card-bg)] border border-[var(--border)] flex flex-col gap-2">
          <div class="flex items-center justify-between">
            <span class="text-xs font-medium text-[var(--text-primary)]">二维码内容</span>
            <span class="text-[11px] text-[var(--text-muted)]">{{ content.length }} 字符</span>
          </div>
          <textarea
            v-model="content"
            rows="3"
            placeholder="输入文本或 URL（例如 https://example.com），实时生成二维码..."
            class="w-full p-2.5 rounded-md bg-[var(--input-bg)] border border-[var(--border)] text-[var(--text-primary)] font-mono text-xs leading-5 resize-y outline-none focus:border-[var(--primary)]"
          />
        </div>

        <!-- 尺寸、边距与容错 -->
        <div class="p-3.5 rounded-lg bg-[var(--card-bg)] border border-[var(--border)] flex flex-col gap-3">
          <div class="text-xs font-medium text-[var(--text-primary)]">尺寸与编码</div>

          <div class="flex flex-col gap-1.5">
            <div class="flex items-center justify-between text-xs">
              <span class="text-[var(--text-secondary)]">导出尺寸: {{ size }} × {{ size }} px</span>
              <div class="flex items-center gap-1">
                <button
                  v-for="preset in sizePresets"
                  :key="preset"
                  type="button"
                  :class="[
                    'h-6 px-2 rounded text-[11px] border cursor-pointer transition-colors',
                    size === preset
                      ? 'bg-[var(--primary)] border-[var(--primary)] text-white'
                      : 'bg-[var(--input-bg)] border-[var(--border)] text-[var(--text-secondary)] hover:text-[var(--text-primary)]',
                  ]"
                  @click="size = preset"
                >
                  {{ preset }}
                </button>
              </div>
            </div>
            <input
              v-model.number="size"
              type="range"
              min="128"
              max="1024"
              step="16"
              class="w-full accent-[var(--primary)] cursor-pointer"
            />
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-1">
            <div class="flex flex-col gap-1.5">
              <span class="text-xs text-[var(--text-secondary)]">外边距 (Margin): {{ margin }}</span>
              <input
                v-model.number="margin"
                type="range"
                min="0"
                max="8"
                step="1"
                class="w-full accent-[var(--primary)] cursor-pointer"
              />
            </div>

            <div class="flex flex-col gap-1.5">
              <div class="flex items-center justify-between">
                <span class="text-xs text-[var(--text-secondary)]">容错率</span>
                <span v-if="autoSwitchedEcc && logoDataUrl" class="text-[11px] text-[var(--primary)]">
                  已为 LOGO 设为 H
                </span>
              </div>
              <div class="grid grid-cols-4 gap-1">
                <button
                  v-for="lvl in eccLevels"
                  :key="lvl"
                  type="button"
                  :class="[
                    'h-7 rounded text-xs border cursor-pointer transition-colors',
                    errorCorrectionLevel === lvl
                      ? 'bg-[var(--primary)] border-[var(--primary)] text-white font-medium'
                      : 'bg-[var(--input-bg)] border-[var(--border)] text-[var(--text-secondary)] hover:text-[var(--text-primary)]',
                  ]"
                  @click="
                    errorCorrectionLevel = lvl;
                    autoSwitchedEcc = false
                  "
                >
                  {{ lvl }}
                </button>
              </div>
            </div>
          </div>
        </div>

        <!-- 颜色设置 -->
        <div class="p-3.5 rounded-lg bg-[var(--card-bg)] border border-[var(--border)] flex flex-col gap-3">
          <div class="flex items-center justify-between">
            <span class="text-xs font-medium text-[var(--text-primary)]">颜色设置</span>
            <label class="flex items-center gap-1.5 text-xs text-[var(--text-secondary)] cursor-pointer">
              <input v-model="transparentBg" type="checkbox" class="accent-[var(--primary)]" />
              <span>透明背景</span>
            </label>
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <label class="flex items-center justify-between gap-2 p-2 rounded bg-[var(--input-bg)] border border-[var(--border)]">
              <span class="text-xs text-[var(--text-secondary)]">前景色</span>
              <div class="flex items-center gap-2">
                <span class="font-mono text-xs text-[var(--text-primary)] uppercase">{{ fgColor }}</span>
                <input
                  v-model="fgColor"
                  type="color"
                  class="w-7 h-6 rounded border-0 bg-transparent cursor-pointer p-0"
                />
              </div>
            </label>

            <label
              :class="[
                'flex items-center justify-between gap-2 p-2 rounded bg-[var(--input-bg)] border border-[var(--border)]',
                transparentBg ? 'opacity-45 pointer-events-none' : '',
              ]"
            >
              <span class="text-xs text-[var(--text-secondary)]">背景色</span>
              <div class="flex items-center gap-2">
                <span class="font-mono text-xs text-[var(--text-primary)] uppercase">{{ bgColor }}</span>
                <input
                  v-model="bgColor"
                  type="color"
                  :disabled="transparentBg"
                  class="w-7 h-6 rounded border-0 bg-transparent cursor-pointer p-0"
                />
              </div>
            </label>
          </div>

          <div class="flex flex-wrap items-center gap-1.5">
            <span class="text-[11px] text-[var(--text-muted)] mr-1">快捷配色:</span>
            <button
              v-for="preset in colorPresets"
              :key="preset.name"
              type="button"
              class="h-6 px-2 rounded bg-[var(--input-bg)] hover:bg-[var(--card-hover-bg)] border border-[var(--border)] text-[11px] text-[var(--text-secondary)] flex items-center gap-1.5 cursor-pointer"
              @click="applyColorPreset(preset)"
            >
              <span
                class="w-2.5 h-2.5 rounded-full border border-white/20 inline-block"
                :style="{ backgroundColor: preset.fg }"
              />
              <span>{{ preset.name }}</span>
            </button>
          </div>
        </div>

        <!-- LOGO 设置 -->
        <div class="p-3.5 rounded-lg bg-[var(--card-bg)] border border-[var(--border)] flex flex-col gap-3">
          <div class="flex items-center justify-between">
            <span class="text-xs font-medium text-[var(--text-primary)]">中心 LOGO</span>
            <button
              v-if="logoDataUrl"
              type="button"
              class="text-xs text-red-400 hover:text-red-300 flex items-center gap-1 cursor-pointer"
              @click="removeLogo"
            >
              <Trash2 :size="12" />
              <span>移除 LOGO</span>
            </button>
          </div>

          <label
            :class="[
              'flex items-center justify-center gap-3 p-3 rounded-md border border-dashed cursor-pointer transition-colors',
              isDraggingLogo
                ? 'border-[var(--primary)] bg-[var(--primary)]/10'
                : 'border-[var(--border)] bg-[var(--input-bg)] hover:border-[var(--primary)]',
            ]"
            @dragover.prevent="isDraggingLogo = true"
            @dragleave.prevent="isDraggingLogo = false"
            @drop.prevent="onLogoDrop"
          >
            <img
              v-if="logoDataUrl"
              :src="logoDataUrl"
              alt="LOGO 预览"
              class="w-9 h-9 rounded object-cover border border-[var(--border)] shrink-0"
            />
            <ImageIcon v-else :size="18" class="text-[var(--text-muted)] shrink-0" />
            <div class="flex flex-col min-w-0">
              <span class="text-xs text-[var(--text-primary)] truncate">
                {{ logoDataUrl ? logoName || '已选择 LOGO' : '点击或拖拽图片到此处作为中心 LOGO' }}
              </span>
              <span class="text-[11px] text-[var(--text-muted)]">支持 PNG / JPG / SVG / WebP，建议使用方形图标</span>
            </div>
            <Upload :size="14" class="text-[var(--text-muted)] ml-auto shrink-0" />
            <input type="file" accept="image/*" class="hidden" @change="onLogoInputChange" />
          </label>

          <div v-if="logoDataUrl" class="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-1">
            <div class="flex flex-col gap-1.5">
              <span class="text-xs text-[var(--text-secondary)]">LOGO 大小比例: {{ logoScale }}%</span>
              <input
                v-model.number="logoScale"
                type="range"
                min="10"
                max="35"
                step="1"
                class="w-full accent-[var(--primary)] cursor-pointer"
              />
            </div>

            <div class="flex flex-col gap-1.5">
              <span class="text-xs text-[var(--text-secondary)]">LOGO 圆角: {{ logoRadius }}%</span>
              <input
                v-model.number="logoRadius"
                type="range"
                min="0"
                max="50"
                step="2"
                class="w-full accent-[var(--primary)] cursor-pointer"
              />
            </div>

            <div class="flex flex-col gap-1.5">
              <span class="text-xs text-[var(--text-secondary)]">留白边框: {{ logoPadding }} px</span>
              <input
                v-model.number="logoPadding"
                type="range"
                min="0"
                max="16"
                step="1"
                :disabled="logoBgMode === 'none'"
                class="w-full accent-[var(--primary)] cursor-pointer disabled:opacity-40"
              />
            </div>

            <div class="flex flex-col gap-1.5">
              <span class="text-xs text-[var(--text-secondary)]">留白背景</span>
              <div class="grid grid-cols-3 gap-1">
                <button
                  v-for="opt in logoBgOptions"
                  :key="opt.value"
                  type="button"
                  :class="[
                    'h-7 rounded text-xs border cursor-pointer transition-colors',
                    logoBgMode === opt.value
                      ? 'bg-[var(--primary)] border-[var(--primary)] text-white'
                      : 'bg-[var(--input-bg)] border-[var(--border)] text-[var(--text-secondary)] hover:text-[var(--text-primary)]',
                  ]"
                  @click="logoBgMode = opt.value"
                >
                  {{ opt.label }}
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 右侧：实时预览 -->
      <div class="lg:col-span-5 p-4 rounded-lg bg-[var(--card-bg)] border border-[var(--border)] flex flex-col min-h-[280px]">
        <div class="flex items-center justify-between mb-3">
          <span class="text-xs font-medium text-[var(--text-primary)]">实时预览</span>
          <span v-if="hasGenerated" class="text-[11px] font-mono text-[var(--text-muted)]">
            {{ size }}×{{ size }} · ECC {{ errorCorrectionLevel }}
          </span>
        </div>

        <div
          class="flex-1 flex items-center justify-center rounded-md border border-[var(--border)] p-4 overflow-hidden"
          :style="
            transparentBg
              ? {
                  backgroundImage:
                    'linear-gradient(45deg, rgba(128,128,128,0.14) 25%, transparent 25%), linear-gradient(-45deg, rgba(128,128,128,0.14) 25%, transparent 25%), linear-gradient(45deg, transparent 75%, rgba(128,128,128,0.14) 75%), linear-gradient(-45deg, transparent 75%, rgba(128,128,128,0.14) 75%)',
                  backgroundSize: '16px 16px',
                  backgroundPosition: '0 0, 0 8px, 8px -8px, -8px 0',
                }
              : { backgroundColor: 'var(--input-bg)' }
          "
        >
          <canvas
            v-show="hasGenerated"
            ref="canvasRef"
            class="max-w-full max-h-full w-auto h-auto rounded shadow-sm"
          />
          <EmptyState
            v-if="!hasGenerated"
            icon="QrCode"
            title="等待输入内容"
            description="在左侧输入文本或 URL 后将实时生成二维码"
          />
        </div>
      </div>
    </div>
  </ToolPage>
</template>
