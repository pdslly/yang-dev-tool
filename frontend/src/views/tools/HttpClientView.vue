<script setup lang="ts">
import { ref } from 'vue'
import { Send, Plus, Trash2 } from 'lucide-vue-next'
import ToolPage from '@/components/tool/ToolPage.vue'
import CopyButton from '@/components/tool/CopyButton.vue'
import ErrorMessage from '@/components/tool/ErrorMessage.vue'

interface HTTPResponse {
  statusCode: number
  status: string
  headers: Record<string, string>
  body: string
  durationMs: number
  sizeBytes: number
}

const method = ref('GET')
const url = ref('https://httpbin.org/get')
const headers = ref<{ key: string; value: string }[]>([
  { key: 'Content-Type', value: 'application/json' },
])
const body = ref('')
const activeTab = ref<'body' | 'headers'>('body')
const respTab = ref<'body' | 'headers'>('body')
const loading = ref(false)
const response = ref<HTTPResponse | null>(null)
const errorMsg = ref('')

const netBinding = () => (window as any)?.go?.network?.NetworkService

async function sendRequest() {
  errorMsg.value = ''
  const svc = netBinding()
  if (!svc) {
    errorMsg.value = '需要在 Wails 桌面环境中运行以发送本地 HTTP 请求（无浏览器 CORS 限制）'
    return
  }
  const hdrMap: Record<string, string> = {}
  for (const h of headers.value) {
    if (h.key.trim()) hdrMap[h.key.trim()] = h.value
  }
  loading.value = true
  try {
    response.value = await svc.SendHTTPRequest({
      method: method.value,
      url: url.value,
      headers: hdrMap,
      body: body.value,
    })
  } catch (e: any) {
    errorMsg.value = String(e?.message || e)
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <ToolPage>
    <div class="flex items-center gap-2 mb-3">
      <select
        v-model="method"
        class="h-9 px-3 rounded-md bg-[var(--card-bg)] border border-[var(--border)] font-mono text-xs font-semibold text-[var(--primary)] outline-none"
      >
        <option>GET</option>
        <option>POST</option>
        <option>PUT</option>
        <option>PATCH</option>
        <option>DELETE</option>
        <option>HEAD</option>
      </select>
      <input
        v-model="url"
        type="text"
        placeholder="https://api.example.com/v1/resource"
        class="flex-1 h-9 px-3 rounded-md bg-[var(--input-bg)] border border-[var(--border)] font-mono text-xs text-[var(--text-primary)] outline-none focus:border-[var(--primary)]"
        @keyup.enter="sendRequest"
      />
      <button
        type="button"
        :disabled="loading"
        class="h-9 px-4 rounded-md bg-[var(--primary)] hover:bg-[var(--primary-hover)] disabled:opacity-50 text-white text-xs font-medium flex items-center gap-1.5 cursor-pointer"
        @click="sendRequest"
      >
        <Send :size="13" />
        <span>{{ loading ? '发送中...' : '发送' }}</span>
      </button>
    </div>

    <ErrorMessage v-if="errorMsg" :message="errorMsg" class="mb-3" />

    <div class="grid grid-cols-1 lg:grid-cols-2 gap-4 flex-1 min-h-0">
      <!-- Request config -->
      <div class="flex flex-col rounded-lg bg-[var(--card-bg)] border border-[var(--border)] overflow-hidden min-h-[240px]">
        <div class="flex items-center border-b border-[var(--border)] px-3 pt-2 gap-4 text-xs">
          <button
            type="button"
            class="pb-2 border-b-2 cursor-pointer"
            :class="activeTab === 'body' ? 'border-[var(--primary)] text-[var(--text-primary)] font-medium' : 'border-transparent text-[var(--text-secondary)]'"
            @click="activeTab = 'body'"
          >
            Body
          </button>
          <button
            type="button"
            class="pb-2 border-b-2 cursor-pointer"
            :class="activeTab === 'headers' ? 'border-[var(--primary)] text-[var(--text-primary)] font-medium' : 'border-transparent text-[var(--text-secondary)]'"
            @click="activeTab = 'headers'"
          >
            Headers ({{ headers.length }})
          </button>
        </div>

        <div v-if="activeTab === 'body'" class="flex-1 p-3 flex flex-col">
          <textarea
            v-model="body"
            placeholder='{"key": "value"}'
            class="flex-1 w-full p-2.5 rounded bg-[var(--input-bg)] border border-[var(--border)] font-mono text-xs resize-none outline-none"
          />
        </div>

        <div v-else class="flex-1 p-3 overflow-y-auto space-y-2">
          <div v-for="(h, idx) in headers" :key="idx" class="flex items-center gap-2">
            <input v-model="h.key" type="text" placeholder="Header Key" class="flex-1 h-7 px-2 rounded bg-[var(--input-bg)] border border-[var(--border)] font-mono text-xs outline-none" />
            <input v-model="h.value" type="text" placeholder="Value" class="flex-1 h-7 px-2 rounded bg-[var(--input-bg)] border border-[var(--border)] font-mono text-xs outline-none" />
            <button type="button" class="text-[var(--text-muted)] hover:text-[var(--danger)] cursor-pointer" @click="headers.splice(idx, 1)">
              <Trash2 :size="13" />
            </button>
          </div>
          <button
            type="button"
            class="h-7 px-2.5 rounded bg-[var(--app-bg)] border border-[var(--border)] text-xs flex items-center gap-1 cursor-pointer"
            @click="headers.push({ key: '', value: '' })"
          >
            <Plus :size="12" /> 添加 Header
          </button>
        </div>
      </div>

      <!-- Response -->
      <div class="flex flex-col rounded-lg bg-[var(--card-bg)] border border-[var(--border)] overflow-hidden min-h-[240px]">
        <div class="flex items-center justify-between border-b border-[var(--border)] px-3 pt-2 text-xs">
          <div class="flex items-center gap-4">
            <button
              type="button"
              class="pb-2 border-b-2 cursor-pointer"
              :class="respTab === 'body' ? 'border-[var(--primary)] text-[var(--text-primary)] font-medium' : 'border-transparent text-[var(--text-secondary)]'"
              @click="respTab = 'body'"
            >
              响应体
            </button>
            <button
              type="button"
              class="pb-2 border-b-2 cursor-pointer"
              :class="respTab === 'headers' ? 'border-[var(--primary)] text-[var(--text-primary)] font-medium' : 'border-transparent text-[var(--text-secondary)]'"
              @click="respTab = 'headers'"
            >
              响应头
            </button>
          </div>

          <div v-if="response" class="flex items-center gap-3 pb-1.5">
            <span
              class="font-mono font-semibold"
              :class="response.statusCode < 400 ? 'text-[var(--success)]' : 'text-[var(--danger)]'"
            >
              {{ response.statusCode }}
            </span>
            <span class="font-mono text-[var(--text-secondary)]">{{ response.durationMs }} ms</span>
            <CopyButton :text="response.body" label="" />
          </div>
        </div>

        <div v-if="!response" class="flex-1 flex items-center justify-center text-xs text-[var(--text-muted)]">
          发送请求后在此查看响应
        </div>
        <pre
          v-else-if="respTab === 'body'"
          class="flex-1 p-3 font-mono text-xs overflow-auto whitespace-pre-wrap break-all selectable"
        >{{ response.body }}</pre>
        <div v-else class="flex-1 p-3 overflow-auto space-y-1 font-mono text-xs selectable">
          <div v-for="(val, key) in response.headers" :key="key" class="flex gap-2">
            <span class="text-[var(--primary)] shrink-0">{{ key }}:</span>
            <span class="text-[var(--text-primary)] break-all">{{ val }}</span>
          </div>
        </div>
      </div>
    </div>
  </ToolPage>
</template>
