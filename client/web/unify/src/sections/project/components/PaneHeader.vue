<template>
  <div class="flex items-center gap-3 px-5 py-4 border-b border-surface">
    <span class="w-10 h-10 rounded-lg grid place-items-center shrink-0 text-lg" :class="tile">
      <i :class="icon" />
    </span>
    <div class="flex-1 min-w-0">
      <h2 class="text-lg font-semibold leading-tight truncate text-color">{{ title }}</h2>
      <div v-if="subtitle" class="text-sm text-muted-color mt-0.5">{{ subtitle }}</div>
    </div>
    <slot name="actions" />
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { hue } from '../config/palette'

// Main-pane header: hue tile, title, optional subtitle, actions on the right.
const props = defineProps({
  icon: { type: String, default: 'pi pi-circle' },
  hue: { type: String, default: 'gray' },
  title: { type: String, required: true },
  subtitle: { type: String, default: '' },
})

const tile = computed(() => `${hue(props.hue).bg} ${hue(props.hue).text}`)
</script>
