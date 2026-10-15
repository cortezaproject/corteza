<template>
  <PanelBody data-test-id="ais-classification">
    <div class="flex flex-col gap-3">
      <p class="text-sm text-muted-color">{{ $t(`${T}.intro`) }}</p>

      <section
        v-for="(step, i) in STEPS"
        :key="step.id"
        class="bg-surface border border-surface rounded-xl px-[1.125rem] py-4 transition-opacity shadow-sm"
        :class="skipReason(step.id, answers) ? 'opacity-[0.55]' : ''"
        :data-test-id="`ais-cls-step-${step.id}`"
      >
        <div class="flex items-center gap-2.5">
          <span
            class="w-6 h-6 shrink-0 grid place-items-center rounded-full text-xs font-bold"
            :class="
              done(step)
                ? 'bg-surface-900 text-surface-0 dark:bg-surface-0 dark:text-surface-900'
                : 'bg-emphasis text-muted-color'
            "
          >
            <i v-if="done(step)" class="pi pi-check text-[0.65rem]" />
            <template v-else>{{ i + 1 }}</template>
          </span>
          <span class="flex-1 min-w-0 text-[0.9rem] font-semibold text-color">
            {{ $t(`${T}.steps.${step.id}.title`) }}
          </span>
          <span
            class="shrink-0 rounded-full bg-emphasis px-2 py-0.5 text-[0.7rem] font-bold text-muted-color"
          >
            {{ step.ref }}
          </span>
        </div>
        <p class="mt-1.5 text-[0.8rem] text-muted-color">{{ $t(`${T}.steps.${step.id}.hint`) }}</p>

        <p
          v-if="skipReason(step.id, answers)"
          class="mt-2 text-[0.8rem] italic text-muted-color"
          :data-test-id="`ais-cls-skip-${step.id}`"
        >
          {{ $t(`${T}.skip.${skipReason(step.id, answers)}`) }}
        </p>
        <div
          v-else
          class="mt-3 flex gap-2"
          :class="step.kind === 'inline' ? 'flex-wrap' : 'flex-col'"
          role="group"
        >
          <button
            v-for="o in step.options"
            :key="o"
            type="button"
            :disabled="!editable"
            :aria-pressed="chosen(step, o)"
            class="inline-flex items-center gap-2 min-h-9 px-3.5 py-1.5 rounded-lg border text-[0.8rem] text-left transition-colors disabled:cursor-default"
            :class="
              chosen(step, o)
                ? 'bg-surface-900 border-surface-900 text-surface-0 font-semibold dark:bg-surface-0 dark:border-surface-0 dark:text-surface-900'
                : 'bg-surface border-surface text-color enabled:hover:bg-emphasis'
            "
            :data-test-id="`ais-cls-${step.id}-${o}`"
            @click="choose(step, o)"
          >
            <i v-if="step.kind !== 'inline'" :class="['pi', optionIcon(step, o), 'text-sm']" />
            <span class="whitespace-normal break-words">
              {{ $t(`${T}.steps.${step.id}.options.${o}`) }}
            </span>
          </button>
        </div>
      </section>
    </div>

    <template #aside>
      <aside class="flex flex-col gap-3.5 sticky top-4">
        <section
          class="bg-surface border border-surface rounded-xl p-4 shadow-sm"
          data-test-id="ais-cls-result"
        >
          <div class="text-xs font-bold uppercase tracking-wider text-muted-color">
            {{ $t(`${T}.heading`) }}
          </div>
          <div class="mt-3 flex items-center gap-3">
            <span
              class="w-[2.375rem] h-[2.375rem] shrink-0 grid place-items-center rounded-lg"
              :class="[tone.bg, tone.text]"
            >
              <i :class="['pi', result.icon, 'text-lg']" />
            </span>
            <div class="min-w-0">
              <div class="text-lg font-semibold text-color" data-test-id="ais-cls-result-label">
                {{ $t(`${T}.results.${result.riskClass || 'pending'}`) }}
              </div>
              <div class="text-xs text-muted-color">{{ basis }}</div>
            </div>
          </div>
          <p class="mt-3 text-[0.8rem] text-color">{{ $t(`${T}.summaries.${result.reason}`) }}</p>
          <div class="mt-3 h-1.5 rounded-full bg-emphasis overflow-hidden">
            <div
              class="h-full rounded-full bg-surface-900 dark:bg-surface-0 transition-[width]"
              :style="{ width: `${Math.round((100 * steps.done) / steps.live)}%` }"
            />
          </div>
          <p class="mt-1.5 text-xs text-muted-color">
            {{ $t(`${T}.progress`, { done: steps.done, live: steps.live }) }}
          </p>
        </section>

        <section
          v-if="dutyList.length"
          class="bg-surface border border-surface rounded-xl p-4 shadow-sm"
          data-test-id="ais-cls-duties"
        >
          <div class="text-base font-semibold text-color">{{ $t(`${T}.follows`) }}</div>
          <p class="mt-1 text-xs text-muted-color">{{ roleNote }}</p>
          <ul class="mt-2.5 flex flex-col">
            <li
              v-for="d in dutyList"
              :key="d.key"
              class="flex items-start gap-2.5 py-2 border-t border-surface"
              :data-test-id="`ais-cls-duty-${d.key}`"
            >
              <i :class="['pi', d.icon, 'text-sm text-muted-color mt-0.5']" />
              <span class="flex-1 min-w-0 text-[0.8rem] text-color">
                {{ $t(`${T}.duties.${d.key}`) }}
              </span>
              <span class="shrink-0 text-[0.7rem] font-bold text-muted-color whitespace-nowrap">
                {{ d.ref }}
              </span>
            </li>
          </ul>
        </section>
      </aside>
    </template>
  </PanelBody>
</template>

<script setup>
import { hue } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  classify,
  duties,
  isAnswered,
  pick,
  progress,
  skipReason,
  STEPS,
} from '../../config/aiClassification'
import PanelBody from '../shared/PanelBody.vue'

// Govern › AI Systems › Classification: the EU AI Act questions for one
// system, each skipped once earlier answers settle it, beside the result they
// reach and the duties that follow. Every pick emits the new answers.
const props = defineProps({
  modelValue: { type: Object, default: () => ({}) },
  editable: { type: Boolean, default: false },
})

const emit = defineEmits(['update:modelValue'])

const T = 'project.console.aiSystems.classification'
const { t } = useI18n()

const answers = computed(() => props.modelValue || {})
const result = computed(() => classify(answers.value))
const steps = computed(() => progress(answers.value))
const dutyList = computed(() => duties(answers.value))
const tone = computed(() => hue(result.value.tone))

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

const choose = (step, o) => {
  if (!props.editable) return
  emit('update:modelValue', pick(answers.value, step.id, o))
}
</script>
