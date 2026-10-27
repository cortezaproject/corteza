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
  draft: 'info',
  live: 'positive',
  governance: 'attention',
  high: 'negative',
  limited: 'attention',
  minimal: 'neutral',
  blocked: 'negative',
  archive: 'neutral',
  invited: 'info',
  suspended: 'negative',
  neutral: 'neutral',
}

const { CPill } = components

defineProps({
  tone: { type: String, default: 'neutral' },
  icon: { type: String, default: '' },
})
</script>
