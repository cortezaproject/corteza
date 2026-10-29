<template>
  <div class="flex flex-col gap-2">
    <CInputSelect
      :id="inputId"
      :model-value="choice"
      :options="options"
      optionLabel="label"
      optionValue="key"
      :disabled="disabled"
      fluid
      @update:model-value="choose"
    >
      <template #value="{ value }">
        <span class="whitespace-normal break-words">{{ labelOf(value) }}</span>
      </template>
      <template #option="{ option }">
        <div class="flex flex-col whitespace-normal break-words">
          <span class="font-medium">{{ option.label }}</span>
          <span class="text-xs text-muted-color">{{ option.description }}</span>
        </div>
      </template>
    </CInputSelect>
    <InputNumber
      v-if="choice === CUSTOM"
      :input-id="`${inputId}-custom`"
      :model-value="modelValue"
      mode="decimal"
      :min="0"
      :suffix="` ${$t('agent.editor.tokenPresets.tokens')}`"
      :disabled="disabled"
      fluid
      @update:model-value="$emit('update:modelValue', $event ?? 0)"
    />
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import { CUSTOM, presetFor } from '../tokenLimits'

const { CInputSelect } = components

const props = defineProps({
  modelValue: { type: Number, default: 0 },
  presets: { type: Array, required: true },
  inputId: { type: String, required: true },
  disabled: { type: Boolean, default: false },
})

const emit = defineEmits(['update:modelValue'])

const { t } = useI18n()

// Custom picked by hand stays open even while the number matches a preset.
const customPicked = ref(false)

const choice = computed(() =>
  customPicked.value ? CUSTOM : presetFor(props.presets, props.modelValue),
)

const options = computed(() => [
  ...props.presets.map(({ key, value }) => ({
    key,
    label:
      value > 0
        ? t('agent.editor.tokenPresets.withValue', {
            name: t(`agent.editor.tokenPresets.${key}.label`),
            value: value.toLocaleString(),
          })
        : t(`agent.editor.tokenPresets.${key}.label`),
    description: t(`agent.editor.tokenPresets.${key}.description`),
  })),
  {
    key: CUSTOM,
    label: t('agent.editor.tokenPresets.custom.label'),
    description: t('agent.editor.tokenPresets.custom.description'),
  },
])

function labelOf(key) {
  return options.value.find(o => o.key === key)?.label ?? ''
}

function choose(key) {
  customPicked.value = key === CUSTOM
  if (key === CUSTOM) return
  emit('update:modelValue', props.presets.find(p => p.key === key).value)
}

defineExpose({ choice })
</script>
