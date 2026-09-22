<template>
  <div class="flex flex-col items-center justify-center text-center gap-3 py-16 px-6">
    <span class="w-14 h-14 rounded-xl grid place-items-center text-2xl" :class="tile">
      <i :class="icon" />
    </span>
    <div class="text-lg font-semibold text-color">{{ title }}</div>
    <p class="max-w-lg text-sm text-muted-color">{{ text }}</p>
    <Button
      v-if="actionLabel"
      :label="actionLabel"
      icon="pi pi-plus"
      size="small"
      :disabled="actionDisabled"
      class="mt-2"
    />
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { hue } from '../config/palette'

// Empty state of a section: icon, title, one sentence, and the single action
// that resolves it.
const props = defineProps({
  icon: { type: String, default: 'pi pi-inbox' },
  hue: { type: String, default: 'gray' },
  title: { type: String, required: true },
  text: { type: String, default: '' },
  actionLabel: { type: String, default: '' },
  actionDisabled: { type: Boolean, default: false },
})

const tile = computed(() => `${hue(props.hue).bg} ${hue(props.hue).text}`)
</script>
