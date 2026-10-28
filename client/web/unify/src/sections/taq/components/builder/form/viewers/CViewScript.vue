<template>
  <code
    v-if="line"
    class="min-w-0 font-mono text-xs whitespace-normal break-words text-color-emphasis"
    data-test-id="taq-script-viewer"
  >
    {{ line }}
  </code>
  <CValueUnset v-else class="min-w-0">{{ $t('builder.script.preview.empty') }}</CValueUnset>
</template>

<script setup>
// A Script argument in a step preview: the script's first line
import { computed } from 'vue'
import { components } from '@planetcrust/human-vue'
import { firstLine } from '../inputs/script-source'

const { CValueUnset } = components

const props = defineProps({
  modelValue: { type: String, default: null },
})

const line = computed(() => firstLine(props.modelValue))
</script>
