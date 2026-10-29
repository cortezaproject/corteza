<template>
  <CPanel
    :title="$t(`${T}.steps.title.${stepsKind}`)"
    :description="$t(`${T}.steps.hint.${stepsHintKind}`)"
    data-test-id="mr-steps"
  >
    <template v-if="editable && shape.multi" #actions>
      <Button
        :label="$t(`${T}.steps.add`)"
        icon="pi pi-plus"
        size="small"
        severity="secondary"
        outlined
        data-test-id="mr-step-add"
        @click="steps = addStep(steps)"
      />
    </template>

    <div class="flex flex-col gap-2">
      <template v-for="(st, i) in steps" :key="i">
        <div
          v-if="i > 0"
          class="flex items-center gap-2 text-xs font-semibold uppercase tracking-wide text-muted-color"
        >
          <span class="h-px w-4 bg-surface-300 dark:bg-surface-600" />
          {{ $t(`${T}.steps.join.${joinKind}`) }}
        </div>
        <div
          class="rounded-lg border border-surface p-3 flex flex-col gap-2"
          :data-test-id="`mr-step-${i}`"
        >
          <div class="flex flex-wrap items-center gap-2">
            <CStepNumber :n="shape.ordered ? i + 1 : '•'" />
            <CInputSelect
              :model-value="st.event"
              :options="eventOptions"
              option-label="label"
              option-value="value"
              option-group-label="label"
              option-group-children="items"
              :hide-search="false"
              :filter-fields="['label', 'value', 'log', 'category']"
              :pt="WRAP"
              class="flex-1 min-w-56"
              :disabled="!editable"
              :aria-label="$t(`${T}.steps.event`)"
              :data-test-id="`mr-step-event-${i}`"
              @update:model-value="steps[i] = pickEvent(st, $event)"
            />
            <template v-if="editable && shape.ordered && steps.length > 1">
              <Button
                v-tooltip.top="$t(`${T}.steps.up`)"
                icon="pi pi-arrow-up"
                size="small"
                severity="secondary"
                outlined
                :disabled="i === 0"
                :aria-label="$t(`${T}.steps.up`)"
                :data-test-id="`mr-step-up-${i}`"
                @click="steps = moveStep(steps, i, -1)"
              />
              <Button
                v-tooltip.top="$t(`${T}.steps.down`)"
                icon="pi pi-arrow-down"
                size="small"
                severity="secondary"
                outlined
                :disabled="i === steps.length - 1"
                :aria-label="$t(`${T}.steps.down`)"
                :data-test-id="`mr-step-down-${i}`"
                @click="steps = moveStep(steps, i, 1)"
              />
            </template>
            <Button
              v-if="editable && steps.length > minSteps"
              v-tooltip.top="$t(`${T}.steps.remove`)"
              icon="pi pi-times"
              size="small"
              severity="danger"
              text
              :aria-label="$t(`${T}.steps.remove`)"
              :data-test-id="`mr-step-remove-${i}`"
              @click="removeStep(i)"
            />
          </div>

          <div v-if="targetKind(st.event)" class="flex flex-col gap-1">
            <div class="flex flex-wrap gap-2">
              <CInputSelect
                :model-value="st.target || NONE"
                :options="targetOptions(st)"
                option-label="label"
                option-value="value"
                :pt="WRAP"
                class="flex-1 min-w-48"
                :disabled="!editable"
                :aria-label="$t(`${T}.steps.target`)"
                :data-test-id="`mr-step-target-${i}`"
                @update:model-value="steps[i] = pickTarget(st, unNone($event))"
              />
              <CInputSelect
                v-if="fieldEvent(st)"
                :model-value="st.field || NONE"
                :options="fieldOptions(st)"
                option-label="label"
                option-value="value"
                :pt="WRAP"
                class="flex-1 min-w-40"
                :disabled="!editable || !takesField(st)"
                :aria-label="$t(`${T}.steps.field`)"
                :data-test-id="`mr-step-field-${i}`"
                @update:model-value="st.field = unNone($event)"
              />
              <InputText
                v-if="recordEvent(st)"
                v-model="st.recordID"
                class="flex-1 min-w-40"
                :placeholder="$t(`${T}.steps.recordPlaceholder`)"
                :disabled="!editable || !takesRecord(st)"
                :aria-label="$t(`${T}.steps.record`)"
                :data-test-id="`mr-step-record-${i}`"
              />
            </div>
            <span
              class="text-xs whitespace-normal break-words"
              :class="
                targetGone(st)
                  ? 'font-semibold text-amber-600 dark:text-amber-400'
                  : 'text-muted-color'
              "
              :data-test-id="`mr-step-target-note-${i}`"
            >
              {{ targetNote(st) }}
            </span>
          </div>

          <InputText
            v-model="st.scope"
            :placeholder="$t(`${T}.steps.notePlaceholder`)"
            :disabled="!editable"
            :aria-label="$t(`${T}.steps.note`)"
            :data-test-id="`mr-step-note-${i}`"
          />
        </div>
      </template>
    </div>
  </CPanel>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  addStep,
  eventGroups,
  eventLabel,
  MODULE_RESOURCE,
  moveStep,
  PATTERNS,
  pickEvent,
  pickTarget,
  takesField,
  takesRecord,
  targetID,
  targetKind,
} from '../../config/monitoringRules'
import { NONE, T, unNone, useRuleRegisterContext, WRAP } from './useRuleRegister'

// The events a monitoring rule is made of, in the order its pattern reads
// them, each with what it is on: a module and its field or record, or an
// enforcement.
const props = defineProps({
  pattern: { type: String, default: 'single' },
})

const steps = defineModel({ type: Array, required: true })

const { CInputSelect, CPanel, CStepNumber } = components

const { t } = useI18n()
const { editable, catalogue, enforcements, modules, fields, held, titles, targetName, fieldLabel } =
  useRuleRegisterContext()

const shape = computed(() => PATTERNS[props.pattern] || PATTERNS.single)
const minSteps = computed(() => (props.pattern === 'count' ? 1 : shape.value.multi ? 2 : 1))
const stepsKind = computed(() =>
  shape.value.ordered ? 'ordered' : shape.value.multi ? 'many' : 'one',
)
const stepsHintKind = computed(() =>
  shape.value.ordered
    ? 'ordered'
    : shape.value.count
      ? 'count'
      : shape.value.multi
        ? 'many'
        : 'one',
)
const joinKind = computed(() =>
  shape.value.ordered ? 'then' : props.pattern === 'count' ? 'or' : 'and',
)

const eventOptions = computed(() => {
  const groups = eventGroups(catalogue.value)
  // An event the catalogue no longer holds still shows as chosen.
  const known = new Set(groups.flatMap(g => g.items.map(i => i.value)))
  const missing = steps.value.map(s => s.event).filter(e => e && !known.has(e))
  return missing.length
    ? [
        {
          key: 'missing',
          label: t(`${T}.steps.unknown`),
          items: [...new Set(missing)].map(value => ({
            value,
            label: eventLabel(value, titles.value),
            log: '',
            category: '',
          })),
        },
        ...groups,
      ]
    : groups
})

// Whether a step names something the version no longer holds.
const targetGone = st => !!st.target && !!held.value && !held.value.has(targetID(st.target))

const targetOptions = st => {
  const kind = targetKind(st.event)
  const noun = kind === MODULE_RESOURCE ? 'module' : 'enforcement'
  const any = { value: NONE, label: t(`${T}.steps.any.${noun}`) }
  const gone = targetGone(st) ? [{ value: st.target, label: t(`${T}.steps.gone.${noun}`) }] : []
  if (kind === MODULE_RESOURCE) {
    return [
      any,
      ...gone,
      ...modules.value.map(m => ({ value: `${kind}/${m.id}`, label: m.name || m.id })),
    ]
  }
  return [
    any,
    ...gone,
    ...enforcements.value.map(e => ({
      value: `${kind}/${e.id}`,
      label: e.title || t(`${T}.untitledEnforcement`),
    })),
  ]
}

// Which of a record event's conditions it shows: a field for one that writes
// values, a record for one about a single record.
const fieldEvent = st => takesField({ ...st, target: `${MODULE_RESOURCE}/` })
const recordEvent = st => takesRecord({ ...st, target: `${MODULE_RESOURCE}/` })

const fieldOptions = st => {
  const list = fields.value[targetID(st.target)] || []
  const gone =
    st.field && !list.some(f => f.name === st.field) ? [{ name: st.field, label: st.field }] : []
  return [
    { value: NONE, label: t(`${T}.steps.anyField`) },
    ...[...gone, ...list].map(f => ({ value: f.name, label: f.label })),
  ]
}

const targetNote = st => {
  const kind = targetKind(st.event) === MODULE_RESOURCE ? 'module' : 'enforcement'
  if (targetGone(st)) return t(`${T}.steps.goneNote.${kind}`)
  const narrows = kind === 'module' && (fieldEvent(st) || recordEvent(st))
  if (!st.target) return t(`${T}.steps.anyNote.${narrows ? 'moduleNarrowed' : kind}`)
  if (narrows && (st.field || st.recordID)) {
    const vars = { target: targetName(st.target), field: fieldLabel(st), record: st.recordID }
    const which = st.field && st.recordID ? 'recordField' : st.field ? 'field' : 'record'
    return t(`${T}.steps.conditionNote.${which}`, vars)
  }
  return t(`${T}.steps.targetNote.${narrows ? 'moduleNarrowable' : kind}`, {
    target: targetName(st.target),
  })
}

const removeStep = i => {
  steps.value = steps.value.filter((_, n) => n !== i)
}
</script>
