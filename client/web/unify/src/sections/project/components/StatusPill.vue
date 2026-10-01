<template>
  <CPill :tone="TONES[tone] || 'neutral'" :icon="icon">
    <slot />
  </CPill>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'

// Small status pill. `tone` picks the colour by meaning (lifecycle, risk
// class, member status, version state) so every caller reads the same way.
const TONES = {
  draft: 'blue',
  live: 'green',
  governance: 'amber',
  high: 'rose',
  limited: 'amber',
  minimal: 'neutral',
  blocked: 'rose',
  archive: 'neutral',
  invited: 'blue',
  suspended: 'rose',
  neutral: 'neutral',
}

const { CPill } = components

defineProps({
  tone: { type: String, default: 'neutral' },
  icon: { type: String, default: '' },
})
</script>
