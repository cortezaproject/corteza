<template>
  <div class="flex flex-wrap gap-1.5" :data-test-id="`${testId}s`">
    <button
      v-for="icon in icons"
      :key="icon"
      type="button"
      :disabled="disabled"
      class="w-9 h-9 rounded-lg grid place-items-center border transition-colors disabled:cursor-default"
      :class="
        icon === modelValue
          ? color
            ? `${hue(color).solid} border-transparent`
            : 'border-primary bg-emphasis text-color'
          : 'border-surface text-muted-color hover:bg-emphasis'
      "
      :aria-pressed="icon === modelValue"
      :aria-label="icon.replace('pi pi-', '')"
      :data-test-id="`${testId}-${icon.replace('pi pi-', '')}`"
      @click="$emit('update:modelValue', icon)"
    >
      <i :class="icon" />
    </button>
  </div>
</template>

<script setup>
import { hue } from '@planetcrust/human-vue'

// A grid of icons to pick one from; the picked one shows in the chosen colour.
defineProps({
  modelValue: { type: String, default: '' },
  icons: { type: Array, required: true },
  color: { type: String, default: '' },
  disabled: { type: Boolean, default: false },
  testId: { type: String, default: 'icons' },
})

defineEmits(['update:modelValue'])
</script>
