<template>
  <div class="flex flex-col gap-3" :class="$attrs.class" :data-test-id="testId">
    <CSegmented
      :model-value="raw ? null : schedule.mode"
      :options="modeOptions"
      :disabled="disabled"
      :test-id="`${testId}-mode`"
      fluid
      :aria-label="$t('general.schedule.repeat')"
      @update:model-value="setMode"
    />

    <div v-if="!raw" class="flex flex-wrap items-center gap-2 text-sm">
      <template v-if="schedule.mode === 'minutes' || schedule.mode === 'hours'">
        <span>{{ $t('general.schedule.every') }}</span>
        <InputNumber
          :model-value="schedule.every"
          :min="1"
          :max="schedule.mode === 'minutes' ? 59 : 23"
          :use-grouping="false"
          :disabled="disabled"
          :aria-label="$t(`general.schedule.unit.${schedule.mode}`, schedule.every)"
          input-class="w-20"
          :data-test-id="`${testId}-every`"
          @update:model-value="v => set({ every: v || 1 })"
        />
        <span>{{ $t(`general.schedule.unit.${schedule.mode}`, schedule.every) }}</span>
        <template v-if="schedule.mode === 'hours'">
          <span>{{ $t('general.schedule.atMinute') }}</span>
          <InputNumber
            :model-value="schedule.minute"
            :min="0"
            :max="59"
            :use-grouping="false"
            :disabled="disabled"
            :aria-label="$t('general.schedule.minutePast')"
            input-class="w-20"
            :data-test-id="`${testId}-minute`"
            @update:model-value="v => set({ minute: v || 0 })"
          />
          <span>{{ $t('general.schedule.minutePast') }}</span>
        </template>
      </template>

      <template v-if="schedule.mode === 'daily'">
        <span>{{ $t('general.schedule.every') }}</span>
        <InputNumber
          :model-value="schedule.every"
          :min="1"
          :max="31"
          :use-grouping="false"
          :disabled="disabled"
          :aria-label="$t('general.schedule.unit.daily', schedule.every)"
          input-class="w-20"
          :data-test-id="`${testId}-every`"
          @update:model-value="v => set({ every: v || 1 })"
        />
        <span>{{ $t('general.schedule.unit.daily', schedule.every) }}</span>
      </template>

      <div
        v-if="schedule.mode === 'weekly'"
        class="flex flex-wrap gap-1"
        role="group"
        :aria-label="$t('general.schedule.days')"
      >
        <Button
          v-for="d in weekdays"
          :key="d.value"
          :label="d.label"
          :aria-label="d.name"
          :aria-pressed="schedule.days.includes(d.value)"
          :severity="schedule.days.includes(d.value) ? 'primary' : 'secondary'"
          :outlined="!schedule.days.includes(d.value)"
          size="small"
          :disabled="disabled"
          :data-test-id="`${testId}-day-${d.value}`"
          @click="toggleDay(d.value)"
        />
      </div>

      <template v-if="schedule.mode === 'monthly'">
        <span>{{ $t('general.schedule.onDay') }}</span>
        <InputNumber
          :model-value="schedule.day"
          :min="1"
          :max="31"
          :use-grouping="false"
          :disabled="disabled"
          :aria-label="$t('general.schedule.dayOfMonth')"
          input-class="w-20"
          :data-test-id="`${testId}-day`"
          @update:model-value="v => set({ day: v || 1 })"
        />
      </template>

      <template v-if="hasTime">
        <span>{{ $t('general.schedule.at') }}</span>
        <InputText
          type="time"
          :model-value="time"
          :disabled="disabled"
          :aria-label="$t('general.schedule.time')"
          :data-test-id="`${testId}-time`"
          @update:model-value="setTime"
        />
      </template>
    </div>

    <InputText
      v-else
      :id="inputId"
      :model-value="value"
      :disabled="disabled"
      :aria-label="$t('general.schedule.expression')"
      placeholder="0 6 * * *"
      class="font-mono"
      :data-test-id="`${testId}-expression`"
      @update:model-value="v => send(String(v ?? ''))"
    />

    <small
      class="whitespace-normal break-words"
      :class="invalid ? 'text-red-600' : 'text-muted-color'"
      :data-test-id="`${testId}-reading`"
    >
      {{ reading }}
    </small>

    <Button
      v-if="!disabled && (!raw || parsed)"
      :label="raw ? $t('general.schedule.useBuilder') : $t('general.schedule.editExpression')"
      link
      size="small"
      class="self-start p-0"
      :data-test-id="`${testId}-toggle`"
      @click="toggleRaw"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Button from 'primevue/button'
import InputNumber from 'primevue/inputnumber'
import InputText from 'primevue/inputtext'
import CSegmented from './CSegmented.vue'
import {
  DEFAULT_SCHEDULE,
  SCHEDULE_MODES,
  type Schedule,
  type ScheduleMode,
  buildSchedule,
  cronShape,
  parseSchedule,
} from './schedule'

// Form hosts such as the TAQ builder bind a placeholder and options to every
// input; only a class is taken from them.
defineOptions({ inheritAttrs: false })

const props = withDefaults(
  defineProps<{
    // A five-field cron expression in the server's time zone; a form host
    // offering presets may hand over the matching option, `{ label, value }`.
    modelValue?: string | { value?: unknown } | unknown[] | null
    disabled?: boolean
    inputId?: string
    testId?: string
  }>(),
  { modelValue: '', disabled: false, inputId: undefined, testId: 'schedule' },
)

const emit = defineEmits<{ 'update:modelValue': [value: string] }>()

const { t, locale } = useI18n()

// The expression, read out of an option or a one-item list when given one.
const value = computed(() => {
  let v: unknown = props.modelValue
  while (v && typeof v === 'object') v = Array.isArray(v) ? v[0] : (v as { value?: unknown }).value
  return typeof v === 'string' ? v.trim() : ''
})
const parsed = computed(() => parseSchedule(value.value))

const schedule = ref<Schedule>({ ...DEFAULT_SCHEDULE })
// Shows the expression itself: chosen, or the builder cannot show the value.
const raw = ref(false)
let emitted: string | null = null

watch(
  value,
  v => {
    if (v === emitted) return
    emitted = null
    const s = parseSchedule(v)
    if (s) schedule.value = s
    raw.value = !s && v !== ''
  },
  { immediate: true },
)

function send(v: string) {
  emitted = v
  emit('update:modelValue', v)
}

function set(patch: Partial<Schedule>) {
  schedule.value = { ...schedule.value, ...patch }
  send(buildSchedule(schedule.value))
}

function setMode(value: unknown) {
  const mode = value as ScheduleMode
  raw.value = false
  const every = mode === 'minutes' ? 15 : 1
  set({ mode, every: schedule.value.mode === mode ? schedule.value.every : every })
}

function toggleRaw() {
  if (raw.value && parsed.value) schedule.value = parsed.value
  raw.value = !raw.value
}

function toggleDay(d: number) {
  const days = schedule.value.days.includes(d)
    ? schedule.value.days.filter(x => x !== d)
    : [...schedule.value.days, d]
  if (days.length) set({ days })
}

const hasTime = computed(() => ['daily', 'weekly', 'monthly'].includes(schedule.value.mode))
const time = computed(
  () =>
    `${String(schedule.value.hour).padStart(2, '0')}:${String(schedule.value.minute).padStart(2, '0')}`,
)

function setTime(v: string | undefined) {
  const m = /^(\d{1,2}):(\d{2})/.exec(v || '')
  if (m) set({ hour: Number(m[1]), minute: Number(m[2]) })
}

const modeOptions = computed(() =>
  SCHEDULE_MODES.map(m => ({ label: t(`general.schedule.mode.${m}`), value: m })),
)

// Monday first; 2024-01-07 was a Sunday.
const weekdays = computed(() =>
  [1, 2, 3, 4, 5, 6, 0].map(d => {
    const date = new Date(2024, 0, 7 + d)
    return {
      value: d,
      label: new Intl.DateTimeFormat(locale?.value, { weekday: 'short' }).format(date),
      name: new Intl.DateTimeFormat(locale?.value, { weekday: 'long' }).format(date),
    }
  }),
)

// The expression in words, in the viewer's language where cronstrue has it.
type Describe = (_expr: string, _opts: Record<string, unknown>) => string
const describe = ref<Describe | null>(null)
import('cronstrue/i18n').then(m => (describe.value = m.default.toString))

const read = computed((): { text: string; bad: boolean } => {
  if (!value.value) return { text: t('general.schedule.empty'), bad: false }
  const fail = { text: t('general.schedule.invalid'), bad: true }
  if (!cronShape(value.value)) return fail
  if (!describe.value) return { text: value.value, bad: false }
  try {
    const words = describe.value(value.value, {
      locale: locale?.value,
      use24HourTimeFormat: true,
      verbose: false,
    })
    return { text: t('general.schedule.reading', { words }), bad: false }
  } catch {
    return fail
  }
})
const reading = computed(() => read.value.text)
const invalid = computed(() => read.value.bad)
</script>
