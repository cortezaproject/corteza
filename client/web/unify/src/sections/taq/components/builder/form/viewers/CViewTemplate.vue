<template>
  <span
    class="min-w-0 whitespace-normal break-words"
    :class="displayLabel !== notSet ? 'text-color-emphasis' : 'italic text-muted-color'"
    :title="displayLabel"
  >
    {{ displayLabel }}
  </span>
</template>

<script setup>
import { inject, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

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
