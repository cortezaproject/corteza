<template>
  <IconField class="min-w-56 flex-1 max-w-sm">
    <InputIcon class="pi pi-search" />
    <InputText
      :model-value="modelValue"
      :placeholder="placeholder"
      size="small"
      class="w-full"
      :data-test-id="testId"
      @update:model-value="$emit('update:modelValue', $event)"
    />
  </IconField>
</template>

<script setup>
// Search box for a register's toolbar.
defineProps({
  modelValue: { type: String, default: '' },
  placeholder: { type: String, default: '' },
  testId: { type: String, default: 'search' },
})

defineEmits(['update:modelValue'])
</script>
