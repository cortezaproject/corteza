<template>
  <span
    class="flex flex-col gap-1 min-w-0 rounded-md border px-2 py-1.5 text-xs transition-colors"
    :class="[shadeOf(chip), highlighted && 'ring-2 ring-primary']"
    :data-test-id="testId"
    :data-highlighted="highlighted || undefined"
  >
    <span class="flex items-start gap-1.5 min-w-0">
      <i v-if="icon" :class="icon" class="text-xs mt-0.5 opacity-75" aria-hidden="true" />
      <span class="font-semibold whitespace-normal break-words leading-tight">
        {{ label }}
      </span>
    </span>
    <StageCaps :chip="chip" :text="text" :tooltip="tooltip" />
  </span>
</template>

<script setup>
import StageCaps from './StageCaps.vue'
import { shadeOf } from './stageShade'

// One stage in a role card's fixed grid: the stage's icon and name, then what
// the role may do there, shaded by how much that is; ringed when the filter asks about this stage.
defineProps({
  chip: { type: Object, required: true },
  label: { type: String, required: true },
  icon: { type: String, default: '' },
  text: { type: String, required: true },
  tooltip: { type: String, default: '' },
  highlighted: { type: Boolean, default: false },
  testId: { type: String, default: undefined },
})
</script>
