<template>
  <div class="flex items-center gap-1.5 flex-wrap" :data-test-id="testId">
    <button
      v-for="option in options"
      :key="option.key"
      type="button"
      class="inline-flex items-center gap-1.5 h-8 px-3 rounded-full border text-sm transition-colors"
      :class="
        selected(option.key)
          ? 'bg-primary border-transparent text-primary-contrast font-semibold'
          : 'bg-surface border-surface text-color hover:bg-emphasis'
      "
      :aria-pressed="selected(option.key)"
      :data-test-id="`${testId}-${option.key || 'all'}`"
      @click="toggle(option.key)"
    >
      <span v-if="option.dot" class="w-2 h-2 rounded-full" :class="option.dot" />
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
// Pill filters, the selected ones filled. Single-select holds one key ('' is
// none); `multiple` holds an array and toggles each key in and out.
const props = defineProps({
  options: { type: Array, required: true },
  modelValue: { type: [String, Array], default: '' },
  multiple: { type: Boolean, default: false },
  testId: { type: String, default: 'filter' },
})

const emit = defineEmits(['update:modelValue'])

const selected = key => (props.multiple ? props.modelValue.includes(key) : props.modelValue === key)

const toggle = key => {
  if (!props.multiple) return emit('update:modelValue', key)
  const next = props.modelValue.includes(key)
    ? props.modelValue.filter(k => k !== key)
    : [...props.modelValue, key]
  emit('update:modelValue', next)
}
</script>
