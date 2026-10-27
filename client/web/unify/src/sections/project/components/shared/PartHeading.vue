<template>
  <div class="flex flex-col gap-1">
    <div class="flex items-center gap-2">
      <CStepNumber v-if="n != null" :n="n" />
      <span class="text-base font-semibold text-color">{{ title }}</span>
      <CCount v-if="count != null" :value="count" />
    </div>
    <div v-if="text" class="text-sm text-muted-color">{{ text }}</div>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'

const { CCount, CStepNumber } = components

// Heading of one part of an open panel, numbered when `n` is given,
// with its lead line and an optional count.
defineProps({
  n: { type: Number, default: null },
  title: { type: String, required: true },
  text: { type: String, default: '' },
  count: { type: Number, default: null },
})
</script>
