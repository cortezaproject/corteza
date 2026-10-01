<template>
  <div class="flex flex-wrap items-center gap-2" :data-test-id="`${testId}s`">
    <button
      v-for="name in choices"
      :key="name || 'none'"
      type="button"
      :disabled="disabled"
      class="w-7 h-7 rounded-full border disabled:cursor-default"
      :class="[
        name ? `${hue(name).solid} border-transparent` : 'bg-surface border-surface',
        name === (modelValue || '') ? 'ring-2 ring-primary' : '',
      ]"
      :aria-pressed="name === (modelValue || '')"
      :aria-label="name || noneLabel"
      :data-test-id="`${testId}-${name || 'none'}`"
      @click="$emit('update:modelValue', name)"
    />
  </div>
</template>

<script setup>
import { HUE_NAMES, hue } from '@planetcrust/human-vue'
import { computed } from 'vue'

// A row of the palette's hues to pick one from; `allowNone` adds a plain swatch.
const props = defineProps({
  modelValue: { type: String, default: '' },
  allowNone: { type: Boolean, default: true },
  noneLabel: { type: String, default: '' },
  disabled: { type: Boolean, default: false },
  testId: { type: String, default: 'colors' },
})

defineEmits(['update:modelValue'])

const choices = computed(() => (props.allowNone ? ['', ...HUE_NAMES] : HUE_NAMES))
</script>
