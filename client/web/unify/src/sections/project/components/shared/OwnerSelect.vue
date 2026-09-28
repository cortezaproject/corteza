<template>
  <Select
    :model-value="modelValue || null"
    :input-id="inputId"
    :options="options"
    option-label="label"
    option-value="value"
    :placeholder="$t('project.console.record.noOwner')"
    show-clear
    filter
    :disabled="disabled"
    :data-test-id="testId"
    @update:model-value="$emit('update:modelValue', $event || '')"
  />
</template>

<script setup>
import { computed } from 'vue'

// Owner picker over the project chain's members; the value is a user ID.
const props = defineProps({
  modelValue: { type: String, default: '' },
  members: { type: Array, default: () => [] },
  inputId: { type: String, default: undefined },
  disabled: { type: Boolean, default: false },
  testId: { type: String, default: 'owner' },
})

defineEmits(['update:modelValue'])

const options = computed(() => props.members.map(m => ({ value: m.id, label: m.name })))
</script>
