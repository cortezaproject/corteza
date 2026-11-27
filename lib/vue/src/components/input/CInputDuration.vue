<template>
  <div class="flex flex-col gap-2" :data-test-id="testId">
    <CInputSelect
      :id="inputId"
      :model-value="choice ?? undefined"
      :options="choices"
      option-label="label"
      option-value="value"
      :placeholder="$t('general.duration.choose')"
      :disabled="disabled"
      :data-test-id="`${testId}-choice`"
      @update:model-value="pick"
    />
    <div v-if="choice === CUSTOM" class="flex gap-2">
      <InputNumber
        :model-value="amount"
        :min="0"
        :max-fraction-digits="3"
        :use-grouping="false"
        :disabled="disabled"
        :aria-label="$t('general.duration.amount')"
        class="w-28 shrink-0"
        input-class="w-full"
        :data-test-id="`${testId}-amount`"
        @update:model-value="setAmount"
      />
      <CInputSelect
        :model-value="unit"
        :options="unitOptions"
        option-label="label"
        option-value="value"
        :disabled="disabled"
        :aria-label="$t('general.duration.unit.label')"
        class="flex-1 min-w-0"
        :data-test-id="`${testId}-unit`"
        @update:model-value="setUnit"
      />
    </div>
    <small
      v-if="unreadable"
      class="text-red-600 whitespace-normal break-words"
      :data-test-id="`${testId}-unreadable`"
    >
      {{ $t('general.duration.unreadable', { value: modelValue }) }}
    </small>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import InputNumber from 'primevue/inputnumber'
import CInputSelect from './CInputSelect.vue'
import {
  DURATION_UNITS,
  type DurationUnit,
  durationLabel,
  durationParts,
  sameDuration,
  toDuration,
} from './duration'

// The choice standing for "type an amount and a unit".
const CUSTOM = '__custom'

const props = withDefaults(
  defineProps<{
    // A Go duration ("90s", "5m", "48h"), or '' for none.
    modelValue?: string | null
    // Common values offered first, as Go durations.
    presets?: string[]
    // When set, '' is a choice of its own under this label, e.g. "No limit".
    emptyLabel?: string
    units?: DurationUnit[]
    disabled?: boolean
    inputId?: string
    testId?: string
  }>(),
  {
    modelValue: '',
    presets: () => [],
    emptyLabel: undefined,
    units: () => DURATION_UNITS,
    disabled: false,
    inputId: undefined,
    testId: 'duration',
  },
)

const emit = defineEmits<{ 'update:modelValue': [value: string] }>()

const { t, locale } = useI18n()

const amount = ref<number | null>(null)
const unit = ref<DurationUnit>('m')
const custom = ref(false)
let emitted: string | null = null

const value = computed(() => (props.modelValue || '').trim())
const preset = computed(() => props.presets.find(p => sameDuration(p, value.value)))
const unreadable = computed(() => value.value !== '' && !durationParts(value.value))

// What the dropdown shows: the empty choice, a preset, or Custom.
const choice = computed(() => {
  if (custom.value) return CUSTOM
  if (value.value === '') return props.emptyLabel !== undefined ? '' : null
  return preset.value ?? CUSTOM
})

const choices = computed(() => [
  ...(props.emptyLabel !== undefined ? [{ label: props.emptyLabel, value: '' }] : []),
  ...props.presets.map(p => ({ label: durationLabel(p, locale?.value), value: p })),
  { label: t('general.duration.custom'), value: CUSTOM },
])

const unitOptions = computed(() =>
  props.units.map(u => ({ label: t(`general.duration.unit.${u}`), value: u })),
)

// A value from outside (another record loaded) fills the amount and unit and
// shows as its preset; one this input emitted leaves them as typed.
watch(
  value,
  v => {
    if (v === emitted) return
    emitted = null
    custom.value = false
    const parts = durationParts(v)
    amount.value = parts?.amount ?? null
    unit.value = parts?.unit ?? 'm'
  },
  { immediate: true },
)

function send(v: string) {
  emitted = v
  emit('update:modelValue', v)
}

function pick(next: string | null) {
  if (next === CUSTOM) {
    custom.value = true
    return
  }
  custom.value = false
  const parts = durationParts(next ?? '')
  amount.value = parts?.amount ?? null
  unit.value = parts?.unit ?? 'm'
  send(next ?? '')
}

function setAmount(n: number | null) {
  amount.value = n
  send(toDuration(n, unit.value))
}

function setUnit(u: DurationUnit) {
  unit.value = u
  send(toDuration(amount.value, u))
}
</script>
