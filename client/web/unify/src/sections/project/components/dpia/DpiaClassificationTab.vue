<template>
  <PanelBody data-test-id="dpia-classification">
    <div class="flex flex-col gap-3">
      <p class="text-sm text-muted-color">{{ $t(`${T}.intro`) }}</p>

      <section
        v-for="(step, i) in STEPS"
        :key="step.id"
        class="bg-surface border border-surface rounded-xl px-[1.125rem] py-4 transition-opacity shadow-sm"
        :class="skipReason(step.id, answers) ? 'opacity-[0.55]' : ''"
        :data-test-id="`dpia-cls-step-${step.id}`"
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
        <p class="mt-1.5 text-[0.8rem] text-muted-color" :data-test-id="`dpia-cls-hint-${step.id}`">
          {{ hint(step) }}
        </p>

        <template v-if="skipReason(step.id, answers)">
          <p
            class="mt-2 text-[0.8rem] italic text-muted-color"
            :data-test-id="`dpia-cls-skip-${step.id}`"
          >
            {{ $t(`${T}.skip.${skipReason(step.id, answers)}`) }}
          </p>
          <div
            v-if="showsPreview(step.id, answers)"
            class="mt-2.5 flex flex-col gap-1.5"
            :data-test-id="`dpia-cls-preview-${step.id}`"
          >
            <div
              v-for="o in step.options.filter(o => o !== 'none')"
              :key="o"
              class="flex items-start gap-2 rounded-lg border border-surface bg-emphasis/40 px-3 py-2"
            >
              <i class="pi pi-circle text-sm text-muted-color mt-0.5" />
              <span class="flex-1 min-w-0 flex flex-col gap-0.5">
                <span class="text-[0.8rem] text-color whitespace-normal break-words">
                  {{ $t(`${T}.steps.${step.id}.options.${o}`) }}
                </span>
                <span
                  v-if="hasDetail(step, o)"
                  class="text-xs text-muted-color whitespace-normal break-words"
                >
                  {{ $t(`${T}.steps.${step.id}.details.${o}`) }}
                </span>
              </span>
            </div>
          </div>
        </template>
        <div
          v-else
          class="mt-3 gap-2"
          :class="
            step.grid
              ? 'grid grid-cols-[repeat(auto-fill,minmax(min(100%,16rem),1fr))]'
              : step.kind === 'inline'
                ? 'flex flex-wrap'
                : 'flex flex-col'
          "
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
            :data-test-id="`dpia-cls-${step.id}-${o}`"
            @click="choose(step, o)"
          >
            <i v-if="step.kind !== 'inline'" :class="['pi', optionIcon(step, o), 'text-sm']" />
            <span class="flex-1 min-w-0 flex flex-col gap-0.5">
              <span class="whitespace-normal break-words">
                {{ $t(`${T}.steps.${step.id}.options.${o}`) }}
              </span>
              <span
                v-if="hasDetail(step, o)"
                class="text-xs font-normal whitespace-normal break-words"
                :class="chosen(step, o) ? 'opacity-75' : 'text-muted-color'"
              >
                {{ $t(`${T}.steps.${step.id}.details.${o}`) }}
              </span>
            </span>
          </button>
        </div>
      </section>
    </div>

    <template #aside>
      <aside class="flex flex-col gap-3.5 sticky top-4">
        <section
          class="bg-surface border border-surface rounded-xl p-4 shadow-sm"
          data-test-id="dpia-cls-result"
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
              <div class="text-lg font-semibold text-color" data-test-id="dpia-cls-result-label">
                {{ $t(`${T}.results.${result.result || 'pending'}`) }}
              </div>
              <div class="text-xs text-muted-color" data-test-id="dpia-cls-result-basis">
                {{ basis }}
              </div>
            </div>
          </div>
          <p class="mt-3 text-[0.8rem] text-color">
            {{ $t(`${T}.summaries.${result.result || 'pending'}`) }}
          </p>
          <div class="mt-3 h-1.5 rounded-full bg-emphasis overflow-hidden">
            <div
              class="h-full rounded-full bg-surface-900 dark:bg-surface-0 transition-[width]"
              :style="{ width: `${Math.round((100 * steps.done) / Math.max(1, steps.live))}%` }"
            />
          </div>
          <p class="mt-1.5 text-xs text-muted-color">
            {{ $t(`${T}.progress`, { done: steps.done, live: steps.live }) }}
          </p>
        </section>

        <section
          v-if="dutyList.length"
          class="bg-surface border border-surface rounded-xl p-4 shadow-sm"
          data-test-id="dpia-cls-duties"
        >
          <div class="text-base font-semibold text-color">{{ $t(`${T}.follows`) }}</div>
          <ul class="mt-2.5 flex flex-col">
            <li
              v-for="d in dutyList"
              :key="d.key"
              class="flex items-start gap-2.5 py-2 border-t border-surface"
              :data-test-id="`dpia-cls-duty-${d.key}`"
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
  showsPreview,
  skipReason,
  STEPS,
} from '../../config/dpiaClassification'
import PanelBody from '../shared/PanelBody.vue'

// Govern › DPIA › Classification: the GDPR Art. 35 questions for one
// processing operation, each skipped once earlier answers settle it, beside
// the result they reach and the duties that follow. Every pick emits the new
// answers.
const props = defineProps({
  modelValue: { type: Object, default: () => ({}) },
  hasAgent: { type: Boolean, default: false },
  editable: { type: Boolean, default: false },
})

const emit = defineEmits(['update:modelValue'])

const T = 'project.console.dpia.classification'
const { t } = useI18n()

const answers = computed(() => props.modelValue || {})
const result = computed(() => classify(answers.value))
const steps = computed(() => progress(answers.value))
const dutyList = computed(() => duties(answers.value, props.hasAgent))
const tone = computed(() => hue(result.value.tone))

const basis = computed(() => {
  const { key, args } = result.value.basis
  if (key === 'pending') return t(`${T}.progress`, steps.value)
  return key === 'criteria'
    ? t(`${T}.basis.criteria`, args, args.count)
    : t(`${T}.basis.${key}`, args)
})

// The criteria step adds that an included agent counts as innovative
// technology.
const hint = step => {
  const text = t(`${T}.steps.${step.id}.hint`)
  return step.id === 'crit' && props.hasAgent ? `${text} ${t(`${T}.steps.crit.hintAgent`)}` : text
}

const hasDetail = (step, o) => !!step.details?.includes(o)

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
