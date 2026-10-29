<template>
  <div class="flex items-end gap-2 flex-wrap" data-test-id="dl-rules-params">
    <CFormGroup
      v-for="p in presetParams(preset)"
      :input-id="`${uid}-${p}`"
      :key="p"
      :label="$t(`project.console.dataLayer.rules.validation.params.${p}`)"
    >
      <InputNumber
        v-model="values[p]"
        :input-id="`${uid}-${p}`"
        size="small"
        :max-fraction-digits="6"
        :data-test-id="`dl-rules-param-${p}`"
      />
    </CFormGroup>
    <CFormGroup
      v-if="presetOther(preset)"
      :input-id="`${uid}-other`"
      :label="$t(`project.console.dataLayer.rules.validation.params.${preset}`)"
    >
      <CInputSelect
        v-model="values.other"
        :input-id="`${uid}-other`"
        :options="otherOptions"
        option-label="label"
        option-value="value"
        size="small"
        class="min-w-48"
        :placeholder="$t('project.console.dataLayer.rules.validation.params.noOther')"
        data-test-id="dl-rules-param-other"
      />
    </CFormGroup>
    <Button
      :label="$t('project.console.dataLayer.rules.add')"
      icon="pi pi-check"
      size="small"
      :disabled="!complete"
      data-test-id="dl-rules-param-add"
      @click="add"
    />
    <Button
      :label="$t('project.console.dataLayer.rules.cancel')"
      size="small"
      severity="secondary"
      variant="text"
      data-test-id="dl-rules-param-cancel"
      @click="$emit('cancel')"
    />
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, reactive, useId, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  otherFieldsFor,
  presetOther,
  presetParams,
  validatorTest,
} from '../../config/dataLayerRules'

const { CInputSelect } = components

// The values a validator preset needs (a range's bounds, the field it is
// compared with), then Add, which hands back the finished `{ test, error }`.
const props = defineProps({
  field: { type: Object, required: true },
  module: { type: Object, required: true },
  preset: { type: String, required: true },
})

const emit = defineEmits(['add', 'cancel'])

const { t } = useI18n()
const uid = `dl-preset-${useId()}`

const values = reactive({ min: null, max: null, other: '' })

watch(
  () => props.preset,
  () => Object.assign(values, { min: null, max: null, other: '' }),
)

const label = f => f.label || f.name

const otherOptions = computed(() =>
  otherFieldsFor(props.preset, props.field, props.module).map(f => ({
    value: f.name,
    label: label(f),
  })),
)

const complete = computed(() => {
  const nums = presetParams(props.preset)
  if (nums.some(p => values[p] == null)) return false
  if (nums.length === 2 && values.min > values.max) return false
  return !presetOther(props.preset) || !!values.other
})

const add = () => {
  if (!complete.value) return
  const { min, max, other } = values
  const otherField = (props.module.fields || []).find(x => x.name === other)
  const words = { label: label(props.field), min, max, other: otherField ? label(otherField) : '' }
  emit('add', {
    test: validatorTest(props.preset, props.field, { min, max, other }),
    error: t(`project.console.dataLayer.rules.validation.errors.${props.preset}`, words),
  })
}
</script>
