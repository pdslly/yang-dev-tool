<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import {
  Send,
  Plus,
  Trash2,
  Import,
  FileCode2,
  Globe,
  History,
  Check,
  X,
} from 'lucide-vue-next'
import ToolPage from '@/components/tool/ToolPage.vue'
import CopyButton from '@/components/tool/CopyButton.vue'
import ErrorMessage from '@/components/tool/ErrorMessage.vue'
import { useAppStore } from '@/stores/appStore'
import { parseCurl, exportCurl } from '@/utils/curl'

interface HTTPResponse {
  statusCode: number
  status: string
  headers: Record<string, string>
  body: string
  durationMs: number
  sizeBytes: number
}

interface EnvVar {
  key: string
  value: string
}

interface HttpEnvironment {
  id: string
  name: string
  vars: EnvVar[]
}

interface HttpHistoryEntry {
  id: number
  method: string
  url: string
  headers: { key: string; value: string }[]
  body: string
  statusCode?: number
  durationMs?: number
  createdAt: string
}

const DEFAULT_ENVS: HttpEnvironment[] = [
  {
    id: 'dev',
    name: '开发环境 (dev)',
    vars: [
      { key: 'baseUrl', value: 'http://127.0.0.1:8080' },
      { key: 'token', value: '' },
    ],
  },
  {
    id: 'staging',
    name: '测试环境 (staging)',
    vars: [
      { key: 'baseUrl', value: 'https://staging-api.example.com' },
      { key: 'token', value: '' },
    ],
  },
  {
    id: 'prod',
    name: '生产环境 (prod)',
    vars: [
      { key: 'baseUrl', value: 'https://api.example.com' },
      { key: 'token', value: '' },
    ],
  },
]

const appStore = useAppStore()

const method = ref('GET')
const url = ref('https://httpbin.org/get')
const headers = ref<{ key: string; value: string }[]>([
  { key: 'Content-Type', value: 'application/json' },
])
const body = ref('')
const activeTab = ref<'body' | 'headers'>('body')
const respTab = ref<'body' | 'headers'>('body')
const formatJsonResp = ref(true)
const loading = ref(false)
const response = ref<HTTPResponse | null>(null)
const errorMsg = ref('')
const statusToast = ref('')

// Environments
const environments = ref<HttpEnvironment[]>(DEFAULT_ENVS)
const activeEnvId = ref<string>('none')
const envModalOpen = ref(false)

// cURL Import modal
const curlModalOpen = ref(false)
const curlInput = ref('')
const curlError = ref('')

// History modal
const historyModalOpen = ref(false)
const historyList = ref<HttpHistoryEntry[]>([])

const netBinding = () => (window as any)?.go?.network?.NetworkService
const storageBinding = () => (window as any)?.go?.storage?.Service

const activeEnv = computed(
  () => environments.value.find((e) => e.id === activeEnvId.value) || null
)

function resolveTemplate(text: string): string {
  const env = activeEnv.value
  if (!env || !text) return text
  const map = new Map<string, string>()
  for (const v of env.vars) {
    if (v.key.trim()) map.set(v.key.trim(), v.value)
  }
  return text.replace(/\{\{\s*([a-zA-Z0-9_.-]+)\s*\}\}/g, (full, key) => {
    return map.has(key) ? (map.get(key) as string) : full
  })
}

function showToast(msg: string) {
  statusToast.value = msg
  setTimeout(() => {
    if (statusToast.value === msg) statusToast.value = ''
  }, 2200)
}

async function persistEnvs() {
  await appStore.setSetting('httpEnvironments', JSON.stringify(environments.value))
  await appStore.setSetting('httpActiveEnvId', activeEnvId.value)
}

function addEnvironment() {
  const id = `env_${Date.now()}`
  environments.value.push({
    id,
    name: `自定义环境 ${environments.value.length + 1}`,
    vars: [{ key: 'baseUrl', value: 'http://localhost:3000' }],
  })
  activeEnvId.value = id
  persistEnvs()
}

function removeEnvironment(id: string) {
  environments.value = environments.value.filter((e) => e.id !== id)
  if (activeEnvId.value === id) {
    activeEnvId.value = 'none'
  }
  persistEnvs()
}

async function loadHistory() {
  const svc = storageBinding()
  if (!svc?.GetHistory) return
  try {
    const rows = await svc.GetHistory('http-client', 30)
    if (!Array.isArray(rows)) {
      historyList.value = []
      return
    }
    historyList.value = rows
      .map((r: any) => {
        try {
          const parsed = JSON.parse(r.content)
          return {
            id: r.id,
            method: parsed.method || 'GET',
            url: parsed.url || '',
            headers: Array.isArray(parsed.headers) ? parsed.headers : [],
            body: parsed.body || '',
            statusCode: parsed.statusCode,
            durationMs: parsed.durationMs,
            createdAt: r.createdAt ? new Date(r.createdAt).toLocaleString('zh-CN', { hour12: false }) : '',
          } as HttpHistoryEntry
        } catch {
          return null
        }
      })
      .filter((x): x is HttpHistoryEntry => Boolean(x))
  } catch {
    historyList.value = []
  }
}

async function recordHistory(res: HTTPResponse) {
  if (appStore.settings.enableHistory === 'false') return
  const svc = storageBinding()
  if (!svc?.AddHistory) return
  try {
    await svc.AddHistory(
      'http-client',
      JSON.stringify({
        method: method.value,
        url: url.value,
        headers: headers.value,
        body: body.value,
        statusCode: res.statusCode,
        durationMs: res.durationMs,
      })
    )
  } catch {
    // ignore history errors
  }
}

async function clearHttpHistory() {
  const svc = storageBinding()
  if (svc?.ClearHistory) {
    await svc.ClearHistory('http-client')
  }
  historyList.value = []
}

function restoreHistory(item: HttpHistoryEntry) {
  method.value = item.method
  url.value = item.url
  headers.value = item.headers.map((h) => ({ ...h }))
  body.value = item.body
  historyModalOpen.value = false
  showToast('已恢复历史请求配置')
}

async function sendRequest() {
  errorMsg.value = ''
  const svc = netBinding()
  if (!svc) {
    errorMsg.value = '需要在 Wails 桌面环境中运行以发送本地 HTTP 请求（无浏览器 CORS 限制）'
    return
  }

  const resolvedUrl = resolveTemplate(url.value)
  const resolvedBody = resolveTemplate(body.value)
  const hdrMap: Record<string, string> = {}
  for (const h of headers.value) {
    const k = resolveTemplate(h.key).trim()
    if (k) hdrMap[k] = resolveTemplate(h.value)
  }

  loading.value = true
  try {
    const res: HTTPResponse = await svc.SendHTTPRequest({
      method: method.value,
      url: resolvedUrl,
      headers: hdrMap,
      body: resolvedBody,
    })
    response.value = res
    await recordHistory(res)
  } catch (e: any) {
    errorMsg.value = String(e?.message || e)
  } finally {
    loading.value = false
  }
}

function handleImportCurl() {
  curlError.value = ''
  try {
    const parsed = parseCurl(curlInput.value)
    method.value = parsed.method
    url.value = parsed.url
    headers.value = parsed.headers.length > 0 ? parsed.headers : [{ key: 'Content-Type', value: 'application/json' }]
    body.value = parsed.body
    curlModalOpen.value = false
    curlInput.value = ''
    showToast('已导入 cURL 请求')
  } catch (e: any) {
    curlError.value = String(e?.message || e)
  }
}

async function handleExportCurl() {
  const cmd = exportCurl({
    method: method.value,
    url: resolveTemplate(url.value),
    headers: headers.value.map((h) => ({
      key: resolveTemplate(h.key),
      value: resolveTemplate(h.value),
    })),
    body: resolveTemplate(body.value),
  })
  await navigator.clipboard.writeText(cmd)
  showToast('已复制 cURL 命令到剪贴板')
}

const formattedResponseBody = computed(() => {
  if (!response.value) return ''
  const raw = response.value.body
  if (!formatJsonResp.value) return raw
  const trimmed = raw.trim()
  if ((trimmed.startsWith('{') && trimmed.endsWith('}')) || (trimmed.startsWith('[') && trimmed.endsWith(']'))) {
    try {
      return JSON.stringify(JSON.parse(trimmed), null, 2)
    } catch {
      return raw
    }
  }
  return raw
})

onMounted(() => {
  try {
    if (appStore.settings.httpEnvironments) {
      const parsed = JSON.parse(appStore.settings.httpEnvironments)
      if (Array.isArray(parsed) && parsed.length > 0) {
        environments.value = parsed
      }
    }
    if (appStore.settings.httpActiveEnvId) {
      activeEnvId.value = appStore.settings.httpActiveEnvId
    }
  } catch {
    // fallback to defaults
  }
})
</script>

<template>
  <ToolPage>
    <template #toolbar>
      <button
        type="button"
        class="h-8 px-3 rounded-md bg-[var(--card-bg)] hover:bg-[var(--card-hover-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] flex items-center gap-1.5 cursor-pointer"
        @click="curlModalOpen = true"
      >
        <Import :size="13" />
        <span>导入 cURL</span>
      </button>

      <button
        type="button"
        class="h-8 px-3 rounded-md bg-[var(--card-bg)] hover:bg-[var(--card-hover-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] flex items-center gap-1.5 cursor-pointer"
        @click="handleExportCurl"
      >
        <FileCode2 :size="13" />
        <span>导出 cURL</span>
      </button>

      <div class="h-5 w-px bg-[var(--border)] mx-1" />

      <div class="flex items-center gap-1.5 text-xs">
        <Globe :size="13" class="text-[var(--text-secondary)]" />
        <select
          v-model="activeEnvId"
          class="h-8 px-2.5 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] outline-none"
          @change="persistEnvs"
        >
          <option value="none">无环境 (直接请求)</option>
          <option v-for="env in environments" :key="env.id" :value="env.id">
            {{ env.name }}
          </option>
        </select>
        <button
          type="button"
          class="h-8 px-2.5 rounded-md bg-[var(--card-bg)] hover:bg-[var(--card-hover-bg)] border border-[var(--border)] text-xs text-[var(--text-secondary)] hover:text-[var(--text-primary)] cursor-pointer"
          @click="envModalOpen = true"
        >
          管理变量
        </button>
      </div>

      <button
        type="button"
        class="h-8 px-3 rounded-md bg-[var(--card-bg)] hover:bg-[var(--card-hover-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] flex items-center gap-1.5 cursor-pointer ml-auto"
        @click="loadHistory(); historyModalOpen = true"
      >
        <History :size="13" />
        <span>历史记录</span>
      </button>
    </template>

    <!-- Request URL bar -->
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
        placeholder="https://api.example.com/v1/resource 或 {{baseUrl}}/users"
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

    <div v-if="statusToast" class="mb-2 text-xs text-[var(--success)] flex items-center gap-1.5">
      <Check :size="13" />
      <span>{{ statusToast }}</span>
    </div>
    <ErrorMessage v-if="errorMsg" :message="errorMsg" class="mb-3" />

    <div class="grid grid-cols-1 lg:grid-cols-2 gap-4 flex-1 min-h-0">
      <!-- Request config -->
      <div class="flex flex-col rounded-lg bg-[var(--card-bg)] border border-[var(--border)] overflow-hidden min-h-[240px]">
        <div class="flex items-center justify-between border-b border-[var(--border)] px-3 pt-2 text-xs">
          <div class="flex items-center gap-4">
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
          <span v-if="activeEnv" class="pb-1.5 text-[11px] text-[var(--primary)]">
            支持 &#123;&#123;变量名&#125;&#125; 替换
          </span>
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
            <label class="flex items-center gap-1 text-[11px] text-[var(--text-secondary)] cursor-pointer">
              <input v-model="formatJsonResp" type="checkbox" class="accent-[var(--primary)]" />
              <span>格式化 JSON</span>
            </label>
            <span
              class="font-mono font-semibold"
              :class="response.statusCode < 400 ? 'text-[var(--success)]' : 'text-[var(--danger)]'"
            >
              {{ response.statusCode }}
            </span>
            <span class="font-mono text-[var(--text-secondary)]">{{ response.durationMs }} ms</span>
            <CopyButton :text="formattedResponseBody" label="" />
          </div>
        </div>

        <div v-if="!response" class="flex-1 flex items-center justify-center text-xs text-[var(--text-muted)]">
          发送请求后在此查看响应
        </div>
        <pre
          v-else-if="respTab === 'body'"
          class="flex-1 p-3 font-mono text-xs overflow-auto whitespace-pre-wrap break-all selectable"
        >{{ formattedResponseBody }}</pre>
        <div v-else class="flex-1 p-3 overflow-auto space-y-1 font-mono text-xs selectable">
          <div v-for="(val, key) in response.headers" :key="key" class="flex gap-2">
            <span class="text-[var(--primary)] shrink-0">{{ key }}:</span>
            <span class="text-[var(--text-primary)] break-all">{{ val }}</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Import cURL Modal -->
    <Teleport to="body">
      <div
        v-if="curlModalOpen"
        class="fixed inset-0 z-50 flex items-center justify-center bg-black/60"
        @mousedown.self="curlModalOpen = false"
      >
        <div class="w-full max-w-xl mx-4 p-5 rounded-lg bg-[var(--card-bg)] border border-[var(--border)] space-y-3">
          <div class="flex items-center justify-between">
            <h3 class="text-sm font-semibold text-[var(--text-primary)]">导入 cURL 命令</h3>
            <button type="button" class="text-[var(--text-muted)] hover:text-[var(--text-primary)] cursor-pointer" @click="curlModalOpen = false">
              <X :size="15" />
            </button>
          </div>
          <p class="text-xs text-[var(--text-secondary)]">
            粘贴从浏览器 DevTools 或接口文档复制的 `curl` 命令，将自动解析请求方法、URL、Headers 与 Body。
          </p>
          <textarea
            v-model="curlInput"
            rows="6"
            placeholder="curl -X POST 'https://httpbin.org/post' -H 'Content-Type: application/json' -d '{&quot;hello&quot;:&quot;world&quot;}'"
            class="w-full p-3 rounded bg-[var(--input-bg)] border border-[var(--border)] font-mono text-xs resize-none outline-none focus:border-[var(--primary)]"
          />
          <ErrorMessage v-if="curlError" :message="curlError" />
          <div class="flex justify-end gap-2">
            <button
              type="button"
              class="h-8 px-3 rounded border border-[var(--border)] bg-[var(--app-bg)] text-xs cursor-pointer"
              @click="curlModalOpen = false"
            >
              取消
            </button>
            <button
              type="button"
              class="h-8 px-4 rounded bg-[var(--primary)] hover:bg-[var(--primary-hover)] text-white text-xs font-medium cursor-pointer"
              @click="handleImportCurl"
            >
              解析并导入
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Environments Modal -->
    <Teleport to="body">
      <div
        v-if="envModalOpen"
        class="fixed inset-0 z-50 flex items-center justify-center bg-black/60"
        @mousedown.self="envModalOpen = false; persistEnvs()"
      >
        <div class="w-full max-w-2xl mx-4 p-5 rounded-lg bg-[var(--card-bg)] border border-[var(--border)] space-y-4 max-h-[80vh] flex flex-col">
          <div class="flex items-center justify-between">
            <h3 class="text-sm font-semibold text-[var(--text-primary)]">环境变量管理（使用 &#123;&#123;变量名&#125;&#125; 引用）</h3>
            <button
              type="button"
              class="h-7 px-2.5 rounded bg-[var(--primary)] text-white text-xs flex items-center gap-1 cursor-pointer"
              @click="addEnvironment"
            >
              <Plus :size="12" /> 新增环境
            </button>
          </div>

          <div class="flex-1 overflow-y-auto space-y-4 pr-1">
            <div
              v-for="env in environments"
              :key="env.id"
              class="p-3.5 rounded-md bg-[var(--app-bg)] border border-[var(--border)] space-y-2.5"
            >
              <div class="flex items-center justify-between gap-2">
                <input
                  v-model="env.name"
                  type="text"
                  class="h-7 px-2 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs font-medium text-[var(--text-primary)] outline-none"
                  @change="persistEnvs"
                />
                <div class="flex items-center gap-2">
                  <button
                    type="button"
                    class="h-7 px-2 rounded border border-[var(--border)] text-[11px] cursor-pointer"
                    :class="activeEnvId === env.id ? 'bg-[var(--primary)] text-white border-[var(--primary)]' : 'bg-[var(--card-bg)] text-[var(--text-secondary)]'"
                    @click="activeEnvId = env.id; persistEnvs()"
                  >
                    {{ activeEnvId === env.id ? '当前启用' : '设为启用' }}
                  </button>
                  <button
                    type="button"
                    class="text-[var(--text-muted)] hover:text-[var(--danger)] cursor-pointer"
                    @click="removeEnvironment(env.id)"
                  >
                    <Trash2 :size="13" />
                  </button>
                </div>
              </div>

              <div class="space-y-1.5">
                <div v-for="(v, vIdx) in env.vars" :key="vIdx" class="flex items-center gap-2">
                  <input
                    v-model="v.key"
                    type="text"
                    placeholder="变量名 (如 baseUrl)"
                    class="w-1/3 h-7 px-2 rounded bg-[var(--input-bg)] border border-[var(--border)] font-mono text-xs outline-none"
                    @change="persistEnvs"
                  />
                  <input
                    v-model="v.value"
                    type="text"
                    placeholder="变量值"
                    class="flex-1 h-7 px-2 rounded bg-[var(--input-bg)] border border-[var(--border)] font-mono text-xs outline-none"
                    @change="persistEnvs"
                  />
                  <button
                    type="button"
                    class="text-[var(--text-muted)] hover:text-[var(--danger)] cursor-pointer"
                    @click="env.vars.splice(vIdx, 1); persistEnvs()"
                  >
                    <Trash2 :size="12" />
                  </button>
                </div>
                <button
                  type="button"
                  class="h-6 px-2 rounded bg-[var(--card-bg)] border border-[var(--border)] text-[11px] flex items-center gap-1 cursor-pointer"
                  @click="env.vars.push({ key: '', value: '' }); persistEnvs()"
                >
                  <Plus :size="11" /> 添加变量
                </button>
              </div>
            </div>
          </div>

          <div class="flex justify-end">
            <button
              type="button"
              class="h-8 px-4 rounded bg-[var(--primary)] text-white text-xs cursor-pointer"
              @click="envModalOpen = false; persistEnvs()"
            >
              完成
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- History Modal -->
    <Teleport to="body">
      <div
        v-if="historyModalOpen"
        class="fixed inset-0 z-50 flex items-center justify-center bg-black/60"
        @mousedown.self="historyModalOpen = false"
      >
        <div class="w-full max-w-2xl mx-4 p-5 rounded-lg bg-[var(--card-bg)] border border-[var(--border)] space-y-3 max-h-[80vh] flex flex-col">
          <div class="flex items-center justify-between">
            <h3 class="text-sm font-semibold text-[var(--text-primary)]">HTTP 请求历史记录</h3>
            <div class="flex items-center gap-2">
              <button
                v-if="historyList.length > 0"
                type="button"
                class="h-7 px-2.5 rounded border border-[var(--danger)]/40 text-xs text-[var(--danger)] hover:bg-[var(--danger)]/10 cursor-pointer"
                @click="clearHttpHistory"
              >
                清空历史
              </button>
              <button type="button" class="text-[var(--text-muted)] hover:text-[var(--text-primary)] cursor-pointer" @click="historyModalOpen = false">
                <X :size="15" />
              </button>
            </div>
          </div>

          <div v-if="historyList.length === 0" class="py-10 text-center text-xs text-[var(--text-muted)]">
            暂无本地请求历史记录
          </div>

          <div v-else class="flex-1 overflow-y-auto space-y-2 pr-1">
            <button
              v-for="item in historyList"
              :key="item.id"
              type="button"
              class="w-full p-3 rounded-md bg-[var(--app-bg)] hover:bg-[var(--card-hover-bg)] border border-[var(--border)] text-left flex items-center justify-between gap-3 cursor-pointer"
              @click="restoreHistory(item)"
            >
              <div class="min-w-0 flex-1">
                <div class="flex items-center gap-2 text-xs">
                  <span class="font-mono font-semibold text-[var(--primary)]">{{ item.method }}</span>
                  <span class="font-mono text-[var(--text-primary)] truncate">{{ item.url }}</span>
                </div>
                <div class="text-[11px] text-[var(--text-muted)] mt-1">{{ item.createdAt }}</div>
              </div>
              <div class="text-xs font-mono shrink-0 flex items-center gap-2">
                <span
                  v-if="item.statusCode"
                  :class="item.statusCode < 400 ? 'text-[var(--success)]' : 'text-[var(--danger)]'"
                >
                  {{ item.statusCode }}
                </span>
                <span v-if="item.durationMs !== undefined" class="text-[var(--text-secondary)]">
                  {{ item.durationMs }} ms
                </span>
              </div>
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </ToolPage>
</template>
