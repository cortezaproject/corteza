<template>
  <div
    class="grid md:grid-cols-3 bg-surface border border-surface rounded-xl overflow-hidden divide-y md:divide-y-0 md:divide-x divide-surface shadow-sm"
    :data-test-id="testId"
  >
    <div v-for="(part, i) in parts" :key="i" class="flex flex-col gap-1.5 p-4">
      <div class="flex items-center gap-2">
        <CStepNumber :n="i + 1" :state="i === 0 ? 'current' : 'todo'" />
        <span class="text-sm font-semibold text-color">{{ part.title }}</span>
      </div>
      <p class="text-sm leading-relaxed text-muted-color">{{ part.text }}</p>
    </div>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'

const { CStepNumber } = components

// A register's numbered explainer: its three parts side by side in one
// bordered box, the first one's number filled.
defineProps({
  parts: { type: Array, required: true },
  testId: { type: String, default: 'explainer' },
})
</script>
