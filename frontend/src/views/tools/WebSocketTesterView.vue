<script setup lang="ts">
import { ref, onMounted, onUnmounted, nextTick } from 'vue'
import {
  Plug,
  Unplug,
  Send,
  SlidersHorizontal,
  Plus,
  Trash2,
  Activity,
  Sparkles,
} from 'lucide-vue-next'
import ToolPage from '@/components/tool/ToolPage.vue'
import ClearButton from '@/components/tool/ClearButton.vue'
import ErrorMessage from '@/components/tool/ErrorMessage.vue'

interface LogEntry {
  id: number
  type: string
  direction: string
  data: string
  timestamp: string
}

const mode = ref<'client' | 'server'>('client')
const url = ref('wss://echo.websocket.events')
const listenPort = ref(8080)
const connected = ref(false)
const showOptions = ref(false)

// wscat options
const headers = ref<{ key: string; value: string }[]>([])
const origin = ref('')
const subprotocols = ref('')
const basicAuth = ref('')
const insecureSkipVerify = ref(false)
const showPingPong = ref(true)
const enableSlash = ref(true)
const formatJson = ref(true)

const messageInput = ref('')
const logs = ref<LogEntry[]>([])
const errorMsg = ref('')
const logContainerRef = ref<HTMLDivElement | null>(null)
let nextLogId = 1

const wsBinding = () => (window as any)?.go?.network?.WebSocketService

function appendLog(entry: Omit<LogEntry, 'id'>) {
  logs.value.push({ id: nextLogId++, ...entry })
  if (logs.value.length > 500) {
    logs.value.shift()
  }
  nextTick(() => {
    if (logContainerRef.value) {
      logContainerRef.value.scrollTop = logContainerRef.value.scrollHeight
    }
  })
}

function tryFormatJson(text: string): string {
  if (!formatJson.value) return text
  const t = text.trim()
  if ((t.startsWith('{') && t.endsWith('}')) || (t.startsWith('[') && t.endsWith(']'))) {
    try {
      return JSON.stringify(JSON.parse(t), null, 2)
    } catch {
      return text
    }
  }
  return text
}

async function handleConnect() {
  errorMsg.value = ''
  const svc = wsBinding()
  if (!svc) {
    errorMsg.value = '需要在 Wails 桌面环境中运行以使用 WebSocket 测试引擎'
    return
  }

  try {
    if (mode.value === 'client') {
      const hdrMap: Record<string, string> = {}
      for (const h of headers.value) {
        if (h.key.trim()) hdrMap[h.key.trim()] = h.value
      }
      const subs = subprotocols.value
        .split(',')
        .map((s) => s.trim())
        .filter(Boolean)

      await svc.Connect({
        url: url.value,
        headers: hdrMap,
        origin: origin.value,
        subprotocols: subs,
        basicAuth: basicAuth.value,
        insecureSkipVerify: insecureSkipVerify.value,
        showPingPong: showPingPong.value,
        enableSlash: enableSlash.value,
      })
    } else {
      await svc.Listen(listenPort.value, showPingPong.value)
    }
    connected.value = true
  } catch (e: any) {
    errorMsg.value = String(e?.message || e)
    connected.value = false
  }
}

async function handleDisconnect() {
  errorMsg.value = ''
  const svc = wsBinding()
  if (!svc) return
  try {
    await svc.Disconnect()
    connected.value = false
  } catch (e: any) {
    errorMsg.value = String(e?.message || e)
  }
}

async function handleSend() {
  errorMsg.value = ''
  if (!messageInput.value) return
  const svc = wsBinding()
  if (!svc) return
  try {
    await svc.SendMessage(messageInput.value)
    messageInput.value = ''
  } catch (e: any) {
    errorMsg.value = String(e?.message || e)
  }
}

async function sendQuickPing() {
  errorMsg.value = ''
  const svc = wsBinding()
  if (!svc) return
  try {
    await svc.SendMessage('/ping')
  } catch (e: any) {
    errorMsg.value = String(e?.message || e)
  }
}

function beautifyInput() {
  try {
    messageInput.value = JSON.stringify(JSON.parse(messageInput.value), null, 2)
  } catch {
    // ignore non-JSON
  }
}

function badgeInfo(entry: LogEntry) {
  if (entry.type === 'ping') return { label: 'PING', cls: 'bg-[var(--warning)]/20 text-[var(--warning)]' }
  if (entry.type === 'pong') return { label: 'PONG', cls: 'bg-[var(--warning)]/20 text-[var(--warning)]' }
  if (entry.direction === 'out') return { label: '发送 ↑', cls: 'bg-[var(--primary)]/20 text-[var(--primary)]' }
  if (entry.direction === 'in') return { label: '接收 ↓', cls: 'bg-[var(--success)]/20 text-[var(--success)]' }
  if (entry.type === 'error') return { label: '错误', cls: 'bg-[var(--danger)]/20 text-[var(--danger)]' }
  return { label: '系统', cls: 'bg-[var(--app-bg)] text-[var(--text-secondary)]' }
}

onMounted(() => {
  const rt = (window as any)?.runtime
  if (rt?.EventsOn) {
    rt.EventsOn('ws:event', (ev: any) => {
      if (!ev) return
      if (ev.type === 'closed') {
        connected.value = false
      } else if (ev.type === 'connected' || ev.type === 'listening') {
        connected.value = true
      }
      appendLog({
        type: ev.type || 'info',
        direction: ev.direction || 'system',
        data: ev.data || '',
        timestamp: ev.timestamp || '',
      })
    })
  }
})

onUnmounted(() => {
  const rt = (window as any)?.runtime
  rt?.EventsOff?.('ws:event')
  wsBinding()?.Disconnect?.()
})
</script>

<template>
  <ToolPage>
    <!-- Top connection bar -->
    <div class="flex flex-wrap items-center gap-2 mb-3">
      <div class="flex rounded-md overflow-hidden border border-[var(--border)]">
        <button
          type="button"
          :disabled="connected"
          class="h-9 px-3 text-xs cursor-pointer disabled:opacity-60"
          :class="mode === 'client' ? 'bg-[var(--primary)] text-white font-medium' : 'bg-[var(--card-bg)] text-[var(--text-secondary)]'"
          @click="mode = 'client'"
        >
          客户端 (-c)
        </button>
        <button
          type="button"
          :disabled="connected"
          class="h-9 px-3 text-xs cursor-pointer disabled:opacity-60"
          :class="mode === 'server' ? 'bg-[var(--primary)] text-white font-medium' : 'bg-[var(--card-bg)] text-[var(--text-secondary)]'"
          @click="mode = 'server'"
        >
          服务端 (-l)
        </button>
      </div>

      <input
        v-if="mode === 'client'"
        v-model="url"
        :disabled="connected"
        type="text"
        placeholder="ws://127.0.0.1:8080 或 wss://..."
        class="flex-1 min-w-[220px] h-9 px-3 rounded-md bg-[var(--input-bg)] border border-[var(--border)] font-mono text-xs text-[var(--text-primary)] outline-none focus:border-[var(--primary)] disabled:opacity-60"
        @keyup.enter="!connected && handleConnect()"
      />
      <div v-else class="flex items-center gap-2">
        <span class="text-xs text-[var(--text-secondary)]">监听端口:</span>
        <input
          v-model.number="listenPort"
          :disabled="connected"
          type="number"
          min="1"
          max="65535"
          class="w-28 h-9 px-3 rounded-md bg-[var(--input-bg)] border border-[var(--border)] font-mono text-xs text-[var(--text-primary)] outline-none"
        />
      </div>

      <button
        v-if="!connected"
        type="button"
        class="h-9 px-4 rounded-md bg-[var(--primary)] hover:bg-[var(--primary-hover)] text-white text-xs font-medium flex items-center gap-1.5 cursor-pointer"
        @click="handleConnect"
      >
        <Plug :size="14" />
        <span>{{ mode === 'client' ? '连接' : '启动监听' }}</span>
      </button>
      <button
        v-else
        type="button"
        class="h-9 px-4 rounded-md bg-[#d32f2f] hover:bg-[#b71c1c] text-white text-xs font-medium flex items-center gap-1.5 cursor-pointer"
        @click="handleDisconnect"
      >
        <Unplug :size="14" />
        <span>{{ mode === 'client' ? '断开连接' : '停止监听' }}</span>
      </button>

      <button
        type="button"
        class="h-9 px-3 rounded-md border border-[var(--border)] bg-[var(--card-bg)] hover:bg-[var(--card-hover-bg)] text-xs text-[var(--text-primary)] flex items-center gap-1.5 cursor-pointer"
        @click="showOptions = !showOptions"
      >
        <SlidersHorizontal :size="13" />
        <span>wscat 选项</span>
      </button>
    </div>

    <!-- Collapsible wscat options -->
    <div
      v-if="showOptions"
      class="p-3.5 rounded-lg bg-[var(--card-bg)] border border-[var(--border)] mb-3 space-y-3 text-xs"
    >
      <div v-if="mode === 'client'" class="grid grid-cols-1 md:grid-cols-3 gap-3">
        <div>
          <label class="block text-[var(--text-secondary)] mb-1">Subprotocols (-s, 逗号分隔)</label>
          <input v-model="subprotocols" type="text" placeholder="如 graphql-ws, chat" class="w-full h-7 px-2 rounded bg-[var(--input-bg)] border border-[var(--border)] font-mono outline-none" />
        </div>
        <div>
          <label class="block text-[var(--text-secondary)] mb-1">Origin (-o)</label>
          <input v-model="origin" type="text" placeholder="https://example.com" class="w-full h-7 px-2 rounded bg-[var(--input-bg)] border border-[var(--border)] font-mono outline-none" />
        </div>
        <div>
          <label class="block text-[var(--text-secondary)] mb-1">Basic Auth (--auth)</label>
          <input v-model="basicAuth" type="text" placeholder="username:password" class="w-full h-7 px-2 rounded bg-[var(--input-bg)] border border-[var(--border)] font-mono outline-none" />
        </div>
      </div>

      <div v-if="mode === 'client'" class="space-y-1.5">
        <div class="flex items-center justify-between">
          <span class="text-[var(--text-secondary)]">自定义 Headers (-H)</span>
          <button
            type="button"
            class="h-6 px-2 rounded bg-[var(--app-bg)] border border-[var(--border)] flex items-center gap-1 cursor-pointer"
            @click="headers.push({ key: '', value: '' })"
          >
            <Plus :size="11" /> 添加
          </button>
        </div>
        <div v-for="(h, idx) in headers" :key="idx" class="flex items-center gap-2">
          <input v-model="h.key" type="text" placeholder="Header Key" class="flex-1 h-7 px-2 rounded bg-[var(--input-bg)] border border-[var(--border)] font-mono outline-none" />
          <input v-model="h.value" type="text" placeholder="Value" class="flex-1 h-7 px-2 rounded bg-[var(--input-bg)] border border-[var(--border)] font-mono outline-none" />
          <button type="button" class="text-[var(--text-muted)] hover:text-[var(--danger)] cursor-pointer" @click="headers.splice(idx, 1)">
            <Trash2 :size="13" />
          </button>
        </div>
      </div>

      <div class="flex flex-wrap items-center gap-4 pt-1 border-t border-[var(--border)]">
        <label v-if="mode === 'client'" class="flex items-center gap-1.5 cursor-pointer">
          <input v-model="insecureSkipVerify" type="checkbox" class="accent-[var(--primary)]" />
          <span>忽略 SSL 证书校验 (-n / --no-check)</span>
        </label>
        <label class="flex items-center gap-1.5 cursor-pointer">
          <input v-model="showPingPong" type="checkbox" class="accent-[var(--primary)]" />
          <span>显示 Ping / Pong 帧 (-P)</span>
        </label>
        <label class="flex items-center gap-1.5 cursor-pointer">
          <input v-model="enableSlash" type="checkbox" class="accent-[var(--primary)]" />
          <span>启用斜杠控制命令 (/ping, /pong, /close)</span>
        </label>
        <label class="flex items-center gap-1.5 cursor-pointer">
          <input v-model="formatJson" type="checkbox" class="accent-[var(--primary)]" />
          <span>自动格式化 JSON 消息</span>
        </label>
      </div>
    </div>

    <ErrorMessage v-if="errorMsg" :message="errorMsg" class="mb-3" />

    <!-- Message log -->
    <div class="flex items-center justify-between mb-1.5">
      <span class="text-xs font-medium text-[var(--text-secondary)]">
        通信日志 ({{ logs.length }})
      </span>
      <ClearButton :disabled="logs.length === 0" @click="logs = []" />
    </div>

    <div
      ref="logContainerRef"
      class="flex-1 min-h-0 p-3 rounded-md border border-[var(--border)] bg-[var(--input-bg)] overflow-y-auto space-y-2 mb-3 font-mono text-xs selectable"
    >
      <div v-if="logs.length === 0" class="h-full flex items-center justify-center text-[var(--text-muted)]">
        连接或监听后，收发消息与 Ping/Pong 帧将实时显示在此处
      </div>

      <div
        v-for="item in logs"
        :key="item.id"
        class="p-2 rounded bg-[var(--card-bg)]/60 border border-[var(--border)]/60"
      >
        <div class="flex items-center gap-2 mb-1">
          <span class="px-1.5 py-0.5 rounded text-[10px] font-semibold" :class="badgeInfo(item).cls">
            {{ badgeInfo(item).label }}
          </span>
          <span class="text-[10px] text-[var(--text-muted)]">{{ item.timestamp }}</span>
        </div>
        <pre class="whitespace-pre-wrap break-all text-[var(--text-primary)] m-0">{{ tryFormatJson(item.data) }}</pre>
      </div>
    </div>

    <!-- Message composer -->
    <div class="rounded-lg border border-[var(--border)] bg-[var(--card-bg)] p-2.5 space-y-2">
      <textarea
        v-model="messageInput"
        rows="3"
        :disabled="!connected"
        placeholder="输入要发送的消息（Ctrl+Enter 发送）；支持 wscat 命令：/ping [data]、/pong [data]、/close [code, reason]"
        class="w-full p-2 rounded bg-[var(--input-bg)] border border-[var(--border)] font-mono text-xs text-[var(--text-primary)] resize-none outline-none focus:border-[var(--primary)] disabled:opacity-50"
        @keydown.ctrl.enter.prevent="handleSend"
      />
      <div class="flex items-center justify-between">
        <div class="flex items-center gap-2">
          <button
            type="button"
            :disabled="!connected"
            class="h-7 px-2.5 rounded bg-[var(--app-bg)] hover:bg-[var(--card-hover-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] disabled:opacity-40 flex items-center gap-1 cursor-pointer"
            @click="sendQuickPing"
          >
            <Activity :size="12" />
            <span>发送 Ping</span>
          </button>
          <button
            type="button"
            :disabled="!messageInput"
            class="h-7 px-2.5 rounded bg-[var(--app-bg)] hover:bg-[var(--card-hover-bg)] border border-[var(--border)] text-xs text-[var(--text-secondary)] hover:text-[var(--text-primary)] disabled:opacity-40 flex items-center gap-1 cursor-pointer"
            @click="beautifyInput"
          >
            <Sparkles :size="12" />
            <span>美化 JSON</span>
          </button>
        </div>

        <button
          type="button"
          :disabled="!connected || !messageInput"
          class="h-8 px-4 rounded-md bg-[var(--primary)] hover:bg-[var(--primary-hover)] disabled:opacity-40 text-white text-xs font-medium flex items-center gap-1.5 cursor-pointer"
          @click="handleSend"
        >
          <Send :size="13" />
          <span>发送 (Ctrl+Enter)</span>
        </button>
      </div>
    </div>
  </ToolPage>
</template>
