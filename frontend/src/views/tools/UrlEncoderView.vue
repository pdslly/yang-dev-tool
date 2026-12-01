<script setup lang="ts">
import { ref, watch } from 'vue'
import ToolPage from '@/components/tool/ToolPage.vue'
import SplitPane from '@/components/tool/SplitPane.vue'
import CopyButton from '@/components/tool/CopyButton.vue'
import ClearButton from '@/components/tool/ClearButton.vue'
import ErrorMessage from '@/components/tool/ErrorMessage.vue'

const mode = ref<'encode' | 'decode'>('encode')
const componentMode = ref(true)
const input = ref('')
const output = ref('')
const queryParams = ref<{ key: string; value: string }[]>([])
const errorMsg = ref('')

const encBinding = () => (window as any)?.go?.encoding?.EncodingService

async function process() {
  errorMsg.value = ''
  queryParams.value = []
  if (!input.value) {
    output.value = ''
    return
  }
  const svc = encBinding()
  try {
    if (mode.value === 'encode') {
      output.value = svc
        ? await svc.URLEncode(input.value, componentMode.value)
        : componentMode.value
          ? encodeURIComponent(input.value)
          : encodeURI(input.value)
    } else {
      output.value = svc
        ? await svc.URLDecode(input.value, componentMode.value)
        : componentMode.value
          ? decodeURIComponent(input.value)
          : decodeURI(input.value)
    }

    const candidate = mode.value === 'decode' ? output.value : input.value
    if (candidate.includes('?') || candidate.includes('=')) {
      if (svc) {
        const parsed = await svc.ParseQueryString(candidate)
        queryParams.value = Array.isArray(parsed) ? parsed : []
      }
    }
  } catch (e: any) {
    output.value = ''
    errorMsg.value = String(e?.message || e)
  }
}

watch([input, mode, componentMode], process)

function clearAll() {
  input.value = ''
  output.value = ''
  queryParams.value = []
  errorMsg.value = ''
}
</script>

<template>
  <ToolPage>
    <template #toolbar>
      <div class="flex rounded-md overflow-hidden border border-[var(--border)]">
        <button
          type="button"
          class="h-8 px-3 text-xs transition-colors cursor-pointer"
          :class="
            mode === 'encode'
              ? 'bg-[var(--primary)] text-white font-medium'
              : 'bg-[var(--card-bg)] text-[var(--text-secondary)] hover:text-[var(--text-primary)]'
          "
          @click="mode = 'encode'"
        >
          URL 编码 (Encode)
        </button>
        <button
          type="button"
          class="h-8 px-3 text-xs transition-colors cursor-pointer"
          :class="
            mode === 'decode'
              ? 'bg-[var(--primary)] text-white font-medium'
              : 'bg-[var(--card-bg)] text-[var(--text-secondary)] hover:text-[var(--text-primary)]'
          "
          @click="mode = 'decode'"
        >
          URL 解码 (Decode)
        </button>
      </div>

      <label class="flex items-center gap-1.5 text-xs text-[var(--text-secondary)] cursor-pointer ml-2">
        <input v-model="componentMode" type="checkbox" class="accent-[var(--primary)]" />
        <span>Query 参数模式 (编码 ? & = / 等保留字符)</span>
      </label>
    </template>

    <ErrorMessage v-if="errorMsg" :message="errorMsg" class="mb-3" />

    <SplitPane class="flex-1 min-h-0">
      <template #left>
        <div class="flex items-center justify-between mb-1.5">
          <span class="text-xs font-medium text-[var(--text-secondary)]">输入内容</span>
          <ClearButton :disabled="!input" @click="clearAll" />
        </div>
        <textarea
          v-model="input"
          placeholder="输入 URL、Query String 或待编码文本..."
          class="flex-1 w-full p-3 rounded-md bg-[var(--input-bg)] border border-[var(--border)] text-[var(--text-primary)] font-mono text-[13px] resize-none outline-none focus:border-[var(--primary)]"
        />
      </template>

      <template #right>
        <div class="flex items-center justify-between mb-1.5">
          <span class="text-xs font-medium text-[var(--text-secondary)]">输出结果</span>
          <CopyButton :text="output" />
        </div>
        <textarea
          :value="output"
          readonly
          placeholder="转换结果..."
          class="flex-1 w-full p-3 rounded-md bg-[var(--input-bg)] border border-[var(--border)] text-[var(--text-primary)] font-mono text-[13px] resize-none outline-none"
        />
      </template>
    </SplitPane>

    <!-- Query String Params Table -->
    <div
      v-if="queryParams.length > 0"
      class="mt-4 rounded-md border border-[var(--border)] bg-[var(--card-bg)] overflow-hidden"
    >
      <div class="px-3 py-2 border-b border-[var(--border)] text-xs font-medium text-[var(--text-secondary)]">
        Query String 参数解析 ({{ queryParams.length }} 项)
      </div>
      <div class="max-h-40 overflow-y-auto">
        <table class="w-full text-xs text-left">
          <thead class="bg-[var(--app-bg)] text-[var(--text-secondary)]">
            <tr>
              <th class="px-3 py-1.5 font-medium w-1/3">Key</th>
              <th class="px-3 py-1.5 font-medium">Value</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-[var(--border)] font-mono selectable">
            <tr v-for="(p, idx) in queryParams" :key="idx">
              <td class="px-3 py-1.5 text-[var(--primary)]">{{ p.key }}</td>
              <td class="px-3 py-1.5 text-[var(--text-primary)] break-all">{{ p.value }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </ToolPage>
</template>
