<script setup lang="ts">
import { ref } from 'vue'
import { ArrowRightLeft } from 'lucide-vue-next'
import ToolPage from '@/components/tool/ToolPage.vue'
import SplitPane from '@/components/tool/SplitPane.vue'
import CodeEditor from '@/components/tool/CodeEditor.vue'
import CopyButton from '@/components/tool/CopyButton.vue'
import ClearButton from '@/components/tool/ClearButton.vue'
import ErrorMessage from '@/components/tool/ErrorMessage.vue'

const direction = ref<'json2yaml' | 'yaml2json'>('json2yaml')
const input = ref('')
const output = ref('')
const errorMsg = ref('')

const convBinding = () => (window as any)?.go?.converter?.ConverterService

async function convert() {
  errorMsg.value = ''
  if (!input.value.trim()) {
    output.value = ''
    return
  }
  const svc = convBinding()
  if (!svc) {
    errorMsg.value = '需要在 Wails 桌面环境中运行以使用 YAML 转换服务'
    return
  }
  try {
    if (direction.value === 'json2yaml') {
      output.value = await svc.JSONToYAML(input.value)
    } else {
      output.value = await svc.YAMLToJSON(input.value, 2)
    }
  } catch (e: any) {
    errorMsg.value = String(e?.message || e)
  }
}

function toggleDirection() {
  direction.value = direction.value === 'json2yaml' ? 'yaml2json' : 'json2yaml'
  if (output.value) {
    input.value = output.value
    convert()
  }
}

function clearAll() {
  input.value = ''
  output.value = ''
  errorMsg.value = ''
}
</script>

<template>
  <ToolPage>
    <template #toolbar>
      <button
        type="button"
        class="h-8 px-3 rounded-md bg-[var(--primary)] hover:bg-[var(--primary-hover)] text-white text-xs font-medium cursor-pointer"
        @click="convert"
      >
        {{ direction === 'json2yaml' ? 'JSON → YAML 转换' : 'YAML → JSON 转换' }}
      </button>
      <button
        type="button"
        class="h-8 px-3 rounded-md bg-[var(--card-bg)] hover:bg-[var(--card-hover-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] flex items-center gap-1.5 cursor-pointer"
        @click="toggleDirection"
      >
        <ArrowRightLeft :size="13" />
        <span>切换方向</span>
      </button>
    </template>

    <ErrorMessage v-if="errorMsg" :message="errorMsg" class="mb-3" />

    <SplitPane>
      <template #left>
        <div class="flex items-center justify-between mb-1.5">
          <span class="text-xs font-medium text-[var(--text-secondary)]">
            输入 ({{ direction === 'json2yaml' ? 'JSON' : 'YAML' }})
          </span>
          <ClearButton :disabled="!input && !output" @click="clearAll" />
        </div>
        <div class="flex-1 min-h-0">
          <CodeEditor
            v-model="input"
            :language="direction === 'json2yaml' ? 'json' : 'yaml'"
            placeholder="在此输入内容..."
          />
        </div>
      </template>

      <template #right>
        <div class="flex items-center justify-between mb-1.5">
          <span class="text-xs font-medium text-[var(--text-secondary)]">
            输出 ({{ direction === 'json2yaml' ? 'YAML' : 'JSON' }})
          </span>
          <CopyButton :text="output" />
        </div>
        <div class="flex-1 min-h-0">
          <CodeEditor
            v-model="output"
            :language="direction === 'json2yaml' ? 'yaml' : 'json'"
            readonly
          />
        </div>
      </template>
    </SplitPane>
  </ToolPage>
</template>
