<template>
  <CInputModuleField
    :model-value="modelValue"
    :module-i-d="moduleID"
    :kinds="['File']"
    :disabled="disabled"
    :placeholder="placeholder"
    @update:model-value="$emit('update:modelValue', $event)"
  />
</template>

<script setup>
import CInputModuleField from './CInputModuleField.vue'

defineOptions({ inheritAttrs: false })

defineProps({
  // The chosen field's name.
  modelValue: {
    type: String,
    default: null,
  },
  // Resolved from the step's module field through the input's dependsOn context.
  moduleID: {
    type: [String, Number],
    default: '',
  },
  placeholder: {
    type: String,
    default: '',
  },
  disabled: {
    type: Boolean,
    default: false,
  },
})

defineEmits(['update:modelValue'])
</script>
