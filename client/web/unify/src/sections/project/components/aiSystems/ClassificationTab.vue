<template>
  <PanelBody data-test-id="ais-classification">
    <div class="flex flex-col gap-4">
      <CPanel
        v-for="(step, i) in STEPS"
        :key="step.id"
        class="transition-opacity"
        :class="skipReason(step.id, answers) ? 'opacity-[0.55]' : ''"
        :description="$t(`${T}.steps.${step.id}.hint`)"
        :data-test-id="`ais-cls-step-${step.id}`"
      >
        <template #title>
          <span class="inline-flex items-center gap-2">
            <CStepNumber :n="i + 1" :state="done(step) ? 'done' : 'todo'" />
            {{ $t(`${T}.steps.${step.id}.title`) }}
          </span>
        </template>
        <template #actions>
          <span class="rounded-full bg-emphasis px-2 py-0.5 text-xs font-bold text-muted-color">
            {{ step.ref }}
          </span>
        </template>

        <p
          v-if="skipReason(step.id, answers)"
          class="text-description"
          :data-test-id="`ais-cls-skip-${step.id}`"
        >
          {{ $t(`${T}.skip.${skipReason(step.id, answers)}`) }}
        </p>
        <CInputChoices
          v-else
          buttons
          :multiple="step.kind === 'multi'"
          :clearable="step.kind !== 'multi'"
          :layout="layoutOf(step)"
          :model-value="answers[step.id] ?? (step.kind === 'multi' ? [] : null)"
          :options="answerOptions(step)"
          :disabled="!editable"
          @update:model-value="choose(step, $event)"
        />
      </CPanel>
    </div>

    <template #aside>
      <aside class="flex flex-col gap-3.5 sticky top-4">
        <CPanel :title="$t(`${T}.heading`)" data-test-id="ais-cls-result">
          <CEntityLabel
            :icon="`pi ${result.icon}`"
            :hue="result.tone"
            tile="soft"
            :subtitle="basis"
          >
            <template #title>
              <span data-test-id="ais-cls-result-label">
                {{ $t(`${T}.results.${result.riskClass || 'pending'}`) }}
              </span>
            </template>
          </CEntityLabel>
          <p class="text-body">{{ $t(`${T}.summaries.${result.reason}`) }}</p>
          <div class="flex flex-col gap-1.5">
            <div class="h-1.5 rounded-full bg-emphasis overflow-hidden">
              <div
                class="h-full rounded-full bg-primary transition-[width]"
                :style="{ width: `${Math.round((100 * steps.done) / steps.live)}%` }"
              />
            </div>
            <p class="text-xs text-muted-color">
              {{ $t(`${T}.progress`, { done: steps.done, live: steps.live }) }}
            </p>
          </div>
        </CPanel>

        <CPanel
          v-if="dutyList.length"
          :title="$t(`${T}.follows`)"
          :description="roleNote"
          data-test-id="ais-cls-duties"
        >
          <ul class="flex flex-col">
            <li
              v-for="d in dutyList"
              :key="d.key"
              class="flex items-start gap-2.5 py-2 border-t border-surface"
              :data-test-id="`ais-cls-duty-${d.key}`"
            >
              <i :class="['pi', d.icon, 'text-sm text-muted-color mt-0.5']" />
              <span class="flex-1 min-w-0 text-body">
                {{ $t(`${T}.duties.${d.key}`) }}
              </span>
              <span
                class="shrink-0 flex flex-col items-end text-xs font-bold text-muted-color whitespace-nowrap"
              >
                <span>{{ d.ref }}</span>
                <span v-if="notYetInForce(d)" :data-test-id="`ais-cls-duty-${d.key}-from`">
                  {{ $t(`${T}.from`, { date: fromDate(d.from) }) }}
                </span>
              </span>
            </li>
          </ul>
        </CPanel>
      </aside>
    </template>
  </PanelBody>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  classify,
  duties,
  isAnswered,
  notYetInForce,
  pick,
  progress,
  skipReason,
  STEPS,
} from '../../config/aiClassification'
import PanelBody from '../shared/PanelBody.vue'

const { CEntityLabel, CInputChoices, CPanel, CStepNumber } = components

// Govern › AI Systems › Classification: the EU AI Act questions for one
// system, each skipped once earlier answers settle it, beside the result they
// reach and the duties that follow. Every pick emits the new answers.
const props = defineProps({
  modelValue: { type: Object, default: () => ({}) },
  editable: { type: Boolean, default: false },
})

const emit = defineEmits(['update:modelValue'])

const T = 'project.console.aiSystems.classification'
const { t, locale } = useI18n()

const answers = computed(() => props.modelValue || {})
const result = computed(() => classify(answers.value))
const steps = computed(() => progress(answers.value))
const dutyList = computed(() => duties(answers.value))

// A duty's start date as the reader's locale writes a day ("2 Dec 2027"). It is
// a calendar date, so it is read in UTC: no time zone moves it a day.
const fromDate = iso =>
  new Date(iso).toLocaleDateString(locale.value, {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
    timeZone: 'UTC',
  })

const basis = computed(() =>
  result.value.riskClass ? result.value.basis : t(`${T}.progress`, steps.value),
)

const roleNote = computed(() => {
  const role = answers.value.role
  return role
    ? t(`${T}.roleNote.set`, { role: t(`${T}.roleNote.roles.${role}`) })
    : t(`${T}.roleNote.unset`)
})

const done = step => !skipReason(step.id, answers.value) && isAnswered(step.id, answers.value)

const chosen = (step, o) => {
  const v = answers.value[step.id]
  return Array.isArray(v) ? v.includes(o) : v === o
}

const optionIcon = (step, o) =>
  step.kind === 'multi'
    ? chosen(step, o)
      ? 'pi-check-square'
      : 'pi-stop'
    : chosen(step, o)
      ? 'pi-circle-on'
      : 'pi-circle'

// A step's options as answer buttons, all but a row with the radio or
// checkbox icon.
const answerOptions = step =>
  step.options.map(o => ({
    value: o,
    label: t(`${T}.steps.${step.id}.options.${o}`),
    icon: step.kind === 'inline' ? undefined : `pi ${optionIcon(step, o)}`,
    testId: `ais-cls-${step.id}-${o}`,
  }))

// How a step's answer buttons are laid out.
const layoutOf = step => (step.grid ? 'grid' : step.kind === 'inline' ? 'row' : 'column')

// The option a press stood for: the single answer pressed (null being the
// chosen one pressed again), or the one value a multi choice gained or lost.
const pressed = (step, next) => {
  const cur = answers.value[step.id]
  if (step.kind !== 'multi') return next ?? cur
  const was = Array.isArray(cur) ? cur : []
  return next.find(v => !was.includes(v)) ?? was.find(v => !next.includes(v))
}

// pick clears a single answer picked twice and keeps "none" alone in a multi
// choice.
const choose = (step, next) => {
  if (!props.editable) return
  emit('update:modelValue', pick(answers.value, step.id, pressed(step, next)))
}
</script>
