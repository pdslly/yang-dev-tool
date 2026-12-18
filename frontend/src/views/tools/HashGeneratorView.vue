<script setup lang="ts">
import { ref, watch } from 'vue'
import { Upload } from 'lucide-vue-next'
import ToolPage from '@/components/tool/ToolPage.vue'
import CopyButton from '@/components/tool/CopyButton.vue'
import ClearButton from '@/components/tool/ClearButton.vue'
import { pickSingleFile } from '@/utils/filePicker'

interface HashResult {
  md5: string
  sha1: string
  sha256: string
  sha512: string
}

const input = ref('')
const uppercase = ref(false)
const fileName = ref('')
const hashes = ref<HashResult>({ md5: '', sha1: '', sha256: '', sha512: '' })

const fileBinding = () => (window as any)?.go?.file?.FileService

async function computeText() {
  fileName.value = ''
  if (!input.value) {
    hashes.value = { md5: '', sha1: '', sha256: '', sha512: '' }
    return
  }
  const svc = fileBinding()
  if (svc) {
    hashes.value = await svc.HashText(input.value)
  } else {
    const data = new TextEncoder().encode(input.value)
    const toHex = (buf: ArrayBuffer) =>
      Array.from(new Uint8Array(buf), (b) => b.toString(16).padStart(2, '0')).join('')
    const [s1, s256, s512] = await Promise.all([
      crypto.subtle.digest('SHA-1', data),
      crypto.subtle.digest('SHA-256', data),
      crypto.subtle.digest('SHA-512', data),
    ])
    hashes.value = {
      md5: '(浏览器预览模式不支持 MD5，桌面端支持)',
      sha1: toHex(s1),
      sha256: toHex(s256),
      sha512: toHex(s512),
    }
  }
}

async function loadFile(file: File) {
  fileName.value = file.name
  const buf = await file.arrayBuffer()
  const toHex = (b: ArrayBuffer) =>
    Array.from(new Uint8Array(b), (x) => x.toString(16).padStart(2, '0')).join('')
  const [s1, s256, s512] = await Promise.all([
    crypto.subtle.digest('SHA-1', buf),
    crypto.subtle.digest('SHA-256', buf),
    crypto.subtle.digest('SHA-512', buf),
  ])
  hashes.value = {
    md5: '-',
    sha1: toHex(s1),
    sha256: toHex(s256),
    sha512: toHex(s512),
  }
}

async function handleSelectFile() {
  const file = await pickSingleFile({ title: '选择要计算哈希的文件' })
  if (file) await loadFile(file)
}

function fmt(val: string) {
  return uppercase.value ? val.toUpperCase() : val
}

watch(input, computeText)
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
        <span>选择本地文件计算</span>
      </button>

      <label class="flex items-center gap-1.5 text-xs text-[var(--text-secondary)] cursor-pointer ml-2">
        <input v-model="uppercase" type="checkbox" class="accent-[var(--primary)]" />
        <span>大写输出</span>
      </label>

      <span v-if="fileName" class="text-xs text-[var(--primary)] ml-2">文件: {{ fileName }}</span>

      <div class="ml-auto">
        <ClearButton :disabled="!input && !fileName" @click="input = ''; fileName = ''; computeText()" />
      </div>
    </template>

    <textarea
      v-model="input"
      rows="4"
      placeholder="输入需要计算哈希的文本，或点击上方按钮选择本地文件..."
      class="w-full p-3 rounded-md bg-[var(--input-bg)] border border-[var(--border)] font-mono text-xs resize-none outline-none focus:border-[var(--primary)] mb-4"
    />

    <div class="space-y-3">
      <div
        v-for="row in [
          { label: 'MD5', val: hashes.md5 },
          { label: 'SHA-1', val: hashes.sha1 },
          { label: 'SHA-256', val: hashes.sha256 },
          { label: 'SHA-512', val: hashes.sha512 },
        ]"
        :key="row.label"
        class="p-3 rounded-lg bg-[var(--card-bg)] border border-[var(--border)]"
      >
        <div class="flex items-center justify-between mb-1">
          <span class="text-xs font-semibold text-[var(--text-secondary)]">{{ row.label }}</span>
          <CopyButton :text="fmt(row.val)" />
        </div>
        <div class="font-mono text-xs text-[var(--text-primary)] break-all selectable">
          {{ fmt(row.val) || '-' }}
        </div>
      </div>
    </div>
  </ToolPage>
</template>
