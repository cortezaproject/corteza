<template>
  <div class="flex items-end gap-3 flex-wrap px-4 pt-2" data-test-id="stage-bar">
    <div
      v-for="phase in phases"
      :key="phase.key"
      class="flex-1 min-w-96 flex flex-col"
      :data-test-id="`stage-phase-${phase.key}`"
      :data-state="phase.active ? 'active' : 'idle'"
    >
      <div
        class="flex items-center gap-2 px-1.5 pb-1.5 text-xs font-bold uppercase tracking-widest"
        :class="phase.active ? 'text-teal-700 dark:text-teal-400' : 'text-muted-color'"
      >
        {{ $t(`project.console.phases.${phase.key}`) }}
        <span class="font-semibold normal-case tracking-normal text-muted-color">
          {{ $t('project.console.phases.steps', { from: phase.from, to: phase.to }) }}
        </span>
      </div>

      <div
        class="flex items-stretch gap-0.5 p-1 rounded-2xl border"
        :class="
          phase.active
            ? 'bg-teal-50 border-teal-100 dark:bg-teal-950/30 dark:border-teal-900/60'
            : 'border-surface'
        "
      >
        <div
          v-for="({ stage, i }, n) in phase.stages"
          :key="stage.key"
          class="flex items-center min-w-0 flex-1"
        >
          <span v-if="n > 0" class="w-5 shrink-0 mx-0.5 border-t-2" :class="railClass(i)" />
          <button
            type="button"
            class="flex items-center gap-3 flex-1 min-w-0 self-stretch min-h-14 px-3 py-1.5 rounded-xl border transition-colors"
            :class="
              current === stage.key
                ? 'bg-surface border-surface shadow-sm'
                : 'border-transparent hover:bg-surface hover:shadow-sm'
            "
            :title="$t(stage.labelKey)"
            :data-test-id="`stage-${stage.key}`"
            :data-state="stateOf(i)"
            @click="$emit('select', stage.key)"
          >
            <span
              class="w-9 h-9 rounded-full grid place-items-center shrink-0 text-base border"
              :class="circleClass(i)"
            >
              <i :class="isDone(i) ? 'pi pi-check' : stage.icon" />
            </span>
            <span class="flex flex-col items-start min-w-0 leading-tight">
              <span class="text-xs font-bold tracking-wider" :class="stepClass(i)">
                {{ $t('project.console.step', { n: i + 1 }) }}
              </span>
              <span class="text-base whitespace-normal break-words" :class="labelClass(i)">
                {{ $t(stage.labelKey) }}
              </span>
            </span>
          </button>
        </div>
      </div>
    </div>

    <div class="shrink-0 pb-3">
      <Button
        v-if="canPublish"
        :label="$t('project.console.publish')"
        icon="pi pi-cloud-upload"
        size="small"
        severity="secondary"
        :variant="current === 'publish' ? 'outlined' : 'text'"
        data-test-id="stage-publish"
        @click="$emit('select', 'publish')"
      />
      <Button
        v-else
        :label="$t('project.console.changelog')"
        icon="pi pi-history"
        size="small"
        severity="secondary"
        :variant="current === 'changelog' ? 'outlined' : 'text'"
        data-test-id="stage-changelog"
        @click="$emit('select', 'changelog')"
      />
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'

// The six-step stage bar in its two phases: Define & Build (steps 1–3) and
// Govern & Assure (4–6), the current step's phase tinted. Steps before the
// current one read as done, except Setup, which is never "finished" — it
// stays editable throughout. The trailing button is Publish while the open
// version is a draft, Change log otherwise.
const props = defineProps({
  stages: { type: Array, required: true },
  current: { type: String, default: '' },
  canPublish: { type: Boolean, default: false },
})

defineEmits(['select'])

const PHASE_SIZE = 3

const currentIndex = computed(() => props.stages.findIndex(s => s.key === props.current))

const phases = computed(() =>
  ['define', 'govern'].map((key, p) => {
    const from = p * PHASE_SIZE
    const to = Math.min(from + PHASE_SIZE, props.stages.length)
    return {
      key,
      from: from + 1,
      to,
      active: currentIndex.value >= from && currentIndex.value < to,
      stages: props.stages.slice(from, to).map((stage, n) => ({ stage, i: from + n })),
    }
  }),
)

const isActive = i => props.current === props.stages[i].key

const isDone = i => i > 0 && i < currentIndex.value

const stateOf = i => (isActive(i) ? 'active' : isDone(i) ? 'done' : 'ahead')

const circleClass = i => {
  if (isActive(i)) return 'bg-primary text-primary-contrast border-transparent'
  if (isDone(i))
    return 'bg-teal-50 text-teal-700 border-teal-200 dark:bg-teal-950/40 dark:text-teal-300 dark:border-teal-800/60'
  return 'bg-surface text-muted-color border-surface'
}

const stepClass = i =>
  isActive(i) ? 'text-teal-700 dark:text-teal-400' : 'text-muted-color opacity-70'

const labelClass = i =>
  isActive(i)
    ? 'font-semibold text-color'
    : isDone(i)
      ? 'font-medium text-color'
      : 'font-medium text-muted-color'

const railClass = i => (isDone(i) || isActive(i) ? 'border-teal-600' : 'border-surface')
</script>
