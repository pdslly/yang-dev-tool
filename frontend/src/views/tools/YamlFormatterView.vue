<script setup lang="ts">
import { ref } from 'vue'
import { Sparkles } from 'lucide-vue-next'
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

const convBinding = () => (window as any)?.go?.converter?.ConverterService

async function handleFormat() {
  errorMsg.value = ''
  if (!input.value.trim()) {
    output.value = ''
    return
  }
  const svc = convBinding()
  if (!svc) {
    errorMsg.value = '需要在 Wails 桌面环境中运行以使用 YAML 格式化服务'
    return
  }
  try {
    output.value = await svc.FormatYAML(input.value, indent.value)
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
        <span>格式化 & 校验 YAML</span>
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
          <span class="text-xs font-medium text-[var(--text-secondary)]">输入 YAML</span>
          <ClearButton :disabled="!input && !output" @click="input = ''; output = ''; errorMsg = ''" />
        </div>
        <div class="flex-1 min-h-0">
          <CodeEditor v-model="input" language="yaml" placeholder="在此输入 YAML 配置..." />
        </div>
      </template>
      <template #right>
        <div class="flex items-center justify-between mb-1.5">
          <span class="text-xs font-medium text-[var(--text-secondary)]">输出结果</span>
          <CopyButton :text="output" />
        </div>
        <div class="flex-1 min-h-0">
          <CodeEditor v-model="output" language="yaml" readonly />
        </div>
      </template>
    </SplitPane>
  </ToolPage>
</template>
