<template>
  <span
    class="flex min-w-0 rounded-md border border-surface px-2 py-1.5 text-xs transition-colors"
    :class="[
      highlighted && 'ring-2 ring-primary',
      compact ? 'items-center gap-2' : 'flex-col gap-1.5',
    ]"
    :data-test-id="testId"
    :data-highlighted="highlighted || undefined"
  >
    <span class="flex items-center gap-1.5 min-w-0" :class="chip.none && 'text-muted-color'">
      <i
        v-if="icon"
        :class="[icon, hue(stageHue).text]"
        class="text-xs shrink-0"
        aria-hidden="true"
        data-test-id="role-chip-stage-icon"
      />
      <span
        class="font-semibold leading-tight"
        :class="compact ? 'whitespace-nowrap' : 'min-w-0 whitespace-normal break-words'"
      >
        {{ label }}
      </span>
      <span
        v-if="chip.overrides"
        class="ml-auto shrink-0 rounded-full bg-emphasis px-1.5 text-[0.625rem] font-bold text-color"
        data-test-id="role-chip-overrides"
      >
        +{{ chip.overrides }}
      </span>
    </span>
    <StageCaps
      :chip="chip"
      :text="text"
      :tooltip="tooltip"
      :class="compact ? 'w-28 shrink-0' : 'w-full'"
    />
  </span>
</template>

<script setup>
import { hue } from '@planetcrust/human-vue'
import StageCaps from './StageCaps.vue'

// One stage of a role, ringed when the filter asks about it: the stage's icon
// in its hue and its name, the count of sections with a rule of their own,
// and the bar of what the role may do there; on a card the bar sits on the
// next line, compact on the same one.
defineProps({
  chip: { type: Object, required: true },
  label: { type: String, required: true },
  icon: { type: String, default: '' },
  stageHue: { type: String, default: 'gray' },
  text: { type: String, required: true },
  tooltip: { type: String, default: '' },
  highlighted: { type: Boolean, default: false },
  // Sized to its content, for a row of stages in the list.
  compact: { type: Boolean, default: false },
  testId: { type: String, default: undefined },
})
</script>
