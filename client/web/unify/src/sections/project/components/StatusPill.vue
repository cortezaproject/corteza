<template>
  <span
    class="inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-bold whitespace-nowrap"
    :class="classes"
  >
    <i v-if="icon" :class="icon" class="text-xs" />
    <slot />
  </span>
</template>

<script setup>
import { computed } from 'vue'

// Small status chip. `tone` picks the colour by meaning (lifecycle, risk
// class, member status, version state) so every caller reads the same way.
const TONES = {
  draft: 'bg-blue-50 text-blue-700 dark:bg-blue-950/40 dark:text-blue-300',
  live: 'bg-green-50 text-green-700 dark:bg-green-950/40 dark:text-green-300',
  governance: 'bg-amber-50 text-amber-700 dark:bg-amber-950/40 dark:text-amber-300',
  high: 'bg-rose-50 text-rose-700 dark:bg-rose-950/40 dark:text-rose-300',
  limited: 'bg-amber-50 text-amber-700 dark:bg-amber-950/40 dark:text-amber-300',
  minimal: 'bg-emphasis text-muted-color',
  blocked: 'bg-rose-50 text-rose-700 dark:bg-rose-950/40 dark:text-rose-300',
  archive: 'bg-emphasis text-muted-color',
  invited: 'bg-blue-50 text-blue-700 dark:bg-blue-950/40 dark:text-blue-300',
  suspended: 'bg-rose-50 text-rose-700 dark:bg-rose-950/40 dark:text-rose-300',
  neutral: 'bg-emphasis text-muted-color',
}

const props = defineProps({
  tone: { type: String, default: 'neutral' },
  icon: { type: String, default: '' },
})

const classes = computed(() => TONES[props.tone] || TONES.neutral)
</script>
