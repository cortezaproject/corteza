<template>
  <span
    class="inline-flex items-center gap-1 rounded-md border border-surface px-1.5 py-0.5 text-xs text-color whitespace-nowrap"
    data-test-id="dl-kind-chip"
  >
    <i :class="kindIcon(kind)" class="text-[0.7rem] text-muted-color" />
    {{ kindLabelKey(kind) ? $t(kindLabelKey(kind)) : kind }}
  </span>
</template>

<script setup>
import { kindIcon, kindLabelKey } from '../../config/dataLayer'

// A module field's kind as a chip with its icon, drawn like the field chips
// on a module's card.
defineProps({
  kind: { type: String, required: true },
})
</script>
