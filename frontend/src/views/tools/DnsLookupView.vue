<script setup lang="ts">
import { ref } from 'vue'
import { Search } from 'lucide-vue-next'
import ToolPage from '@/components/tool/ToolPage.vue'
import ErrorMessage from '@/components/tool/ErrorMessage.vue'

interface DNSResult {
  domain: string
  a: string[]
  aaaa: string[]
  cname: string
  mx: string[]
  txt: string[]
  ns: string[]
}

const domain = ref('example.com')
const loading = ref(false)
const result = ref<DNSResult | null>(null)
const errorMsg = ref('')

const netBinding = () => (window as any)?.go?.network?.NetworkService

async function lookup() {
  errorMsg.value = ''
  const svc = netBinding()
  if (!svc) {
    errorMsg.value = '需要在 Wails 桌面环境中运行以查询 DNS 记录'
    return
  }
  loading.value = true
  try {
    result.value = await svc.DNSLookup(domain.value)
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
        v-model="domain"
        type="text"
        placeholder="输入域名，如 example.com"
        class="h-8 px-3 w-72 rounded-md bg-[var(--input-bg)] border border-[var(--border)] font-mono text-xs text-[var(--text-primary)] outline-none focus:border-[var(--primary)]"
        @keyup.enter="lookup"
      />
      <button
        type="button"
        :disabled="loading"
        class="h-8 px-4 rounded-md bg-[var(--primary)] hover:bg-[var(--primary-hover)] disabled:opacity-50 text-white text-xs font-medium flex items-center gap-1.5 cursor-pointer"
        @click="lookup"
      >
        <Search :size="13" />
        <span>{{ loading ? '查询中...' : '查询 DNS' }}</span>
      </button>
    </template>

    <ErrorMessage v-if="errorMsg" :message="errorMsg" class="mb-3" />

    <div v-if="result" class="grid grid-cols-1 md:grid-cols-2 gap-4 overflow-y-auto">
      <div
        v-for="section in [
          { title: 'A 记录 (IPv4)', items: result.a || [] },
          { title: 'AAAA 记录 (IPv6)', items: result.aaaa || [] },
          { title: 'CNAME 记录', items: result.cname ? [result.cname] : [] },
          { title: 'MX 邮件记录', items: result.mx || [] },
          { title: 'NS 域名服务器', items: result.ns || [] },
          { title: 'TXT 记录', items: result.txt || [] },
        ]"
        :key="section.title"
        class="p-4 rounded-lg bg-[var(--card-bg)] border border-[var(--border)]"
      >
        <h3 class="text-xs font-semibold text-[var(--text-secondary)] mb-2">{{ section.title }}</h3>
        <div v-if="section.items.length === 0" class="text-xs text-[var(--text-muted)]">无记录</div>
        <ul v-else class="space-y-1 font-mono text-xs text-[var(--text-primary)] selectable">
          <li v-for="(item, idx) in section.items" :key="idx" class="break-all">{{ item }}</li>
        </ul>
      </div>
    </div>
  </ToolPage>
</template>
