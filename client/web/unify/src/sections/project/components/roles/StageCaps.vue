<template>
  <span v-tooltip.top="tooltip" class="grid grid-cols-4 gap-0.5" :data-test-id="testId">
    <span v-if="chip.none" class="sr-only">{{ text }}</span>
    <span
      v-for="cap in CAPS"
      :key="cap"
      class="px-1 py-0.5 text-center text-[0.625rem] font-bold leading-tight first:rounded-l last:rounded-r"
      :class="held(cap) ? ON : OFF"
      :role="held(cap) ? 'img' : undefined"
      :aria-label="held(cap) ? $t(capLabelKey(cap)) : undefined"
      :aria-hidden="held(cap) ? undefined : 'true'"
      :data-state="held(cap) ? 'on' : 'off'"
      :data-test-id="`role-chip-cap-${cap}`"
    >
      {{ CAP_ABBR[cap] }}
    </span>
  </span>
</template>

<script setup>
import { CAPS, CAP_ABBR, capLabelKey } from '../../config/projectRoles'

// What a role may do on one stage, as a bar of the four capabilities in
// canonical order: a cell the role holds is filled in the theme's success
// colour, one it does not is pale.
const props = defineProps({
  chip: { type: Object, required: true },
  text: { type: String, required: true },
  tooltip: { type: String, default: '' },
  testId: { type: String, default: undefined },
})

const ON = 'bg-[var(--p-button-success-background)] text-[var(--p-button-success-color)]'
const OFF = 'bg-emphasis text-muted-color opacity-60'

const held = cap => props.chip.caps.includes(cap)
</script>
