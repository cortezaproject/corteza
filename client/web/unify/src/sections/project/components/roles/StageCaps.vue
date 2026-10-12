<template>
  <span
    v-tooltip.top="tooltip"
    class="inline-flex items-center gap-1.5 text-xs whitespace-nowrap"
    :data-test-id="testId"
  >
    <span v-if="chip.none" class="font-medium">{{ text }}</span>
    <template v-else>
      <i
        v-for="cap in chip.caps"
        :key="cap"
        :class="CAP_ICON[cap]"
        class="text-xs"
        role="img"
        :aria-label="$t(capLabelKey(cap))"
        :data-test-id="`role-chip-cap-${cap}`"
      />
    </template>
    <span
      v-if="chip.overrides"
      class="rounded-full bg-black/10 dark:bg-white/15 px-1.5 text-xs font-bold"
      data-test-id="role-chip-overrides"
    >
      +{{ chip.overrides }}
    </span>
  </span>
</template>

<script setup>
import { CAP_ICON, capLabelKey } from '../../config/projectRoles'

// What a role may do on one stage: an icon per capability in the colour
// around it, None in words when it may do nothing, and after them the count
// of sections with a rule of their own.
defineProps({
  chip: { type: Object, required: true },
  text: { type: String, required: true },
  tooltip: { type: String, default: '' },
  testId: { type: String, default: undefined },
})
</script>
