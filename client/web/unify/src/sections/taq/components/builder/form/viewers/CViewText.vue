<template>
  <CValueUnset v-if="!modelValue" class="min-w-0">{{ notSet }}</CValueUnset>
  <span
    v-else
    class="min-w-0 whitespace-normal break-words text-color-emphasis"
    :title="String(modelValue)"
  >
    {{ modelValue }}
  </span>
</template>

<script setup>
import { useI18n } from 'vue-i18n'
import { components } from '@planetcrust/human-vue'

const { CValueUnset } = components

const { t } = useI18n()
const notSet = t('builder.preview.notSet')

defineProps({
  modelValue: { type: [String, Number], default: null },
})
</script>
