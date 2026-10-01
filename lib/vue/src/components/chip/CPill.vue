<template>
  <span
    class="inline-flex items-center rounded-full py-0.5 text-xs whitespace-nowrap"
    :class="classes"
    :data-tone="toneName"
  >
    <i v-if="icon" :class="icon" class="text-xs" />
    <slot />
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { hue, isHue } from '../../utils/hues'

// A small rounded pill for a count, a status or a fact. `soft` is a tinted
// pill in bold; `outline` adds a border and reads as a quieter fact chip.
// `tone` is a hue name from utils/hues, `neutral` (grey surface) or `plain`
// (no fill, muted text).
defineOptions({ name: 'CPill' })

export type PillVariant = 'soft' | 'outline'

const props = withDefaults(
  defineProps<{
    tone?: string
    variant?: PillVariant
    icon?: string
  }>(),
  { tone: 'neutral', variant: 'soft', icon: '' },
)

const SHAPE: Record<PillVariant, string> = {
  soft: 'gap-1 px-2 font-bold',
  outline: 'gap-1.5 px-2.5 font-semibold border',
}

const NEUTRAL: Record<PillVariant, Record<'neutral' | 'plain', string>> = {
  soft: { neutral: 'bg-emphasis text-muted-color', plain: 'text-muted-color' },
  outline: {
    neutral: 'bg-emphasis border-surface text-color',
    plain: 'border-surface text-muted-color',
  },
}

const variantName = computed<PillVariant>(() => (props.variant === 'outline' ? 'outline' : 'soft'))

const toneName = computed(() =>
  isHue(props.tone) || props.tone === 'plain' ? props.tone : 'neutral',
)

const classes = computed(() => {
  const v = variantName.value
  const t = toneName.value
  let colour: string
  if (t === 'neutral' || t === 'plain') colour = NEUTRAL[v][t]
  else colour = v === 'outline' ? `${hue(t).pill} ${hue(t).border}` : hue(t).pill
  return `${SHAPE[v]} ${colour}`
})
</script>
