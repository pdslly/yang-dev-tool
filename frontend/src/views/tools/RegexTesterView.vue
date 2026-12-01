<script setup lang="ts">
import { ref, computed } from 'vue'
import ToolPage from '@/components/tool/ToolPage.vue'
import ErrorMessage from '@/components/tool/ErrorMessage.vue'

const pattern = ref('([a-zA-Z0-9._%+-]+)@([a-zA-Z0-9.-]+\\.[a-zA-Z]{2,})')
const flags = ref('g')
const testText = ref(
  '联系邮箱: dev@example.com, support@devbox.local\n测试 IP: 192.168.1.100, 10.0.0.1'
)

const PRESETS = [
  { label: '邮箱 Email', pattern: '([a-zA-Z0-9._%+-]+)@([a-zA-Z0-9.-]+\\.[a-zA-Z]{2,})' },
  { label: 'IPv4 地址', pattern: '\\b(?:\\d{1,3}\\.){3}\\d{1,3}\\b' },
  { label: 'URL 链接', pattern: 'https?:\\/\\/[\\w\\-]+(\\.[\\w\\-]+)+[/#?]?.*$' },
  { label: '中国手机号', pattern: '1[3-9]\\d{9}' },
  { label: '中文字符', pattern: '[\\u4e00-\\u9fa5]+' },
]

function toggleFlag(f: string) {
  if (flags.value.includes(f)) {
    flags.value = flags.value.replace(f, '')
  } else {
    flags.value += f
  }
}

const regexEval = computed(() => {
  if (!pattern.value) {
    return { matches: [] as RegExpExecArray[], error: '', highlighted: '' }
  }
  try {
    const safeFlags = flags.value.includes('g') ? flags.value : flags.value + 'g'
    const re = new RegExp(pattern.value, safeFlags)
    const matches: RegExpExecArray[] = []
    let m: RegExpExecArray | null
    while ((m = re.exec(testText.value)) !== null) {
      matches.push(m)
      if (m[0] === '') re.lastIndex++
      if (matches.length >= 200) break
    }

    // Build escaped highlighted HTML
    const esc = (s: string) =>
      s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')

    let html = ''
    let lastIdx = 0
    for (const match of matches) {
      const start = match.index
      const end = start + match[0].length
      html += esc(testText.value.slice(lastIdx, start))
      html += `<mark class="bg-[var(--primary)]/35 text-[var(--text-primary)] rounded px-0.5 border border-[var(--primary)]/60">${esc(match[0])}</mark>`
      lastIdx = end
    }
    html += esc(testText.value.slice(lastIdx))

    return { matches, error: '', highlighted: html }
  } catch (e: any) {
    return { matches: [], error: String(e?.message || e), highlighted: '' }
  }
})
</script>

<template>
  <ToolPage>
    <template #toolbar>
      <div class="flex flex-wrap items-center gap-1.5">
        <span class="text-xs text-[var(--text-secondary)]">常用预设:</span>
        <button
          v-for="p in PRESETS"
          :key="p.label"
          type="button"
          class="h-7 px-2.5 rounded bg-[var(--card-bg)] hover:bg-[var(--card-hover-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] cursor-pointer"
          @click="pattern = p.pattern"
        >
          {{ p.label }}
        </button>
      </div>
    </template>

    <!-- Regex input -->
    <div class="flex items-center gap-2 mb-3">
      <div class="flex-1 flex items-center h-9 px-3 rounded-md bg-[var(--input-bg)] border border-[var(--border)] focus-within:border-[var(--primary)]">
        <span class="font-mono text-[var(--text-muted)] mr-1">/</span>
        <input
          v-model="pattern"
          type="text"
          placeholder="输入正则表达式..."
          class="flex-1 bg-transparent font-mono text-sm text-[var(--text-primary)] outline-none"
        />
        <span class="font-mono text-[var(--text-muted)] ml-1">/{{ flags }}</span>
      </div>

      <div class="flex rounded-md overflow-hidden border border-[var(--border)]">
        <button
          v-for="f in ['g', 'i', 'm', 's']"
          :key="f"
          type="button"
          class="h-9 w-9 font-mono text-xs cursor-pointer"
          :class="
            flags.includes(f)
              ? 'bg-[var(--primary)] text-white font-semibold'
              : 'bg-[var(--card-bg)] text-[var(--text-secondary)]'
          "
          @click="toggleFlag(f)"
        >
          {{ f }}
        </button>
      </div>
    </div>

    <ErrorMessage v-if="regexEval.error" :message="regexEval.error" class="mb-3" />

    <div class="grid grid-cols-1 lg:grid-cols-2 gap-4 flex-1 min-h-0">
      <div class="flex flex-col min-h-[200px]">
        <span class="text-xs font-medium text-[var(--text-secondary)] mb-1.5">测试文本</span>
        <textarea
          v-model="testText"
          placeholder="输入待匹配的文本..."
          class="flex-1 w-full p-3 rounded-md bg-[var(--input-bg)] border border-[var(--border)] font-mono text-xs leading-6 resize-none outline-none focus:border-[var(--primary)]"
        />
      </div>

      <div class="flex flex-col min-h-[200px] gap-3">
        <div class="flex-1 flex flex-col min-h-0">
          <div class="flex items-center justify-between mb-1.5">
            <span class="text-xs font-medium text-[var(--text-secondary)]">匹配高亮</span>
            <span class="text-xs text-[var(--primary)]">共 {{ regexEval.matches.length }} 处匹配</span>
          </div>
          <div
            class="flex-1 p-3 rounded-md bg-[var(--input-bg)] border border-[var(--border)] font-mono text-xs leading-6 overflow-auto whitespace-pre-wrap break-all selectable"
            v-html="regexEval.highlighted"
          />
        </div>

        <div
          v-if="regexEval.matches.length > 0"
          class="max-h-44 rounded-md border border-[var(--border)] bg-[var(--card-bg)] overflow-auto"
        >
          <table class="w-full text-xs text-left">
            <thead class="bg-[var(--app-bg)] text-[var(--text-secondary)] sticky top-0">
              <tr>
                <th class="px-3 py-1.5 font-medium">#</th>
                <th class="px-3 py-1.5 font-medium">匹配内容</th>
                <th class="px-3 py-1.5 font-medium">位置</th>
                <th class="px-3 py-1.5 font-medium">捕获组</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-[var(--border)] font-mono">
              <tr v-for="(m, idx) in regexEval.matches" :key="idx">
                <td class="px-3 py-1 text-[var(--text-muted)]">{{ idx + 1 }}</td>
                <td class="px-3 py-1 text-[var(--primary)]">{{ m[0] }}</td>
                <td class="px-3 py-1 text-[var(--text-secondary)]">{{ m.index }}</td>
                <td class="px-3 py-1 text-[var(--text-secondary)]">
                  {{ m.slice(1).join(' | ') || '-' }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>
  </ToolPage>
</template>
