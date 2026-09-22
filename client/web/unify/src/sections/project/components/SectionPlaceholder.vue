<template>
  <div class="flex flex-col items-center justify-center text-center gap-3 py-16 px-6">
    <span class="w-14 h-14 rounded-xl grid place-items-center text-2xl" :class="tile">
      <i :class="icon" />
    </span>
    <div class="text-lg font-semibold text-color">{{ title }}</div>
    <p class="max-w-lg text-sm text-muted-color">{{ text }}</p>
    <p v-if="note" class="max-w-lg text-xs text-muted-color italic">{{ note }}</p>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { hue } from '../config/palette'

// Stands in for a section body that is not built yet: the section's icon,
// its name, what it will hold, and a note saying so.
const props = defineProps({
  icon: { type: String, default: 'pi pi-inbox' },
  hue: { type: String, default: 'gray' },
  title: { type: String, required: true },
  text: { type: String, default: '' },
  note: { type: String, default: '' },
})

const tile = computed(() => `${hue(props.hue).bg} ${hue(props.hue).text}`)
</script>
