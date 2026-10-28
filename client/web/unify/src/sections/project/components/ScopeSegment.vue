<template>
  <CSegmented
    :model-value="modelValue"
    :options="options"
    option-value="key"
    :test-id="testId"
    :disabled="disabled"
    :fluid="fluid"
    @update:model-value="$emit('update:modelValue', $event)"
  />
</template>

<script setup>
import { components } from '@planetcrust/human-vue'

// CSegmented over options keyed by `key`, tested as `scope-<key>` unless named
// otherwise: a wrapper for callers not yet on CSegmented.
const { CSegmented } = components

defineProps({
  options: { type: Array, required: true },
  modelValue: { type: [String, Number, Boolean], default: '' },
  testId: { type: String, default: 'scope' },
  disabled: { type: Boolean, default: false },
  fluid: { type: Boolean, default: false },
})

defineEmits(['update:modelValue'])
</script>
