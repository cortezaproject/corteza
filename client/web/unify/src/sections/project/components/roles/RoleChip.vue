<template>
  <span
    class="flex items-center gap-1.5 min-w-0 rounded-md border px-2 py-1 text-xs transition-colors"
    :class="[shadeOf(chip), highlighted && 'ring-2 ring-primary']"
    :data-test-id="testId"
    :data-highlighted="highlighted || undefined"
  >
    <i v-if="icon" :class="icon" class="text-xs opacity-75 shrink-0" aria-hidden="true" />
    <span
      class="font-semibold leading-tight"
      :class="compact ? 'whitespace-nowrap' : 'flex-1 min-w-0 whitespace-normal break-words'"
    >
      {{ label }}
    </span>
    <StageCaps :chip="chip" :text="text" :tooltip="tooltip" class="shrink-0" />
  </span>
</template>

<script setup>
import StageCaps from './StageCaps.vue'
import { shadeOf } from './stageShade'

// One stage in a role card's fixed grid on one line: the stage's icon and
// name, and what the role may do there at the end, shaded by how much that is; ringed when the filter asks about this stage.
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
