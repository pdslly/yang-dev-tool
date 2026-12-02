<script setup lang="ts">
import { ref, onMounted } from "vue";
import { Plus, Trash2, RefreshCw } from "lucide-vue-next";
import ToolPage from "@/components/tool/ToolPage.vue";
import CodeEditor from "@/components/tool/CodeEditor.vue";
import CopyButton from "@/components/tool/CopyButton.vue";
import {
  generateChineseName,
  generateEmail,
  generateIdCard,
  generatePhoneNumber,
} from "@/utils/mockGenerator";

type FieldType =
  | "id"
  | "uuid"
  | "name"
  | "email"
  | "phone"
  | "idCard"
  | "boolean"
  | "number"
  | "date"
  | "ip"
  | "url";

interface FieldDef {
  key: string;
  type: FieldType;
}

const fields = ref<FieldDef[]>([
  { key: "id", type: "id" },
  { key: "name", type: "name" },
  { key: "phone", type: "phone" },
  { key: "idCard", type: "idCard" },
  { key: "email", type: "email" },
  { key: "active", type: "boolean" },
  { key: "createdAt", type: "date" },
]);
const count = ref(5);
const output = ref("");

function mockValue(type: FieldType, idx: number): unknown {
  switch (type) {
    case "id":
      return idx + 1;
    case "uuid":
      return crypto.randomUUID();
    case "name":
      return generateChineseName();
    case "email":
      return generateEmail(idx);
    case "phone":
      return generatePhoneNumber();
    case "idCard":
      return generateIdCard();
    case "boolean":
      return idx % 2 === 0;
    case "number":
      return Math.floor(Math.random() * 1000);
    case "date":
      return new Date(Date.now() - idx * 86400_000).toISOString();
    case "ip":
      return `192.168.1.${10 + idx}`;
    case "url":
      return `https://api.example.com/v1/items/${idx + 1}`;
  }
}

function generate() {
  const n = Math.min(Math.max(count.value, 1), 200);
  const items = [];
  for (let i = 0; i < n; i++) {
    const obj: Record<string, unknown> = {};
    for (const f of fields.value) {
      if (f.key.trim()) {
        obj[f.key.trim()] = mockValue(f.type, i);
      }
    }
    items.push(obj);
  }
  output.value = JSON.stringify(items, null, 2);
}

function addField() {
  fields.value.push({ key: `field_${fields.value.length + 1}`, type: "name" });
}

function removeField(idx: number) {
  fields.value.splice(idx, 1);
}

onMounted(generate);
</script>

<template>
  <ToolPage>
    <template #toolbar>
      <button
        type="button"
        class="h-8 px-3 rounded-md bg-[var(--primary)] hover:bg-[var(--primary-hover)] text-white text-xs font-medium flex items-center gap-1.5 cursor-pointer"
        @click="generate"
      >
        <RefreshCw :size="13" />
        <span>生成 Mock JSON</span>
      </button>

      <label
        class="flex items-center gap-1.5 text-xs text-[var(--text-secondary)] ml-2"
      >
        <span>条数:</span>
        <input
          v-model.number="count"
          type="number"
          min="1"
          max="200"
          class="w-16 h-8 px-2 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] outline-none"
        />
      </label>

      <div class="ml-auto">
        <CopyButton :text="output" />
      </div>
    </template>

    <div class="grid grid-cols-1 lg:grid-cols-12 gap-4 flex-1 min-h-0">
      <div
        class="lg:col-span-5 flex flex-col p-3.5 rounded-lg bg-[var(--card-bg)] border border-[var(--border)] overflow-y-auto"
      >
        <div class="flex items-center justify-between mb-3">
          <span class="text-xs font-medium text-[var(--text-secondary)]"
            >字段模板</span
          >
          <button
            type="button"
            class="h-7 px-2.5 rounded bg-[var(--app-bg)] hover:bg-[var(--card-hover-bg)] border border-[var(--border)] text-xs flex items-center gap-1 cursor-pointer"
            @click="addField"
          >
            <Plus :size="12" />
            <span>添加字段</span>
          </button>
        </div>

        <div class="space-y-2">
          <div
            v-for="(f, idx) in fields"
            :key="idx"
            class="flex items-center gap-2"
          >
            <input
              v-model="f.key"
              type="text"
              placeholder="字段名"
              class="flex-1 h-8 px-2.5 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs font-mono text-[var(--text-primary)] outline-none"
            />
            <select
              v-model="f.type"
              class="h-8 px-2 rounded bg-[var(--input-bg)] border border-[var(--border)] text-xs text-[var(--text-primary)] outline-none"
            >
              <option value="id">自增 ID</option>
              <option value="uuid">UUID</option>
              <option value="name">姓名</option>
              <option value="email">邮箱</option>
              <option value="phone">手机号</option>
              <option value="idCard">身份证号</option>
              <option value="boolean">布尔值</option>
              <option value="number">随机数字</option>
              <option value="date">ISO 日期</option>
              <option value="ip">IP 地址</option>
              <option value="url">URL</option>
            </select>
            <button
              type="button"
              class="h-8 w-8 flex items-center justify-center rounded text-[var(--text-muted)] hover:text-[var(--danger)] cursor-pointer"
              @click="removeField(idx)"
            >
              <Trash2 :size="14" />
            </button>
          </div>
        </div>
      </div>

      <div class="lg:col-span-7 flex flex-col min-h-[260px]">
        <CodeEditor v-model="output" language="json" readonly />
      </div>
    </div>
  </ToolPage>
</template>
