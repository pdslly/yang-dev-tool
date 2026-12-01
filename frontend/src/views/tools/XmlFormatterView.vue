<script setup lang="ts">
import { ref } from 'vue'
import { Sparkles, Minimize2 } from 'lucide-vue-next'
import ToolPage from '@/components/tool/ToolPage.vue'
import SplitPane from '@/components/tool/SplitPane.vue'
import CodeEditor from '@/components/tool/CodeEditor.vue'
import CopyButton from '@/components/tool/CopyButton.vue'
import ClearButton from '@/components/tool/ClearButton.vue'
import ErrorMessage from '@/components/tool/ErrorMessage.vue'

const input = ref('')
const output = ref('')
const indent = ref(2)
const errorMsg = ref('')

function formatXml(xml: string, spaces: number): string {
  const parser = new DOMParser()
  const doc = parser.parseFromString(xml, 'application/xml')
  const parserErr = doc.querySelector('parsererror')
  if (parserErr) {
    throw new Error(parserErr.textContent || 'XML 语法错误')
  }
  const padStr = ' '.repeat(spaces)
  const reg = /(>)(<)(\/*)/g
  const normalized = xml.trim().replace(/>\s+</g, '><').replace(reg, '$1\n$2$3')
  let pad = 0
  return normalized
    .split('\n')
    .map((line) => {
      let indentDelta = 0
      if (line.match(/.+<\/\w[^>]*>$/)) {
        indentDelta = 0
      } else if (line.match(/^<\/\w/)) {
        if (pad > 0) pad -= 1
      } else if (line.match(/^<\w([^>]*[^/])?>.*$/)) {
        indentDelta = 1
      }
      const padded = padStr.repeat(pad) + line
      pad += indentDelta
      return padded
    })
    .join('\n')
}

function handleFormat() {
  errorMsg.value = ''
  if (!input.value.trim()) {
    output.value = ''
    return
  }
  try {
    output.value = formatXml(input.value, indent.value)
  } catch (e: any) {
    errorMsg.value = String(e?.message || e)
  }
}

function handleMinify() {
  errorMsg.value = ''
  if (!input.value.trim()) {
    output.value = ''
    return
  }
  try {
    const parser = new DOMParser()
    const doc = parser.parseFromString(input.value, 'application/xml')
    if (doc.querySelector('parsererror')) {
      throw new Error('XML 语法错误')
    }
    output.value = input.value.trim().replace(/>\s+</g, '><')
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
        @click="handleFormat"
      >
        <Sparkles :size="14" />
        <span>格式化</span>
      </button>
      <button
        type="button"
        class="h-8 px-3 rounded-md bg-[var(--card-bg)] hover:bg-[var(--card-hover-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] flex items-center gap-1.5 cursor-pointer"
        @click="handleMinify"
      >
        <Minimize2 :size="14" />
        <span>压缩</span>
      </button>
      <label class="flex items-center gap-1.5 text-xs text-[var(--text-secondary)] ml-2">
        <span>缩进:</span>
        <select
          v-model.number="indent"
          class="h-7 px-2 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] outline-none"
        >
          <option :value="2">2 空格</option>
          <option :value="4">4 空格</option>
        </select>
      </label>
    </template>

    <ErrorMessage v-if="errorMsg" :message="errorMsg" class="mb-3" />

    <SplitPane>
      <template #left>
        <div class="flex items-center justify-between mb-1.5">
          <span class="text-xs font-medium text-[var(--text-secondary)]">输入 XML</span>
          <ClearButton :disabled="!input && !output" @click="input = ''; output = ''; errorMsg = ''" />
        </div>
        <div class="flex-1 min-h-0">
          <CodeEditor v-model="input" language="xml" placeholder="在此输入 XML..." />
        </div>
      </template>
      <template #right>
        <div class="flex items-center justify-between mb-1.5">
          <span class="text-xs font-medium text-[var(--text-secondary)]">输出结果</span>
          <CopyButton :text="output" />
        </div>
        <div class="flex-1 min-h-0">
          <CodeEditor v-model="output" language="xml" readonly />
        </div>
      </template>
    </SplitPane>
  </ToolPage>
</template>
