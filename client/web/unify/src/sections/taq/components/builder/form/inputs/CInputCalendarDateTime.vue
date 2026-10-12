<template>
  <InputText
    :model-value="localValue"
    type="datetime-local"
    step="60"
    :disabled="disabled"
    fluid
    @update:model-value="onInput"
  />
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  modelValue: { type: String, default: '' },
  disabled: { type: Boolean, default: false },
})

const emit = defineEmits(['update:modelValue'])

// A datetime-local input wants "YYYY-MM-DDTHH:MM"; strip any seconds or offset
// off the stored value for display.
const localValue = computed(() => {
  const m = (props.modelValue || '').match(/^(\d{4}-\d{2}-\d{2}T\d{2}:\d{2})/)
  return m ? m[1] : ''
})

// Store the wall-clock time with seconds; the TIME ZONE field gives it meaning,
// so Google reads it in the chosen zone rather than as UTC.
function onInput(value) {
  emit('update:modelValue', value ? `${value}:00` : '')
}
</script>
