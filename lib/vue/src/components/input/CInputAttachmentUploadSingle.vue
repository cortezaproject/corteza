<template>
  <CInputAttachmentUpload
    :model-value="modelValue"
    :multiple="false"
    :disabled="disabled"
    @update:model-value="$emit('update:modelValue', $event)"
  />
</template>

<script setup>
import CInputAttachmentUpload from './CInputAttachmentUpload.vue'

defineOptions({ inheritAttrs: false })

defineProps({
  modelValue: {
    type: [String, Number],
    default: null,
  },
  disabled: {
    type: Boolean,
    default: false,
  },
})

defineEmits(['update:modelValue'])
</script>
