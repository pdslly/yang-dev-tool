<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { RefreshCw } from 'lucide-vue-next'
import ToolPage from '@/components/tool/ToolPage.vue'
import CopyButton from '@/components/tool/CopyButton.vue'
import ClearButton from '@/components/tool/ClearButton.vue'
import ErrorMessage from '@/components/tool/ErrorMessage.vue'

const count = ref(5)
const uppercase = ref(false)
const hyphens = ref(true)
const output = ref('')
const errorMsg = ref('')

const genBinding = () => (window as any)?.go?.generator?.GeneratorService

async function generate() {
  errorMsg.value = ''
  const svc = genBinding()
  try {
    if (svc) {
      const list: string[] = await svc.GenerateUUIDs(count.value, uppercase.value, hyphens.value)
      output.value = list.join('\n')
    } else {
      const list: string[] = []
      for (let i = 0; i < Math.min(Math.max(count.value, 1), 1000); i++) {
        let id: string = crypto.randomUUID()
        if (!hyphens.value) id = id.replace(/-/g, '')
        if (uppercase.value) id = id.toUpperCase()
        list.push(id)
      }
      output.value = list.join('\n')
    }
  } catch (e: any) {
    errorMsg.value = String(e?.message || e)
  }
}

onMounted(generate)
</script>

<template>
  <ToolPage>
    <template #toolbar>
      <button
        type="button"
        class="h-8 px-3 rounded-md bg-[var(--primary)] hover:bg-[var(--primary-hover)] text-white text-xs font-medium flex items-center gap-1.5 cursor-pointer"
        @click="generate"
      >
        <RefreshCw :size="14" />
        <span>生成 UUID v4</span>
      </button>

      <label class="flex items-center gap-1.5 text-xs text-[var(--text-secondary)] ml-2">
        <span>数量:</span>
        <input
          v-model.number="count"
          type="number"
          min="1"
          max="1000"
          class="w-20 h-7 px-2 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] outline-none"
        />
      </label>

      <label class="flex items-center gap-1.5 text-xs text-[var(--text-secondary)] cursor-pointer ml-2">
        <input v-model="uppercase" type="checkbox" class="accent-[var(--primary)]" @change="generate" />
        <span>大写字母</span>
      </label>

      <label class="flex items-center gap-1.5 text-xs text-[var(--text-secondary)] cursor-pointer ml-2">
        <input v-model="hyphens" type="checkbox" class="accent-[var(--primary)]" @change="generate" />
        <span>包含连字符 (-)</span>
      </label>

      <div class="ml-auto flex items-center gap-2">
        <CopyButton :text="output" label="复制全部" />
        <ClearButton :disabled="!output" @click="output = ''" />
      </div>
    </template>

    <ErrorMessage v-if="errorMsg" :message="errorMsg" class="mb-3" />

    <textarea
      :value="output"
      readonly
      placeholder="生成的 UUID 将显示在这里..."
      class="flex-1 w-full p-3 rounded-md bg-[var(--input-bg)] border border-[var(--border)] text-[var(--text-primary)] font-mono text-[13px] leading-6 resize-none outline-none"
    />
  </ToolPage>
</template>
