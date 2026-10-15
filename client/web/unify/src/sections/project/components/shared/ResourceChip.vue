<template>
  <span
    class="inline-flex items-center gap-1 rounded-md border border-surface px-1.5 py-0.5 text-xs font-semibold text-color whitespace-normal break-words"
  >
    <i :class="[icon, tone.text]" class="text-[0.7rem]" aria-hidden="true" />
    <slot>{{ label }}</slot>
  </span>
</template>

<script setup>
import { hue as hueOf } from '@planetcrust/human-vue'
import { computed } from 'vue'

// A resource named inline — a module, a knowledge base, an agent — as a square
// chip with its icon in its hue: a module's own, or its kind's.
const props = defineProps({
  icon: { type: String, required: true },
  hue: { type: String, default: 'gray' },
  label: { type: String, default: '' },
})

const tone = computed(() => hueOf(props.hue))
</script>
