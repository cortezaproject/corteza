<template>
  <div class="stage-bar" data-test-id="stage-bar">
    <div class="flex items-end gap-3 flex-wrap px-2 lg:px-4 pt-2">
      <!-- Narrow: the current step named above a track of the six steps as circles -->
      <div
        class="stage-bar__compact flex-1 min-w-0 flex flex-col pb-2"
        data-test-id="stage-compact"
      >
        <div
          v-if="currentIndex >= 0"
          class="flex items-baseline gap-1.5 px-1.5 pb-1.5 text-sm leading-tight whitespace-normal break-words"
          data-test-id="stage-current"
        >
          <span class="text-xs font-bold tracking-wider text-teal-700 dark:text-teal-400">
            {{ $t('project.console.step', { n: currentIndex + 1 }) }}
          </span>
          <span class="font-semibold text-color">
            {{ $t(stages[currentIndex].labelKey) }}
          </span>
        </div>
        <div class="flex items-center p-2 rounded-2xl border bg-emphasis border-surface">
          <template v-for="(stage, i) in stages" :key="stage.key">
            <span v-if="i > 0" class="flex-1 min-w-1 border-t-2" :class="railClass(i)" />
            <button
              type="button"
              class="w-10 h-10 rounded-full grid place-items-center shrink-0 text-base border"
              :class="circleClass(i)"
              :title="titleOf(stage, $t)"
              :aria-label="titleOf(stage, $t)"
              :aria-current="isActive(i) ? 'step' : undefined"
              :data-test-id="`stage-compact-${stage.key}`"
              :data-state="stateOf(i)"
              @click="$emit('select', stage.key)"
            >
              <i :class="iconOf(i)" />
            </button>
          </template>
        </div>
      </div>

      <div
        v-for="phase in phases"
        :key="phase.key"
        class="stage-bar__phase flex-auto flex-col"
        :data-test-id="`stage-phase-${phase.key}`"
        :data-state="phase.active ? 'active' : 'idle'"
      >
        <div
          class="flex items-center gap-2 px-1.5 pb-1.5 text-xs font-bold uppercase tracking-widest"
          :class="phase.active ? 'text-teal-700 dark:text-teal-400' : 'text-muted-color'"
        >
          {{ $t(`project.console.phases.${phase.key}`) }}
        </div>

        <div
          class="grid grid-flow-col auto-cols-fr gap-0.5 p-1 rounded-2xl border bg-emphasis border-surface"
        >
          <button
            v-for="{ stage, i } in phase.stages"
            :key="stage.key"
            type="button"
            class="group flex items-center gap-3 min-w-[13.5rem] min-h-14 px-3 py-1.5 rounded-xl border transition-colors"
            :class="
              current === stage.key ? 'bg-surface border-surface shadow-sm' : 'border-transparent'
            "
            :title="titleOf(stage, $t)"
            :data-test-id="`stage-${stage.key}`"
            :data-state="stateOf(i)"
            @click="$emit('select', stage.key)"
          >
            <span
              class="w-9 h-9 rounded-full grid place-items-center shrink-0 text-base border"
              :class="circleClass(i)"
            >
              <i :class="iconOf(i)" />
            </span>
            <span class="flex flex-col items-start leading-tight">
              <span class="text-xs font-bold tracking-wider" :class="stepClass(i)">
                {{ $t('project.console.step', { n: i + 1 }) }}
              </span>
              <span class="text-base whitespace-nowrap" :class="labelClass(i)">
                {{ $t(stage.labelKey) }}
              </span>
            </span>
          </button>
        </div>
      </div>

      <!-- Narrow, the box is the compact track's height, so the button centres on it -->
      <div class="stage-bar__action shrink-0 ml-auto flex items-center h-[calc(3.5rem+2px)] mb-2">
        <Button
          v-if="canPublish"
          :label="$t('project.console.publish')"
          icon="pi pi-cloud-upload"
          size="small"
          severity="secondary"
          :variant="current === 'publish' ? 'outlined' : 'text'"
          :pt="{ label: { class: 'hidden sm:inline' } }"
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
          :pt="{ label: { class: 'hidden sm:inline' } }"
          data-test-id="stage-changelog"
          @click="$emit('select', 'changelog')"
        />
      </div>
    </div>
  </div>
</template>

<script setup>
import { hue } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { STEP_ICON } from '../config/gates'

// The six-step stage bar in its two phases: Define & Build (steps 1–3) and
// Govern & Assure (4–6), each a grey track with the current step raised on it
// as a segmented control's selection, its phase named in teal. Steps share one
// width and keep their label on one line, and the phases grow to fill the row.
// A step reads done once every approval gate on its stage is signed for the
// open version, and shows a waiting, sent-back or changed mark while one is
// not; `signoff` holds each stage's state. The trailing button is Publish while
// the open version is a draft, Change log otherwise. Narrower than 1400px,
// where both phases and the button no longer share one row, the phases give way
// to one track of step circles joined by rails, the current step named above
// it; below sm the button keeps only its icon.
const props = defineProps({
  stages: { type: Array, required: true },
  current: { type: String, default: '' },
  canPublish: { type: Boolean, default: false },
  // { [stage]: signed | awaiting | sent-back | lapsed | not-requested | none }
  signoff: { type: Object, default: () => ({}) },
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
      active: currentIndex.value >= from && currentIndex.value < to,
      stages: props.stages.slice(from, to).map((stage, n) => ({ stage, i: from + n })),
    }
  }),
)

const isActive = i => props.current === props.stages[i].key

const signoffOf = i => props.signoff?.[props.stages[i].key] || ''

const isDone = i => signoffOf(i) === 'signed'

const stateOf = i => (isActive(i) ? 'active' : isDone(i) ? 'done' : 'ahead')

const iconOf = i => STEP_ICON[signoffOf(i)] || props.stages[i].icon

const titleOf = (stage, t) => {
  const state = props.signoff?.[stage.key]
  return state && state !== 'none'
    ? `${t(stage.labelKey)} · ${t(`project.console.gates.states.${state}`)}`
    : t(stage.labelKey)
}

const MARKED = {
  awaiting: [hue('amber').bg, hue('amber').text, hue('amber').border].join(' '),
  'sent-back': [hue('rose').bg, hue('rose').text, hue('rose').border].join(' '),
  lapsed: [hue('rose').bg, hue('rose').text, hue('rose').border].join(' '),
}

const circleClass = i => {
  if (isActive(i)) return 'bg-primary text-primary-contrast border-transparent'
  if (isDone(i))
    return 'bg-teal-50 text-teal-700 border-teal-200 dark:bg-teal-950/40 dark:text-teal-300 dark:border-teal-800/60'
  return MARKED[signoffOf(i)] || 'bg-surface text-muted-color border-surface'
}

const stepClass = i =>
  isActive(i) ? 'text-teal-700 dark:text-teal-400' : 'text-muted-color opacity-70'

const labelClass = i =>
  isActive(i)
    ? 'font-semibold text-color'
    : isDone(i)
      ? 'font-medium text-color'
      : 'font-medium text-muted-color group-hover:text-color'

const railClass = i => (isDone(i - 1) && isDone(i) ? 'border-teal-600' : 'border-surface')
</script>

<style>
.stage-bar {
  container-type: inline-size;
}
.stage-bar .stage-bar__phase {
  display: none;
}
@container (min-width: 1400px) {
  .stage-bar .stage-bar__compact {
    display: none;
  }
  .stage-bar .stage-bar__phase {
    display: flex;
  }
  .stage-bar .stage-bar__action {
    display: block;
    height: auto;
    margin-bottom: 0;
    padding-bottom: 0.75rem;
  }
}
</style>
