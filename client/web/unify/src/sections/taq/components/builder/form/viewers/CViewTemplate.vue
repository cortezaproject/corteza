<template>
  <CValueUnset v-if="displayLabel === notSet" class="min-w-0" :title="displayLabel">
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
import { inject, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { components } from '@planetcrust/human-vue'

const { CValueUnset } = components

const { t } = useI18n()

const props = defineProps({
  modelValue: { type: [String, Number], default: null },
})

const $SystemAPI = inject('$SystemAPI')
const notSet = t('builder.preview.notSet')
const displayLabel = ref(notSet)

async function resolve(templateID) {
  if (!templateID || templateID === '0') {
    displayLabel.value = notSet
    return
  }

  try {
    const template = await $SystemAPI.templateRead({ templateID: String(templateID) })
    displayLabel.value = template.meta?.short || template.handle || String(templateID)
  } catch {
    displayLabel.value = String(templateID)
  }
}

watch(() => props.modelValue, resolve, { immediate: false })
onMounted(() => resolve(props.modelValue))
</script>
