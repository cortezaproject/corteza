<template>
  <div
    class="flex gap-1 overflow-x-auto overflow-y-hidden border-t border-surface px-2"
    role="tablist"
  >
    <button
      v-for="tab in tabs"
      :id="`${testId}-tab-${tab.key}`"
      :key="tab.key"
      type="button"
      role="tab"
      :aria-selected="modelValue === tab.key"
      class="flex shrink-0 items-center gap-2 h-12 px-4 border-b-2 text-base font-semibold whitespace-nowrap transition-colors"
      :class="
        modelValue === tab.key
          ? 'border-current text-primary'
          : 'border-transparent text-muted-color hover:text-color'
      "
      :data-test-id="`${testId}-tab-${tab.key}`"
      @click="$emit('update:modelValue', tab.key)"
    >
      {{ tab.label }}
      <span
        v-if="tab.count != null"
        class="text-xs font-bold rounded-full px-2 py-0.5"
        :class="tab.tone ? hue(tab.tone).pill : 'bg-emphasis text-muted-color'"
        :data-test-id="`${testId}-tab-${tab.key}-count`"
      >
        {{ tab.count }}
      </span>
    </button>
  </div>
</template>

<script setup>
import { hue } from '@planetcrust/human-vue'

// A panel's tab bar, a band in its header card under a top hairline: one tab
// selected, the active one in the primary colour and underlined, each with an
// optional count, tinted by the tab's `tone` (a hue) when it has one.
defineProps({
  tabs: { type: Array, required: true },
  modelValue: { type: String, required: true },
  testId: { type: String, required: true },
})

defineEmits(['update:modelValue'])
</script>
