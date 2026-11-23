<template>
  <span
    v-if="typed"
    class="min-w-0 whitespace-normal break-words text-color-emphasis"
    data-test-id="taq-document-reference-viewer"
  >
    {{ t('builder.documentReference.typed', { count: String(modelValue).length }) }}
  </span>
  <CValueUnset v-else class="min-w-0">{{ t('builder.preview.notSet') }}</CValueUnset>
</template>

<script setup>
// A document attachment in a step preview: typed content as its length, never
// its raw text.
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { components } from '@planetcrust/human-vue'

const { CValueUnset } = components

const props = defineProps({
  modelValue: { type: [String, Number, Object], default: null },
})

const { t } = useI18n()

const typed = computed(() => typeof props.modelValue === 'string' && props.modelValue !== '')
</script>
