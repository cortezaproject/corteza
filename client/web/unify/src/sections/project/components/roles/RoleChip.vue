<template>
  <span
    v-tooltip.top="tooltip"
    class="inline-flex items-center gap-1.5 rounded-md border border-surface bg-surface px-2 py-0.5 text-xs whitespace-nowrap"
    :class="chip.tone === 'grey' ? 'text-muted-color' : 'text-color'"
    :data-test-id="testId"
  >
    <i v-if="icon" :class="icon" class="text-xs text-muted-color" aria-hidden="true" />
    <span class="font-semibold">{{ label }}</span>
    <span v-if="chip.full || chip.none" class="font-medium text-muted-color">{{ text }}</span>
    <span v-else class="inline-flex items-center gap-1.5 text-muted-color">
      <i
        v-for="cap in chip.caps"
        :key="cap"
        :class="CAP_ICON[cap]"
        class="text-xs"
        role="img"
        :aria-label="$t(capLabelKey(cap))"
        :data-test-id="`role-chip-cap-${cap}`"
      />
    </span>
    <span
      v-if="chip.overrides"
      class="rounded-full bg-emphasis px-1.5 text-xs font-bold text-color"
      data-test-id="role-chip-overrides"
    >
      +{{ chip.overrides }}
    </span>
  </span>
</template>

<script setup>
import { CAP_ICON, capLabelKey } from '../../config/projectRoles'

// One stage on a role row, drawn like a step of the stage bar: the stage's
// icon and name, what the role may do there as an
// icon per capability (Full or None in words), muted when it only reads, and the
// count of sections that carry their own rule.
defineProps({
  chip: { type: Object, required: true },
  label: { type: String, required: true },
  icon: { type: String, default: '' },
  text: { type: String, required: true },
  tooltip: { type: String, default: '' },
  testId: { type: String, default: undefined },
})
</script>
