<template>
  <label
    class="inline-flex items-center gap-2 min-w-0 text-sm text-color select-none"
    :class="disabled ? 'opacity-60 cursor-default' : 'cursor-pointer'"
    :data-test-id="testId || undefined"
  >
    <ToggleSwitch
      :model-value="modelValue"
      :disabled="disabled"
      class="shrink-0"
      @update:model-value="$emit('update:modelValue', $event)"
    />
    <span class="min-w-0 whitespace-normal break-words">{{ label }}</span>
  </label>
</template>

<script setup lang="ts">
// An on/off switch with its label beside it, for a toolbar or a row: a layer
// or a filter that is shown or not. A setting that changes behaviour takes
// CInputToggleCard; a form field takes CInputSwitch.
defineOptions({ name: 'CInputSwitchInline' })

withDefaults(
  defineProps<{
    modelValue?: boolean
    label?: string
    disabled?: boolean
    testId?: string
  }>(),
  { modelValue: false, label: '', disabled: false, testId: '' },
)

defineEmits<{ 'update:modelValue': [value: boolean] }>()
</script>
