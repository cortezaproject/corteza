<template>
  <span
    class="w-6 h-6 rounded-full grid place-items-center shrink-0 text-xs font-bold tabular-nums"
    :class="STATE[state]"
    :data-step-state="state"
  >
    <i v-if="state === 'done'" class="pi pi-check text-xs" aria-hidden="true" />
    <i v-else-if="icon" :class="icon" class="text-xs" aria-hidden="true" />
    <template v-else>{{ n }}</template>
  </span>
</template>

<script setup lang="ts">
import { hue } from '../../utils/hues'

// The number of a step in a sequence. `current` is the step being worked on,
// `done` one finished, shown as a tick; `care` one finished that still has
// something to look at; `todo` the rest. `icon` stands in for the number on a
// step that has none, such as an opening page.
defineOptions({ name: 'CStepNumber' })

export type StepState = 'todo' | 'current' | 'done' | 'care'

withDefaults(defineProps<{ n?: number | string; state?: StepState; icon?: string }>(), {
  n: '',
  state: 'todo',
  icon: '',
})

const STATE: Record<StepState, string> = {
  todo: 'bg-emphasis text-color',
  current: 'bg-primary text-primary-contrast',
  done: hue('green').solid,
  care: hue('amber').solid,
}
</script>
