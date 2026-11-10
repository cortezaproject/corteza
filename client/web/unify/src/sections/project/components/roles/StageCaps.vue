<template>
  <span v-tooltip.top="tooltip" class="flex gap-[3px]" :data-test-id="testId">
    <span v-if="chip.none" class="sr-only">{{ text }}</span>
    <span
      v-for="cap in CAPS"
      :key="cap"
      class="size-[22px] shrink-0 grid place-items-center rounded-[3px] text-[0.625rem] font-bold leading-none transition-[opacity,box-shadow]"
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
  // A capability lit from the legend: its tag is ringed where held, the
  // others fade.
  spotlight: { type: String, default: '' },
  testId: { type: String, default: undefined },
})

const ON = 'bg-[var(--p-button-success-background)] text-[var(--p-button-success-color)]'
const OFF = 'bg-emphasis text-muted-color'
const RING = 'shadow-[0_0_0_2px_var(--p-content-background),0_0_0_4px_var(--p-primary-color)]'

const held = cap => props.chip.caps.includes(cap)

const lit = cap => {
  if (!props.spotlight) return held(cap) ? '' : 'opacity-60'
  if (cap !== props.spotlight) return 'opacity-15'
  return held(cap) ? RING : 'opacity-60'
}
</script>
