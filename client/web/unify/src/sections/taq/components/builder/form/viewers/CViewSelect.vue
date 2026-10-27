<template>
  <CValueUnset v-if="modelValue == null || modelValue === ''" class="min-w-0" :title="displayLabel">
    {{ displayLabel }}
  </CValueUnset>
  <span
    v-else
    class="min-w-0 whitespace-normal break-words text-color-emphasis"
    :title="displayLabel"
  >
    {{ displayLabel }}
  </span>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { components } from '@planetcrust/human-vue'

const { CValueUnset } = components

const { t } = useI18n()

const props = defineProps({
  modelValue: { type: [String, Number], default: null },
  options: { type: Array, default: () => [] },
})

const displayLabel = computed(() => {
  if (props.modelValue == null || props.modelValue === '') {
    return t('builder.preview.notSet')
  }

  // Match value to option label
  const match = props.options.find(o => o.value === props.modelValue)
  if (match) return match.label || String(props.modelValue)

  return String(props.modelValue)
})
</script>
