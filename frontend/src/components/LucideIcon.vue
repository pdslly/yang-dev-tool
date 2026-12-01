<script setup lang="ts">
import { computed } from 'vue'
import * as icons from 'lucide-vue-next'
import type { Component } from 'vue'

const props = withDefaults(
  defineProps<{
    name: string
    size?: number
    strokeWidth?: number
  }>(),
  {
    size: 20,
    strokeWidth: 1.75,
  }
)

const iconComponent = computed<Component>(() => {
  const map = icons as unknown as Record<string, Component>
  return map[props.name] || icons.Wrench
})
</script>

<template>
  <component :is="iconComponent" :size="size" :stroke-width="strokeWidth" />
</template>
