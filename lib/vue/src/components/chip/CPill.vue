<template>
  <span
    class="inline-flex items-center max-w-full min-w-0 rounded-xl py-0.5 text-xs"
    :class="classes"
    :data-tone="toneName"
  >
    <i v-if="icon" :class="icon" class="text-xs shrink-0" />
    <span class="min-w-0 whitespace-normal break-words" data-pill-part="label"><slot /></span>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { hue, isHue, type HueName } from '../../utils/hues'
import { PILL_MEANINGS } from './pillTones'

// A small rounded pill for a count, a status or a fact. `soft` is a tinted
// pill in bold; `outline` adds a border and reads as a quieter fact chip.
// `tone` is what the state means — `positive`, `info`, `attention`,
// `negative` — which this pill colours the same way everywhere; or a hue name
// from utils/hues, `neutral` (grey surface), `plain` (no fill, muted text) or
// `primary` (solid in the app's own colour, for a count of new things).
// A label wider than its container wraps inside it.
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

const UNHUED: Record<PillVariant, Record<'neutral' | 'plain' | 'primary', string>> = {
  soft: {
    neutral: 'bg-emphasis text-muted-color',
    plain: 'text-muted-color',
    primary: 'bg-primary text-primary-contrast',
  },
  outline: {
    neutral: 'bg-emphasis border-surface text-color',
    plain: 'border-surface text-muted-color',
    primary: 'border-primary text-primary',
  },
}

const variantName = computed<PillVariant>(() => (props.variant === 'outline' ? 'outline' : 'soft'))

const toneName = computed((): HueName | 'plain' | 'neutral' | 'primary' => {
  // A meaning resolves to its hue; `data-tone` carries the hue.
  const tone: string = PILL_MEANINGS[props.tone as keyof typeof PILL_MEANINGS] ?? props.tone
  return isHue(tone) || tone === 'plain' || tone === 'primary' ? tone : 'neutral'
})

const classes = computed(() => {
  const v = variantName.value
  const t = toneName.value
  let colour: string
  if (t === 'neutral' || t === 'plain' || t === 'primary') colour = UNHUED[v][t]
  else colour = v === 'outline' ? `${hue(t).pill} ${hue(t).border}` : hue(t).pill
  return `${SHAPE[v]} ${colour}`
})
</script>
