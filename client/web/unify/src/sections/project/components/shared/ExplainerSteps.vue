<template>
  <CPanel flush :data-test-id="testId">
    <div class="grid md:grid-cols-3 divide-y md:divide-y-0 md:[&>*+*]:border-s divide-surface">
      <div v-for="(part, i) in parts" :key="i" class="flex flex-col gap-1.5 p-4">
        <div class="flex items-center gap-2">
          <CStepNumber :n="i + 1" :state="i === 0 ? 'current' : 'todo'" />
          <span class="text-item-title">{{ part.title }}</span>
        </div>
        <p class="text-description leading-relaxed">{{ part.text }}</p>
      </div>
    </div>
  </CPanel>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'

const { CPanel, CStepNumber } = components

// A register's numbered explainer: its three parts side by side in one
// flush panel, the first one's number filled.
defineProps({
  parts: { type: Array, required: true },
  testId: { type: String, default: 'explainer' },
})
</script>
