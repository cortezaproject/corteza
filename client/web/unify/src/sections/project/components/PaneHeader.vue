<template>
  <div
    class="flex items-center gap-3 px-5 py-4 border-b border-surface bg-emphasis"
    data-test-id="pane-header"
  >
    <span
      class="w-10 h-10 rounded-lg grid place-items-center shrink-0 text-lg"
      :class="hue(tint).solid"
    >
      <i :class="icon" />
    </span>
    <h2
      class="flex-1 min-w-0 text-lg font-semibold leading-tight whitespace-normal break-words text-color"
    >
      {{ title }}
    </h2>
    <slot name="actions" />
  </div>
</template>

<script setup>
import { hue } from '@planetcrust/human-vue'

// Main-pane header band: the section's solid hue tile and title, actions on
// the right.
defineProps({
  icon: { type: String, default: 'pi pi-circle' },
  tint: { type: String, default: 'gray' },
  title: { type: String, required: true },
})
</script>
