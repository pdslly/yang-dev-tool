<script setup lang="ts">
import { ref, watch } from 'vue'
import ToolPage from '@/components/tool/ToolPage.vue'
import CodeEditor from '@/components/tool/CodeEditor.vue'
import CopyButton from '@/components/tool/CopyButton.vue'
import ClearButton from '@/components/tool/ClearButton.vue'
import ErrorMessage from '@/components/tool/ErrorMessage.vue'

interface JWTResult {
  header: string
  payload: string
  signature: string
  claims: Record<string, string>
  expired: boolean
  hasExp: boolean
}

const token = ref('')
const result = ref<JWTResult | null>(null)
const errorMsg = ref('')

const SAMPLE_JWT =
  'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkRldkJveCBVc2VyIiwicm9sZSI6ImFkbWluIiwiaWF0IjoxNzAwMDAwMDAwLCJleHAiOjE5OTk5OTk5OTl9.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c'

const encBinding = () => (window as any)?.go?.encoding?.EncodingService

async function decode() {
  errorMsg.value = ''
  if (!token.value.trim()) {
    result.value = null
    return
  }
  const svc = encBinding()
  try {
    if (svc) {
      result.value = await svc.DecodeJWT(token.value)
    } else {
      const parts = token.value.trim().split('.')
      if (parts.length < 2) throw new Error('无效的 JWT 格式')
      const decodePart = (p: string) =>
        JSON.stringify(JSON.parse(atob(p.replace(/-/g, '+').replace(/_/g, '/'))), null, 2)
      result.value = {
        header: decodePart(parts[0]),
        payload: decodePart(parts[1]),
        signature: parts[2] || '',
        claims: {},
        expired: false,
        hasExp: false,
      }
    }
  } catch (e: any) {
    result.value = null
    errorMsg.value = String(e?.message || e)
  }
}

watch(token, decode)
</script>

<template>
  <ToolPage>
    <template #toolbar>
      <button
        type="button"
        class="h-8 px-3 rounded-md bg-[var(--card-bg)] hover:bg-[var(--card-hover-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] cursor-pointer"
        @click="token = SAMPLE_JWT"
      >
        加载示例 Token
      </button>
      <ClearButton :disabled="!token" @click="token = ''" />
      <span class="text-xs text-[var(--text-muted)] ml-2">
        仅本地解析 Token 内容，不验证签名
      </span>
    </template>

    <div class="mb-3">
      <label class="block text-xs font-medium text-[var(--text-secondary)] mb-1.5">
        JWT Token
      </label>
      <textarea
        v-model="token"
        rows="3"
        placeholder="粘贴 eyJ... 开头的 JWT Token"
        class="w-full p-3 rounded-md bg-[var(--input-bg)] border border-[var(--border)] text-[var(--text-primary)] font-mono text-xs resize-none outline-none focus:border-[var(--primary)]"
      />
    </div>

    <ErrorMessage v-if="errorMsg" :message="errorMsg" class="mb-3" />

    <div v-if="result" class="grid grid-cols-1 lg:grid-cols-2 gap-4 flex-1 min-h-0">
      <div class="flex flex-col min-h-[200px]">
        <div class="flex items-center justify-between mb-1.5">
          <span class="text-xs font-medium text-[var(--text-secondary)]">Header (算法与类型)</span>
          <CopyButton :text="result.header" />
        </div>
        <div class="flex-1 min-h-0">
          <CodeEditor :model-value="result.header" language="json" readonly />
        </div>

        <div class="mt-3 p-3 rounded-md bg-[var(--card-bg)] border border-[var(--border)]">
          <div class="flex items-center justify-between mb-1.5">
            <span class="text-xs font-medium text-[var(--text-secondary)]">Signature</span>
            <CopyButton :text="result.signature" />
          </div>
          <p class="font-mono text-xs text-[var(--text-primary)] break-all selectable">
            {{ result.signature || '(无签名)' }}
          </p>
        </div>
      </div>

      <div class="flex flex-col min-h-[200px]">
        <div class="flex items-center justify-between mb-1.5">
          <div class="flex items-center gap-2">
            <span class="text-xs font-medium text-[var(--text-secondary)]">Payload (载荷数据)</span>
            <span
              v-if="result.hasExp"
              class="text-[11px] px-1.5 py-0.5 rounded"
              :class="
                result.expired
                  ? 'bg-[var(--danger)]/20 text-[var(--danger)]'
                  : 'bg-[var(--success)]/20 text-[var(--success)]'
              "
            >
              {{ result.expired ? '已过期' : '未过期' }}
            </span>
          </div>
          <CopyButton :text="result.payload" />
        </div>
        <div class="flex-1 min-h-0">
          <CodeEditor :model-value="result.payload" language="json" readonly />
        </div>

        <div
          v-if="Object.keys(result.claims).length > 0"
          class="mt-3 p-3 rounded-md bg-[var(--card-bg)] border border-[var(--border)] space-y-1 text-xs"
        >
          <div
            v-for="(val, key) in result.claims"
            :key="key"
            class="flex items-center justify-between"
          >
            <span class="font-mono text-[var(--primary)]">{{ key }}</span>
            <span class="text-[var(--text-primary)]">{{ val }}</span>
          </div>
        </div>
      </div>
    </div>
  </ToolPage>
</template>
