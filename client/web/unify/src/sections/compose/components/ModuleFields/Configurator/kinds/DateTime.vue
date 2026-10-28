<template>
  <div class="flex flex-col gap-6">
    <!-- Input type (date+time / date only / time only) -->
    <CFormGroup :label="$t('field.kind.dateTime.type.label')">
      <CSegmented
        :model-value="inputType"
        :options="inputTypeOptions"
        test-id="datetime-input-type"
        @update:model-value="onInputTypeChange"
      />
    </CFormGroup>

    <!-- Constraints (not shown when time-only) -->
    <CInputChoices
      v-if="!field.options.onlyTime"
      :model-value="constraintType"
      :label="$t('field.kind.dateTime.constraints.label')"
      :options="constraintOptions"
      input-id="constraint"
      @update:model-value="onConstraintChange"
    />

    <!-- Output format -->
    <CInputToggleCard
      v-model="field.options.outputRelative"
      :label="$t('field.kind.dateTime.relativeOutput')"
    />
    <CFormGroup
      v-if="!field.options.outputRelative"
      :label="$t('field.kind.dateTime.outputFormat')"
    >
      <InputText v-model="field.options.format" placeholder="YYYY-MM-DD HH:mm" class="w-full" />
      <small class="text-muted-color mt-1 block">
        {{ $t('field.kind.dateTime.outputFormatFootnote', ['Moment.js']) }}
      </small>
    </CFormGroup>
  </div>
</template>

<script setup>
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { components } from '@planetcrust/human-vue'

const { CSegmented } = components
const { t } = useI18n()

const field = inject('fieldDraft')

const inputTypeOptions = computed(() => [
  { value: 'dateTime', label: t('field.kind.dateTime.type.options.dateTime') },
  { value: 'date', label: t('field.kind.dateTime.type.options.date') },
  { value: 'time', label: t('field.kind.dateTime.type.options.time') },
])

const constraintOptions = computed(() => [
  { value: 'all', label: t('field.kind.dateTime.constraints.options.all') },
  { value: 'pastValuesOnly', label: t('field.kind.dateTime.constraints.options.pastValuesOnly') },
  {
    value: 'futureValuesOnly',
    label: t('field.kind.dateTime.constraints.options.futureValuesOnly'),
  },
])

const inputType = computed(() => {
  if (field.value.options.onlyDate) return 'date'
  if (field.value.options.onlyTime) return 'time'
  return 'dateTime'
})

const constraintType = computed(() => {
  if (field.value.options.onlyPastValues) return 'pastValuesOnly'
  if (field.value.options.onlyFutureValues) return 'futureValuesOnly'
  return 'all'
})

function onInputTypeChange(v) {
  field.value.options.onlyDate = v === 'date'
  field.value.options.onlyTime = v === 'time'
}

function onConstraintChange(v) {
  field.value.options.onlyPastValues = v === 'pastValuesOnly'
  field.value.options.onlyFutureValues = v === 'futureValuesOnly'
}
</script>
