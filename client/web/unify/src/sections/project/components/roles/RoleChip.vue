<template>
  <span
    class="flex min-w-0 rounded-md border px-2 py-1 text-xs transition-colors"
    :class="[
      shadeOf(chip),
      highlighted && 'ring-2 ring-primary',
      compact ? 'items-center gap-1.5' : 'flex-col gap-1',
    ]"
    :data-test-id="testId"
    :data-highlighted="highlighted || undefined"
  >
    <span class="flex items-center gap-1.5 min-w-0">
      <i v-if="icon" :class="icon" class="text-xs opacity-75 shrink-0" aria-hidden="true" />
      <span
        class="font-semibold leading-tight"
        :class="compact ? 'whitespace-nowrap' : 'min-w-0 whitespace-normal break-words'"
      >
        {{ label }}
      </span>
    </span>
    <StageCaps :chip="chip" :text="text" :tooltip="tooltip" class="shrink-0" />
  </span>
</template>

<script setup>
import StageCaps from './StageCaps.vue'
import { shadeOf } from './stageShade'

// One stage of a role, shaded by how much the role may do there and ringed
// when the filter asks about it: on a card the stage's icon and name on one
// line and what the role may do there on the next; compact, both on one line.
defineProps({
  chip: { type: Object, required: true },
  label: { type: String, required: true },
  icon: { type: String, default: '' },
  text: { type: String, required: true },
  tooltip: { type: String, default: '' },
  highlighted: { type: Boolean, default: false },
  // Sized to its content, for a row of stages in the list.
  compact: { type: Boolean, default: false },
  testId: { type: String, default: undefined },
})
</script>
