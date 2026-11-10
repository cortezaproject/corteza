<template>
  <span v-tooltip.top="tooltip" class="flex gap-[3px]" :data-test-id="testId">
    <span v-if="chip.none" class="sr-only">{{ text }}</span>
    <span
      v-for="cap in CAPS"
      :key="cap"
      class="size-[22px] shrink-0 grid place-items-center rounded-[3px] text-[0.625rem] font-bold leading-none transition-opacity"
      :class="[held(cap) ? ON : OFF, lit(cap)]"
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

// What a role may do on one stage, as four square tags in canonical order:
// a tag the role holds is filled in the theme's success colour, one it does
// not is pale.
const props = defineProps({
  chip: { type: Object, required: true },
  text: { type: String, required: true },
  tooltip: { type: String, default: '' },
  // A capability lit from the legend: the other tags fade.
  spotlight: { type: String, default: '' },
  testId: { type: String, default: undefined },
})

const ON = 'bg-[var(--p-button-success-background)] text-[var(--p-button-success-color)]'
const OFF =
  'bg-[color-mix(in_srgb,var(--p-content-hover-background)_60%,transparent)] text-muted-color'

const held = cap => props.chip.caps.includes(cap)

const lit = cap => (props.spotlight && cap !== props.spotlight ? 'opacity-15' : '')
</script>
