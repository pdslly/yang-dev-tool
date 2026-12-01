<script setup lang="ts">
import { ref } from 'vue'
import { PlugZap } from 'lucide-vue-next'
import ToolPage from '@/components/tool/ToolPage.vue'
import ErrorMessage from '@/components/tool/ErrorMessage.vue'

interface TCPResult {
  connected: boolean
  latencyMs: number
  response: string
  error: string
}

const host = ref('127.0.0.1')
const port = ref(80)
const payload = ref('')
const timeoutSec = ref(5)
const loading = ref(false)
const result = ref<TCPResult | null>(null)
const errorMsg = ref('')

const netBinding = () => (window as any)?.go?.network?.NetworkService

async function testTcp() {
  errorMsg.value = ''
  const svc = netBinding()
  if (!svc) {
    errorMsg.value = '需要在 Wails 桌面环境中运行以执行 TCP 连接测试'
    return
  }
  loading.value = true
  try {
    result.value = await svc.TCPTest(host.value, port.value, payload.value, timeoutSec.value)
  } catch (e: any) {
    errorMsg.value = String(e?.message || e)
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <ToolPage>
    <template #toolbar>
      <input
        v-model="host"
        type="text"
        placeholder="主机 / IP"
        class="h-8 px-3 w-52 rounded-md bg-[var(--input-bg)] border border-[var(--border)] font-mono text-xs text-[var(--text-primary)] outline-none focus:border-[var(--primary)]"
      />
      <input
        v-model.number="port"
        type="number"
        min="1"
        max="65535"
        placeholder="端口"
        class="h-8 px-3 w-24 rounded-md bg-[var(--input-bg)] border border-[var(--border)] font-mono text-xs text-[var(--text-primary)] outline-none focus:border-[var(--primary)]"
      />
      <label class="flex items-center gap-1 text-xs text-[var(--text-secondary)]">
        <span>超时(s):</span>
        <input v-model.number="timeoutSec" type="number" min="1" max="30" class="w-14 h-8 px-2 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)]" />
      </label>
      <button
        type="button"
        :disabled="loading"
        class="h-8 px-4 rounded-md bg-[var(--primary)] hover:bg-[var(--primary-hover)] disabled:opacity-50 text-white text-xs font-medium flex items-center gap-1.5 cursor-pointer"
        @click="testTcp"
      >
        <PlugZap :size="13" />
        <span>{{ loading ? '连接中...' : '测试连接' }}</span>
      </button>
    </template>

    <ErrorMessage v-if="errorMsg" :message="errorMsg" class="mb-3" />

    <div class="mb-4">
      <label class="block text-xs font-medium text-[var(--text-secondary)] mb-1.5">
        可选发送报文 (连接成功后发送并尝试读取响应)
      </label>
      <textarea
        v-model="payload"
        rows="4"
        placeholder="例如 PING\r\n 或 HEAD / HTTP/1.1\r\nHost: example.com\r\n\r\n"
        class="w-full p-3 rounded-md bg-[var(--input-bg)] border border-[var(--border)] font-mono text-xs resize-none outline-none focus:border-[var(--primary)]"
      />
    </div>

    <div v-if="result" class="p-4 rounded-lg bg-[var(--card-bg)] border border-[var(--border)] space-y-3 text-xs">
      <div class="flex items-center gap-4">
        <span
          class="px-2 py-0.5 rounded font-medium"
          :class="result.connected ? 'bg-[var(--success)]/20 text-[var(--success)]' : 'bg-[var(--danger)]/20 text-[var(--danger)]'"
        >
          {{ result.connected ? 'TCP 连接成功' : 'TCP 连接失败' }}
        </span>
        <span class="font-mono text-[var(--text-secondary)]">耗时: {{ result.latencyMs }} ms</span>
      </div>
      <div v-if="result.error" class="text-[var(--danger)] font-mono selectable">{{ result.error }}</div>
      <div v-if="result.response">
        <div class="text-[var(--text-secondary)] mb-1">服务端响应:</div>
        <pre class="p-3 rounded bg-[var(--input-bg)] font-mono overflow-auto max-h-60 selectable">{{ result.response }}</pre>
      </div>
    </div>
  </ToolPage>
</template>
