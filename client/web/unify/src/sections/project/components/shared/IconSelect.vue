<template>
  <CInputSelect
    :options="options"
    option-value="value"
    option-look="plain"
    :show-clear="false"
    v-bind="$attrs"
  />
</template>

<script setup>
import { components } from '@planetcrust/human-vue'

// A CInputSelect over options `{ value, label, icon?, count? }`, each drawn
// as its glyph and label in the list and in the chosen value.
defineOptions({ inheritAttrs: false })

defineProps({
  options: { type: Array, default: () => [] },
})

const { CInputSelect } = components
</script>
