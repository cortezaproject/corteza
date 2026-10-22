<template>
  <Select
    :model-value="modelValue || null"
    :input-id="inputId"
    :options="options"
    option-label="label"
    option-value="value"
    :placeholder="placeholder || $t('project.console.panel.noOwner')"
    show-clear
    filter
    :disabled="disabled"
    :data-test-id="testId"
    @update:model-value="$emit('update:modelValue', $event || '')"
  >
    <template #value="{ value, placeholder }">
      <CUserAvatar v-if="value" :userID="value" :name="labelOf(value)" with-name />
      <span v-else>{{ placeholder }}</span>
    </template>
    <template #option="{ option }">
      <CUserAvatar :userID="option.value" :name="option.label" with-name />
    </template>
  </Select>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed } from 'vue'

const { CUserAvatar } = components

// Owner picker over the project chain's members; the value is a user ID and
// `placeholder` names an empty one.
const props = defineProps({
  modelValue: { type: String, default: '' },
  members: { type: Array, default: () => [] },
  inputId: { type: String, default: undefined },
  placeholder: { type: String, default: '' },
  disabled: { type: Boolean, default: false },
  testId: { type: String, default: 'owner' },
})

defineEmits(['update:modelValue'])

const options = computed(() => props.members.map(m => ({ value: m.id, label: m.name })))
const labelOf = id => options.value.find(o => o.value === id)?.label || id
</script>
