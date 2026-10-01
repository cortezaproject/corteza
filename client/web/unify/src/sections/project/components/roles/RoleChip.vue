<template>
  <span
    v-tooltip.top="tooltip"
    class="inline-flex items-center gap-1.5 rounded-md px-2 py-0.5 text-xs ring-1 ring-inset whitespace-nowrap"
    :class="TONES[chip.tone]"
    :data-test-id="testId"
  >
    <span class="font-semibold">{{ label }}</span>
    <span class="font-medium tracking-wide opacity-75">{{ text }}</span>
    <span
      v-if="chip.overrides"
      class="rounded-full bg-surface px-1.5 text-xs font-bold text-color"
      data-test-id="role-chip-overrides"
    >
      +{{ chip.overrides }}
    </span>
  </span>
</template>

<script setup>
import { hue } from '@planetcrust/human-vue'

// One stage on a role row: what the role may do there, tinted by its
// strongest capability, with the count of sections that carry their own rule.
const TONES = {
  purple: [hue('purple').bg, hue('purple').text, hue('purple').ring].join(' '),
  blue: [hue('blue').bg, hue('blue').text, hue('blue').ring].join(' '),
  grey: 'bg-emphasis text-muted-color ring-surface-500/40',
}

defineProps({
  chip: { type: Object, required: true },
  label: { type: String, required: true },
  text: { type: String, required: true },
  tooltip: { type: String, default: '' },
  testId: { type: String, default: undefined },
})
</script>
