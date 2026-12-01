export type FitMode = 'contain' | 'cover' | 'stretch'

export interface RenderedIcon {
  size: number
  pngBytes: Uint8Array
  previewUrl: string
}

/**
 * Renders an HTMLImageElement onto a square canvas of `size x size`
 * using the chosen fit mode and returns PNG bytes + object URL.
 */
export async function renderSquarePng(
  img: HTMLImageElement,
  size: number,
  fitMode: FitMode
): Promise<RenderedIcon> {
  const canvas = document.createElement('canvas')
  canvas.width = size
  canvas.height = size
  const ctx = canvas.getContext('2d')
  if (!ctx) {
    throw new Error('无法初始化 Canvas 2D 上下文')
  }

  ctx.clearRect(0, 0, size, size)
  ctx.imageSmoothingEnabled = true
  ctx.imageSmoothingQuality = 'high'

  const sw = img.naturalWidth
  const sh = img.naturalHeight

  if (fitMode === 'stretch' || sw === sh) {
    ctx.drawImage(img, 0, 0, size, size)
  } else if (fitMode === 'contain') {
    const scale = Math.min(size / sw, size / sh)
    const dw = sw * scale
    const dh = sh * scale
    const dx = (size - dw) / 2
    const dy = (size - dh) / 2
    ctx.drawImage(img, dx, dy, dw, dh)
  } else {
    // cover: center-crop source image to square
    const minSide = Math.min(sw, sh)
    const sx = (sw - minSide) / 2
    const sy = (sh - minSide) / 2
    ctx.drawImage(img, sx, sy, minSide, minSide, 0, 0, size, size)
  }

  const blob = await new Promise<Blob>((resolve, reject) => {
    canvas.toBlob((b) => {
      if (b) resolve(b)
      else reject(new Error(`生成 ${size}x${size} PNG 失败`))
    }, 'image/png')
  })

  const pngBytes = new Uint8Array(await blob.arrayBuffer())
  const previewUrl = URL.createObjectURL(blob)
  return { size, pngBytes, previewUrl }
}

/**
 * Packs one or more PNG-encoded square icons into a standard Windows .ico binary.
 */
export function buildIcoFile(icons: { size: number; pngBytes: Uint8Array }[]): Uint8Array {
  if (icons.length === 0) {
    throw new Error('请至少选择一个输出尺寸')
  }

  const headerSize = 6
  const dirEntrySize = 16
  const directorySize = dirEntrySize * icons.length
  const totalDataSize = icons.reduce((sum, item) => sum + item.pngBytes.length, 0)

  const buffer = new ArrayBuffer(headerSize + directorySize + totalDataSize)
  const view = new DataView(buffer)
  const out = new Uint8Array(buffer)

  // ICONDIR header
  view.setUint16(0, 0, true) // Reserved
  view.setUint16(2, 1, true) // Type: 1 = ICO
  view.setUint16(4, icons.length, true) // Image count

  let dataOffset = headerSize + directorySize

  for (let i = 0; i < icons.length; i++) {
    const { size, pngBytes } = icons[i]
    const entryOffset = headerSize + i * dirEntrySize
    const dimByte = size >= 256 ? 0 : size

    view.setUint8(entryOffset + 0, dimByte) // Width
    view.setUint8(entryOffset + 1, dimByte) // Height
    view.setUint8(entryOffset + 2, 0) // Color palette count
    view.setUint8(entryOffset + 3, 0) // Reserved
    view.setUint16(entryOffset + 4, 1, true) // Color planes
    view.setUint16(entryOffset + 6, 32, true) // Bits per pixel
    view.setUint32(entryOffset + 8, pngBytes.length, true) // Image data size
    view.setUint32(entryOffset + 12, dataOffset, true) // Image data offset

    out.set(pngBytes, dataOffset)
    dataOffset += pngBytes.length
  }

  return out
}
