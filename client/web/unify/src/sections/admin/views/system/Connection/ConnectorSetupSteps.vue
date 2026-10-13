<template>
  <ol
    class="flex items-stretch gap-0.5 p-1 rounded-2xl border border-teal-100 bg-teal-50 dark:bg-teal-950/30 dark:border-teal-900/60 flex-wrap"
    data-test-id="connector-steps"
  >
    <li v-for="(step, i) in steps" :key="step.key" class="flex items-center min-w-48 flex-1">
      <span
        v-if="i > 0"
        class="w-5 shrink-0 mx-0.5 border-t-2"
        :class="step.state === 'todo' ? 'border-surface' : 'border-teal-400 dark:border-teal-600'"
      />
      <div
        class="flex items-center gap-3 flex-1 min-w-0 min-h-14 px-3 py-1.5 rounded-xl border"
        :class="
          step.state === 'current' ? 'bg-surface border-surface shadow-sm' : 'border-transparent'
        "
        :aria-current="step.state === 'current' ? 'step' : undefined"
        :data-test-id="`connector-step-${step.key}`"
        :data-state="step.state"
      >
        <span
          class="w-9 h-9 rounded-full grid place-items-center shrink-0 border text-sm font-semibold"
          :class="CIRCLE[step.state]"
        >
          <i v-if="step.state === 'done'" class="pi pi-check" />
          <template v-else>{{ i + 1 }}</template>
        </span>
        <span class="flex flex-col min-w-0">
          <span
            class="text-xs font-bold tracking-wider"
            :class="step.state === 'todo' ? 'text-muted-color' : 'text-teal-700 dark:text-teal-400'"
          >
            {{ $t('system.connections.steps.step', { n: i + 1 }) }}
          </span>
          <span
            class="text-sm leading-tight whitespace-normal break-words"
            :class="step.state === 'current' ? 'font-semibold text-color' : 'text-muted-color'"
          >
            {{ step.label }}
          </span>
        </span>
      </div>
    </li>
  </ol>
</template>

<script setup>
// The steps that take a connector from the library to a working connection,
// each `done`, `current` or `todo`.
defineProps({
  steps: { type: Array, required: true },
})

const CIRCLE = {
  done: 'bg-teal-600 border-teal-600 text-white',
  current: 'bg-surface border-teal-500 text-teal-700 dark:text-teal-400',
  todo: 'bg-surface border-surface text-muted-color',
}
</script>
