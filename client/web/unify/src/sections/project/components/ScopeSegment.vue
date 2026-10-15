<template>
  <div
    class="inline-flex bg-emphasis border border-surface rounded-lg p-0.5 gap-0.5"
    role="tablist"
  >
    <button
      v-for="option in options"
      :key="option.key"
      type="button"
      role="tab"
      :aria-selected="modelValue === option.key"
      :disabled="disabled"
      class="flex items-center gap-2 h-8 px-3 rounded-md text-sm font-medium whitespace-nowrap transition-colors disabled:cursor-default"
      :class="
        modelValue === option.key
          ? 'bg-surface text-color shadow-sm'
          : 'text-muted-color enabled:hover:text-color'
      "
      :data-test-id="`${testId}-${option.key || 'all'}`"
      @click="$emit('update:modelValue', option.key)"
    >
      <i v-if="option.icon" :class="option.icon" class="text-xs" />
      {{ option.label }}
      <span
        v-if="option.count != null"
        class="text-xs font-semibold rounded-full px-1.5 bg-emphasis text-muted-color"
      >
        {{ option.count }}
      </span>
    </button>
  </div>
</template>

<script setup>
// Segmented control: one selected option out of a short list, each with an
// optional icon and count. An option keyed '' is tested as `<testId>-all`.
// Disabled, it shows the selection and takes no clicks.
defineProps({
  options: { type: Array, required: true },
  modelValue: { type: String, default: '' },
  testId: { type: String, default: 'scope' },
  disabled: { type: Boolean, default: false },
})

defineEmits(['update:modelValue'])
</script>
