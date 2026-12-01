<script setup lang="ts">
import { ref } from 'vue'
import { format as formatSql } from 'sql-formatter'
import { Sparkles } from 'lucide-vue-next'
import ToolPage from '@/components/tool/ToolPage.vue'
import SplitPane from '@/components/tool/SplitPane.vue'
import CodeEditor from '@/components/tool/CodeEditor.vue'
import CopyButton from '@/components/tool/CopyButton.vue'
import ClearButton from '@/components/tool/ClearButton.vue'
import ErrorMessage from '@/components/tool/ErrorMessage.vue'

const input = ref('')
const output = ref('')
const dialect = ref<'sql' | 'mysql' | 'postgresql' | 'sqlite' | 'tsql'>('mysql')
const keywordCase = ref<'upper' | 'lower' | 'preserve'>('upper')
const errorMsg = ref('')

function handleFormat() {
  errorMsg.value = ''
  if (!input.value.trim()) {
    output.value = ''
    return
  }
  try {
    output.value = formatSql(input.value, {
      language: dialect.value,
      keywordCase: keywordCase.value,
      tabWidth: 2,
    })
  } catch (e: any) {
    errorMsg.value = String(e?.message || e)
  }
}

function loadSample() {
  input.value =
    "SELECT u.id, u.name, COUNT(o.id) AS total_orders FROM users u LEFT JOIN orders o ON o.user_id = u.id WHERE u.status = 'active' GROUP BY u.id, u.name ORDER BY total_orders DESC LIMIT 20;"
  handleFormat()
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
        <span>格式化 SQL</span>
      </button>

      <button
        type="button"
        class="h-8 px-3 rounded-md bg-[var(--card-bg)] hover:bg-[var(--card-hover-bg)] border border-[var(--border)] text-xs text-[var(--text-secondary)] hover:text-[var(--text-primary)] cursor-pointer"
        @click="loadSample"
      >
        示例 SQL
      </button>

      <label class="flex items-center gap-1.5 text-xs text-[var(--text-secondary)] ml-2">
        <span>方言:</span>
        <select
          v-model="dialect"
          class="h-7 px-2 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] outline-none"
        >
          <option value="mysql">MySQL</option>
          <option value="postgresql">PostgreSQL</option>
          <option value="sqlite">SQLite</option>
          <option value="tsql">SQL Server (T-SQL)</option>
          <option value="sql">标准 SQL</option>
        </select>
      </label>

      <label class="flex items-center gap-1.5 text-xs text-[var(--text-secondary)] ml-2">
        <span>关键字:</span>
        <select
          v-model="keywordCase"
          class="h-7 px-2 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] outline-none"
        >
          <option value="upper">全大写 (SELECT)</option>
          <option value="lower">全小写 (select)</option>
          <option value="preserve">保持原样</option>
        </select>
      </label>
    </template>

    <ErrorMessage v-if="errorMsg" :message="errorMsg" class="mb-3" />

    <SplitPane>
      <template #left>
        <div class="flex items-center justify-between mb-1.5">
          <span class="text-xs font-medium text-[var(--text-secondary)]">输入 SQL</span>
          <ClearButton :disabled="!input && !output" @click="input = ''; output = ''; errorMsg = ''" />
        </div>
        <div class="flex-1 min-h-0">
          <CodeEditor v-model="input" language="sql" placeholder="在此输入 SQL 语句..." />
        </div>
      </template>
      <template #right>
        <div class="flex items-center justify-between mb-1.5">
          <span class="text-xs font-medium text-[var(--text-secondary)]">输出结果</span>
          <CopyButton :text="output" />
        </div>
        <div class="flex-1 min-h-0">
          <CodeEditor v-model="output" language="sql" readonly />
        </div>
      </template>
    </SplitPane>
  </ToolPage>
</template>
