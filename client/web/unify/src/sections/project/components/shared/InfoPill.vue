<template>
  <span
    class="inline-flex items-center gap-1.5 rounded-full border px-2.5 py-0.5 text-xs font-semibold whitespace-nowrap"
    :class="TONES[tone] || TONES.neutral"
  >
    <i v-if="icon" :class="icon" class="text-xs" />
    <slot />
  </span>
</template>

<script setup>
// A bordered fact chip on a register card: who, where, how long.
const TONES = {
  neutral: 'bg-emphasis border-surface text-color',
  blue: 'bg-blue-50 border-blue-200 text-blue-700 dark:bg-blue-950/40 dark:border-blue-800/60 dark:text-blue-300',
  plain: 'border-surface text-muted-color',
}

defineProps({
  tone: { type: String, default: 'neutral' },
  icon: { type: String, default: '' },
})
</script>
