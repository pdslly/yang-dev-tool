interface PickedFileDTO {
  name: string
  path: string
  size: number
  mimeType: string
  dataBase64: string
}

export interface FilePickOptions {
  title?: string
  filterDisplay?: string
  filterPattern?: string
  accept?: string
}

function base64ToFile(dto: PickedFileDTO): File {
  const bin = atob(dto.dataBase64)
  const len = bin.length
  const bytes = new Uint8Array(len)
  for (let i = 0; i < len; i++) {
    bytes[i] = bin.charCodeAt(i)
  }
  return new File([bytes], dto.name, { type: dto.mimeType || 'application/octet-stream' })
}

function fallbackPickFiles(accept: string, multiple: boolean): Promise<File[]> {
  return new Promise((resolve) => {
    const input = document.createElement('input')
    input.type = 'file'
    if (accept) input.accept = accept
    input.multiple = multiple
    input.onchange = () => {
      resolve(input.files ? Array.from(input.files) : [])
    }
    input.oncancel = () => resolve([])
    input.click()
  })
}

export async function pickSingleFile(opts: FilePickOptions = {}): Promise<File | null> {
  const svc = (window as any)?.go?.file?.FileService
  if (svc?.SelectFile) {
    const dto: PickedFileDTO | null = await svc.SelectFile(
      opts.title || '选择文件',
      opts.filterDisplay || '所有文件',
      opts.filterPattern || '*.*'
    )
    return dto ? base64ToFile(dto) : null
  }
  const files = await fallbackPickFiles(opts.accept || '', false)
  return files[0] || null
}

export async function pickMultipleFiles(opts: FilePickOptions = {}): Promise<File[]> {
  const svc = (window as any)?.go?.file?.FileService
  if (svc?.SelectMultipleFiles) {
    const list: PickedFileDTO[] = await svc.SelectMultipleFiles(
      opts.title || '选择文件',
      opts.filterDisplay || '所有文件',
      opts.filterPattern || '*.*'
    )
    return Array.isArray(list) ? list.map(base64ToFile) : []
  }
  return fallbackPickFiles(opts.accept || '', true)
}
